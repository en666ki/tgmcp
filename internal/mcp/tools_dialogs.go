package mcp

import (
	"context"

	"github.com/kchernyshov/mcptg/internal/telegram"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func registerDialogTools(s *server.MCPServer, tg telegram.TelegramAPI) {
	s.AddTool(
		mcp.NewTool("list_dialogs",
			mcp.WithDescription("List Telegram dialogs (chats, channels, groups). Returns id, type, title, unread_count, last_message."),
			mcp.WithNumber("limit",
				mcp.Description("Maximum number of dialogs to return (default 50, max 100)"),
			),
			mcp.WithBoolean("unread_only",
				mcp.Description("Only return dialogs with unread messages"),
			),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			limit := int(req.GetFloat("limit", 50))
			if limit <= 0 || limit > 100 {
				limit = 50
			}
			unreadOnly := req.GetBool("unread_only", false)

			dialogs, err := tg.ListDialogs(ctx, limit, unreadOnly)
			if err != nil {
				return errResult("failed to list dialogs: %v", err)
			}
			return jsonResult(dialogs)
		},
	)
}
