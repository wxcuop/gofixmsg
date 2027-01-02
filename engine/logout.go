package engine

import (
	"time"

	"github.com/wxcuop/gofixmsg/engine/handler"
	"github.com/wxcuop/gofixmsg/state"
)

// Logout sends a FIX Logout (35=5), waits up to timeout for the peer's Logout
// reply to transition the state machine to Disconnected, and then closes the engine.
func (e *FixEngine) Logout(timeout time.Duration) error {
	if e.SM != nil {
		_, _ = e.SM.OnEvent(state.EventLogout)
	}
	sender, target := e.CompIDs()
	if sender == "" {
		sender = "S"
	}
	if target == "" {
		target = "T"
	}
	out := handler.NewLogoutMessage(sender, target)
	if err := e.SendMessage(out); err != nil {
		_ = e.Close()
		return err
	}
	if e.SM != nil && timeout > 0 {
		deadline := time.Now().Add(timeout)
		for time.Now().Before(deadline) {
			if e.SM.State() == state.StateDisconnected {
				break
			}
			time.Sleep(10 * time.Millisecond)
		}
	}
	_ = e.Close()
	return nil
}
