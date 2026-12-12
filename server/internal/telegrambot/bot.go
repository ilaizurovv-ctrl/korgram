package telegrambot

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type loginConfirmer interface {
	ConfirmTelegramStart(startToken, telegramUserID string) (string, error)
}

type Bot struct {
	token string
	auth loginConfirmer
	client *http.Client
	offset int64
}

type apiResponse struct {
	OK bool `json:"ok"`
	Result json.RawMessage `json:"result"`
	Description string `json:"description"`
}

type update struct {
	UpdateID int64 `json:"update_id"`
	Message *message `json:"message"`
}
type message struct {
	From *telegramUser `json:"from"`
	Chat telegramChat `json:"chat"`
	Text string `json:"text"`
}
type telegramUser struct { ID int64 `json:"id"` }
type telegramChat struct { ID int64 `json:"id"`; Type string `json:"type"` }

func New(token string, auth loginConfirmer) *Bot {
	return &Bot{token: token, auth: auth, client: &http.Client{Timeout: 40 * time.Second}}
}

// Run uses Telegram Bot API long polling. Run only one poller per bot token.
func (b *Bot) Run(ctx context.Context) error {
	if b.token == "" || b.auth == nil { return fmt.Errorf("Telegram bot token and auth service are required") }
	for {
		if err := ctx.Err(); err != nil { return err }
		updates, err := b.getUpdates(ctx)
		if err != nil {
			if ctx.Err() != nil { return ctx.Err() }
			select { case <-ctx.Done(): return ctx.Err(); case <-time.After(2 * time.Second): }
			continue
		}
		for _, item := range updates {
			b.offset = item.UpdateID + 1
			if err := b.handleMessage(ctx, item.Message); err != nil {
				// Do not log message contents, tokens, user IDs, or verification codes.
				continue
			}
		}
	}
}

func (b *Bot) getUpdates(ctx context.Context) ([]update, error) {
	q := url.Values{}
	q.Set("offset", strconv.FormatInt(b.offset, 10))
	q.Set("timeout", "25")
	q.Set("allowed_updates", `["message"]`)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		"https://api.telegram.org/bot"+b.token+"/getUpdates?"+q.Encode(), nil)
	if err != nil { return nil, err }
	resp, err := b.client.Do(req)
	if err != nil { return nil, err }
	defer resp.Body.Close()
	var result apiResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil { return nil, err }
	if !result.OK { return nil, fmt.Errorf("Telegram getUpdates failed: %s", result.Description) }
	var items []update
	if err := json.Unmarshal(result.Result, &items); err != nil { return nil, err }
	return items, nil
}

func (b *Bot) handleMessage(ctx context.Context, msg *message) error {
	if msg == nil || msg.From == nil || msg.Chat.Type != "private" { return nil }
	fields := strings.Fields(msg.Text)
	if len(fields) != 2 || fields[0] != "/start" { return nil }
	code, err := b.auth.ConfirmTelegramStart(fields[1], strconv.FormatInt(msg.From.ID, 10))
	if err != nil {
		return b.sendMessage(ctx, msg.Chat.ID, "Ссылка KorGram недействительна или устарела. Вернитесь в приложение и запросите новую.")
	}
	return b.sendMessage(ctx, msg.Chat.ID, "Код входа в KorGram: "+code+"\n\nВведите его в приложении. Код действует 5 минут и используется один раз. Никому не пересылайте его.")
}

func (b *Bot) sendMessage(ctx context.Context, chatID int64, text string) error {
	payload := strings.NewReader(url.Values{"chat_id": {strconv.FormatInt(chatID, 10)}, "text": {text}}.Encode())
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		"https://api.telegram.org/bot"+b.token+"/sendMessage", payload)
	if err != nil { return err }
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := b.client.Do(req)
	if err != nil { return err }
	defer resp.Body.Close()
	var result apiResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil { return err }
	if !result.OK { return fmt.Errorf("Telegram sendMessage failed: %s", result.Description) }
	return nil
}
