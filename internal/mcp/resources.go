package mcp

import (
	"context"
	"encoding/json"

	"github.com/kchernyshov/mcptg/internal/telegram"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func registerResources(s *server.MCPServer, tg telegram.TelegramAPI) {
	s.AddResource(
		mcp.NewResource(
			"telegram://me",
			"Current User Profile",
			mcp.WithResourceDescription("Information about the currently authenticated Telegram user"),
			mcp.WithMIMEType("application/json"),
		),
		func(ctx context.Context, req mcp.ReadResourceRequest) ([]mcp.ResourceContents, error) {
			user, err := tg.GetSelf(ctx)
			if err != nil {
				return nil, err
			}

			data, err := json.MarshalIndent(user, "", "  ")
			if err != nil {
				return nil, err
			}

			return []mcp.ResourceContents{
				mcp.TextResourceContents{
					URI:      "telegram://me",
					MIMEType: "application/json",
					Text:     string(data),
				},
			}, nil
		},
	)
}
