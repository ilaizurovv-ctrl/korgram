package main

import (
	"context"
	"errors"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ilaizurovv-ctrl/korgram/server/internal/auth"
	"github.com/ilaizurovv-ctrl/korgram/server/internal/health"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	mux := http.NewServeMux()
	mux.Handle("/health", health.Handler())

	// The in-memory OTP implementation is intentionally restricted to local development.
	// It loses accounts and sessions on restart and must not be exposed publicly.
	if os.Getenv("AUTH_DEV_OTP") == "true" {
		service, err := auth.NewMemoryService(auth.DevLogSender{
			Logger: slog.New(slog.NewTextHandler(os.Stderr, nil)),
		})
		if err != nil {
			log.Fatalf("initialize development auth: %v", err)
		}
		mux.Handle("/v1/auth/phone/", auth.NewHandler(service))
		log.Print("WARNING: local development OTP enabled; codes are logged and no SMS is sent")
	}

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	stop, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	go func() {
		log.Printf("KorGram API listening on :%s", port)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	<-stop.Done()

	ctx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Printf("graceful shutdown failed: %v", err)
	}
}
