//go:build js && wasm

// Command triagem-web is the collector of the Rancher extension, compiled to
// WebAssembly. It adds one object to the page:
//
//	triagemCollector.version
//	triagemCollector.collect(request) -> Promise<{name, evidence, summary, hypotheses, observed, gaps, zip}>
//
// request is a JSON text (web.Request). evidence and hypotheses are JSON texts, summary is a
// text, observed and gaps are lists of texts, and zip is a Uint8Array. The promise is rejected with a JSON text (web.Error).
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"syscall/js"
	_ "time/tzdata" // the browser has no timezone files

	"github.com/pcechetto/triagem/internal/web"
)

var version = "dev" // set by -ldflags "-X main.version=..."

func main() {
	register()
	select {} // the page calls collect while it is open
}

func register() {
	js.Global().Set("triagemCollector", map[string]any{
		"version": version,
		"collect": js.FuncOf(func(_ js.Value, args []js.Value) any {
			request := ""
			if len(args) > 0 {
				request = args[0].String()
			}
			return promise(func() (any, error) { return collect(request) })
		}),
	})
}

func collect(request string) (any, error) {
	var r web.Request
	if err := json.Unmarshal([]byte(request), &r); err != nil {
		return nil, fmt.Errorf("invalid request: %w", err)
	}
	res, err := web.Collect(context.Background(), r, version)
	if err != nil {
		return nil, err
	}
	zip := js.Global().Get("Uint8Array").New(len(res.Zip))
	js.CopyBytesToJS(zip, res.Zip)
	return map[string]any{"name": res.Name, "observed": list(res.Observed), "gaps": list(res.Gaps), "evidence": string(res.Evidence),
		"summary": string(res.Summary), "hypotheses": string(res.Hypotheses), "zip": zip}, nil
}

// list is lines for js.ValueOf, which takes no []string.
func list(lines []string) []any {
	out := make([]any, len(lines))
	for i, line := range lines {
		out[i] = line
	}
	return out
}

// promise runs f outside the event loop of the page, which the requests of f need.
func promise(f func() (any, error)) js.Value {
	var executor js.Func
	executor = js.FuncOf(func(_ js.Value, args []js.Value) any {
		resolve, reject := args[0], args[1]
		go func() {
			defer executor.Release()
			// A panic would end the collector until the page is loaded again.
			defer func() {
				if p := recover(); p != nil {
					reject.Invoke(failure(fmt.Errorf("panic: %v", p)))
				}
			}()
			v, err := f()
			if err != nil {
				reject.Invoke(failure(err))
				return
			}
			resolve.Invoke(v)
		}()
		return nil
	})
	return js.Global().Get("Promise").New(executor)
}

func failure(err error) string {
	var e *web.Error
	if !errors.As(err, &e) {
		e = &web.Error{Code: web.CodeOther, Detail: err.Error()}
	}
	b, _ := json.Marshal(e) // only texts
	return string(b)
}
