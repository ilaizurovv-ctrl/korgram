package auth

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

type testSender struct{ code string }

func (s *testSender) SendCode(_, code string) error {
	s.code = code
	return nil
}

func TestPhoneCodeCreatesAccountAndCannotBeReused(t *testing.T) {
	sender := &testSender{}
	service, err := NewMemoryService(sender)
	if err != nil {
		t.Fatal(err)
	}
	handler := NewHandler(service)

	request := httptest.NewRequest(http.MethodPost, "/v1/auth/phone/request", stringsReader(`{"phone":"+31612345678"}`))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusAccepted {
		t.Fatalf("request status = %d, want %d", response.Code, http.StatusAccepted)
	}
	var requested struct {
		ChallengeID string `json:"challenge_id"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &requested); err != nil {
		t.Fatal(err)
	}
	if requested.ChallengeID == "" || sender.code == "" {
		t.Fatal("expected challenge ID and development delivery code")
	}

	verifyBody := `{"challenge_id":"` + requested.ChallengeID + `","code":"` + sender.code + `"}`
	verify := httptest.NewRequest(http.MethodPost, "/v1/auth/phone/verify", stringsReader(verifyBody))
	verifyResponse := httptest.NewRecorder()
	handler.ServeHTTP(verifyResponse, verify)
	if verifyResponse.Code != http.StatusOK {
		t.Fatalf("verify status = %d, want %d: %s", verifyResponse.Code, http.StatusOK, verifyResponse.Body.String())
	}
	var result struct {
		AccountID string `json:"account_id"`
		Session   string `json:"session_token"`
		IsNew     bool   `json:"is_new_account"`
	}
	if err := json.Unmarshal(verifyResponse.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.AccountID == "" || result.Session == "" || !result.IsNew {
		t.Fatalf("unexpected first verification result: %+v", result)
	}

	replay := httptest.NewRequest(http.MethodPost, "/v1/auth/phone/verify", stringsReader(verifyBody))
	replayResponse := httptest.NewRecorder()
	handler.ServeHTTP(replayResponse, replay)
	if replayResponse.Code != http.StatusUnauthorized {
		t.Fatalf("replay status = %d, want %d", replayResponse.Code, http.StatusUnauthorized)
	}
}

func TestRequestRejectsNonE164Phone(t *testing.T) {
	sender := &testSender{}
	service, err := NewMemoryService(sender)
	if err != nil {
		t.Fatal(err)
	}
	_, err = service.RequestCode("0612345678")
	if err == nil {
		t.Fatal("expected invalid phone number to be rejected")
	}
	if sender.code != "" {
		t.Fatal("sender must not be called for invalid phone")
	}
}

type stringReader string

func (s stringReader) Read(p []byte) (int, error) {
	if len(s) == 0 {
		return 0, io.EOF
	}
	n := copy(p, string(s))
	s = s[n:]
	return n, nil
}
