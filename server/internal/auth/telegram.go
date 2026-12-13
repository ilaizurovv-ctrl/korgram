package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"strings"
	"time"
)

type telegramChallenge struct {
	startTokenHash []byte
	telegramID string
	codeMAC []byte
	expiresAt time.Time
	attempts int
	confirmed bool
}

type TelegramChallenge struct {
	AttemptID string
	TelegramID string
	CodeMAC []byte
	ExpiresAt time.Time
	Attempts int
	Confirmed bool
}

type TelegramChallengeStore interface {
	CreateTelegramChallenge(ctx context.Context, attemptID string, startTokenHash []byte, expiresAt time.Time) error
	ConfirmTelegramChallenge(ctx context.Context, startTokenHash []byte, telegramUserID string, codeMAC []byte) error
	GetTelegramChallenge(ctx context.Context, attemptID string) (TelegramChallenge, error)
	IncrementTelegramAttempts(ctx context.Context, attemptID string) error
	ConsumeTelegramChallenge(ctx context.Context, attemptID string, codeMAC []byte) (string, error)
}

type TelegramIdentityStore interface {
	CreateOrGetTelegramAccount(ctx context.Context, telegramUserID string) (accountID string, isNew bool, err error)
}

// BeginTelegramLogin stores only a hash of the opaque Telegram deep-link token.
func (s *Service) BeginTelegramLogin() (attemptID, startToken string, err error) {
	attemptID, err = randomHex(24)
	if err != nil { return "", "", err }
	startToken, err = randomHex(32)
	if err != nil { return "", "", err }
	sum := sha256.Sum256([]byte(startToken))
	expiresAt := s.now().Add(codeLifetime)
	if s.telegramStore != nil {
		if err := s.telegramStore.CreateTelegramChallenge(context.Background(), attemptID, sum[:], expiresAt); err != nil {
			return "", "", fmt.Errorf("persist Telegram challenge: %w", err)
		}
		return attemptID, startToken, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.telegramChallenges == nil { s.telegramChallenges = make(map[string]*telegramChallenge) }
	s.telegramChallenges[attemptID] = &telegramChallenge{startTokenHash: sum[:], expiresAt: expiresAt}
	return attemptID, startToken, nil
}

// ConfirmTelegramStart is called by the trusted Bot API update consumer.
func (s *Service) ConfirmTelegramStart(startToken, telegramUserID string) (string, error) {
	if startToken == "" || telegramUserID == "" { return "", errors.New("invalid Telegram start") }
	sum := sha256.Sum256([]byte(startToken))
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil { return "", fmt.Errorf("generate Telegram code: %w", err) }
	code := fmt.Sprintf("%06d", n.Int64())
	codeMAC := s.codeMAC(code)
	if s.telegramStore != nil {
		if err := s.telegramStore.ConfirmTelegramChallenge(context.Background(), sum[:], telegramUserID, codeMAC); err != nil {
			return "", errors.New("invalid or expired Telegram start token")
		}
		return code, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, ch := range s.telegramChallenges {
		if !s.now().Before(ch.expiresAt) || ch.confirmed { continue }
		if subtle.ConstantTimeCompare(ch.startTokenHash, sum[:]) != 1 { continue }
		ch.telegramID, ch.codeMAC, ch.confirmed = telegramUserID, codeMAC, true
		return code, nil
	}
	return "", errors.New("invalid or expired Telegram start token")
}

func (s *Service) VerifyTelegramCode(attemptID, code string) (VerifyResult, error) {
	var telegramID string
	if s.telegramStore != nil {
		ch, err := s.telegramStore.GetTelegramChallenge(context.Background(), attemptID)
		if err != nil || !ch.Confirmed || !s.now().Before(ch.ExpiresAt) || ch.Attempts >= maxAttempts {
			return VerifyResult{}, errors.New("invalid or expired code")
		}
		candidate := s.codeMAC(code)
		if len(code) != 6 || subtle.ConstantTimeCompare(ch.CodeMAC, candidate) != 1 {
			_ = s.telegramStore.IncrementTelegramAttempts(context.Background(), attemptID)
			return VerifyResult{}, errors.New("invalid or expired code")
		}
		telegramID, err = s.telegramStore.ConsumeTelegramChallenge(context.Background(), attemptID, candidate)
		if err != nil { return VerifyResult{}, errors.New("invalid or expired code") }
	} else {
		s.mu.Lock()
		ch, ok := s.telegramChallenges[attemptID]
		if !ok || !ch.confirmed || !s.now().Before(ch.expiresAt) || ch.attempts >= maxAttempts {
			delete(s.telegramChallenges, attemptID)
			s.mu.Unlock()
			return VerifyResult{}, errors.New("invalid or expired code")
		}
		if len(code) != 6 || subtle.ConstantTimeCompare(ch.codeMAC, s.codeMAC(code)) != 1 {
			ch.attempts++
			s.mu.Unlock()
			return VerifyResult{}, errors.New("invalid or expired code")
		}
		telegramID = ch.telegramID
		delete(s.telegramChallenges, attemptID)
		s.mu.Unlock()
	}

	var acc *account
	isNew := false
	if s.accountStore != nil {
		identityStore, ok := s.accountStore.(TelegramIdentityStore)
		if !ok { return VerifyResult{}, errors.New("Telegram identity storage is not configured") }
		id, created, err := identityStore.CreateOrGetTelegramAccount(context.Background(), telegramID)
		if err != nil { return VerifyResult{}, fmt.Errorf("persist Telegram account: %w", err) }
		acc, isNew = &account{id: id}, created
	} else {
		key := "telegram:" + telegramID
		s.mu.Lock()
		acc = s.accounts[key]
		if acc == nil {
			id, err := randomHex(16)
			if err != nil { s.mu.Unlock(); return VerifyResult{}, err }
			acc = &account{id: id}
			s.accounts[key] = acc
			isNew = true
		}
		s.mu.Unlock()
	}
	token, err := randomHex(32)
	if err != nil { return VerifyResult{}, err }
	sum := sha256.Sum256([]byte(token))
	tokenHash := hex.EncodeToString(sum[:])
	expiresAt := s.now().Add(sessionLifetime)
	if s.sessionStore != nil {
		if err := s.sessionStore.CreateSession(context.Background(), tokenHash, acc.id, expiresAt); err != nil {
			return VerifyResult{}, fmt.Errorf("persist session: %w", err)
		}
	} else {
		s.mu.Lock()
		s.sessions[tokenHash] = acc.id
		s.sessionExpiry[tokenHash] = expiresAt
		s.mu.Unlock()
	}
	return VerifyResult{AccountID: acc.id, Session: token, IsNew: isNew}, nil
}

func (h *Handler) requestTelegramLogin(w http.ResponseWriter, r *http.Request) {
	if h.botUsername == "" { http.Error(w, "Telegram sign-in is not configured", http.StatusServiceUnavailable); return }
	attemptID, startToken, err := h.service.BeginTelegramLogin()
	if err != nil { http.Error(w, "unable to start Telegram sign-in", http.StatusInternalServerError); return }
	botURL := "https://t.me/" + h.botUsername + "?start=" + startToken
	writeJSON(w, http.StatusAccepted, map[string]any{
		"attempt_id": attemptID, "bot_url": botURL, "expires_in": int(codeLifetime.Seconds()),
	})
}

func (h *Handler) verifyTelegramLogin(w http.ResponseWriter, r *http.Request) {
	var req struct { AttemptID string `json:"attempt_id"`; Code string `json:"code"` }
	if !decodeJSON(w, r, &req) { return }
	if len(req.AttemptID) > 128 || len(req.Code) > 16 {
		http.Error(w, "invalid or expired code", http.StatusUnauthorized); return
	}
	result, err := h.service.VerifyTelegramCode(strings.TrimSpace(req.AttemptID), strings.TrimSpace(req.Code))
	if err != nil { http.Error(w, "invalid or expired code", http.StatusUnauthorized); return }
	writeJSON(w, http.StatusOK, map[string]any{
		"account_id": result.AccountID, "session_token": result.Session,
		"expires_in": int(sessionLifetime.Seconds()), "is_new_account": result.IsNew,
		"profile_setup_required": result.IsNew,
	})
}
