package main

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestServeAnswersWhileItStops(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	url := "http://" + listener.Addr().String() + "/"
	ctx, stop := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- serve(ctx, &http.Server{Handler: handler(t.TempDir())}, listener, time.Second) }()

	get := func() (*http.Response, error) {
		resp, err := http.Get(url)
		if err == nil {
			resp.Body.Close()
		}
		return resp, err
	}
	if _, err := get(); err != nil {
		t.Fatal(err)
	}
	stop()
	time.Sleep(200 * time.Millisecond)
	resp, err := get()
	if err != nil {
		t.Fatalf("no answer while it stops: %v", err)
	}
	if !resp.Close {
		t.Error("the connection was kept open while it stops")
	}
	if err := <-done; err != nil {
		t.Errorf("serve ended with %v", err)
	}
	if _, err := get(); err == nil {
		t.Error("still answers after it stopped")
	}
}

func TestHandler(t *testing.T) {
	root := t.TempDir()
	www := filepath.Join(root, "www")
	if err := os.MkdirAll(filepath.Join(www, "plugin"), 0o755); err != nil {
		t.Fatal(err)
	}
	for path, text := range map[string]string{
		filepath.Join(www, "index.yaml"):          "entries",
		filepath.Join(www, "plugin", "files.txt"): "plugin/a.js",
		filepath.Join(root, "outside"):            "outside the folder",
	} {
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	for _, c := range []struct {
		method, path string
		code         int
		body         string
	}{
		{http.MethodGet, "/index.yaml", http.StatusOK, "entries"},
		{http.MethodGet, "/plugin/files.txt", http.StatusOK, "plugin/a.js"},
		{http.MethodHead, "/index.yaml", http.StatusOK, ""},
		{http.MethodGet, "/no-such-file", http.StatusNotFound, "404"},
		{http.MethodGet, "/../outside", http.StatusNotFound, "404"},
		{http.MethodGet, "/%2e%2e/outside", http.StatusNotFound, "404"},
		{http.MethodPost, "/index.yaml", http.StatusMethodNotAllowed, "only GET and HEAD"},
	} {
		w := httptest.NewRecorder()
		handler(www).ServeHTTP(w, httptest.NewRequest(c.method, c.path, nil))
		if w.Code != c.code || !strings.Contains(w.Body.String(), c.body) {
			t.Errorf("%s %s: got %d %q, want %d with %q", c.method, c.path, w.Code, w.Body.String(), c.code, c.body)
		}
	}
}
