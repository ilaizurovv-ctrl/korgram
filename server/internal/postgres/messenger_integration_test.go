package postgres

import (
    "context"
    "testing"
    "os"
    "time"
)

func TestDirectChatPersistenceAndMembership(t *testing.T) {
    dsn := getenv("DATABASE_URL")
    if dsn == "" { t.Skip("DATABASE_URL is not set; PostgreSQL integration test skipped") }
    ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
    defer cancel()
    store, err := Open(ctx, dsn)
    if err != nil { t.Fatalf("open store: %v", err) }
    defer store.Close()

    firstID, _, err := store.CreateOrGetTelegramAccount(ctx, "korgram-integration-user-a")
    if err != nil { t.Fatalf("create first account: %v", err) }
    secondID, _, err := store.CreateOrGetTelegramAccount(ctx, "korgram-integration-user-b")
    if err != nil { t.Fatalf("create second account: %v", err) }
    outsiderID, _, err := store.CreateOrGetTelegramAccount(ctx, "korgram-integration-user-outsider")
    if err != nil { t.Fatalf("create outsider account: %v", err) }

    chat, err := store.CreateDirectChat(ctx, firstID, secondID)
    if err != nil { t.Fatalf("create direct chat: %v", err) }
    repeated, err := store.CreateDirectChat(ctx, secondID, firstID)
    if err != nil { t.Fatalf("open existing direct chat: %v", err) }
    if repeated.ID != chat.ID { t.Fatalf("direct chat duplicated: %s != %s", repeated.ID, chat.ID) }

    clientID := "00000000-0000-4000-8000-000000000001"
    sent, err := store.SendMessage(ctx, firstID, chat.ID, clientID, "hello KorGram")
    if err != nil { t.Fatalf("send message: %v", err) }
    retried, err := store.SendMessage(ctx, firstID, chat.ID, clientID, "different retry payload")
    if err != nil { t.Fatalf("retry message: %v", err) }
    if retried.ID != sent.ID || retried.Body != "hello KorGram" { t.Fatalf("retry created a duplicate or changed content: %+v", retried) }

    history, err := store.ListMessages(ctx, secondID, chat.ID, 0, 50)
    if err != nil { t.Fatalf("list messages for participant: %v", err) }
    if len(history) != 1 || history[0].Body != "hello KorGram" { t.Fatalf("unexpected history: %+v", history) }

    chats, err := store.ListChats(ctx, secondID)
    if err != nil { t.Fatalf("list chats: %v", err) }
    if len(chats) != 3 { t.Fatalf("expected direct chat, private KorGram chat, and automatic community chat, got: %+v", chats) }
    var foundDirect, foundCommunity, foundKorGram bool
    var welcomeChatID string
    for _, item := range chats {
        if item.ID == chat.ID && item.Type == "direct" && item.UnreadCount == 1 { foundDirect = true }
        if item.Type == "group" && item.Title == "chat" { foundCommunity = true }
        if item.Type == "direct" && item.PeerKorGramID == "KORGRAM" { foundKorGram = true; welcomeChatID = item.ID }
    }
    if !foundDirect || !foundCommunity || !foundKorGram { t.Fatalf("missing expected direct/community/KorGram chat: %+v", chats) }
    welcome, err := store.ListMessages(ctx, secondID, welcomeChatID, 0, 50)
    if err != nil { t.Fatalf("load private KorGram welcome message: %v", err) }
    if len(welcome) != 1 || welcome[0].SenderAccountID == secondID || welcome[0].Body != "Добро пожаловать в KorGram! Ваш аккаунт создан. Мы автоматически добавили вас в общий чат chat — там можно общаться с другими пользователями." {
        t.Fatalf("expected one private welcome message from KorGram: %+v", welcome)
    }
    if _, _, err := store.CreateOrGetTelegramAccount(ctx, "korgram-integration-user-b"); err != nil {
        t.Fatalf("repeat login for existing account: %v", err)
    }
    welcomeAgain, err := store.ListMessages(ctx, secondID, welcomeChatID, 0, 50)
    if err != nil { t.Fatalf("reload welcome history: %v", err) }
    if len(welcomeAgain) != 1 { t.Fatalf("repeat login must not duplicate welcome message: %+v", welcomeAgain) }

    if _, err := store.ListMessages(ctx, outsiderID, chat.ID, 0, 50); err == nil {
        t.Fatal("non-participant must not read conversation history")
    }
    if _, err := store.SendMessage(ctx, outsiderID, chat.ID, "00000000-0000-4000-8000-000000000002", "intrusion"); err == nil {
        t.Fatal("non-participant must not send a message")
    }
}

func getenv(key string) string { return os.Getenv(key) }
