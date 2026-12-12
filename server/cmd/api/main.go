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
	"github.com/ilaizurovv-ctrl/korgram/server/internal/postgres"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	mux := http.NewServeMux()
	mux.Handle("/health", health.Handler())

	// Development OTP is intentionally opt-in. Never expose this mode publicly:
	// the verification code is written to the server log and is not an SMS.
	if os.Getenv("AUTH_DEV_OTP") == "true" {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		sender := auth.DevLogSender{
			Logger: slog.New(slog.NewTextHandler(os.Stderr, nil)),
		}
		var service *auth.Service
		databaseURL := os.Getenv("DATABASE_URL")
		if databaseURL != "" {
			store, err := postgres.Open(ctx, databaseURL)
			if err != nil {
				log.Fatalf("initialize PostgreSQL: %v", err)
			}
			defer store.Close()

			service, err = auth.NewPersistentService(sender, store)
			if err != nil {
				log.Fatalf("initialize persistent auth: %v", err)
			}
			log.Print("PostgreSQL account persistence enabled")
		} else {
			var err error
			service, err = auth.NewMemoryService(sender)
			if err != nil {
				log.Fatalf("initialize development auth: %v", err)
			}
			log.Print("WARNING: DATABASE_URL is empty; development accounts are temporary and will be lost on restart")
		}

		mux.Handle("/v1/auth/phone/", auth.NewHandler(service))
		log.Print("WARNING: development OTP enabled; codes are logged and no SMS is sent")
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
