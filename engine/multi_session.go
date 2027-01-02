package engine

import (
	"crypto/tls"
	"fmt"
	"sync"

	"github.com/wxcuop/gofixmsg/engine/session"
	"github.com/wxcuop/gofixmsg/fixmsg"
	"github.com/wxcuop/gofixmsg/network"
	"github.com/wxcuop/gofixmsg/state"
	"github.com/wxcuop/gofixmsg/store"
)

// MultiSessionEngine manages multiple concurrent FIX sessions.
// It supports acceptor-mode operation where multiple initiators can connect
// to a single acceptor, each establishing its own independent session.
type MultiSessionEngine struct {
	// session map keyed by session ID
	sessions map[string]*FixEngine
	stopped  bool
	mu       sync.RWMutex

	// Acceptor listens for incoming connections
	Acceptor *network.Acceptor

	// Application callback interface (shared across all sessions)
	App Application

	// Per-session factories (for creating state machines and stores)
	StateMachineFactory func(string) *state.StateMachine
	StoreFactory        func(string) store.Store
	Metrics             Metrics
	defaultSettings     *SessionSettings
	sessionSettings     map[string]SessionSettings
}

// NewMultiSessionEngine creates a new multi-session engine for the given address.
func NewMultiSessionEngine(addr string) *MultiSessionEngine {
	return &MultiSessionEngine{
		sessions:            make(map[string]*FixEngine),
		Acceptor:            network.NewAcceptor(addr),
		App:                 &NoOpApplication{},
		StateMachineFactory: NewDefaultStateMachine,
		StoreFactory:        NewDefaultStore,
	}
}

// SetApplication sets the application callback for all sessions.
func (m *MultiSessionEngine) SetApplication(app Application) {
	m.App = app
}

// SetStateMachineFactory sets the factory function for creating state machines per session.
func (m *MultiSessionEngine) SetStateMachineFactory(factory func(string) *state.StateMachine) {
	m.StateMachineFactory = factory
}

// SetStoreFactory sets the factory function for creating stores per session.
func (m *MultiSessionEngine) SetStoreFactory(factory func(string) store.Store) {
	m.StoreFactory = factory
}

// SetMetrics sets the Metrics implementation propagated to all accepted sessions.
func (m *MultiSessionEngine) SetMetrics(metrics Metrics) {
	m.Metrics = metrics
}

// WithTLS configures TLS on the underlying Acceptor.
func (m *MultiSessionEngine) WithTLS(cfg *tls.Config) *MultiSessionEngine {
	m.Acceptor.WithTLS(cfg)
	return m
}

// Start begins accepting incoming connections.
// Each connection creates a new session with a unique session ID.
func (m *MultiSessionEngine) Start() error {
	return m.Acceptor.Start(func(conn *network.Conn) {
		m.handleNewConnection(conn)
	})
}

// handleNewConnection processes a new incoming connection.
// It creates a session ID, initializes engine components, and starts message processing.
func (m *MultiSessionEngine) handleNewConnection(conn *network.Conn) {
	m.mu.RLock()
	stopped := m.stopped
	m.mu.RUnlock()
	if stopped {
		return
	}

	// Create session ID (will be finalized after logon contains BeginString, SenderCompID, TargetCompID)
	sessionID := generateSessionID("")

	// Create engine components
	sm := m.StateMachineFactory(sessionID)
	st := m.StoreFactory(sessionID)

	engine := NewFixEngine(nil)
	engine.AcceptorMode = true
	engine.SetApplication(m.App)
	if m.Metrics != nil {
		engine.SetMetrics(m.Metrics)
	}
	engine.SetSessionID(sessionID)
	engine.OnLogonIdentify = func(beginStr, sender, target string) {
		if sender != "" {
			engine.SenderCompID = sender
		}
		if target != "" {
			engine.TargetCompID = target
		}
		newID := generateSessionID(beginStr, sender, target)
		m.applySettingsToEngine(engine, newID)
		m.rekeySession(engine.GetSessionID(), newID, engine)
	}
	m.applySettingsToEngine(engine, sessionID)
	engine.SetupComponents(sm, st)

	// Attach connection and session (conn is already a wrapped network.Conn)
	s := session.NewSession(conn, engine.Proc)
	engine.Conn = conn.Underlying()

	// Register before AttachSession so inbound Logon cannot race ahead of registration.
	m.registerSession(sessionID, engine)

	if err := engine.AttachSession(s); err != nil {
		m.unregisterSession(engine.GetSessionID())
		conn.Close()
		return
	}

	// Keep the handler alive for the full session lifetime so Acceptor does not
	// close the connection prematurely.
	<-s.Context().Done()
	m.unregisterSession(engine.GetSessionID())
}

