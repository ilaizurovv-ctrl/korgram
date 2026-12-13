package messenger

import (
    "context"
    "net/http"
    "net/http/httptest"
    "strings"
    "testing"
    "time"
)
type fakeAuth struct{}
func (fakeAuth) Authenticate(_ context.Context, token string) (string,error) { if token!="valid-session" { return "",context.Canceled }; return "account-1",nil }
type fakeStore struct { sent Message; createdPeer string }
func (s *fakeStore) CreateDirectChat(_ context.Context, account, peer string) (Chat,error) { s.createdPeer=peer; return Chat{ID:"chat-1",PeerAccountID:peer},nil }
func (s *fakeStore) ListChats(context.Context,string) ([]Chat,error) { return []Chat{},nil }
func (s *fakeStore) ListMessages(context.Context,string,string,int64,int) ([]Message,error) { return []Message{{ID:1,Body:"hello"}},nil }
func (s *fakeStore) SendMessage(_ context.Context,account,chat,clientID,body string) (Message,error) { s.sent=Message{ID:1,ChatID:chat,SenderAccountID:account,ClientMessageID:clientID,Body:body,CreatedAt:time.Now()}; return s.sent,nil }
func TestDirectChatRequiresAuthentication(t *testing.T) {
    h:=NewHandler(fakeAuth{},&fakeStore{}); r:=httptest.NewRequest(http.MethodGet,"/v1/chats",nil); w:=httptest.NewRecorder(); h.ServeHTTP(w,r)
    if w.Code!=http.StatusUnauthorized { t.Fatalf("status=%d",w.Code) }
}
func TestCreateDirectChatAndSendMessage(t *testing.T) {
    store:=&fakeStore{}; h:=NewHandler(fakeAuth{},store)
    create:=httptest.NewRequest(http.MethodPost,"/v1/chats/direct",strings.NewReader(`{"peer_account_id":"account-2"}`)); create.Header.Set("Authorization","Bearer valid-session")
    created:=httptest.NewRecorder(); h.ServeHTTP(created,create)
    if created.Code!=http.StatusOK || store.createdPeer!="account-2" { t.Fatalf("status=%d body=%s",created.Code,created.Body.String()) }
    send:=httptest.NewRequest(http.MethodPost,"/v1/chats/chat-1/messages",strings.NewReader(`{"client_message_id":"00000000-0000-4000-8000-000000000001","body":"hello"}`)); send.Header.Set("Authorization","Bearer valid-session")
    sent:=httptest.NewRecorder(); h.ServeHTTP(sent,send)
    if sent.Code!=http.StatusCreated || store.sent.Body!="hello" { t.Fatalf("status=%d body=%s",sent.Code,sent.Body.String()) }
}
func TestMessageLimitValidation(t *testing.T) {
    h:=NewHandler(fakeAuth{},&fakeStore{}); r:=httptest.NewRequest(http.MethodGet,"/v1/chats/chat-1/messages?limit=101",nil); r.Header.Set("Authorization","Bearer valid-session")
    w:=httptest.NewRecorder(); h.ServeHTTP(w,r); if w.Code!=http.StatusBadRequest { t.Fatalf("status=%d",w.Code) }
}
