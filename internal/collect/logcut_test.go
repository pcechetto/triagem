package collect

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"

	"github.com/pcechetto/triagem/internal/evidence"
)

// The connection ends in the middle of a log. What came is not in the package: it would
// look like the whole log, and its last line like the end of the app. HTTP/2 has its own
// error for it.
func TestLogCutInTheMiddle(t *testing.T) {
	for _, http2 := range []bool{false, true} {
		t.Run(fmt.Sprintf("http2=%t", http2), func(t *testing.T) {
			var proto atomic.Int32
			srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				switch {
				case strings.HasSuffix(r.URL.Path, "/pods/api/log"):
					proto.Store(int32(r.ProtoMajor))
					w.Header().Set("Content-Type", "text/plain")
					fmt.Fprintln(w, "2026-12-14T15:02:01Z the first line")
					w.(http.Flusher).Flush()
					time.Sleep(50 * time.Millisecond) // the line reaches the client before the cut
					panic(http.ErrAbortHandler)
				case strings.HasSuffix(r.URL.Path, "/pods/api"):
					fmt.Fprint(w, `{"kind":"Pod","apiVersion":"v1","metadata":{"name":"api","namespace":"shop","uid":"u1"},
						"spec":{"containers":[{"name":"app"}]},
						"status":{"phase":"Running","containerStatuses":[{"name":"app","ready":true,"state":{"running":{}}}]}}`)
				case strings.HasSuffix(r.URL.Path, "/events"):
					fmt.Fprint(w, `{"kind":"EventList","apiVersion":"v1","items":[]}`)
				default:
					w.WriteHeader(http.StatusNotFound)
					fmt.Fprint(w, `{"kind":"Status","apiVersion":"v1","status":"Failure","reason":"NotFound","code":404}`)
				}
			}))
			srv.EnableHTTP2 = http2
			srv.StartTLS()
			defer srv.Close()
			cs, err := kubernetes.NewForConfig(&rest.Config{Host: srv.URL, TLSClientConfig: rest.TLSClientConfig{Insecure: true}})
			if err != nil {
				t.Fatal(err)
			}
			p, err := New(cs).CollectPod(context.Background(), "shop", "api")
			if err != nil {
				t.Fatal(err)
			}
			if want := map[bool]int32{false: 1, true: 2}[http2]; proto.Load() != want {
				t.Fatalf("the log came by HTTP/%d, want %d", proto.Load(), want)
			}
			var gap string
			for _, g := range p.Gaps {
				if g.Code == evidence.GapLogUnavailable {
					gap = g.Text
				}
			}
			if !strings.Contains(gap, "current log of container app unavailable") {
				t.Errorf("no gap for the log: %+v", p.Gaps)
			}
			for _, f := range p.Files {
				if strings.HasPrefix(f.Name, "logs/") {
					t.Errorf("the package has the log that was cut: %s %q", f.Name, f.Content)
				}
			}
			if len(p.Logs) != 0 {
				t.Errorf("the package has an excerpt of the log that was cut: %+v", p.Logs)
			}
			t.Log(gap)
		})
	}
}
