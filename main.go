package main

import (
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	cfg := loadConfig()
	if err := initDB(cfg); err != nil {
		log.Printf("database not ready: %v", err)
	}
	log.Printf("chromebook-portal starting on :%s baseDir=%s", cfg.Port, cfg.BaseDir)

	// Start ttyd (loopback only) if available.
	if err := startTTYD(cfg); err != nil {
		log.Printf("ttyd not started: %v", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	mux.Handle("/api/ls", authMiddleware(cfg, http.HandlerFunc(lsHandler(cfg))))
	mux.Handle("/api/tmux-sessions", authMiddleware(cfg, http.HandlerFunc(tmuxSessionsHandler())))
	mux.Handle("/api/kill-session", authMiddleware(cfg, http.HandlerFunc(killSessionHandler())))
	mux.Handle("/api/send-key", authMiddleware(cfg, http.HandlerFunc(sendKeyHandler())))
	mux.Handle("/api/codex", authMiddleware(cfg, http.HandlerFunc(codexCollectionHandler())))
	mux.Handle("/api/codex/{id}", authMiddleware(cfg, http.HandlerFunc(codexItemHandler())))
	mux.Handle("/api/models", authMiddleware(cfg, http.HandlerFunc(modelsHandler(cfg))))
	mux.Handle("/api/chat", authMiddleware(cfg, http.HandlerFunc(chatHandler(cfg))))
	mux.Handle("/terminal/", authMiddleware(cfg, http.HandlerFunc(terminalHandler(cfg))))
	mux.Handle("/terminal", authMiddleware(cfg, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/terminal/", http.StatusMovedPermanently)
	})))
	mux.Handle("/", authMiddleware(cfg, http.HandlerFunc(portalHandler(cfg))))

	srv := &http.Server{
		Addr:    "0.0.0.0:" + cfg.Port,
		Handler: mux,
	}

	// Discord notification non-blocking.
	go notifyDiscord(cfg)

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	// Wait for signal.
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig
	log.Println("shutting down")
	stopTTYD()
	_ = srv.Close()
}

func getenv(keys ...string) string {
	for _, k := range keys {
		if v := os.Getenv(k); v != "" {
			return v
		}
	}
	return ""
}
