package postgres

import (
    "context"
    "fmt"

    "github.com/ilaizurovv-ctrl/korgram/server/internal/messenger"
)

func (s *Store) CreateDirectChat(ctx context.Context, accountID, peerAccountID string) (messenger.Chat, error) {
    tx, err := s.pool.Begin(ctx); if err != nil { return messenger.Chat{}, err }; defer tx.Rollback(ctx)
    var chatID string
    err = tx.QueryRow(ctx, `
        INSERT INTO conversations (conversation_type, direct_key, created_by)
        VALUES ('direct', LEAST($1::uuid, $2::uuid)::text || ':' || GREATEST($1::uuid, $2::uuid)::text, $1::uuid)
        ON CONFLICT (direct_key) DO UPDATE SET direct_key = EXCLUDED.direct_key
        RETURNING id::text
    `, accountID, peerAccountID).Scan(&chatID)
    if err != nil { return messenger.Chat{}, fmt.Errorf("create conversation: %w", err) }
    for _, id := range []string{accountID, peerAccountID} {
        if _, err := tx.Exec(ctx, `INSERT INTO conversation_participants (conversation_id, account_id)
            VALUES ($1::uuid, $2::uuid) ON CONFLICT DO NOTHING`, chatID, id); err != nil {
            return messenger.Chat{}, fmt.Errorf("add participant: %w", err)
        }
    }
    if err := tx.Commit(ctx); err != nil { return messenger.Chat{}, err }
    return s.getChatForAccount(ctx, accountID, chatID)
}
func (s *Store) getChatForAccount(ctx context.Context, accountID, chatID string) (messenger.Chat, error) {
    var c messenger.Chat
    err := s.pool.QueryRow(ctx, `
        SELECT c.id::text, peer.id::text, peer.display_name, peer.korgram_id,
               COALESCE(lm.body, ''), lm.created_at, COALESCE(unread.total, 0), c.created_at
        FROM conversations c
        JOIN conversation_participants mine ON mine.conversation_id=c.id AND mine.account_id=$1::uuid
        JOIN conversation_participants other ON other.conversation_id=c.id AND other.account_id<>$1::uuid
        JOIN accounts peer ON peer.id=other.account_id
        LEFT JOIN LATERAL (SELECT body, created_at FROM messages WHERE conversation_id=c.id AND deleted_at IS NULL ORDER BY id DESC LIMIT 1) lm ON TRUE
        LEFT JOIN LATERAL (SELECT count(*) AS total FROM messages m WHERE m.conversation_id=c.id AND m.sender_account_id<>$1::uuid
            AND m.id>COALESCE(mine.last_read_message_id,0) AND m.deleted_at IS NULL) unread ON TRUE
        WHERE c.id=$2::uuid
    `, accountID, chatID).Scan(&c.ID, &c.PeerAccountID, &c.PeerDisplayName, &c.PeerKorGramID,
        &c.LastMessage, &c.LastMessageAt, &c.UnreadCount, &c.CreatedAt)
    if err != nil { return messenger.Chat{}, fmt.Errorf("load chat: %w", err) }; return c, nil
}
func (s *Store) ListChats(ctx context.Context, accountID string) ([]messenger.Chat, error) {
    rows, err := s.pool.Query(ctx, `
        SELECT c.id::text, peer.id::text, peer.display_name, peer.korgram_id,
               COALESCE(lm.body, ''), lm.created_at, COALESCE(unread.total, 0), c.created_at
        FROM conversation_participants mine
        JOIN conversations c ON c.id=mine.conversation_id
        JOIN conversation_participants other ON other.conversation_id=c.id AND other.account_id<>mine.account_id
        JOIN accounts peer ON peer.id=other.account_id
        LEFT JOIN LATERAL (SELECT body, created_at FROM messages WHERE conversation_id=c.id AND deleted_at IS NULL ORDER BY id DESC LIMIT 1) lm ON TRUE
        LEFT JOIN LATERAL (SELECT count(*) AS total FROM messages m WHERE m.conversation_id=c.id AND m.sender_account_id<>mine.account_id
            AND m.id>COALESCE(mine.last_read_message_id,0) AND m.deleted_at IS NULL) unread ON TRUE
        WHERE mine.account_id=$1::uuid ORDER BY COALESCE(lm.created_at,c.created_at) DESC
    `, accountID)
    if err != nil { return nil, fmt.Errorf("list chats: %w", err) }; defer rows.Close()
    chats := make([]messenger.Chat, 0)
    for rows.Next() {
        var c messenger.Chat
        if err := rows.Scan(&c.ID, &c.PeerAccountID, &c.PeerDisplayName, &c.PeerKorGramID, &c.LastMessage,
            &c.LastMessageAt, &c.UnreadCount, &c.CreatedAt); err != nil { return nil, err }
        chats = append(chats, c)
    }
    return chats, rows.Err()
}
func (s *Store) ListMessages(ctx context.Context, accountID, chatID string, beforeID int64, limit int) ([]messenger.Message, error) {
    var member bool
    if err := s.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM conversation_participants WHERE conversation_id=$1::uuid AND account_id=$2::uuid)`, chatID, accountID).Scan(&member); err != nil { return nil, err }
    if !member { return nil, fmt.Errorf("conversation not found") }
    rows, err := s.pool.Query(ctx, `
        SELECT id, conversation_id::text, sender_account_id::text, client_message_id::text,
            CASE WHEN deleted_at IS NULL THEN body ELSE '' END, created_at, edited_at, deleted_at
        FROM messages WHERE conversation_id=$1::uuid AND ($2::bigint=0 OR id<$2) ORDER BY id DESC LIMIT $3
    `, chatID, beforeID, limit)
    if err != nil { return nil, err }; defer rows.Close()
    messages := make([]messenger.Message, 0)
    for rows.Next() {
        var m messenger.Message
        if err := rows.Scan(&m.ID, &m.ChatID, &m.SenderAccountID, &m.ClientMessageID, &m.Body, &m.CreatedAt, &m.EditedAt, &m.DeletedAt); err != nil { return nil, err }
        messages = append(messages, m)
    }
    if err := rows.Err(); err != nil { return nil, err }
    for i,j:=0,len(messages)-1; i<j; i,j=i+1,j-1 { messages[i],messages[j]=messages[j],messages[i] }
    return messages,nil
}
func (s *Store) SendMessage(ctx context.Context, accountID, chatID, clientMessageID, body string) (messenger.Message, error) {
    var m messenger.Message
    err := s.pool.QueryRow(ctx, `
        INSERT INTO messages (conversation_id, sender_account_id, client_message_id, body)
        SELECT $1::uuid,$2::uuid,$3::uuid,$4
        WHERE EXISTS(SELECT 1 FROM conversation_participants WHERE conversation_id=$1::uuid AND account_id=$2::uuid)
        ON CONFLICT(sender_account_id,client_message_id) DO UPDATE SET client_message_id=EXCLUDED.client_message_id
        RETURNING id,conversation_id::text,sender_account_id::text,client_message_id::text,body,created_at,edited_at,deleted_at
    `, chatID, accountID, clientMessageID, body).Scan(&m.ID,&m.ChatID,&m.SenderAccountID,&m.ClientMessageID,&m.Body,&m.CreatedAt,&m.EditedAt,&m.DeletedAt)
    if err != nil { return messenger.Message{}, fmt.Errorf("insert message: %w", err) }
    if m.ChatID != chatID { return messenger.Message{}, fmt.Errorf("client message ID was reused in another chat") }
    return m,nil
}
