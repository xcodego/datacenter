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
	"datacenter/cdc"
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
		path := strings.TrimPrefix(r.URL.Path, "/")
		serveIndex := r.URL.Path == "/" || (path != "" && !strings.Contains(path, "."))
		if serveIndex {
			// SPA fallback；入口 HTML 禁止缓存，避免指向旧 hash 资源
			data, err := fs.ReadFile(sub, "index.html")
			if err != nil {
				http.Error(w, "index.html missing", http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate")
			w.Header().Set("Pragma", "no-cache")
			_, _ = w.Write(data)
			return
		}
		// 带 hash 的静态资源可长期缓存
		if strings.HasPrefix(path, "assets/") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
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
	cdc.StartRuntime(ctx, reg)
	return nil
}

func Stop() {
	if global == nil {
		return
	}
	cdc.StopRuntime()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = global.httpServer.Shutdown(ctx)
	global.reg.Close()
}
