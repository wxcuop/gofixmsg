// Package engine implements the FIX session engine, multi-session acceptor, and lifecycle management.
package engine

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"strconv"
	"sync"
	"time"

	"github.com/wxcuop/gofixmsg/engine/handler"
	"github.com/wxcuop/gofixmsg/engine/session"
	"github.com/wxcuop/gofixmsg/fixmsg"
	"github.com/wxcuop/gofixmsg/fixmsg/codec"
	"github.com/wxcuop/gofixmsg/fixmsg/spec"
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
	sessionMu sync.RWMutex
	sessionID string
	// optional callback invoked on acceptor Logon with (beginStr, senderCompID, targetCompID)
	OnLogonIdentify func(beginStr, sender, target string)
	// observability metrics
	Metrics Metrics
	// optional raw FIX wire & event logger
	MessageLog MessageLog
	// logger for engine operations
	Logger *slog.Logger
	// injected config reader (optional)
	Config scheduler.ConfigReader
	// optional QuickFIX XML spec for codec & validation
	Spec *spec.FixSpec
	// optional application-layer QuickFIX XML spec (e.g., FIX50SP2)
	AppSpec *spec.FixSpec
	// EnforceSeqNum enables inbound MsgSeqNum validation and gap recovery
	EnforceSeqNum bool
	// AcceptorMode enables automatic Logon reply on inbound Logon
	AcceptorMode bool
	// MaxSendingTimeDrift enables SendingTime (52) and PossDupFlag/OrigSendingTime checks when > 0
	MaxSendingTimeDrift time.Duration
	// BeginString overrides default "FIX.4.4" on outbound messages (e.g., "FIXT.1.1")
	BeginString string
	// DefaultApplVerID stamps tag 1137 on outbound Logon when BeginString == "FIXT.1.1"
	DefaultApplVerID string
	// ResendRequestChunkSize caps EndSeqNo on outbound ResendRequest when > 0
	ResendRequestChunkSize int
	// EnableNextExpectedMsgSeqNum stamps tag 789 on Logon and replays missed outbound msgs on inbound 789
	EnableNextExpectedMsgSeqNum bool
	// EnableLastMsgSeqNumProcessed stamps tag 369 on outbound messages
	EnableLastMsgSeqNumProcessed bool
	// DisablePersistMessages skips Store.SaveMessage on outbound messages (gap-fill-only mode)
	DisablePersistMessages bool
	// DisableRequireOrigSendingTime skips requiring tag 122 when PossDupFlag=Y
	DisableRequireOrigSendingTime bool
	// CheckCompID verifies inbound SenderCompID (49) == TargetCompID and TargetCompID (56) == SenderCompID
	CheckCompID bool
	resendMu    sync.Mutex
	resendEnd   int
	// scheduler for config-driven actions
	Scheduler *scheduler.RuntimeScheduler
}

// SetEnforceSeqNum enables or disables inbound MsgSeqNum validation.
func (e *FixEngine) SetEnforceSeqNum(v bool) {
	e.EnforceSeqNum = v
}

// SetSpec configures the QuickFIX XML spec on the engine, processor, and session codec.
func (e *FixEngine) SetSpec(s *spec.FixSpec) {
	e.Spec = s
	if e.Proc != nil {
		e.Proc.SetSpec(s)
		if s != nil {
			e.Proc.SetValidateFunc(codec.ValidateMessage)
		}
	}
	e.attachMu.Lock()
	sess := e.Session
	e.attachMu.Unlock()
	if sess != nil && s != nil {
		sess.SetCodec(codec.New(s))
	}
}

// SetSpecs configures split transport (e.g. FIXT11) and application (e.g. FIX50SP2) specs.
func (e *FixEngine) SetSpecs(transportSpec, appSpec *spec.FixSpec) {
	e.Spec = transportSpec
	e.AppSpec = appSpec
	if e.Proc != nil {
		e.Proc.SetSpec(transportSpec)
		e.Proc.SetAppSpec(appSpec)
		if transportSpec != nil || appSpec != nil {
			e.Proc.SetValidateFunc(codec.ValidateMessage)
		}
	}
	codecSpec := appSpec
	if codecSpec == nil {
		codecSpec = transportSpec
	}
	e.attachMu.Lock()
	sess := e.Session
	e.attachMu.Unlock()
	if sess != nil && codecSpec != nil {
		sess.SetCodec(codec.New(codecSpec))
	}
}

