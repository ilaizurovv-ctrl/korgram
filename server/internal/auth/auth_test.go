package auth

import (
	"context"
	"crypto/hmac"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type testSender struct{ code string }
func (s *testSender) SendCode(_, code string) error { s.code = code; return nil }

func TestPhoneCodeCreatesAccountAndCannotBeReused(t *testing.T) {
	sender := &testSender{}
	service, err := NewMemoryService(sender); if err != nil { t.Fatal(err) }
	handler := NewHandler(service)
	request := httptest.NewRequest(http.MethodPost, "/v1/auth/phone/request", strings.NewReader(`{"phone":"+31612345678"}`))
	response := httptest.NewRecorder(); handler.ServeHTTP(response, request)
	if response.Code != http.StatusAccepted { t.Fatalf("request status = %d, want %d", response.Code, http.StatusAccepted) }
	var requested struct { ChallengeID string `json:"challenge_id"` }
	if err := json.Unmarshal(response.Body.Bytes(), &requested); err != nil { t.Fatal(err) }
	if requested.ChallengeID == "" || sender.code == "" { t.Fatal("expected challenge ID and development delivery code") }
	verifyBody := `{"challenge_id":"` + requested.ChallengeID + `","code":"` + sender.code + `"}`
	verify := httptest.NewRequest(http.MethodPost, "/v1/auth/phone/verify", strings.NewReader(verifyBody))
	verifyResponse := httptest.NewRecorder(); handler.ServeHTTP(verifyResponse, verify)
	if verifyResponse.Code != http.StatusOK { t.Fatalf("verify status = %d, want %d: %s", verifyResponse.Code, http.StatusOK, verifyResponse.Body.String()) }
	var result struct { AccountID string `json:"account_id"`; Session string `json:"session_token"`; IsNew bool `json:"is_new_account"` }
	if err := json.Unmarshal(verifyResponse.Body.Bytes(), &result); err != nil { t.Fatal(err) }
	if result.AccountID == "" || result.Session == "" || !result.IsNew { t.Fatalf("unexpected first verification result: %+v", result) }
	replay := httptest.NewRequest(http.MethodPost, "/v1/auth/phone/verify", strings.NewReader(verifyBody))
	replayResponse := httptest.NewRecorder(); handler.ServeHTTP(replayResponse, replay)
	if replayResponse.Code != http.StatusUnauthorized { t.Fatalf("replay status = %d, want %d", replayResponse.Code, http.StatusUnauthorized) }
}

func TestRequestRejectsNonE164Phone(t *testing.T) {
	sender := &testSender{}; service, err := NewMemoryService(sender); if err != nil { t.Fatal(err) }
	_, err = service.RequestCode("0612345678")
	if err == nil { t.Fatal("expected invalid phone number to be rejected") }
	if sender.code != "" { t.Fatal("sender must not be called for invalid phone") }
}

type fakeAccountStore struct { id string; isNew bool; calls int }
func (s *fakeAccountStore) CreateOrGetAccount(_ context.Context, _ string) (string, bool, error) {
	s.calls++; return s.id, s.isNew, nil
}

func TestPersistentServiceUsesAccountStore(t *testing.T) {
	sender := &testSender{}; store := &fakeAccountStore{id: "persisted-account-id", isNew: true}
	service, err := NewPersistentService(sender, store); if err != nil { t.Fatal(err) }
	challengeID, err := service.RequestCode("+31612345678"); if err != nil { t.Fatal(err) }
	result, err := service.VerifyCode(challengeID, sender.code); if err != nil { t.Fatal(err) }
	if result.AccountID != store.id || !result.IsNew || store.calls != 1 { t.Fatalf("unexpected persistent result: %+v, store calls=%d", result, store.calls) }
}

func TestMeRequiresValidSessionAndReturnsProfile(t *testing.T) {
	sender := &testSender{}; service, err := NewMemoryService(sender); if err != nil { t.Fatal(err) }
	challengeID, err := service.RequestCode("+31612345678"); if err != nil { t.Fatal(err) }
	login, err := service.VerifyCode(challengeID, sender.code); if err != nil { t.Fatal(err) }
	handler := NewHandler(service)

	unauthorized := httptest.NewRecorder()
	handler.ServeHTTP(unauthorized, httptest.NewRequest(http.MethodGet, "/v1/me", nil))
	if unauthorized.Code != http.StatusUnauthorized { t.Fatalf("unauthorized status=%d", unauthorized.Code) }

	request := httptest.NewRequest(http.MethodGet, "/v1/me", nil)
	request.Header.Set("Authorization", "Bearer "+login.Session)
	response := httptest.NewRecorder(); handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK { t.Fatalf("me status=%d body=%s", response.Code, response.Body.String()) }
	var profile Profile
	if err := json.Unmarshal(response.Body.Bytes(), &profile); err != nil { t.Fatal(err) }
	if profile.AccountID != login.AccountID || profile.Phone != "+31612345678" { t.Fatalf("unexpected profile: %+v", profile) }
}

type durableFakeStore struct {
	fakeAccountStore
	tokenHash string
	accountID string
	expires time.Time
	revoked bool
}
func (s *durableFakeStore) CreateSession(_ context.Context, hash, accountID string, expires time.Time) error {
	s.tokenHash, s.accountID, s.expires = hash, accountID, expires; return nil
}
func (s *durableFakeStore) GetSessionAccount(_ context.Context, hash string) (string, error) {
	if hash != s.tokenHash || s.revoked || time.Now().After(s.expires) { return "", context.DeadlineExceeded }
	return s.accountID, nil
}
func (s *durableFakeStore) DeleteSession(_ context.Context, hash string) error {
	if hash != s.tokenHash { return context.DeadlineExceeded }
	s.revoked = true
	return nil
}
func (s *durableFakeStore) GetProfile(_ context.Context, id string) (Profile, error) {
	return Profile{AccountID:id, Phone:"+31612345678", KorGramID:"KGTEST"}, nil
}

func TestPersistentServiceStoresOnlySessionHashAndLoadsProfile(t *testing.T) {
	sender := &testSender{}
	store := &durableFakeStore{fakeAccountStore: fakeAccountStore{id:"account-123", isNew:true}}
	service, err := NewPersistentService(sender, store); if err != nil { t.Fatal(err) }
	challengeID, err := service.RequestCode("+31612345678"); if err != nil { t.Fatal(err) }
	login, err := service.VerifyCode(challengeID, sender.code); if err != nil { t.Fatal(err) }
	if store.tokenHash == "" || store.tokenHash == login.Session { t.Fatal("expected only a one-way session token hash to be persisted") }
	id, err := service.Authenticate(context.Background(), login.Session)
	if err != nil || id != login.AccountID { t.Fatalf("authenticate id=%q err=%v", id, err) }
	profile, err := service.GetProfile(context.Background(), id)
	if err != nil || profile.KorGramID != "KGTEST" { t.Fatalf("profile=%+v err=%v", profile, err) }
}

func TestLogoutRevokesMemorySessionAndEndpoint(t *testing.T) {
	sender := &testSender{}
	service, err := NewMemoryService(sender)
	if err != nil { t.Fatal(err) }
	challengeID, err := service.RequestCode("+31612345678")
	if err != nil { t.Fatal(err) }
	login, err := service.VerifyCode(challengeID, sender.code)
	if err != nil { t.Fatal(err) }

	handler := NewHandler(service)
	request := httptest.NewRequest(http.MethodPost, "/v1/auth/logout", nil)
	request.Header.Set("Authorization", "Bearer "+login.Session)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusNoContent { t.Fatalf("logout status=%d body=%s", response.Code, response.Body.String()) }
	if _, err := service.Authenticate(context.Background(), login.Session); err == nil {
		t.Fatal("session must be rejected after logout")
	}
}

func TestLogoutRevokesPersistentSession(t *testing.T) {
	sender := &testSender{}
	store := &durableFakeStore{fakeAccountStore: fakeAccountStore{id:"account-123", isNew:true}}
	service, err := NewPersistentService(sender, store)
	if err != nil { t.Fatal(err) }
	challengeID, err := service.RequestCode("+31612345678")
	if err != nil { t.Fatal(err) }
	login, err := service.VerifyCode(challengeID, sender.code)
	if err != nil { t.Fatal(err) }
	if err := service.Logout(context.Background(), login.Session); err != nil { t.Fatal(err) }
	if _, err := service.Authenticate(context.Background(), login.Session); err == nil {
		t.Fatal("persistent session must be rejected after logout")
	}
}

func TestTelegramLoginBindsNumericIdentityAndConsumesCode(t *testing.T) {
	service, err := NewMemoryService(nil)
	if err != nil { t.Fatal(err) }
	attemptID, startToken, err := service.BeginTelegramLogin()
	if err != nil { t.Fatal(err) }
	code, err := service.ConfirmTelegramStart(startToken, "987654321")
	if err != nil { t.Fatal(err) }
	login, err := service.VerifyTelegramCode(attemptID, code)
	if err != nil { t.Fatal(err) }
	if login.AccountID == "" || login.Session == "" || !login.IsNew { t.Fatalf("unexpected Telegram login: %+v", login) }
	replay, err := service.VerifyTelegramCode(attemptID, code)
	if err == nil || replay.Session != "" { t.Fatal("Telegram code must be single-use") }
}

func TestTelegramLoginRejectsInvalidStartAndLimitsCodeAttempts(t *testing.T) {
	service, err := NewMemoryService(nil)
	if err != nil { t.Fatal(err) }
	attemptID, startToken, err := service.BeginTelegramLogin()
	if err != nil { t.Fatal(err) }
	if _, err := service.ConfirmTelegramStart("wrong-token", "123"); err == nil { t.Fatal("invalid start token must be rejected") }
	if _, err := service.ConfirmTelegramStart(startToken, "123"); err != nil { t.Fatal(err) }
	for i := 0; i < maxAttempts; i++ {
		if _, err := service.VerifyTelegramCode(attemptID, "x"); err == nil { t.Fatal("wrong code must be rejected") }
	}
	if _, err := service.VerifyTelegramCode(attemptID, "000000"); err == nil { t.Fatal("attempt limit must invalidate challenge") }
}

func TestTelegramHTTPRequestAndVerify(t *testing.T) {
	service, err := NewMemoryService(nil)
	if err != nil { t.Fatal(err) }
	handler := NewHandler(service, "korgram_auth_bot")
	request := httptest.NewRecorder()
	handler.ServeHTTP(request, httptest.NewRequest(http.MethodPost, "/v1/auth/telegram/request", strings.NewReader(`{}`)))
	if request.Code != http.StatusAccepted { t.Fatalf("request status=%d body=%s", request.Code, request.Body.String()) }
	var issued struct { AttemptID string `json:"attempt_id"`; BotURL string `json:"bot_url"` }
	if err := json.Unmarshal(request.Body.Bytes(), &issued); err != nil { t.Fatal(err) }
	if issued.AttemptID == "" || !strings.HasPrefix(issued.BotURL, "https://t.me/korgram_auth_bot?start=") { t.Fatalf("unexpected login response: %+v", issued) }
}

type persistentTelegramFake struct {
	durableFakeStore
	challenges map[string]TelegramChallenge
	startTokens map[string]string
	identities map[string]string
}

func newPersistentTelegramFake() *persistentTelegramFake {
	return &persistentTelegramFake{
		challenges: map[string]TelegramChallenge{},
		startTokens: map[string]string{},
		identities: map[string]string{},
	}
}
func (s *persistentTelegramFake) CreateTelegramChallenge(_ context.Context, id string, tokenHash []byte, expiry time.Time) error {
	s.challenges[id] = TelegramChallenge{AttemptID:id, CodeMAC:nil, ExpiresAt:expiry}
	s.startTokens[string(tokenHash)] = id
	return nil
}
func (s *persistentTelegramFake) ConfirmTelegramChallenge(_ context.Context, tokenHash []byte, telegramID string, codeMAC []byte) error {
	id := s.startTokens[string(tokenHash)]
	ch, ok := s.challenges[id]
	if !ok || ch.Confirmed || time.Now().After(ch.ExpiresAt) { return context.DeadlineExceeded }
	ch.TelegramID, ch.CodeMAC, ch.Confirmed = telegramID, append([]byte(nil), codeMAC...), true
	s.challenges[id] = ch
	return nil
}
func (s *persistentTelegramFake) GetTelegramChallenge(_ context.Context, id string) (TelegramChallenge, error) {
	ch, ok := s.challenges[id]
	if !ok { return TelegramChallenge{}, context.DeadlineExceeded }
	ch.CodeMAC = append([]byte(nil), ch.CodeMAC...)
	return ch, nil
}
func (s *persistentTelegramFake) IncrementTelegramAttempts(_ context.Context, id string) error {
	ch, ok := s.challenges[id]
	if !ok { return context.DeadlineExceeded }
	ch.Attempts++
	s.challenges[id] = ch
	return nil
}
func (s *persistentTelegramFake) ConsumeTelegramChallenge(_ context.Context, id string, codeMAC []byte) (string, error) {
	ch, ok := s.challenges[id]
	if !ok || !ch.Confirmed || ch.Attempts >= maxAttempts || !time.Now().Before(ch.ExpiresAt) || !hmac.Equal(ch.CodeMAC, codeMAC) {
		return "", context.DeadlineExceeded
	}
	delete(s.challenges, id)
	return ch.TelegramID, nil
}
func (s *persistentTelegramFake) CreateOrGetTelegramAccount(_ context.Context, telegramID string) (string, bool, error) {
	if id, ok := s.identities[telegramID]; ok { return id, false, nil }
	id := "telegram-account-" + telegramID
	s.identities[telegramID] = id
	return id, true, nil
}

func TestTelegramChallengeSurvivesServiceRestartWithStableKey(t *testing.T) {
	store := newPersistentTelegramFake()
	key := []byte("a-stable-test-key-with-at-least-32-bytes")
	first, err := NewPersistentServiceWithKey(nil, store, key)
	if err != nil { t.Fatal(err) }
	attemptID, startToken, err := first.BeginTelegramLogin()
	if err != nil { t.Fatal(err) }
	code, err := first.ConfirmTelegramStart(startToken, "987654321")
	if err != nil { t.Fatal(err) }

	// A new service instance simulates an API process restart. The challenge and
	// HMAC key are durable/shared, so verification should still succeed.
	second, err := NewPersistentServiceWithKey(nil, store, key)
	if err != nil { t.Fatal(err) }
	login, err := second.VerifyTelegramCode(attemptID, code)
	if err != nil { t.Fatalf("verify after restart: %v", err) }
	if login.AccountID == "" || login.Session == "" { t.Fatalf("unexpected login: %+v", login) }
	if _, err := second.VerifyTelegramCode(attemptID, code); err == nil { t.Fatal("persisted challenge must be single-use") }
}

func TestPersistentServiceRequiresStrongTelegramHMACKey(t *testing.T) {
	if _, err := NewPersistentServiceWithKey(nil, newPersistentTelegramFake(), []byte("short")); err == nil {
		t.Fatal("expected short HMAC key to be rejected")
	}
}
