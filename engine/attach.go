package engine

import (
	"context"
	"fmt"
	"time"

	"github.com/wxcuop/gofixmsg/engine/handler"
	"github.com/wxcuop/gofixmsg/engine/session"
	"github.com/wxcuop/gofixmsg/fixmsg"
	"github.com/wxcuop/gofixmsg/fixmsg/codec"
	"github.com/wxcuop/gofixmsg/heartbeat"
)

// AttachSession attaches an existing Session to the engine and starts monitor and heartbeat sender.
func (e *FixEngine) AttachSession(s *session.Session) error {
	if s == nil {
		return fmt.Errorf("nil session")
	}
	e.attachMu.Lock()
	defer e.attachMu.Unlock()
	e.Session = s
	if e.Spec != nil {
		s.SetCodec(codec.New(e.Spec))
	}
	if e.Logger != nil {
		s.Logger = e.Logger
	}
	// Call OnCreate callback
	if e.App != nil {
		e.App.OnCreate(e.GetSessionID())
	}
	// Initialize monitor BEFORE starting session so it's available when callbacks execute
	if e.Monitor == nil {
		e.Monitor = NewHeartbeatMonitor(e, e.heartbeatInterval, e.heartbeatInterval)
	}
	if e.Monitor != nil {
		e.Monitor.Start(context.Background())
	}
	// Initialize heartbeat sender BEFORE starting session
	if e.hbSender == nil {
		interval := e.heartbeatInterval
		if interval <= 0 {
			interval = 30 * time.Second
		}
		e.hbSender = heartbeat.New(interval, func() {
			// send a minimal heartbeat using configured comp ids
			sender := e.SenderCompID
			target := e.TargetCompID
			if sender == "" {
				sender = "S"
			}
			if target == "" {
				target = "T"
			}
			hb := handler.NewHeartbeatMessage(sender, target)
			if err := e.SendMessage(hb); err != nil {
				e.Logger.Error("failed to send heartbeat", "error", err)
			}
		})
		e.hbSender.Start(context.Background())
	}
	// wire inbound message handling to engine and monitor (now safe since Monitor is initialized)
	s.SetOnMessage(func(m *fixmsg.FixMessage) {
		if err := e.HandleIncoming(m); err != nil {
			e.Logger.Error("failed to handle incoming message", "error", err)
		}
		if e.Monitor != nil {
			e.Monitor.Seen()
		}
	})
	// Chain with any existing OnClose callback (e.g. set by tests before AttachSession)
	existingOnClose := s.OnClose
	// on session close, detach and optionally start reconnect loop in a goroutine
	s.SetOnClose(func() {
		if existingOnClose != nil {
			existingOnClose()
		}
		go func() {
			// ensure we stop monitor/hb sender and clear session
			e.DetachSession()
			// if this engine has an Initiator configured and reconnect enabled, start reconnect loop
			if e.enableReconnect && e.Initiator != nil {
				e.startReconnectLoop()
			}
		}()
	})
	s.Start()
	return nil
}

// DetachSession stops heartbeat and monitor and detaches session
func (e *FixEngine) DetachSession() {
	e.attachMu.Lock()
	hb := e.hbSender
	e.hbSender = nil
	mon := e.Monitor
	sess := e.Session
	e.Session = nil
	e.attachMu.Unlock()

	if hb != nil {
		hb.Stop()
	}
	if mon != nil {
		mon.Stop()
	}
	if sess != nil {
		sess.Stop()
	}
}
