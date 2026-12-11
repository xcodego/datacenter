package server

import (
	"context"
	"embed"
	"fmt"
	"html"
	"io/fs"
	"net/http"
	"strings"
	"time"

	"datacenter/app"
	"datacenter/cdc"
	"datacenter/engine"
	"datacenter/sink"
	"datacenter/task"

	"go.uber.org/zap"
)

//go:embed all:dist
var distFS embed.FS

type Server struct {
	httpServer *http.Server
	reg        *engine.Registry
	luaMgr     *LuaManager
}

// Run 启动 HTTP / CDC / SINK，然后阻塞到 signal ctx 取消；
// 取消后关 HTTP、等全部 worker、再关 registry，由 signal 统一驱动退出。
func Run(ctx context.Context) error {
	reg := engine.NewRegistry(app.Cfg)
	mux := http.NewServeMux()
	luaMgr := NewLuaManager(reg, app.Cfg.LuaStopTimeout())
	s := &Server{reg: reg, luaMgr: luaMgr}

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
			data = injectTitle(data, app.Cfg.Title)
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
	sink.StartRuntime(ctx, reg)
	task.StartRuntime(ctx, reg)
	s.luaMgr.StartRuntime(ctx)

	<-ctx.Done()
	shutCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	_ = s.httpServer.Shutdown(shutCtx)
	cancel()
	app.WaitWorkers()
	reg.Close()
	return nil
}

func injectTitle(indexHTML []byte, title string) []byte {
	t := strings.TrimSpace(title)
	if t == "" {
		return indexHTML
	}
	s := string(indexHTML)
	const openTag = "<title>"
	const closeTag = "</title>"
	start := strings.Index(s, openTag)
	if start < 0 {
		return indexHTML
	}
	end := strings.Index(s[start+len(openTag):], closeTag)
	if end < 0 {
		return indexHTML
	}
	end += start + len(openTag)
	return []byte(s[:start+len(openTag)] + html.EscapeString(t) + s[end:])
}
