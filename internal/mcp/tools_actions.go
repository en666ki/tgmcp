package mcp

import (
	"context"
	"fmt"

	"github.com/kchernyshov/mcptg/internal/telegram"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func registerActionTools(s *server.MCPServer, tg telegram.TelegramAPI) {
	// mark_as_read
	s.AddTool(
		mcp.NewTool("mark_as_read",
			mcp.WithDescription("Mark all messages in a chat as read."),
			mcp.WithNumber("chat_id",
				mcp.Required(),
				mcp.Description("Chat/channel/user ID"),
			),
			mcp.WithString("chat_type",
				mcp.Description("Type of chat: user, chat, channel, supergroup"),
				mcp.Enum("user", "chat", "channel", "supergroup"),
			),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			chatID := int64(req.GetFloat("chat_id", 0))
			if chatID == 0 {
				return errResult("chat_id is required")
			}
			chatType := req.GetString("chat_type", "")

			if err := tg.MarkAsRead(ctx, chatID, chatType); err != nil {
				return errResult("failed to mark as read: %v", err)
			}
			return mcp.NewToolResultText(fmt.Sprintf("Chat %d marked as read", chatID)), nil
		},
	)

	// get_unread_messages
	s.AddTool(
		mcp.NewTool("get_unread_messages",
			mcp.WithDescription("Get unread messages across all chats or from a specific chat. Returns dialogs with their unread messages."),
			mcp.WithNumber("chat_id",
				mcp.Description("Specific chat ID. Omit to get unread from all chats."),
			),
			mcp.WithString("chat_type",
				mcp.Description("Type of chat: user, chat, channel, supergroup"),
				mcp.Enum("user", "chat", "channel", "supergroup"),
			),
			mcp.WithNumber("limit",
				mcp.Description("Max dialogs to check (default 20, max 50)"),
			),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			chatID := int64(req.GetFloat("chat_id", 0))
			chatType := req.GetString("chat_type", "")
			limit := int(req.GetFloat("limit", 20))
			if limit <= 0 || limit > 50 {
				limit = 20
			}

			if chatID != 0 {
				// Specific chat: get its unread messages
				msgs, err := tg.GetMessages(ctx, chatID, chatType, limit, 0)
				if err != nil {
					return errResult("failed to get messages: %v", err)
				}
				return jsonResult(msgs)
			}

			// All chats: list dialogs with unread, then fetch messages
			dialogs, err := tg.ListDialogs(ctx, limit, true)
			if err != nil {
				return errResult("failed to list dialogs: %v", err)
			}

			type unreadChat struct {
				telegram.DialogInfo
				Messages []telegram.MessageInfo `json:"messages"`
			}

			var results []unreadChat
			for _, d := range dialogs {
				msgLimit := d.UnreadCount
				if msgLimit > 20 {
					msgLimit = 20
				}
				if msgLimit == 0 {
					msgLimit = 5
				}
				msgs, err := tg.GetMessages(ctx, d.ID, d.Type, msgLimit, 0)
				if err != nil {
					continue
				}
				results = append(results, unreadChat{
					DialogInfo: d,
					Messages:   msgs,
				})
			}
			return jsonResult(results)
		},
	)
}
