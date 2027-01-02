package engine

import (
	"context"
	"math/rand"
	"time"

	"github.com/wxcuop/gofixmsg/engine/session"
)

// SetReconnectParams configures reconnect/backoff policy.
func (e *FixEngine) SetReconnectParams(initial, max time.Duration, enable bool) {
	e.reconnectInitial = initial
	e.reconnectMax = max
	e.enableReconnect = enable
}

// startReconnectLoop attempts to re-establish a connection with exponential backoff.
func (e *FixEngine) startReconnectLoop() {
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
				e.Conn = c
				s := session.NewSession(c, e.Proc)
				if err := e.AttachSession(s); err != nil {
					e.Logger.Error("failed to attach session after reconnect", "error", err)
					c.Close()
					continue
				}
				e.reconnectMu.Lock()
				if e.reconnectCancel != nil {
					e.reconnectCancel()
				}
				e.reconnectCtx = nil
				e.reconnectCancel = nil
				e.reconnectMu.Unlock()
				e.metrics().IncReconnects(e.GetSessionID())
				return
			}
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
	e.reconnectWG.Wait()
}
