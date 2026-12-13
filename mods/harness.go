package mods

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"sync"
)

// ErrNoHook is returned by a Harness when the App registered no hook that matches what it was asked to fire.
var ErrNoHook = errors.New("mods: no hook is registered for that event")

// HandlerError is a handler that returned an error or panicked.
type HandlerError struct{ Message string }

func (e *HandlerError) Error() string { return e.Message }

// Call is one thing a handler asked the host to do: a mods API method, or next(e).
type Call struct {
	// Method is the mods API method for a method call, and "next" for next(e).
	Method Method
	// Args are a method call's arguments, as JSON.
	Args []json.RawMessage
	// Next is true for next(e), whose event is in Event.
	Next  bool
	Event json.RawMessage
}

// Result is what one fired event came to.
type Result struct {
	// Value is the handler's result as JSON, as the shim would hand it to Claude Code.
	Value json.RawMessage
	// Calls are the host calls the handler made, in order.
	Calls []Call
	// Refused reports that the handler failed in a hook that is fail-closed (see App.FailClosed), which the generated
	// shim turns into a refusal. The harness does not produce the shim's refusal text.
	Refused bool
}

// A Harness runs an App's handlers in this process, against answers you give instead of Claude Code, so a mod can be
// tested with go test. It is not Claude Code: it does not decide which hook an event reaches, run the shim, or know
// what the real methods return. Host and Next say what they return in the test.
type Harness struct {
	// Host answers the mods API methods a handler calls ($.fs.read and the rest): the method and its JSON arguments in,
	// the result out. Unset, every method call fails with an error naming the method.
	Host func(m Method, args []json.RawMessage) (any, error)
	// Next answers next(e): the event the handler passed in, and what the hooks after it and Claude Code would give
	// back. Unset, next fails.
	Next func(e json.RawMessage) (any, error)

	app *App

	mu    sync.Mutex
	calls []Call
}

// Harness returns a harness for the App.
func (a *App) Harness() *Harness { return &Harness{app: a} }

// Fire runs the first handler registered for event with e, which is marshalled to JSON as Claude Code would send it.
// It does not simulate the matching Where options do: use FireMatching for a hook registered with Where.
func (h *Harness) Fire(event string, e any) (Result, error) {
	return h.fire(event, nil, false, e)
}

// FireMatching runs the handler registered for event with exactly this Where match, with e.
func (h *Harness) FireMatching(event string, match map[string]string, e any) (Result, error) {
	return h.fire(event, match, true, e)
}

func (h *Harness) fire(event string, match map[string]string, byMatch bool, e any) (Result, error) {
	reg := -1
	for i, r := range h.app.regs {
		if r.hook.Event != event {
			continue
		}
		if byMatch && !reflect.DeepEqual(nonNil(r.hook.Match), nonNil(match)) {
			continue
		}
		reg = i
		break
	}
	if reg < 0 {
		return Result{}, ErrNoHook
	}
	raw, err := json.Marshal(e)
	if err != nil {
		return Result{}, fmt.Errorf("mods: encoding the event: %w", err)
	}
	h.mu.Lock()
	h.calls = nil
	h.mu.Unlock()
	closed := h.app.failClosed && guardEvents[event]
	step := h.app.execute(h, "harness", Start{Reg: reg, Event: event, E: raw, Closed: closed})
	h.mu.Lock()
	res := Result{Calls: append([]Call(nil), h.calls...), Value: step.Value}
	h.mu.Unlock()
	if step.Op == OpError {
		res.Refused = closed
		return res, &HandlerError{Message: step.Message}
	}
	return res, nil
}

func nonNil(m map[string]string) map[string]string {
	if m == nil {
		return map[string]string{}
	}
	return m
}

// step is the driver a handler's calls go through: it records each one and answers it from Host or Next.
func (h *Harness) step(s Step) (Resume, error) {
	switch s.Op {
	case OpNext:
		h.record(Call{Method: "next", Next: true, Event: s.Event})
		if h.Next == nil {
			return Resume{CID: s.CID, OK: false, Error: "Harness.Next is not set"}, nil
		}
		return answer(s.CID, h.Next)(s.Event)
	case OpCall:
		h.record(Call{Method: Method(s.Method), Args: s.Args})
		if h.Host == nil {
			return Resume{CID: s.CID, OK: false, Error: "Harness.Host is not set, so " + s.Method + " has no answer"}, nil
		}
		return answer(s.CID, func(json.RawMessage) (any, error) { return h.Host(Method(s.Method), s.Args) })(nil)
	}
	return Resume{CID: s.CID, OK: false, Error: "the harness does not handle op " + s.Op}, nil
}

// answer turns a function's result or error into the Resume a handler's call receives.
func answer(cid int, f func(json.RawMessage) (any, error)) func(json.RawMessage) (Resume, error) {
	return func(arg json.RawMessage) (Resume, error) {
		v, err := f(arg)
		if err != nil {
			return Resume{CID: cid, OK: false, Error: err.Error()}, nil
		}
		b, err := json.Marshal(v)
		if err != nil {
			return Resume{CID: cid, OK: false, Error: "encoding the answer: " + err.Error()}, nil
		}
		return Resume{CID: cid, OK: true, Value: b}, nil
	}
}

// record notes a call. A handler that was refused after a deadline can still be running, so this is locked.
func (h *Harness) record(c Call) {
	h.mu.Lock()
	h.calls = append(h.calls, c)
	h.mu.Unlock()
}
