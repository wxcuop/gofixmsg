package engine

import (
	"context"
	"fmt"
	"log/slog"
	"math/rand"
	"net"
	"strconv"
	"sync"
	"time"

	"github.com/wxcuop/gofixmsg/config"
	"github.com/wxcuop/gofixmsg/engine/handler"
	"github.com/wxcuop/gofixmsg/engine/session"
	"github.com/wxcuop/gofixmsg/fixmsg"
	"github.com/wxcuop/gofixmsg/heartbeat"
	"github.com/wxcuop/gofixmsg/network"
	"github.com/wxcuop/gofixmsg/scheduler"
	"github.com/wxcuop/gofixmsg/state"
	"github.com/wxcuop/gofixmsg/store"
)

// FixEngine holds components needed for a session.
type FixEngine struct {
	Initiator *network.Initiator
	Conn      net.Conn
	Session   *session.Session
	Proc      *handler.Processor
	SM        *state.StateMachine
	Store     store.Store
	SeqMgr    *SeqManager
	Monitor   *HeartbeatMonitor
	// configured CompIDs for outgoing admin messages
	SenderCompID string
	TargetCompID string
	// heartbeat sender
	hbSender          *heartbeat.Heartbeat
	heartbeatInterval time.Duration
	// reconnect/backoff
	reconnectMu      sync.Mutex
	reconnectCtx     context.Context
	reconnectCancel  context.CancelFunc
	reconnectWG      sync.WaitGroup
	reconnectInitial time.Duration
	reconnectMax     time.Duration
	enableReconnect  bool // disable for tests by default
	// attach/detach synchronization
	attachMu sync.Mutex
	// application callbacks
	App Application
	// session ID for callbacks
	sessionID string
	// logger for engine operations
	Logger *slog.Logger
	// injected config manager (optional)
	Config *config.Manager
	// scheduler for config-driven actions
	Scheduler *scheduler.RuntimeScheduler
}

// SetConfig injects a config.Manager into the engine.
func (e *FixEngine) SetConfig(mgr *config.Manager) {
	e.Config = mgr
}

func (e *FixEngine) SessionSend(b []byte) error {
	if e.Session == nil {
		if e.Conn == nil {
			return fmt.Errorf("no connection/session")
		}
		// fallback: direct write
		_, err := e.Conn.Write(b)
		return err
	}
	return e.Session.Send(b)
}

func NewFixEngine(init *network.Initiator) *FixEngine {
	fe := &FixEngine{
		Initiator: init,
		Logger:    slog.Default(),
	}
	// default reconnect parameters
	fe.reconnectInitial = 1 * time.Second
	fe.reconnectMax = 30 * time.Second
	// default to NoOpApplication
	fe.App = &NoOpApplication{}
	return fe
}

