package mcp

import (
	"encoding/json"
	"fmt"

	"github.com/kchernyshov/mcptg/internal/telegram"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// NewServer creates an MCP server with all Telegram tools registered.
func NewServer(tg telegram.TelegramAPI) *server.MCPServer {
	s := server.NewMCPServer(
		"mcptg",
		"0.1.0",
		server.WithToolCapabilities(true),
		server.WithResourceCapabilities(true, false),
	)

	registerDialogTools(s, tg)
	registerMessageTools(s, tg)
	registerActionTools(s, tg)
	registerUserTools(s, tg)
	registerResources(s, tg)

	return s
}

// jsonResult marshals v to JSON and returns a text tool result.
func jsonResult(v any) (*mcp.CallToolResult, error) {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("marshal result: %w", err)
	}
	return mcp.NewToolResultText(string(data)), nil
}

// errResult returns an MCP error result.
func errResult(format string, args ...any) (*mcp.CallToolResult, error) {
	return mcp.NewToolResultError(fmt.Sprintf(format, args...)), nil
}
