package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"
)

const (
	codeLifetime = 5 * time.Minute
	maxAttempts  = 5
)

var phonePattern = regexp.MustCompile(`^\+[1-9][0-9]{7,14}$`)

type CodeSender interface {
	SendCode(phone, code string) error
}

type challenge struct {
	phone     string
	codeMAC   []byte
	expiresAt time.Time
	attempts  int
}

type account struct {
	id    string
	phone string
}

type AccountStore interface {
	CreateOrGetAccount(ctx context.Context, phone string) (accountID string, isNew bool, err error)
}

type Service struct {
	accountStore AccountStore
	mu         sync.Mutex
	challenges map[string]*challenge
	accounts   map[string]*account
	sessions   map[string]string // token hash -> account ID
	key        []byte
	sender     CodeSender
	now        func() time.Time
}

func NewMemoryService(sender CodeSender) (*Service, error) {
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return nil, fmt.Errorf("create OTP hashing key: %w", err)
	}
	return &Service{
		challenges: make(map[string]*challenge),
		accounts:   make(map[string]*account),
		sessions:   make(map[string]string),
		key:        key,
		sender:     sender,
		now:        time.Now,
	}, nil
}

// NewPersistentService uses PostgreSQL for durable account records. OTP challenges and
// sessions remain process-local in this first persistence milestone.
func NewPersistentService(sender CodeSender, store AccountStore) (*Service, error) {
	service, err := NewMemoryService(sender)
	if err != nil {
		return nil, err
	}
	if store == nil {
		return nil, errors.New("account store is required")
	}
	service.accountStore = store
	return service, nil
}

func randomHex(bytes int) (string, error) {
	value := make([]byte, bytes)
	if _, err := rand.Read(value); err != nil {
		return "", err
	}
	return hex.EncodeToString(value), nil
}

func (s *Service) codeMAC(code string) []byte {
	mac := hmac.New(sha256.New, s.key)
	_, _ = mac.Write([]byte(code))
	return mac.Sum(nil)
}

func (s *Service) RequestCode(phone string) (string, error) {
	phone = strings.TrimSpace(phone)
	if !phonePattern.MatchString(phone) {
		return "", errors.New("phone must be in E.164 format")
	}
	if s.sender == nil {
		return "", errors.New("code delivery is not configured")
	}

	challengeID, err := randomHex(24)
	if err != nil {
		return "", err
	}
	randomCode, err := randomHex(4)
	if err != nil {
		return "", err
	}
	// Map eight random hexadecimal digits to a six-digit decimal OTP.
	var codeNumber uint32
	for _, digit := range randomCode {
		codeNumber = (codeNumber*16 + uint32(strings.IndexByte("0123456789abcdef", byte(digit)))) % 1000000
	}
	code := fmt.Sprintf("%06d", codeNumber)

	s.mu.Lock()
	s.challenges[challengeID] = &challenge{
		phone: phone, codeMAC: s.codeMAC(code), expiresAt: s.now().Add(codeLifetime),
	}
	s.mu.Unlock()

	if err := s.sender.SendCode(phone, code); err != nil {
		s.mu.Lock()
		delete(s.challenges, challengeID)
		s.mu.Unlock()
		return "", err
	}
	return challengeID, nil
}

type VerifyResult struct {
	AccountID string
	Session   string
	IsNew     bool
}

func (s *Service) VerifyCode(challengeID, code string) (VerifyResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	ch, ok := s.challenges[challengeID]
	if !ok {
		return VerifyResult{}, errors.New("invalid or expired code")
	}
	if !s.now().Before(ch.expiresAt) || ch.attempts >= maxAttempts {
		delete(s.challenges, challengeID)
		return VerifyResult{}, errors.New("invalid or expired code")
	}
	if len(code) != 6 {
		ch.attempts++
		return VerifyResult{}, errors.New("invalid or expired code")
	}
	expected := ch.codeMAC
	actual := s.codeMAC(code)
	if subtle.ConstantTimeCompare(expected, actual) != 1 {
		ch.attempts++
		return VerifyResult{}, errors.New("invalid or expired code")
	}

	acc, exists := s.accounts[ch.phone]
	if s.accountStore != nil {
		id, isNew, err := s.accountStore.CreateOrGetAccount(context.Background(), ch.phone)
		if err != nil {
			return VerifyResult{}, fmt.Errorf("persist account: %w", err)
		}
		acc = &account{id: id, phone: ch.phone}
		exists = !isNew
	} else if !exists {
		id, err := randomHex(16)
		if err != nil {
			return VerifyResult{}, err
		}
		acc = &account{id: id, phone: ch.phone}
		s.accounts[ch.phone] = acc
	}
	delete(s.challenges, challengeID) // A challenge can be used only once, after persistence succeeds.
	token, err := randomHex(32)
	if err != nil {
		return VerifyResult{}, err
	}
	tokenMAC := sha256.Sum256([]byte(token))
	s.sessions[hex.EncodeToString(tokenMAC[:])] = acc.id
	return VerifyResult{AccountID: acc.id, Session: token, IsNew: !exists}, nil
}

type Handler struct {
	service *Service
}

func NewHandler(service *Service) http.Handler {
	return &Handler{service: service}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.URL.Path == "/v1/auth/phone/request" && r.Method == http.MethodPost:
		h.requestCode(w, r)
	case r.URL.Path == "/v1/auth/phone/verify" && r.Method == http.MethodPost:
		h.verifyCode(w, r)
	default:
		http.NotFound(w, r)
	}
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 4<<10)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return false
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func (h *Handler) requestCode(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Phone string `json:"phone"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	id, err := h.service.RequestCode(req.Phone)
	if err != nil {
		http.Error(w, "unable to send verification code", http.StatusBadRequest)
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]any{"challenge_id": id, "expires_in": int(codeLifetime.Seconds())})
}

func (h *Handler) verifyCode(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ChallengeID string `json:"challenge_id"`
		Code        string `json:"code"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	result, err := h.service.VerifyCode(req.ChallengeID, req.Code)
	if err != nil {
		http.Error(w, "invalid or expired code", http.StatusUnauthorized)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"account_id": result.AccountID,
		"session_token": result.Session,
		"is_new_account": result.IsNew,
		"profile_setup_required": result.IsNew,
	})
}

// DevLogSender is for local development only. It must never be enabled on a public deployment.
type DevLogSender struct {
	Logger *slog.Logger
}

func (d DevLogSender) SendCode(phone, code string) error {
	d.Logger.Warn("DEVELOPMENT OTP (not an SMS)", "phone", phone, "code", code)
	return nil
}