// SetupComponents wires state machine and store into the engine and registers handlers.
// Also loads TLS configuration from config if ssl_* keys are present.
func (e *FixEngine) SetupComponents(sm *state.StateMachine, st store.Store) {
	e.SM = sm
	e.Store = st
	// Only create a new processor if one hasn't been set already
	if e.Proc == nil {
		e.Proc = handler.NewProcessor()
	}
	e.Proc.SetLogger(e.Logger)
	// set application on processor for FromApp callbacks
	e.Proc.SetApplication(e.App)
	// create sequence manager with a session id derived from initiator address if present
	sid := "default"
	if e.Initiator != nil && e.Initiator.Addr != "" {
		sid = e.Initiator.Addr
	}
	e.SeqMgr = NewSeqManager(st, sid)
	// read heartbeat interval and comp ids from injected config manager if present
	mgr := e.Config
	intervalSec := 30
	if mgr != nil {
		if v := mgr.Get("", "heartbeat_interval"); v != "" {
			if n, err := strconv.Atoi(v); err == nil && n > 0 {
				intervalSec = n
			}
		}
		// only set comp ids if not already configured on engine
		if e.SenderCompID == "" {
			if v := mgr.Get("", "sender_comp_id"); v != "" {
				e.SenderCompID = v
			} else {
				e.SenderCompID = "S"
			}
		}
		if e.TargetCompID == "" {
			if v := mgr.Get("", "target_comp_id"); v != "" {
				e.TargetCompID = v
			} else {
				e.TargetCompID = "T"
			}
		}
		// Load TLS configuration if ssl_* keys are present
		certFile := mgr.Get("", "ssl_cert_file")
		keyFile := mgr.Get("", "ssl_key_file")
		caFile := mgr.Get("", "ssl_ca_file")
		if certFile != "" {
			tlsCfg, err := network.LoadTLSConfig(certFile, keyFile, caFile)
			if err != nil {
				e.Logger.Warn("failed to load TLS config", "error", err, "certFile", certFile)
			} else if tlsCfg != nil {
				// Apply TLS config to Initiator if present
				if e.Initiator != nil {
					e.Initiator.WithTLS(tlsCfg)
				}
				// Note: Acceptor TLS is set separately via AcceptorWithTLS() if needed
			}
		}
	}
	// ensure defaults
	if e.SenderCompID == "" {
		e.SenderCompID = "S"
	}
	if e.TargetCompID == "" {
		e.TargetCompID = "T"
	}
	e.heartbeatInterval = time.Duration(intervalSec) * time.Second
	ctx := &handler.HandlerContext{SM: sm, Store: st, Engine: e}
	handler.RegisterDefaultHandlers(e.Proc, ctx)

	// Initialize scheduler and wire actions
	e.Scheduler = scheduler.NewRuntimeScheduler()
	e.wireSchedulerActions()

	// Load scheduler configuration
	if mgr != nil {
		if err := e.Scheduler.Load(mgr); err != nil {
			e.GetLogger().Warn("failed to load scheduler config", "error", err)
		}
	}
	// Note: OnCreate callback should be called after session is attached, not here
}

// SetReconnectParams configures reconnect/backoff policy
func (e *FixEngine) SetReconnectParams(initial, max time.Duration, enable bool) {
	e.reconnectInitial = initial
	e.reconnectMax = max
	e.enableReconnect = enable
}

// SetApplication sets the application callback handler.
func (e *FixEngine) SetApplication(app Application) {
	if app != nil {
		e.App = app
	}
}

// SetSessionID sets the session ID for application callbacks.
func (e *FixEngine) SetSessionID(sid string) {
	e.sessionID = sid
}

func (e *FixEngine) Connect() error {
	if e.Initiator == nil {
		return fmt.Errorf("no initiator configured")
	}
	c, err := e.Initiator.Connect()
	if err != nil {
		return err
	}
	e.Conn = c
	// create session and attach
	s := session.NewSession(c, e.Proc)
	return e.AttachSession(s)
}

// startReconnectLoop attempts to re-establish a connection with exponential backoff.
func (e *FixEngine) startReconnectLoop() {
	// ensure only one reconnect loop runs
	e.reconnectMu.Lock()
	if e.reconnectCtx != nil {
		e.reconnectMu.Unlock()
		return
	}
	e.reconnectCtx, e.reconnectCancel = context.WithCancel(context.Background())
	ctx := e.reconnectCtx
	e.reconnectWG.Add(1)
	e.reconnectMu.Unlock()
	go func() {
		defer e.reconnectWG.Done()
		backoff := e.reconnectInitial
		if backoff <= 0 {
			backoff = 1 * time.Second
		}
		max := e.reconnectMax
		if max <= 0 {
			max = 30 * time.Second
		}
		for {
			select {
			case <-ctx.Done():
				return
			default:
			}
			c, err := e.Initiator.Connect()
			if err == nil {
				// attach new session
				e.Conn = c
				s := session.NewSession(c, e.Proc)
				if err := e.AttachSession(s); err != nil {
					e.Logger.Error("failed to attach session after reconnect", "error", err)
					c.Close()
					// continue trying if attachment fails for some reason
					continue
				}
				// stop reconnect loop
				e.reconnectMu.Lock()
				if e.reconnectCancel != nil {
					e.reconnectCancel()
				}
				e.reconnectCtx = nil
				e.reconnectCancel = nil
				e.reconnectMu.Unlock()
				return
			}
			// wait with jitter
			j := time.Duration(rand.Int63n(int64(backoff/2 + 1)))
			wait := backoff + j
			select {
			case <-time.After(wait):
			case <-ctx.Done():
				return
			}
			backoff *= 2
			if backoff > max {
				backoff = max
			}
		}
	}()
}

