package handler

import (
	"fmt"
	"log/slog"
	"sync"

	"github.com/wxcuop/gofixmsg/fixmsg"
	"github.com/wxcuop/gofixmsg/fixmsg/spec"
)

// Processor dispatches by MsgType to registered handlers.
type Processor struct {
	mu             sync.RWMutex
	h              map[string]func(*fixmsg.FixMessage) error
	app            Application
	spec           *spec.FixSpec
	appSpec        *spec.FixSpec
	validateFn     func(*fixmsg.FixMessage, *spec.FixSpec) error
	logger         *slog.Logger
	getSessionIDFn func() string // callback to get current session ID for app callbacks
	onRejectFn     func(m *fixmsg.FixMessage, reason string)
}

func (p *Processor) getLogger() *slog.Logger {
	if p.logger == nil {
		return slog.Default()
	}
	return p.logger
}

func NewProcessor() *Processor {
	return &Processor{
		h:      make(map[string]func(*fixmsg.FixMessage) error),
		logger: slog.Default(),
	}
}

// SetApplication sets the application for FromApp callbacks.
func (p *Processor) SetApplication(app Application) {
	p.app = app
}

// SetGetSessionIDFn sets the function to retrieve the current session ID for app callbacks.
func (p *Processor) SetGetSessionIDFn(fn func() string) {
	p.getSessionIDFn = fn
}

// SetSpec sets the FIX dictionary spec for validation.
func (p *Processor) SetSpec(s *spec.FixSpec) {
	p.spec = s
}

// SetAppSpec sets the application-layer FIX dictionary spec (e.g., FIX50SP2)
// used for non-admin messages when split from the transport spec (FIXT11).
func (p *Processor) SetAppSpec(s *spec.FixSpec) {
	p.appSpec = s
}

// SetValidateFunc sets the validation function
func (p *Processor) SetValidateFunc(fn func(*fixmsg.FixMessage, *spec.FixSpec) error) {
	p.validateFn = fn
}

// SetRejectFn sets an optional callback invoked when message validation fails.
func (p *Processor) SetRejectFn(fn func(m *fixmsg.FixMessage, reason string)) {
	p.onRejectFn = fn
}

// SetLogger sets the logger for the processor.
func (p *Processor) SetLogger(l *slog.Logger) {
	if l != nil {
		p.logger = l
	}
}

func (p *Processor) Register(msgType string, fn func(*fixmsg.FixMessage) error) {
	// automatically wrap admin handlers with FromAdmin and non-admin handlers with FromApp/OnMessage
	wrapped := func(m *fixmsg.FixMessage) error {
		if p.app != nil {
			sessionID := ""
			if p.getSessionIDFn != nil {
				sessionID = p.getSessionIDFn()
			}
			if IsAdminMessageType(msgType) {
				if err := p.app.FromAdmin(m, sessionID); err != nil {
					p.app.OnReject(m, fmt.Sprintf("FromAdmin rejected: %v", err), sessionID)
					return err
				}
			} else {
				if err := p.app.FromApp(m, sessionID); err != nil {
					p.app.OnReject(m, fmt.Sprintf("FromApp rejected: %v", err), sessionID)
					return err
				}
				p.app.OnMessage(m, sessionID)
			}
		}
		// call the actual handler
		return fn(m)
	}
	p.mu.Lock()
	p.h[msgType] = wrapped
	p.mu.Unlock()
}

// RegisterWithFromApp wraps a handler to automatically call FromApp for non-admin messages.
func (p *Processor) RegisterWithFromApp(msgType string, sessionID string, fn func(*fixmsg.FixMessage) error) {
	wrapped := func(m *fixmsg.FixMessage) error {
		// call FromApp for non-admin messages
		if !IsAdminMessageType(msgType) && p.app != nil {
			if err := p.app.FromApp(m, sessionID); err != nil {
				if p.app != nil {
					p.app.OnReject(m, fmt.Sprintf("FromApp rejected: %v", err), sessionID)
				}
				return err
			}
			// Call OnMessage after successful FromApp
			if p.app != nil {
				p.app.OnMessage(m, sessionID)
			}
		}
		// call the actual handler
		return fn(m)
	}
	p.mu.Lock()
	p.h[msgType] = wrapped
	p.mu.Unlock()
}

func (p *Processor) Process(m *fixmsg.FixMessage) error {
	mt, _ := m.Get(35)
	// Validate message structure and dictionary if provided
	var validateErr error
	if p.validateFn != nil {
		s := p.spec
		if mt != "" && !IsAdminMessageType(mt) && p.appSpec != nil {
			s = p.appSpec
		}
		validateErr = p.validateFn(m, s)
	}
	if validateErr != nil {
		p.getLogger().Error("validation failed", "msgType", m.FixFragment[35], "error", validateErr)
		if p.app != nil {
			sessionID := ""
			if p.getSessionIDFn != nil {
				sessionID = p.getSessionIDFn()
			}
			p.app.OnReject(m, fmt.Sprintf("Validation failed: %v", validateErr), sessionID)
		}
		if p.onRejectFn != nil {
			p.onRejectFn(m, validateErr.Error())
		}
		return fmt.Errorf("validation failed: %w", validateErr)
	}

	if mt == "" {
		return fmt.Errorf("missing MsgType")
	}
	p.mu.RLock()
	fn, ok := p.h[mt]
	p.mu.RUnlock()
	if ok {
		return fn(m)
	}
	return fmt.Errorf("no handler for %s", mt)
}
