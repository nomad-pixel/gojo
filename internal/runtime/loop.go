package runtime

import (
	"sync"
	"time"

	"github.com/dop251/goja"
)

type timer struct {
	id       int64
	when     time.Time
	interval time.Duration
	callback goja.Callable
	stop     bool
}

type EventLoop struct {
	vm          *goja.Runtime
	mu          sync.Mutex
	timers      map[int64]*timer
	nextTimerID int64
}

func NewEventLoop(vm *goja.Runtime) *EventLoop {
	return &EventLoop{
		vm:     vm,
		timers: make(map[int64]*timer),
	}
}

func (el *EventLoop) installTimerApi() {
	_ = el.vm.Set("setTimeout", func(call goja.FunctionCall) goja.Value {
		cb, ok := goja.AssertFunction(call.Argument(0))
		if !ok {
			panic(el.vm.ToValue("First argument to setTimeout must be a function"))
		}

		delayMs := call.Argument(1).ToInteger()
		if delayMs < 0 {
			delayMs = 0
		}

		id := el.registerTimer(
			cb, time.Duration(delayMs)*time.Millisecond, false)
		return el.vm.ToValue(id)

	})
	_ = el.vm.Set("setInterval", func(call goja.FunctionCall) goja.Value {
		cb, ok := goja.AssertFunction(call.Argument(0))
		if !ok {
			panic(el.vm.ToValue("setInterval: first argument must be a function"))
		}
		delayMs := call.Argument(1).ToInteger()
		if delayMs < 0 {
			delayMs = 0
		}

		id := el.registerTimer(cb, time.Duration(delayMs)*time.Millisecond, true)
		return el.vm.ToValue(id)
	})

	clearFn := func(call goja.FunctionCall) goja.Value {
		if len(call.Arguments) == 0 {
			return goja.Undefined()
		}
		id := call.Argument(0).ToInteger()
		el.clearTimer(id)
		return goja.Undefined()
	}

	_ = el.vm.Set("clearTimeout", clearFn)
	_ = el.vm.Set("clearInterval", clearFn)
}

func (el *EventLoop) registerTimer(cb goja.Callable, delay time.Duration, repeat bool) int64 {
	el.mu.Lock()
	defer el.mu.Unlock()

	el.nextTimerID++
	id := el.nextTimerID

	t := &timer{
		id:       id,
		when:     time.Now().Add(delay),
		callback: cb,
	}

	if repeat {
		t.interval = delay
	}

	el.timers[id] = t
	return id
}

func (el *EventLoop) clearTimer(id int64) {
	el.mu.Lock()
	defer el.mu.Unlock()

	if t, ok := el.timers[id]; ok {
		t.stop = true
	}
}

func (el *EventLoop) Run(code, filename string) error {
	if _, err := el.vm.RunScript(filename, code); err != nil {
		return err
	}

	for {
		el.mu.Lock()
		if len(el.timers) == 0 {
			el.mu.Unlock()
			break
		}

		now := time.Now()
		var (
			readyTimers []*timer
			nextTimer   *timer
		)
		for id, t := range el.timers {
			if t.stop {
				delete(el.timers, id)
				continue
			}

			if !t.when.After(now) {
				readyTimers = append(readyTimers, t)
			} else {
				if nextTimer == nil || t.when.Before(nextTimer.when) {
					nextTimer = t
				}
			}
		}
		el.mu.Unlock()

		for _, t := range readyTimers {
			_, err := t.callback(goja.Undefined(), nil)
			if err != nil {
				if ex, ok := err.(*goja.Exception); ok {
					println(ex.String())
				} else {
					println(err.Error())
				}
			}

			el.mu.Lock()
			if t.interval > 0 && !t.stop {
				t.when = time.Now().Add(t.interval)
			} else {
				delete(el.timers, t.id)
			}
			el.mu.Unlock()
		}

		if nextTimer != nil {
			sleep := time.Until(nextTimer.when)
			if sleep < 0 {
				sleep = 0
			}
			time.Sleep(sleep)
		} else {
			time.Sleep(time.Millisecond * 5)
		}
	}

	return nil
}