func (e *FixEngine) stopReconnect() {
	e.reconnectMu.Lock()
	if e.reconnectCancel != nil {
		e.reconnectCancel()
	}
	e.reconnectMu.Unlock()
	// wait for goroutine to finish
	e.reconnectWG.Wait()
}

func (e *FixEngine) Close() error {
	e.stopReconnect()
	// stop heartbeat and monitor and session
	e.DetachSession()
	if e.Conn != nil {
		return e.Conn.Close()
	}
	return nil
}

// HandleIncoming processes an incoming FIX message using registered handlers.
func (e *FixEngine) HandleIncoming(m *fixmsg.FixMessage) error {
	if e.Proc == nil {
		return fmt.Errorf("processor not configured")
	}
	return e.Proc.Process(m)
}

// SendMessage sends a FIX message with automatic field setup (CompIDs, SeqNum, SendingTime).
func (e *FixEngine) SendMessage(m *fixmsg.FixMessage) error {
	// ensure Sender/Target CompIDs are present
	if !m.Contains(fixmsg.TagSenderCompID) {
		sender := e.SenderCompID
		if sender == "" {
			sender = "S"
		}
		m.Set(fixmsg.TagSenderCompID, sender)
	}
	if !m.Contains(fixmsg.TagTargetCompID) {
		target := e.TargetCompID
		if target == "" {
			target = "T"
		}
		m.Set(fixmsg.TagTargetCompID, target)
	}

	// stamp MsgSeqNum if missing
	if !m.Contains(fixmsg.TagMsgSeqNum) {
		seq := 1
		if e.SeqMgr != nil {
			n, err := e.SeqMgr.IncrementOutgoing()
			if err != nil {
				return fmt.Errorf("engine: increment outgoing seq: %w", err)
			}
			seq = n
		}
		m.Set(fixmsg.TagMsgSeqNum, strconv.Itoa(seq))
	}

	// stamp SendingTime if missing
	if !m.Contains(fixmsg.TagSendingTime) {
		m.Set(fixmsg.TagSendingTime, time.Now().UTC().Format("20060102-15:04:05.000"))
	}

	// Call ToApp callback for non-admin messages (admin callbacks are called by handlers/callers)
	msgType, _ := m.Get(35)
	if msgType != "" && !handler.IsAdminMessageType(msgType) {
		if e.App != nil {
			if err := e.App.ToApp(m, e.sessionID); err != nil {
				if e.App != nil {
					e.App.OnReject(m, fmt.Sprintf("ToApp rejected: %v", err), e.sessionID)
				}
				return err
			}
		}
	}

	b, err := m.ToWire()
	if err != nil {
		return err
	}
	if e.Store != nil {
		beginStr, _ := m.Get(fixmsg.TagBeginString)
		sender, _ := m.Get(fixmsg.TagSenderCompID)
		target, _ := m.Get(fixmsg.TagTargetCompID)
		seqStr, _ := m.Get(fixmsg.TagMsgSeqNum)
		seqNum, _ := strconv.Atoi(seqStr)
		if saveErr := e.Store.SaveMessage(&store.Message{
			BeginString:  beginStr,
			SenderCompID: sender,
			TargetCompID: target,
			MsgSeqNum:    seqNum,
			MsgType:      msgType,
			Body:         append([]byte(nil), b...),
			Created:      time.Now().UTC(),
		}); saveErr != nil {
			e.GetLogger().Warn("failed to persist outbound message", "error", saveErr, "seqNum", seqNum)
		}
	}
	// prefer SessionSend when session is present
	// use lock to prevent race with DetachSession
	e.attachMu.Lock()
	sess := e.Session
	e.attachMu.Unlock()

	if sess != nil {
		return sess.Send(b)
	}
	if e.Conn == nil {
		return fmt.Errorf("no connection")
	}
	_, err = e.Conn.Write(b)
	return err
}