// SetConfig injects a scheduler.ConfigReader into the engine.
func (e *FixEngine) SetConfig(mgr scheduler.ConfigReader) {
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
	fe.Metrics = NoOpMetrics{}
	return fe
}

// SetMetrics configures the Metrics implementation on the engine.
func (e *FixEngine) SetMetrics(m Metrics) {
	if m != nil {
		e.Metrics = m
	}
}

// SetMessageLog configures the MessageLog on the engine.
func (e *FixEngine) SetMessageLog(l MessageLog) {
	e.MessageLog = l
}

func (e *FixEngine) metrics() Metrics {
	if e.Metrics == nil {
		return NoOpMetrics{}
	}
	return e.Metrics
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
	// set application and session ID callback on processor
	e.Proc.SetApplication(e.App)
	e.Proc.SetGetSessionIDFn(e.GetSessionID)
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
	if e.Spec != nil {
		e.Proc.SetSpec(e.Spec)
		e.Proc.SetValidateFunc(codec.ValidateMessage)
	}
	ctx := &handler.HandlerContext{
		SM:              sm,
		Store:           st,
		Engine:          e,
		AcceptorMode:    e.AcceptorMode,
		OnLogonIdentify: e.OnLogonIdentify,
	}
	handler.RegisterDefaultHandlers(e.Proc, ctx)
	e.Proc.SetRejectFn(func(m *fixmsg.FixMessage, reason string) {
		e.sendSessionReject(m, 5, reason)
	})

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

// SetApplication sets the application callback handler.
func (e *FixEngine) SetApplication(app Application) {
	if app != nil {
		e.App = app
	}
}

// SetSessionID sets the session ID for application callbacks.
func (e *FixEngine) SetSessionID(sid string) {
	e.sessionMu.Lock()
	defer e.sessionMu.Unlock()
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

func (e *FixEngine) Close() error {
	e.stopReconnect()
	// stop heartbeat and monitor and session
	e.DetachSession()
	if e.Conn != nil {
		return e.Conn.Close()
	}
	return nil
}

// CheckIncomingSeqNum validates inbound MsgSeqNum (tag 34), advances
// SeqMgr.Incoming() on match, triggers ResendRequest on a gap, and rejects
// lower-than-expected sequence numbers unless PossDupFlag=Y.
func (e *FixEngine) CheckIncomingSeqNum(m *fixmsg.FixMessage) error {
	if e.SeqMgr == nil {
		return nil
	}
	mt, _ := m.Get(fixmsg.TagMsgType)
	if mt == "4" {
		if gf, _ := m.Get(fixmsg.TagGapFillFlag); gf != "Y" {
			return nil
		}
	}
	seqStr, ok := m.Get(fixmsg.TagMsgSeqNum)
	if !ok || seqStr == "" {
		return fmt.Errorf("missing MsgSeqNum (34)")
	}
	seq, err := strconv.Atoi(seqStr)
	if err != nil || seq <= 0 {
		return fmt.Errorf("invalid MsgSeqNum %q", seqStr)
	}

	expected := e.SeqMgr.Incoming() + 1
	if seq == expected {
		if err := e.SeqMgr.SetIncoming(seq); err != nil {
			return err
		}
		e.clearResendIfCovered(seq)
		return nil
	}
	if seq > expected {
		e.handleSequenceGap(expected, seq)
		return fmt.Errorf("sequence gap: expected %d, got %d", expected, seq)
	}
	if pd, _ := m.Get(fixmsg.TagPossDupFlag); pd == "Y" {
		return nil
	}
	reason := fmt.Sprintf("sequence too low: expected %d, got %d", expected, seq)
	if e.App != nil {
		e.App.OnReject(m, reason, e.GetSessionID())
	}
	return fmt.Errorf("%s", reason)
}

// HandleIncoming processes an incoming FIX message using registered handlers.
func (e *FixEngine) HandleIncoming(m *fixmsg.FixMessage) error {
	if e.Proc == nil {
		return fmt.Errorf("processor not configured")
	}
	mt, _ := m.Get(fixmsg.TagMsgType)
	e.metrics().IncMessagesReceived(e.GetSessionID(), mt)
	if e.MessageLog != nil && len(m.RawMessage) > 0 {
		e.MessageLog.OnIncoming(m.RawMessage)
	}
	if e.CheckCompID {
		inSender, _ := m.Get(fixmsg.TagSenderCompID)
		inTarget, _ := m.Get(fixmsg.TagTargetCompID)
		if (e.TargetCompID != "" && inSender != e.TargetCompID) || (e.SenderCompID != "" && inTarget != e.SenderCompID) {
			reason := fmt.Sprintf("CompID mismatch: got 49=%q 56=%q", inSender, inTarget)
			e.sendSessionReject(m, 9, reason)
			return fmt.Errorf("%s", reason)
		}
	}
	if e.MaxSendingTimeDrift > 0 {
		if err := e.CheckSendingTime(m); err != nil {
			return err
		}
	}
	if e.EnforceSeqNum {
		if err := e.CheckIncomingSeqNum(m); err != nil {
			return err
		}
	}
	if err := e.Proc.Process(m); err != nil {
		return err
	}
	if mt == "A" {
		e.handleLogonNextExpected(m)
	}
	return nil
}

// SendMessage sends a FIX message with automatic field setup (CompIDs, SeqNum, SendingTime).
func (e *FixEngine) SendMessage(m *fixmsg.FixMessage) error {
	if !m.Contains(fixmsg.TagBeginString) {
		bs := e.BeginString
		if bs == "" {
			bs = "FIX.4.4"
		}
		m.Set(fixmsg.TagBeginString, bs)
	}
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
	if e.EnableLastMsgSeqNumProcessed && e.SeqMgr != nil && !m.Contains(fixmsg.TagLastMsgSeqNumProcessed) {
		if inSeq := e.SeqMgr.Incoming(); inSeq > 0 {
			m.Set(fixmsg.TagLastMsgSeqNumProcessed, strconv.Itoa(inSeq))
		}
	}

	// Call ToAdmin / ToApp callbacks
	msgType, _ := m.Get(35)
	if msgType == "A" && e.BeginString == "FIXT.1.1" && e.DefaultApplVerID != "" && !m.Contains(1137) {
		m.Set(1137, e.DefaultApplVerID)
	}
	if msgType == "A" && e.EnableNextExpectedMsgSeqNum && e.SeqMgr != nil && !m.Contains(fixmsg.TagNextExpectedMsgSeqNum) {
		m.Set(fixmsg.TagNextExpectedMsgSeqNum, strconv.Itoa(e.SeqMgr.Incoming()+1))
	}
	if msgType != "" && e.App != nil {
		sid := e.GetSessionID()
		if handler.IsAdminMessageType(msgType) {
			if err := e.App.ToAdmin(m, sid); err != nil {
				e.App.OnReject(m, fmt.Sprintf("ToAdmin rejected: %v", err), sid)
				return err
			}
		} else {
			if err := e.App.ToApp(m, sid); err != nil {
				e.App.OnReject(m, fmt.Sprintf("ToApp rejected: %v", err), sid)
				return err
			}
		}
	}

	b, err := m.ToWire()
	if err != nil {
		return err
	}
	if e.Store != nil && !e.DisablePersistMessages {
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
		if err := sess.Send(b); err != nil {
			return err
		}
		if e.MessageLog != nil {
			e.MessageLog.OnOutgoing(b)
		}
		e.metrics().IncMessagesSent(e.GetSessionID(), msgType)
		return nil
	}
	if e.Conn == nil {
		return fmt.Errorf("no connection")
	}
	if _, err = e.Conn.Write(b); err != nil {
		return err
	}
	if e.MessageLog != nil {
		e.MessageLog.OnOutgoing(b)
	}
	e.metrics().IncMessagesSent(e.GetSessionID(), msgType)
	return nil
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
	e.sessionMu.RLock()
	defer e.sessionMu.RUnlock()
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
