package main

import (
	"context"
	"encoding/json"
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
	mux.HandleFunc("/v1", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"service": "KorGram API",
			"version": "v1",
			"health": "/health",
			"endpoints": []map[string]string{
				{"method": "POST", "path": "/v1/auth/telegram/request", "description": "Start Telegram sign-in"},
				{"method": "POST", "path": "/v1/auth/telegram/verify", "description": "Verify Telegram sign-in"},
				{"method": "GET", "path": "/v1/me", "description": "Current account profile"},
				{"method": "POST", "path": "/v1/auth/logout", "description": "End current session"},
				{"method": "GET", "path": "/v1/chats", "description": "List chats (requires bearer token)"},
			},
		})
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" { http.NotFound(w, r); return }
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusOK)
		if r.Method == http.MethodHead { return }
		_, _ = w.Write([]byte(korgramLandingPage))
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

const korgramLandingPage = `<!doctype html>
<html lang="ru">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<meta name="theme-color" content="#111827">
<title>KorGram API</title>
<style>
:root{color-scheme:dark;font-family:Inter,system-ui,-apple-system,Segoe UI,sans-serif;background:#0b1020;color:#eef2ff}
*{box-sizing:border-box}body{margin:0;min-height:100vh;display:grid;place-items:center;padding:24px}
main{width:min(720px,100%);border:1px solid #29334b;border-radius:24px;padding:32px;background:linear-gradient(145deg,#151e33,#0e1425);box-shadow:0 24px 80px #0006}
.brand{display:flex;align-items:center;gap:14px}.logo{width:48px;height:48px;border-radius:15px;background:#6d5dfc;display:grid;place-items:center;font-weight:900;font-size:23px}
h1{font-size:30px;margin:0}p{color:#aab5cc;line-height:1.6}.status{display:inline-flex;align-items:center;gap:9px;border:1px solid #245b47;background:#102d25;color:#7ce0b1;padding:8px 12px;border-radius:999px;font-size:14px;margin:26px 0 8px}.dot{width:8px;height:8px;background:#48d597;border-radius:50%}
.links{display:grid;gap:12px;margin-top:24px}.link{display:flex;justify-content:space-between;align-items:center;gap:16px;text-decoration:none;color:#eef2ff;border:1px solid #29334b;border-radius:14px;padding:16px}.link:hover{border-color:#8175ff;background:#ffffff08}.link small{display:block;color:#9eabc4;margin-top:4px}code{color:#bdb5ff;font-size:14px}.foot{font-size:13px;margin-top:26px;color:#8290aa}
</style>
</head>
<body><main>
<div class="brand"><div class="logo">K</div><div><h1>KorGram API</h1><p style="margin:3px 0 0">Собственная серверная платформа KorGram</p></div></div>
<div class="status"><span class="dot"></span> API отвечает</div>
<p>Сервер доступен. Используйте API v1 для интеграции приложений KorGram.</p>
<div class="links">
<a class="link" href="/health"><span>Проверка сервера<small>Состояние API в формате JSON</small></span><code>/health →</code></a>
<a class="link" href="/v1"><span>API v1<small>Список доступных маршрутов</small></span><code>/v1 →</code></a>
</div>
<div class="foot">KorGram · Independent messaging platform</div>
</main></body></html>`