// EngineI interface implementations

// GetApp returns the application callback handler.
func (e *FixEngine) GetApp() handler.Application {
	// engine.Application and handler.Application have the same interface definition
	// so this is safe even though they're technically different types
	return e.App
}

// GetSessionID returns the session ID.
func (e *FixEngine) GetSessionID() string {
	return e.sessionID
}

// GetSeqMgr returns the sequence manager.
func (e *FixEngine) GetSeqMgr() handler.SeqMgrI {
	return e.SeqMgr
}

func (e *FixEngine) GetLogger() *slog.Logger {
	if e.Logger == nil {
		return slog.Default()
	}
	return e.Logger
}

// CompIDs returns the configured SenderCompID and TargetCompID.
func (e *FixEngine) CompIDs() (string, string) {
	return e.SenderCompID, e.TargetCompID
}

// StopSession safely stops the currently attached session, if any.
func (e *FixEngine) StopSession() {
	e.attachMu.Lock()
	sess := e.Session
	e.attachMu.Unlock()
	if sess != nil {
		sess.Stop()
	}
}

// Helper functions for creating FIX messages

// newHeartbeatMessage creates a minimal FIX heartbeat message (MsgType=0).
func newHeartbeatMessage(sender, target string) *fixmsg.FixMessage {
	m := fixmsg.NewFixMessageFromMap(map[int]string{
		8:  "FIX.4.4",
		35: "0",
		49: sender,
		56: target,
	})
	m.SetLenAndChecksum()
	return m
}

// newSequenceResetMessage creates a SequenceReset message (MsgType=4).
func newSequenceResetMessage(sender, target string, newSeq int, gapFill bool) *fixmsg.FixMessage {
	m := fixmsg.NewFixMessageFromMap(map[int]string{
		8:  "FIX.4.4",
		35: "4",
		49: sender,
		56: target,
		36: strconv.Itoa(newSeq),
	})
	if gapFill {
		m.Set(123, "Y")
	}
	m.SetLenAndChecksum()
	return m
}

// wireSchedulerActions registers scheduler action handlers to engine methods
func (e *FixEngine) wireSchedulerActions() {
	if e.Scheduler == nil {
		return
	}

	// start: Connect to FIX peer
	e.Scheduler.RegisterAction("start", func() {
		if err := e.Connect(); err != nil {
			e.GetLogger().Error("scheduler: error connecting", "error", err)
		}
	})

	// stop/logout: Logout and close connection
	e.Scheduler.RegisterAction("stop/logout", func() {
		if err := e.Close(); err != nil {
			e.GetLogger().Error("scheduler: error closing", "error", err)
		}
	})

	// reset: Reset sequence numbers
	e.Scheduler.RegisterAction("reset", func() {
		if e.SeqMgr != nil {
			_ = e.SeqMgr.SetIncoming(1)
			if err := e.SeqMgr.SetOutgoing(1); err != nil {
				e.GetLogger().Error("scheduler: error resetting sequence", "error", err)
			}
		}
	})

	// reset_start: Reset sequence and connect
	e.Scheduler.RegisterAction("reset_start", func() {
		if e.SeqMgr != nil {
			_ = e.SeqMgr.SetIncoming(1)
			if err := e.SeqMgr.SetOutgoing(1); err != nil {
				e.GetLogger().Error("scheduler: error resetting sequence", "error", err)
			}
		}
		if err := e.Connect(); err != nil {
			e.GetLogger().Error("scheduler: error connecting after reset", "error", err)
		}
	})
}

// StartScheduler begins the runtime scheduler
func (e *FixEngine) StartScheduler() {
	if e.Scheduler != nil {
		e.Scheduler.Start()
	}
}

// StopScheduler halts the runtime scheduler
func (e *FixEngine) StopScheduler() {
	if e.Scheduler != nil {
		e.Scheduler.Stop()
	}
}
