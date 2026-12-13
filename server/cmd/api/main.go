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
	"github.com/ilaizurovv-ctrl/korgram/server/internal/messenger"
	"github.com/ilaizurovv-ctrl/korgram/server/internal/postgres"
	"github.com/ilaizurovv-ctrl/korgram/server/internal/telegrambot"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" { port = "8080" }

	mux := http.NewServeMux()
	mux.Handle("/health", health.Handler())
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" { http.NotFound(w, r); return }
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("KorGram API is running. Health: /health\\n"))
	})

	botToken := os.Getenv("TELEGRAM_BOT_TOKEN")
	botUsername := os.Getenv("TELEGRAM_BOT_USERNAME")
	devPhoneAuth := os.Getenv("AUTH_DEV_OTP") == "true"
	var bot *telegrambot.Bot

	if botToken != "" && botUsername == "" {
		log.Fatal("TELEGRAM_BOT_USERNAME is required when TELEGRAM_BOT_TOKEN is configured")
	}
	if botToken != "" || devPhoneAuth {
		startupCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		var store *postgres.Store
		var err error
		if databaseURL := os.Getenv("DATABASE_URL"); databaseURL != "" {
			store, err = postgres.Open(startupCtx, databaseURL)
			if err != nil { cancel(); log.Fatalf("initialize PostgreSQL: %v", err) }
			defer store.Close()
		}
		cancel()

		var sender auth.CodeSender
		if devPhoneAuth {
			sender = auth.DevLogSender{Logger: slog.New(slog.NewTextHandler(os.Stderr, nil))}
		}
		var service *auth.Service
		if store != nil && botToken != "" {
			hmacKey := []byte(os.Getenv("AUTH_HMAC_KEY"))
			service, err = auth.NewPersistentServiceWithKey(sender, store, hmacKey)
		} else if store != nil {
			service, err = auth.NewPersistentService(sender, store)
		} else {
			service, err = auth.NewMemoryService(sender)
		}
		if err != nil { log.Fatalf("initialize authentication: %v", err) }

		mux.Handle("/v1/", auth.NewHandler(service, botUsername))
		if store != nil { mux.Handle("/v1/chats", messenger.NewHandler(service, store)); mux.Handle("/v1/chats/", messenger.NewHandler(service, store)) }
		if botToken != "" {
			bot = telegrambot.New(botToken, service)
			if store == nil {
				log.Print("WARNING: Telegram accounts and sessions are in memory only; configure DATABASE_URL before public use")
			}
		}
		if devPhoneAuth { log.Print("WARNING: development phone OTP enabled; codes are logged and no SMS is sent") }
	}

	server := &http.Server{Addr: ":" + port, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	stop, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	if bot != nil {
		go func() {
			if err := bot.Run(stop); err != nil && !errors.Is(err, context.Canceled) {
				log.Printf("Telegram bot stopped: %v", err)
			}
		}()
	}

	go func() {
		log.Printf("KorGram API listening on :%s", port)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	<-stop.Done()
	ctx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	if err := server.Shutdown(ctx); err != nil { log.Printf("graceful shutdown failed: %v", err) }
}
