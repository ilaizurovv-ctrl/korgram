package auth

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math/big"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"
)

const (
	codeLifetime = 5 * time.Minute
	sessionLifetime = 30 * 24 * time.Hour
	maxAttempts = 5
)

var phonePattern = regexp.MustCompile(`^\+[1-9][0-9]{7,14}$`)

type CodeSender interface { SendCode(phone, code string) error }

type challenge struct {
	phone string
	codeMAC []byte
	expiresAt time.Time
	attempts int
}

type account struct { id, phone string }

type AccountStore interface {
	CreateOrGetAccount(ctx context.Context, phone string) (accountID string, isNew bool, err error)
}

type SessionStore interface {
	CreateSession(ctx context.Context, tokenHash, accountID string, expiresAt time.Time) error
	GetSessionAccount(ctx context.Context, tokenHash string) (string, error)
}

type SessionRevoker interface {
	DeleteSession(ctx context.Context, tokenHash string) error
}

type Profile struct {
	AccountID string `json:"account_id"`
	Phone string `json:"phone,omitempty"`
	DisplayName string `json:"display_name"`
	FirstName string `json:"first_name"`
	LastName string `json:"last_name"`
	KorGramID string `json:"korgram_id"`
	KorGramNumber string `json:"korgram_number"`
	AvatarURL string `json:"avatar_url,omitempty"`
	CreatedAt time.Time `json:"created_at,omitempty"`
}

type ProfileStore interface {
	GetProfile(ctx context.Context, accountID string) (Profile, error)
}

type Service struct {
	accountStore AccountStore
	sessionStore SessionStore
	profileStore ProfileStore
	mu sync.Mutex
	challenges map[string]*challenge
	accounts map[string]*account
	sessions map[string]string // SHA-256 token hash -> account ID (memory mode only)
	sessionExpiry map[string]time.Time
	telegramChallenges map[string]*telegramChallenge
	telegramStore TelegramChallengeStore
	key []byte
	sender CodeSender
	now func() time.Time
}

func NewMemoryService(sender CodeSender) (*Service, error) {
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil { return nil, fmt.Errorf("create OTP hashing key: %w", err) }
	return &Service{
		challenges: make(map[string]*challenge), accounts: make(map[string]*account),
		sessions: make(map[string]string), sessionExpiry: make(map[string]time.Time),
		key: key, sender: sender, now: time.Now,
	}, nil
}

// NewPersistentService persists accounts and, when supported by the store, login sessions.
func NewPersistentService(sender CodeSender, store AccountStore) (*Service, error) {
	if store == nil { return nil, errors.New("account store is required") }
	service, err := NewMemoryService(sender)
	if err != nil { return nil, err }
	service.accountStore = store
	if sessions, ok := store.(SessionStore); ok { service.sessionStore = sessions }
	if profiles, ok := store.(ProfileStore); ok { service.profileStore = profiles }
	if challenges, ok := store.(TelegramChallengeStore); ok { service.telegramStore = challenges }
	return service, nil
}


func NewPersistentServiceWithKey(sender CodeSender, store AccountStore, key []byte) (*Service, error) {
	if len(key) < 32 { return nil, errors.New("AUTH_HMAC_KEY must contain at least 32 bytes") }
	service, err := NewPersistentService(sender, store)
	if err != nil { return nil, err }
	service.key = append([]byte(nil), key...)
	return service, nil
}

func randomHex(bytes int) (string, error) {
	value := make([]byte, bytes)
	if _, err := rand.Read(value); err != nil { return "", err }
	return hex.EncodeToString(value), nil
}

func (s *Service) codeMAC(code string) []byte {
	mac := hmac.New(sha256.New, s.key)
	_, _ = mac.Write([]byte(code))
	return mac.Sum(nil)
}

