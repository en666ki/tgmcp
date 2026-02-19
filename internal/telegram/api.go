package telegram

import "context"

// TelegramAPI defines the interface that MCP tools depend on.
// Concrete implementation is *Client; mock implementation is used in tests.
type TelegramAPI interface {
	ListDialogs(ctx context.Context, limit int, unreadOnly bool) ([]DialogInfo, error)
	GetMessages(ctx context.Context, peerID int64, peerType string, limit int, offsetID int) ([]MessageInfo, error)
	SendMessage(ctx context.Context, peerID int64, peerType string, text string, replyTo int) (*MessageInfo, error)
	EditMessage(ctx context.Context, peerID int64, peerType string, msgID int, newText string) error
	DeleteMessages(ctx context.Context, peerID int64, peerType string, msgIDs []int) error
	ForwardMessages(ctx context.Context, fromPeerID int64, fromPeerType string, toPeerID int64, toPeerType string, msgIDs []int) error
	SearchMessages(ctx context.Context, peerID int64, peerType string, query string, limit int) ([]MessageInfo, error)
	MarkAsRead(ctx context.Context, peerID int64, peerType string) error
	ResolveUsername(ctx context.Context, username string) (*UserInfo, error)
	GetUserInfo(ctx context.Context, userID int64) (*UserInfo, error)
	GetSelf(ctx context.Context) (*UserInfo, error)
	ChatSummary(ctx context.Context, peerID int64, peerType string, limit int) (string, error)
}

// Compile-time check that *Client implements TelegramAPI.
var _ TelegramAPI = (*Client)(nil)
