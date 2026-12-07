package server

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"net/http"
	"strings"
	"time"

	"datacenter/app"
	"datacenter/engine"

	"go.uber.org/zap"
)

//go:embed all:dist
var distFS embed.FS

type Server struct {
	httpServer *http.Server
	reg        *engine.Registry
}

var global *Server

func Run(ctx context.Context) error {
	reg := engine.NewRegistry(app.Cfg)
	mux := http.NewServeMux()
	s := &Server{reg: reg}
	global = s

	mux.HandleFunc("/ws", s.handleWS)

	sub, err := fs.Sub(distFS, "dist")
	if err != nil {
		return fmt.Errorf("embed dist: %w", err)
	}
	fileServer := http.FileServer(http.FS(sub))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" && !strings.Contains(strings.TrimPrefix(r.URL.Path, "/"), ".") {
			// SPA fallback
			data, err := fs.ReadFile(sub, "index.html")
			if err != nil {
				http.Error(w, "index.html missing", http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write(data)
			return
		}
		fileServer.ServeHTTP(w, r)
	})

	addr := fmt.Sprintf(":%d", app.Cfg.Port)
	s.httpServer = &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}
	app.Logger.Info("http server starting", zap.String("addr", addr))
	go func() {
		if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			app.Logger.Error("http server failed", zap.Error(err))
		}
	}()
	return nil
}

func Stop() {
	if global == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = global.httpServer.Shutdown(ctx)
	global.reg.Close()
}
