// Isolated synthetic K3 demo: no Hub/helper/Console registration or credentials.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"github.com/zhangzongchu2019/dingwei/internal/kbpocdemo"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	root := flag.String("sandbox", "", "fresh private 0700 /tmp directory")
	flag.Parse()
	d, e := kbpocdemo.Build(*root)
	if e != nil {
		fmt.Fprintln(os.Stderr, "K3 sandbox initialization failed:", e)
		os.Exit(1)
	}
	defer d.Close()
	l, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		panic(e)
	}
	s := http.Server{Handler: d, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 10 * time.Second, IdleTimeout: 5 * time.Second, MaxHeaderBytes: 8192}
	json.NewEncoder(os.Stdout).Encode(map[string]any{"url": "http://" + l.Addr().String(), "sessions": d.SessionPaths(), "scope": "synthetic-only"})
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-stop
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		s.Shutdown(ctx)
	}()
	if e = s.Serve(l); e != http.ErrServerClosed {
		fmt.Fprintln(os.Stderr, "K3 server stopped")
		os.Exit(1)
	}
}
