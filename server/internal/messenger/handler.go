package messenger

import (
    "context"
    "encoding/json"
    "errors"
    "io"
    "net/http"
    "strconv"
    "strings"
    "time"
)

type Authenticator interface { Authenticate(ctx context.Context, token string) (string, error) }
type Store interface {
    CreateDirectChat(ctx context.Context, accountID, peerAccountID string) (Chat, error)
    ListChats(ctx context.Context, accountID string) ([]Chat, error)
    ListMessages(ctx context.Context, accountID, chatID string, beforeID int64, limit int) ([]Message, error)
    SendMessage(ctx context.Context, accountID, chatID, clientMessageID, body string) (Message, error)
}
type Chat struct {
    ID string `json:"id"`
    Type string `json:"type"`
    Title string `json:"title,omitempty"`
    PeerAccountID string `json:"peer_account_id,omitempty"`
    PeerDisplayName string `json:"peer_display_name"`
    PeerKorGramID string `json:"peer_korgram_id"`
    LastMessage string `json:"last_message,omitempty"`
    LastMessageAt *time.Time `json:"last_message_at,omitempty"`
    UnreadCount int64 `json:"unread_count"`
    CreatedAt time.Time `json:"created_at"`
}
type Message struct {
    ID int64 `json:"id"`
    ChatID string `json:"chat_id"`
    SenderAccountID string `json:"sender_account_id"`
    ClientMessageID string `json:"client_message_id"`
    Body string `json:"body"`
    CreatedAt time.Time `json:"created_at"`
    EditedAt *time.Time `json:"edited_at,omitempty"`
    DeletedAt *time.Time `json:"deleted_at,omitempty"`
}
type Handler struct { auth Authenticator; store Store }
func NewHandler(auth Authenticator, store Store) http.Handler { return &Handler{auth: auth, store: store} }

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
    accountID, err := h.auth.Authenticate(r.Context(), bearerToken(r))
    if err != nil { http.Error(w, "unauthorized", http.StatusUnauthorized); return }
    path := strings.Trim(strings.TrimPrefix(r.URL.Path, "/v1/chats"), "/")
    if path == "" {
        if r.Method == http.MethodGet { h.listChats(w, r, accountID); return }
        http.Error(w, "method not allowed", http.StatusMethodNotAllowed); return
    }
    parts := strings.Split(path, "/")
    if len(parts) == 1 && parts[0] == "direct" && r.Method == http.MethodPost { h.createDirectChat(w, r, accountID); return }
    if len(parts) == 2 && parts[1] == "messages" {
        if r.Method == http.MethodGet { h.listMessages(w, r, accountID, parts[0]); return }
        if r.Method == http.MethodPost { h.sendMessage(w, r, accountID, parts[0]); return }
        http.Error(w, "method not allowed", http.StatusMethodNotAllowed); return
    }
    http.NotFound(w, r)
}
func bearerToken(r *http.Request) string {
    value := r.Header.Get("Authorization")
    if len(value) < 8 || !strings.EqualFold(value[:7], "Bearer ") { return "" }
    return strings.TrimSpace(value[7:])
}
func decode(w http.ResponseWriter, r *http.Request, dst any) bool {
    r.Body = http.MaxBytesReader(w, r.Body, 8<<10)
    decoder := json.NewDecoder(r.Body); decoder.DisallowUnknownFields()
    if err := decoder.Decode(dst); err != nil { http.Error(w, "invalid request", http.StatusBadRequest); return false }
    if err := decoder.Decode(new(any)); !errors.Is(err, io.EOF) { http.Error(w, "invalid request", http.StatusBadRequest); return false }
    return true
}
func writeJSON(w http.ResponseWriter, status int, value any) {
    w.Header().Set("Content-Type", "application/json; charset=utf-8"); w.WriteHeader(status); _ = json.NewEncoder(w).Encode(value)
}
func (h *Handler) createDirectChat(w http.ResponseWriter, r *http.Request, accountID string) {
    var req struct { PeerAccountID string `json:"peer_account_id"` }
    if !decode(w, r, &req) { return }
    req.PeerAccountID = strings.TrimSpace(req.PeerAccountID)
    if req.PeerAccountID == "" || req.PeerAccountID == accountID { http.Error(w, "invalid peer_account_id", http.StatusBadRequest); return }
    chat, err := h.store.CreateDirectChat(r.Context(), accountID, req.PeerAccountID)
    if err != nil { http.Error(w, "unable to create direct chat", http.StatusBadRequest); return }
    writeJSON(w, http.StatusOK, chat)
}
func (h *Handler) listChats(w http.ResponseWriter, r *http.Request, accountID string) {
    chats, err := h.store.ListChats(r.Context(), accountID)
    if err != nil { http.Error(w, "unable to load chats", http.StatusInternalServerError); return }
    writeJSON(w, http.StatusOK, map[string]any{"chats": chats})
}
func (h *Handler) listMessages(w http.ResponseWriter, r *http.Request, accountID, chatID string) {
    beforeID := int64(0)
    if raw := r.URL.Query().Get("before_id"); raw != "" {
        parsed, err := strconv.ParseInt(raw, 10, 64)
        if err != nil || parsed <= 0 { http.Error(w, "invalid before_id", http.StatusBadRequest); return }; beforeID = parsed
    }
    limit := 50
    if raw := r.URL.Query().Get("limit"); raw != "" {
        parsed, err := strconv.Atoi(raw)
        if err != nil || parsed < 1 || parsed > 100 { http.Error(w, "limit must be between 1 and 100", http.StatusBadRequest); return }; limit = parsed
    }
    messages, err := h.store.ListMessages(r.Context(), accountID, chatID, beforeID, limit)
    if err != nil { http.Error(w, "chat not found", http.StatusNotFound); return }
    writeJSON(w, http.StatusOK, map[string]any{"messages": messages})
}
func (h *Handler) sendMessage(w http.ResponseWriter, r *http.Request, accountID, chatID string) {
    var req struct { ClientMessageID string `json:"client_message_id"`; Body string `json:"body"` }
    if !decode(w, r, &req) { return }
    req.ClientMessageID, req.Body = strings.TrimSpace(req.ClientMessageID), strings.TrimSpace(req.Body)
    if req.ClientMessageID == "" || req.Body == "" || len([]rune(req.Body)) > 4096 {
        http.Error(w, "client_message_id and body are required; body limit is 4096 characters", http.StatusBadRequest); return
    }
    message, err := h.store.SendMessage(r.Context(), accountID, chatID, req.ClientMessageID, req.Body)
    if err != nil { http.Error(w, "unable to send message", http.StatusBadRequest); return }
    writeJSON(w, http.StatusCreated, message)
}
