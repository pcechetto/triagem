//go:build js && wasm

package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"syscall/js"
	"testing"

	"github.com/pcechetto/triagem/internal/web"
)

// Runs in Node, compiled to WebAssembly (make web-test), with the server in the same
// process: Go does not use fetch in Node.

// call calls triagemCollector.collect as the page does and waits for the promise.
func call(t *testing.T, args ...any) (value js.Value, rejected bool) {
	t.Helper()
	type result struct {
		v        js.Value
		rejected bool
	}
	done := make(chan result, 1)
	then := func(rejected bool) js.Func {
		f := js.FuncOf(func(_ js.Value, a []js.Value) any { done <- result{a[0], rejected}; return nil })
		t.Cleanup(f.Release)
		return f
	}
	js.Global().Get("triagemCollector").Call("collect", args...).Call("then", then(false), then(true))
	r := <-done
	return r.v, r.rejected
}

func TestCollectFromThePage(t *testing.T) {
	version = "v0.0.0-test"
	register()
	if v := js.Global().Get("triagemCollector").Get("version").String(); v != version {
		t.Errorf("version %q", v)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if strings.HasSuffix(r.URL.Path, "/api/v1/namespaces/lab/pods/app") {
			fmt.Fprint(w, `{"kind":"Pod","apiVersion":"v1","metadata":{"name":"app","namespace":"lab","uid":"u1","creationTimestamp":"2026-12-20T00:00:00Z"},
				"spec":{"containers":[{"name":"app","image":"busybox:1.36"}]},"status":{"phase":"Pending"}}`)
			return
		}
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprint(w, `{"kind":"Status","apiVersion":"v1","status":"Failure","reason":"NotFound","code":404}`)
	}))
	defer srv.Close()
	request := func(target string) string {
		b, _ := json.Marshal(web.Request{Host: srv.URL + "/k8s/clusters/c-1", Cluster: "prod", Target: target, Namespace: "lab", Language: "pt-BR", Timezone: "America/Sao_Paulo"})
		return string(b)
	}

	v, rejected := call(t, request("app"))
	if rejected {
		t.Fatal(v.String())
	}
	if !json.Valid([]byte(v.Get("evidence").String())) || !strings.Contains(v.Get("summary").String(), "Evidências: pod lab/app") {
		t.Errorf("evidence or summary:\n%s", v.Get("summary").String())
	}
	if o := v.Get("observed"); o.Length() == 0 || o.Index(0).String() != "Fase: Pending, sem nó" {
		t.Errorf("observed: %s", js.Global().Get("JSON").Call("stringify", o).String())
	}
	if h := v.Get("hypotheses").String(); !strings.HasPrefix(h, "[") || !json.Valid([]byte(h)) {
		t.Errorf("hypotheses: %s", h)
	}
	b := make([]byte, v.Get("zip").Length())
	js.CopyBytesToGo(b, v.Get("zip"))
	zr, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		t.Fatal(err)
	}
	if name := v.Get("name").String(); !strings.HasPrefix(zr.File[0].Name, name+"/") || !strings.HasSuffix(name, "_pod_lab_app") {
		t.Errorf("name %q, first file %q", name, zr.File[0].Name)
	}

	for _, c := range []struct {
		args []any
		code string
	}{{[]any{request("missing")}, web.CodeNotFound}, {[]any{"not json"}, web.CodeOther}, {nil, web.CodeOther}} {
		v, rejected := call(t, c.args...)
		var e web.Error
		if !rejected || json.Unmarshal([]byte(v.String()), &e) != nil || e.Code != c.code || e.Detail == "" {
			t.Errorf("%v: rejected %v with %s, want code %s", c.args, rejected, v.String(), c.code)
		}
	}
}

// A panic in one collection rejects its promise and does not end the collector.
func TestPanicRejects(t *testing.T) {
	done := make(chan string, 1)
	f := js.FuncOf(func(_ js.Value, a []js.Value) any { done <- a[0].String(); return nil })
	defer f.Release()
	promise(func() (any, error) { panic("boom") }).Call("catch", f)
	if got := <-done; !strings.Contains(got, "panic: boom") {
		t.Errorf("got %s", got)
	}
}
