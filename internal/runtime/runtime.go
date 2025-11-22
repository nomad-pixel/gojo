package runtime

import (
	"fmt"
	"os"

	"github.com/dop251/goja"
)

type Runtime struct {
	vm   *goja.Runtime
	loop *EventLoop
}

func New() *Runtime {
	vm := goja.New()
	r := &Runtime{
		vm:   vm,
		loop: NewEventLoop(vm),
	}
	r.initGlobals()
	r.loop.installTimerApi()
	return r
}

func (r *Runtime) SetProcessArgs(args []string) {
	_ = r.vm.Set("process", map[string]interface{}{
		"argv": args,
		"exit": func(code int) {
			os.Exit(code)
		},
	})
}

func (r *Runtime) initGlobals() {
	console := map[string]func(goja.FunctionCall) goja.Value{
		"log": func(call goja.FunctionCall) goja.Value {
			args := make([]interface{}, len(call.Arguments))
			for i, a := range call.Arguments {
				args[i] = a.Export()
			}
			fmt.Println(args...)
			return goja.Undefined()
		},
	}

	_ = r.vm.Set("console", console)
}

func (r *Runtime) Run(code, filename string) error {
	return r.loop.Run(code, filename)
}

func (r *Runtime) VM() *goja.Runtime {
	return r.vm
}