// rekeySession updates a session's map key and engine session ID after Logon.
func (m *MultiSessionEngine) rekeySession(oldID, newID string, eng *FixEngine) {
	if oldID == newID {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if cur, ok := m.sessions[oldID]; ok && cur == eng {
		delete(m.sessions, oldID)
		m.sessions[newID] = eng
		eng.SetSessionID(newID)
	}
}

// registerSession adds a session to the map.
func (m *MultiSessionEngine) registerSession(sessionID string, engine *FixEngine) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sessions[sessionID] = engine
}

// unregisterSession removes a session from the map and closes it.
func (m *MultiSessionEngine) unregisterSession(sessionID string) {
	m.mu.Lock()
	engine, exists := m.sessions[sessionID]
	if exists {
		delete(m.sessions, sessionID)
	}
	m.mu.Unlock()

	if exists {
		_ = engine.Close()
	}
}

// GetSession retrieves a session by ID (read-only).
func (m *MultiSessionEngine) GetSession(sessionID string) (*FixEngine, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	engine, exists := m.sessions[sessionID]
	return engine, exists
}

// SessionCount returns the number of active sessions.
func (m *MultiSessionEngine) SessionCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.sessions)
}

// Stop closes all active sessions and stops accepting new connections.
func (m *MultiSessionEngine) Stop() error {
	m.mu.Lock()
	m.stopped = true
	engines := make([]*FixEngine, 0, len(m.sessions))
	for sessionID, engine := range m.sessions {
		engines = append(engines, engine)
		delete(m.sessions, sessionID)
	}
	m.mu.Unlock()

	for _, engine := range engines {
		_ = engine.Close()
	}
	return m.Acceptor.Stop()
}

// generateSessionID creates a session ID in the format:
// "BeginString:SenderCompID:TargetCompID"
// If any component is empty, a temporary ID is used and updated after logon.
var sessionIDCounter int64 = 0
var sessionIDMu sync.Mutex

func generateSessionID(parts ...string) string {
	if len(parts) >= 3 && parts[0] != "" && parts[1] != "" && parts[2] != "" {
		return fmt.Sprintf("%s:%s:%s", parts[0], parts[1], parts[2])
	}
	// Return a temporary ID that will be updated on logon
	sessionIDMu.Lock()
	defer sessionIDMu.Unlock()
	sessionIDCounter++
	return fmt.Sprintf("temp-%d", sessionIDCounter)
}

// NewDefaultStateMachine creates a new state machine for a session.
func NewDefaultStateMachine(sessionID string) *state.StateMachine {
	return state.NewStateMachine()
}

// NewDefaultStore creates and initializes an in-memory SQLite message store for a session.
func NewDefaultStore(sessionID string) store.Store {
	st := store.NewSQLiteStore()
	_ = st.Init(":memory:")
	return st
}

// BroadcastMessage sends a message to all active sessions.
func (m *MultiSessionEngine) BroadcastMessage(msg *fixmsg.FixMessage) error {
	m.mu.RLock()
	engines := make([]*FixEngine, 0, len(m.sessions))
	for _, engine := range m.sessions {
		engines = append(engines, engine)
	}
	m.mu.RUnlock()

	var lastErr error
	for _, engine := range engines {
		if err := engine.SendMessage(msg); err != nil {
			lastErr = err
		}
	}
	return lastErr
}

// SessionIDs returns all active session IDs (for monitoring).
func (m *MultiSessionEngine) SessionIDs() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()

	ids := make([]string, 0, len(m.sessions))
	for id := range m.sessions {
		ids = append(ids, id)
	}
	return ids
}