func (s *Service) RequestCode(phone string) (string, error) {
	phone = strings.TrimSpace(phone)
	if !phonePattern.MatchString(phone) { return "", errors.New("phone must be in E.164 format") }
	if s.sender == nil { return "", errors.New("code delivery is not configured") }
	challengeID, err := randomHex(24); if err != nil { return "", err }
	n, err := rand.Int(rand.Reader, big.NewInt(1000000)); if err != nil { return "", fmt.Errorf("generate verification code: %w", err) }
	code := fmt.Sprintf("%06d", n.Int64())
	s.mu.Lock()
	s.challenges[challengeID] = &challenge{phone: phone, codeMAC: s.codeMAC(code), expiresAt: s.now().Add(codeLifetime)}
	s.mu.Unlock()
	if err := s.sender.SendCode(phone, code); err != nil {
		s.mu.Lock(); delete(s.challenges, challengeID); s.mu.Unlock()
		return "", err
	}
	return challengeID, nil
}

type VerifyResult struct {
	AccountID string
	Session string
	IsNew bool
}

func (s *Service) VerifyCode(challengeID, code string) (VerifyResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	ch, ok := s.challenges[challengeID]
	if !ok { return VerifyResult{}, errors.New("invalid or expired code") }
	if !s.now().Before(ch.expiresAt) || ch.attempts >= maxAttempts {
		delete(s.challenges, challengeID); return VerifyResult{}, errors.New("invalid or expired code")
	}
	if len(code) != 6 { ch.attempts++; return VerifyResult{}, errors.New("invalid or expired code") }
	if subtle.ConstantTimeCompare(ch.codeMAC, s.codeMAC(code)) != 1 {
		ch.attempts++; return VerifyResult{}, errors.New("invalid or expired code")
	}
	acc, exists := s.accounts[ch.phone]
	if s.accountStore != nil {
		id, isNew, err := s.accountStore.CreateOrGetAccount(context.Background(), ch.phone)
		if err != nil { return VerifyResult{}, fmt.Errorf("persist account: %w", err) }
		acc = &account{id: id, phone: ch.phone}; exists = !isNew
	} else if !exists {
		id, err := randomHex(16); if err != nil { return VerifyResult{}, err }
		acc = &account{id: id, phone: ch.phone}; s.accounts[ch.phone] = acc
	}
	token, err := randomHex(32); if err != nil { return VerifyResult{}, err }
	sum := sha256.Sum256([]byte(token))
	tokenHash := hex.EncodeToString(sum[:])
	expiresAt := s.now().Add(sessionLifetime)
	if s.sessionStore != nil {
		if err := s.sessionStore.CreateSession(context.Background(), tokenHash, acc.id, expiresAt); err != nil {
			return VerifyResult{}, fmt.Errorf("persist session: %w", err)
		}
	} else {
		s.sessions[tokenHash] = acc.id
		s.sessionExpiry[tokenHash] = expiresAt
	}
	delete(s.challenges, challengeID)
	return VerifyResult{AccountID: acc.id, Session: token, IsNew: !exists}, nil
}

func (s *Service) Authenticate(ctx context.Context, token string) (string, error) {
	if token == "" { return "", errors.New("missing session token") }
	sum := sha256.Sum256([]byte(token))
	hash := hex.EncodeToString(sum[:])
	if s.sessionStore != nil { return s.sessionStore.GetSessionAccount(ctx, hash) }
	s.mu.Lock(); defer s.mu.Unlock()
	accountID, ok := s.sessions[hash]
	if !ok || !s.now().Before(s.sessionExpiry[hash]) {
		delete(s.sessions, hash); delete(s.sessionExpiry, hash)
		return "", errors.New("invalid or expired session")
	}
	return accountID, nil
}

