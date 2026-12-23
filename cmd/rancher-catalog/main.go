// Command rancher-catalog serves the files of the catalog of the Rancher extension, a Helm
// repository in a folder. It is the only program in the image that a Rancher admin imports,
// and only Rancher calls it: the browser gets the extension from Rancher.
package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

// drain is how long it still answers after it is told to stop. When an admin changes the
// image, the Service sends requests to the old pod for a moment more; without an answer,
// Rancher waits 30 seconds and only reads the catalog again after 5 minutes.
const drain = 5 * time.Second

func main() {
	addr := flag.String("addr", ":8080", "address to listen on; Rancher uses the port 8080")
	dir := flag.String("dir", "/www", "folder of the catalog")
	flag.Parse()
	log.SetFlags(log.LstdFlags | log.LUTC)

	srv := &http.Server{
		Addr:              *addr,
		Handler:           handler(*dir),
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       time.Minute,
	}
	listener, err := net.Listen("tcp", *addr)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("serving %s on %s", *dir, *addr)
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()
	if err := serve(ctx, srv, listener, drain); err != nil {
		log.Fatal(err)
	}
}

// serve answers until the context ends, and then for the time of drain, closing the
// connections that were kept open.
func serve(ctx context.Context, srv *http.Server, listener net.Listener, drain time.Duration) error {
	failed := make(chan error, 1)
	go func() { failed <- srv.Serve(listener) }()
	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}
	srv.SetKeepAlivesEnabled(false)
	time.Sleep(drain)
	stopped, cancel := context.WithTimeout(context.Background(), drain)
	defer cancel()
	if err := srv.Shutdown(stopped); err != nil {
		return err
	}
	if err := <-failed; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// handler serves the folder, only for reading, and logs each request.
func handler(dir string) http.Handler {
	files := http.FileServerFS(os.DirFS(dir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %q", r.Method, r.URL.Path)
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "only GET and HEAD", http.StatusMethodNotAllowed)
			return
		}
		files.ServeHTTP(w, r)
	})
}
