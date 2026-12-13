package mods

import (
	"encoding/json"
	"fmt"
	"time"
)

// refusal is the answer that refuses a guard event.
func refusal(event, reason string) json.RawMessage {
	v := map[string]string{"deny": reason}
	switch event {
	case "tool.check":
		v = map[string]string{"decision": "deny", "reason": reason}
	case "prompt.submit":
		v = map[string]string{"drop": reason}
	}
	b, _ := json.Marshal(v) // a map of strings cannot fail to encode
	return b
}

// execute runs the handler for one event and returns its final Step.
func (a *App) execute(drv driver, run string, st Start) (final Step) {
	fail := func(format string, args ...any) Step {
		return Step{Run: run, Op: OpError, Message: fmt.Sprintf(format, args...)}
	}
	if st.Reg < 0 || st.Reg >= len(a.regs) {
		return fail("mods: no hook registered at index %d", st.Reg)
	}
	reg := a.regs[st.Reg]
	if reg.hook.Event != st.Event {
		return fail("mods: hook %d handles %q, not %q: the shim and the binary are from different builds", st.Reg, reg.hook.Event, st.Event)
	}
	// A modgo older than FailClosed drops Hook.Closed, and the hook would fail
	// open without anyone noticing. Refuse every call it guards instead.
	if a.failClosed && guardEvents[st.Event] && !st.Closed {
		return Step{Run: run, Op: OpDone, Value: refusal(st.Event,
			a.name+": refused, this plugin was built by a modgo without FailClosed support; rebuild it with the modgo of the same version")}
	}
	defer func() {
		if r := recover(); r != nil {
			if _, ok := r.(suspendSignal); ok {
				final = Step{Run: run, Op: "suspended"}
				return
			}
			final = fail("panic in %s handler: %v", st.Event, r)
		}
	}()
	ctx := a.newCtx(drv, run, st.E)
	if a.failClosed && a.guardDeadline > 0 && guardEvents[st.Event] {
		return a.executeWithin(ctx, reg, st, run, fail)
	}
	v, err := reg.h(ctx, st.E)
	if err != nil {
		return fail("%v", err)
	}
	b, err := json.Marshal(v)
	if err != nil {
		return fail("mods: encoding the %s result: %v", st.Event, err)
	}
	return Step{Run: run, Op: OpDone, Value: b}
}

// executeWithin runs a guard's handler for at most the App's guard deadline. Past it the guard is refused, the run's
// Ctx is closed so that the handler's later host calls fail, and the handler is left to finish on its own.
func (a *App) executeWithin(ctx *Ctx, reg registration, st Start, run string, fail func(string, ...any) Step) Step {
	type outcome struct {
		v   any
		err error
		pan any
	}
	done := make(chan outcome, 1)
	go func() {
		var o outcome
		defer func() {
			if r := recover(); r != nil {
				o.pan = r
			}
			done <- o
		}()
		o.v, o.err = reg.h(ctx, st.E)
	}()
	timer := time.NewTimer(a.guardDeadline)
	defer timer.Stop()
	select {
	case o := <-done:
		if o.pan != nil {
			if _, ok := o.pan.(suspendSignal); ok {
				return Step{Run: run, Op: "suspended"}
			}
			return fail("panic in %s handler: %v", st.Event, o.pan)
		}
		if o.err != nil {
			return fail("%v", o.err)
		}
		b, err := json.Marshal(o.v)
		if err != nil {
			return fail("mods: encoding the %s result: %v", st.Event, err)
		}
		return Step{Run: run, Op: OpDone, Value: b}
	case <-timer.C:
		ctx.abandon()
		return Step{Run: run, Op: OpDone, Value: refusal(st.Event,
			fmt.Sprintf("%s: refused, the %s hook did not answer within %s", a.name, st.Event, a.guardDeadline))}
	}
}