// Logout revokes the current bearer session. Only a token hash is used for lookup.
func (s *Service) Logout(ctx context.Context, token string) error {
	if token == "" { return errors.New("missing session token") }
	sum := sha256.Sum256([]byte(token))
	hash := hex.EncodeToString(sum[:])
	if revoker, ok := s.sessionStore.(SessionRevoker); ok {
		return revoker.DeleteSession(ctx, hash)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.sessions[hash]; !ok { return errors.New("invalid or expired session") }
	delete(s.sessions, hash)
	delete(s.sessionExpiry, hash)
	return nil
}

func (s *Service) GetProfile(ctx context.Context, accountID string) (Profile, error) {
	if s.profileStore != nil { return s.profileStore.GetProfile(ctx, accountID) }
	s.mu.Lock(); defer s.mu.Unlock()
	for _, acc := range s.accounts {
		if acc.id == accountID { return Profile{AccountID: acc.id, Phone: acc.phone}, nil }
	}
	return Profile{}, errors.New("profile not found")
}

type Handler struct { service *Service; botUsername string }

func NewHandler(service *Service, botUsername ...string) http.Handler {
	name := ""
	if len(botUsername) > 0 { name = strings.TrimPrefix(botUsername[0], "@") }
	return &Handler{service: service, botUsername: name}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.URL.Path == "/v1/auth/telegram/request" && r.Method == http.MethodPost: h.requestTelegramLogin(w, r)
	case r.URL.Path == "/v1/auth/telegram/verify" && r.Method == http.MethodPost: h.verifyTelegramLogin(w, r)
	case r.URL.Path == "/v1/auth/phone/request" && r.Method == http.MethodPost: h.requestCode(w, r)
	case r.URL.Path == "/v1/auth/phone/verify" && r.Method == http.MethodPost: h.verifyCode(w, r)
	case r.URL.Path == "/v1/me" && r.Method == http.MethodGet: h.me(w, r)
	case r.URL.Path == "/v1/auth/logout" && r.Method == http.MethodPost: h.logout(w, r)
	default: http.NotFound(w, r)
	}
}

func bearerToken(r *http.Request) string {
	value := r.Header.Get("Authorization")
	if len(value) < 8 || !strings.EqualFold(value[:7], "Bearer ") { return "" }
	return strings.TrimSpace(value[7:])
}

func (h *Handler) me(w http.ResponseWriter, r *http.Request) {
	accountID, err := h.service.Authenticate(r.Context(), bearerToken(r))
	if err != nil { http.Error(w, "unauthorized", http.StatusUnauthorized); return }
	profile, err := h.service.GetProfile(r.Context(), accountID)
	if err != nil { http.Error(w, "profile unavailable", http.StatusNotFound); return }
	writeJSON(w, http.StatusOK, profile)
}

func (h *Handler) logout(w http.ResponseWriter, r *http.Request) {
	if err := h.service.Logout(r.Context(), bearerToken(r)); err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 4<<10)
	decoder := json.NewDecoder(r.Body); decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil { http.Error(w, "invalid request", http.StatusBadRequest); return false }
	if err := decoder.Decode(new(any)); err != io.EOF { http.Error(w, "invalid request", http.StatusBadRequest); return false }
	return true
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status); _ = json.NewEncoder(w).Encode(value)
}

func (h *Handler) requestCode(w http.ResponseWriter, r *http.Request) {
	var req struct { Phone string `json:"phone"` }
	if !decodeJSON(w, r, &req) { return }
	id, err := h.service.RequestCode(req.Phone)
	if err != nil { http.Error(w, "unable to send verification code", http.StatusBadRequest); return }
	writeJSON(w, http.StatusAccepted, map[string]any{"challenge_id": id, "expires_in": int(codeLifetime.Seconds())})
}

func (h *Handler) verifyCode(w http.ResponseWriter, r *http.Request) {
	var req struct { ChallengeID string `json:"challenge_id"`; Code string `json:"code"` }
	if !decodeJSON(w, r, &req) { return }
	result, err := h.service.VerifyCode(req.ChallengeID, req.Code)
	if err != nil { http.Error(w, "invalid or expired code", http.StatusUnauthorized); return }
	writeJSON(w, http.StatusOK, map[string]any{
		"account_id": result.AccountID, "session_token": result.Session,
		"expires_in": int(sessionLifetime.Seconds()), "is_new_account": result.IsNew,
		"profile_setup_required": result.IsNew,
	})
}

// DevLogSender is for local development only. It must never be enabled on a public deployment.
type DevLogSender struct { Logger *slog.Logger }
func (d DevLogSender) SendCode(phone, code string) error {
	d.Logger.Warn("DEVELOPMENT OTP (not an SMS)", "phone", phone, "code", code); return nil
}
