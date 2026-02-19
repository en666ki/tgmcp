package mcp

import (
	"context"

	"github.com/kchernyshov/mcptg/internal/telegram"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func registerUserTools(s *server.MCPServer, tg telegram.TelegramAPI) {
	// resolve_username
	s.AddTool(
		mcp.NewTool("resolve_username",
			mcp.WithDescription("Resolve a Telegram @username to user info (id, first_name, last_name, username, phone, bot)."),
			mcp.WithString("username",
				mcp.Required(),
				mcp.Description("Username to resolve (without @ prefix)"),
			),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			username := req.GetString("username", "")
			if username == "" {
				return errResult("username is required")
			}

			user, err := tg.ResolveUsername(ctx, username)
			if err != nil {
				return errResult("failed to resolve username: %v", err)
			}
			return jsonResult(user)
		},
	)

	// get_user_info
	s.AddTool(
		mcp.NewTool("get_user_info",
			mcp.WithDescription("Get information about a Telegram user by their ID."),
			mcp.WithNumber("user_id",
				mcp.Required(),
				mcp.Description("Telegram user ID"),
			),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			userID := int64(req.GetFloat("user_id", 0))
			if userID == 0 {
				return errResult("user_id is required")
			}

			user, err := tg.GetUserInfo(ctx, userID)
			if err != nil {
				return errResult("failed to get user info: %v", err)
			}
			return jsonResult(user)
		},
	)
}
