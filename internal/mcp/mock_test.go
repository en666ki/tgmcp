package mcp

import (
	"context"
	"fmt"

	"github.com/en666ki/tgmcp/internal/telegram"
)

// mockAPI implements telegram.TelegramAPI for testing.
type mockAPI struct {
	dialogs  []telegram.DialogInfo
	messages map[int64][]telegram.MessageInfo
	users    map[int64]*telegram.UserInfo
	self     *telegram.UserInfo

	// Track calls for verification.
	sendCalls    []sendCall
	editCalls    []editCall
	deleteCalls  []deleteCall
	forwardCalls []forwardCall
	readCalls    []int64

	// Configurable errors.
	errListDialogs    error
	errGetMessages    error
	errSendMessage    error
	errEditMessage    error
	errDeleteMessages error
	errForward        error
	errSearch         error
	errMarkAsRead     error
	errResolve        error
	errGetUser        error
	errGetSelf        error
}

type sendCall struct {
	PeerID   int64
	PeerType string
	Text     string
	ReplyTo  int
}

type editCall struct {
	PeerID   int64
	PeerType string
	MsgID    int
	NewText  string
}

type deleteCall struct {
	PeerID   int64
	PeerType string
	MsgIDs   []int
}

type forwardCall struct {
	FromID   int64
	FromType string
	ToID     int64
	ToType   string
	MsgIDs   []int
}

func newMockAPI() *mockAPI {
	return &mockAPI{
		messages: make(map[int64][]telegram.MessageInfo),
		users:    make(map[int64]*telegram.UserInfo),
		self: &telegram.UserInfo{
			ID:        99,
			FirstName: "Test",
			LastName:  "User",
			Username:  "testuser",
		},
	}
}

func (m *mockAPI) ListDialogs(_ context.Context, limit int, unreadOnly bool) ([]telegram.DialogInfo, error) {
	if m.errListDialogs != nil {
		return nil, m.errListDialogs
	}
	result := m.dialogs
	if unreadOnly {
		var filtered []telegram.DialogInfo
		for _, d := range result {
			if d.Unread > 0 {
				filtered = append(filtered, d)
			}
		}
		result = filtered
	}
	if limit > 0 && len(result) > limit {
		result = result[:limit]
	}
	return result, nil
}

func (m *mockAPI) GetMessages(_ context.Context, peerID int64, _ string, limit int, _ int) ([]telegram.MessageInfo, error) {
	if m.errGetMessages != nil {
		return nil, m.errGetMessages
	}
	msgs := m.messages[peerID]
	if limit > 0 && len(msgs) > limit {
		msgs = msgs[:limit]
	}
	return msgs, nil
}

func (m *mockAPI) SendMessage(_ context.Context, peerID int64, peerType string, text string, replyTo int) (*telegram.MessageInfo, error) {
	if m.errSendMessage != nil {
		return nil, m.errSendMessage
	}
	m.sendCalls = append(m.sendCalls, sendCall{peerID, peerType, text, replyTo})
	return &telegram.MessageInfo{ID: 1000, Time: "14.11 22:13", Text: text}, nil
}

func (m *mockAPI) EditMessage(_ context.Context, peerID int64, peerType string, msgID int, newText string) error {
	if m.errEditMessage != nil {
		return m.errEditMessage
	}
	m.editCalls = append(m.editCalls, editCall{peerID, peerType, msgID, newText})
	return nil
}

func (m *mockAPI) DeleteMessages(_ context.Context, peerID int64, peerType string, msgIDs []int) error {
	if m.errDeleteMessages != nil {
		return m.errDeleteMessages
	}
	m.deleteCalls = append(m.deleteCalls, deleteCall{peerID, peerType, msgIDs})
	return nil
}

func (m *mockAPI) ForwardMessages(_ context.Context, fromID int64, fromType string, toID int64, toType string, msgIDs []int) error {
	if m.errForward != nil {
		return m.errForward
	}
	m.forwardCalls = append(m.forwardCalls, forwardCall{fromID, fromType, toID, toType, msgIDs})
	return nil
}

func (m *mockAPI) SearchMessages(_ context.Context, peerID int64, _ string, query string, limit int) ([]telegram.MessageInfo, error) {
	if m.errSearch != nil {
		return nil, m.errSearch
	}
	// Return messages matching query from the specified peer (or all if peerID==0)
	var results []telegram.MessageInfo
	for id, msgs := range m.messages {
		if peerID != 0 && id != peerID {
			continue
		}
		for _, msg := range msgs {
			if contains(msg.Text, query) {
				results = append(results, msg)
			}
		}
	}
	if limit > 0 && len(results) > limit {
		results = results[:limit]
	}
	return results, nil
}

func (m *mockAPI) MarkAsRead(_ context.Context, peerID int64, _ string) error {
	if m.errMarkAsRead != nil {
		return m.errMarkAsRead
	}
	m.readCalls = append(m.readCalls, peerID)
	return nil
}

func (m *mockAPI) ResolveUsername(_ context.Context, username string) (*telegram.UserInfo, error) {
	if m.errResolve != nil {
		return nil, m.errResolve
	}
	for _, u := range m.users {
		if u.Username == username {
			return u, nil
		}
	}
	return nil, fmt.Errorf("user @%s not found", username)
}

func (m *mockAPI) GetUserInfo(_ context.Context, userID int64) (*telegram.UserInfo, error) {
	if m.errGetUser != nil {
		return nil, m.errGetUser
	}
	if u, ok := m.users[userID]; ok {
		return u, nil
	}
	return nil, fmt.Errorf("user %d not found", userID)
}

func (m *mockAPI) GetSelf(_ context.Context) (*telegram.UserInfo, error) {
	if m.errGetSelf != nil {
		return nil, m.errGetSelf
	}
	return m.self, nil
}

func (m *mockAPI) ChatSummary(_ context.Context, peerID int64, _ string, limit int) (string, error) {
	msgs := m.messages[peerID]
	if limit > 0 && len(msgs) > limit {
		msgs = msgs[:limit]
	}
	var result string
	for _, msg := range msgs {
		result += fmt.Sprintf("[%s] %s (#%d): %s\n", msg.Time, msg.From, msg.ID, msg.Text)
	}
	return result, nil
}

func contains(s, substr string) bool {
	return len(substr) == 0 || len(s) >= len(substr) && searchString(s, substr)
}

func searchString(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
