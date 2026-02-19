package mcp

import (
	"context"
	"fmt"

	"github.com/en666ki/tgmcp/internal/telegram"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func registerMessageTools(s *server.MCPServer, tg telegram.TelegramAPI) {
	// get_messages
	s.AddTool(
		mcp.NewTool("get_messages",
			mcp.WithDescription("Get message history from a Telegram chat. Returns id, date, from_id, from_name, text, reply_to."),
			mcp.WithNumber("chat_id",
				mcp.Required(),
				mcp.Description("Chat/channel/user ID"),
			),
			mcp.WithString("chat_type",
				mcp.Description("Type of chat: user, chat, channel, supergroup. If omitted, auto-detected."),
				mcp.Enum("user", "chat", "channel", "supergroup"),
			),
			mcp.WithNumber("limit",
				mcp.Description("Maximum number of messages to return (default 20, max 100)"),
			),
			mcp.WithNumber("offset_id",
				mcp.Description("Return messages older than this message ID"),
			),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			chatID := int64(req.GetFloat("chat_id", 0))
			if chatID == 0 {
				return errResult("chat_id is required")
			}
			chatType := req.GetString("chat_type", "")
			limit := int(req.GetFloat("limit", 20))
			if limit <= 0 || limit > 100 {
				limit = 20
			}
			offsetID := int(req.GetFloat("offset_id", 0))

			msgs, err := tg.GetMessages(ctx, chatID, chatType, limit, offsetID)
			if err != nil {
				return errResult("failed to get messages: %v", err)
			}
			return jsonResult(msgs)
		},
	)

	// send_message
	s.AddTool(
		mcp.NewTool("send_message",
			mcp.WithDescription("Send a text message to a Telegram chat."),
			mcp.WithNumber("chat_id",
				mcp.Required(),
				mcp.Description("Chat/channel/user ID"),
			),
			mcp.WithString("chat_type",
				mcp.Description("Type of chat: user, chat, channel, supergroup. If omitted, auto-detected."),
				mcp.Enum("user", "chat", "channel", "supergroup"),
			),
			mcp.WithString("text",
				mcp.Required(),
				mcp.Description("Message text to send"),
			),
			mcp.WithNumber("reply_to",
				mcp.Description("Message ID to reply to"),
			),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			chatID := int64(req.GetFloat("chat_id", 0))
			if chatID == 0 {
				return errResult("chat_id is required")
			}
			chatType := req.GetString("chat_type", "")
			text := req.GetString("text", "")
			if text == "" {
				return errResult("text is required")
			}
			replyTo := int(req.GetFloat("reply_to", 0))

			msg, err := tg.SendMessage(ctx, chatID, chatType, text, replyTo)
			if err != nil {
				return errResult("failed to send message: %v", err)
			}
			return jsonResult(msg)
		},
	)

	// edit_message
	s.AddTool(
		mcp.NewTool("edit_message",
			mcp.WithDescription("Edit an existing message in a Telegram chat."),
			mcp.WithNumber("chat_id",
				mcp.Required(),
				mcp.Description("Chat/channel/user ID"),
			),
			mcp.WithString("chat_type",
				mcp.Description("Type of chat: user, chat, channel, supergroup"),
				mcp.Enum("user", "chat", "channel", "supergroup"),
			),
			mcp.WithNumber("message_id",
				mcp.Required(),
				mcp.Description("ID of the message to edit"),
			),
			mcp.WithString("text",
				mcp.Required(),
				mcp.Description("New message text"),
			),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			chatID := int64(req.GetFloat("chat_id", 0))
			chatType := req.GetString("chat_type", "")
			msgID := int(req.GetFloat("message_id", 0))
			text := req.GetString("text", "")

			if chatID == 0 || msgID == 0 || text == "" {
				return errResult("chat_id, message_id, and text are required")
			}

			if err := tg.EditMessage(ctx, chatID, chatType, msgID, text); err != nil {
				return errResult("failed to edit message: %v", err)
			}
			return mcp.NewToolResultText(fmt.Sprintf("Message %d edited successfully", msgID)), nil
		},
	)

	// delete_messages
	s.AddTool(
		mcp.NewTool("delete_messages",
			mcp.WithDescription("Delete messages from a Telegram chat. Requires confirm=true for safety."),
			mcp.WithNumber("chat_id",
				mcp.Required(),
				mcp.Description("Chat/channel/user ID"),
			),
			mcp.WithString("chat_type",
				mcp.Description("Type of chat: user, chat, channel, supergroup"),
				mcp.Enum("user", "chat", "channel", "supergroup"),
			),
			mcp.WithString("message_ids",
				mcp.Required(),
				mcp.Description("Comma-separated message IDs to delete"),
			),
			mcp.WithBoolean("confirm",
				mcp.Required(),
				mcp.Description("Must be true to confirm deletion"),
			),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			if !req.GetBool("confirm", false) {
				return errResult("confirm must be true to delete messages")
			}
			chatID := int64(req.GetFloat("chat_id", 0))
			chatType := req.GetString("chat_type", "")
			idsStr := req.GetString("message_ids", "")
			if chatID == 0 || idsStr == "" {
				return errResult("chat_id and message_ids are required")
			}

			ids, err := parseIntList(idsStr)
			if err != nil {
				return errResult("invalid message_ids: %v", err)
			}

			if err := tg.DeleteMessages(ctx, chatID, chatType, ids); err != nil {
				return errResult("failed to delete messages: %v", err)
			}
			return mcp.NewToolResultText(fmt.Sprintf("Deleted %d messages", len(ids))), nil
		},
	)

	// forward_messages
	s.AddTool(
		mcp.NewTool("forward_messages",
			mcp.WithDescription("Forward messages from one chat to another."),
			mcp.WithNumber("from_chat_id",
				mcp.Required(),
				mcp.Description("Source chat ID"),
			),
			mcp.WithString("from_chat_type",
				mcp.Description("Source chat type: user, chat, channel, supergroup"),
				mcp.Enum("user", "chat", "channel", "supergroup"),
			),
			mcp.WithNumber("to_chat_id",
				mcp.Required(),
				mcp.Description("Destination chat ID"),
			),
			mcp.WithString("to_chat_type",
				mcp.Description("Destination chat type: user, chat, channel, supergroup"),
				mcp.Enum("user", "chat", "channel", "supergroup"),
			),
			mcp.WithString("message_ids",
				mcp.Required(),
				mcp.Description("Comma-separated message IDs to forward"),
			),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			fromID := int64(req.GetFloat("from_chat_id", 0))
			fromType := req.GetString("from_chat_type", "")
			toID := int64(req.GetFloat("to_chat_id", 0))
			toType := req.GetString("to_chat_type", "")
			idsStr := req.GetString("message_ids", "")

			if fromID == 0 || toID == 0 || idsStr == "" {
				return errResult("from_chat_id, to_chat_id, and message_ids are required")
			}

			ids, err := parseIntList(idsStr)
			if err != nil {
				return errResult("invalid message_ids: %v", err)
			}

			if err := tg.ForwardMessages(ctx, fromID, fromType, toID, toType, ids); err != nil {
				return errResult("failed to forward messages: %v", err)
			}
			return mcp.NewToolResultText(fmt.Sprintf("Forwarded %d messages", len(ids))), nil
		},
	)

	// get_chat_summary
	s.AddTool(
		mcp.NewTool("get_chat_summary",
			mcp.WithDescription("Get a compact plain-text summary of recent messages in a chat. Much more token-efficient than get_messages."),
			mcp.WithNumber("chat_id",
				mcp.Required(),
				mcp.Description("Chat/channel/user ID"),
			),
			mcp.WithString("chat_type",
				mcp.Description("Type of chat: user, chat, channel, supergroup"),
				mcp.Enum("user", "chat", "channel", "supergroup"),
			),
			mcp.WithNumber("limit",
				mcp.Description("Number of messages (default 30, max 100)"),
			),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			chatID := int64(req.GetFloat("chat_id", 0))
			if chatID == 0 {
				return errResult("chat_id is required")
			}
			chatType := req.GetString("chat_type", "")
			limit := int(req.GetFloat("limit", 30))
			if limit <= 0 || limit > 100 {
				limit = 30
			}

			summary, err := tg.ChatSummary(ctx, chatID, chatType, limit)
			if err != nil {
				return errResult("failed to get chat summary: %v", err)
			}
			return mcp.NewToolResultText(summary), nil
		},
	)

	// search_messages
	s.AddTool(
		mcp.NewTool("search_messages",
			mcp.WithDescription("Search messages in a specific chat or globally across all chats."),
			mcp.WithNumber("chat_id",
				mcp.Description("Chat ID to search in. Omit for global search."),
			),
			mcp.WithString("chat_type",
				mcp.Description("Chat type: user, chat, channel, supergroup"),
				mcp.Enum("user", "chat", "channel", "supergroup"),
			),
			mcp.WithString("query",
				mcp.Required(),
				mcp.Description("Search query text"),
			),
			mcp.WithNumber("limit",
				mcp.Description("Maximum results (default 20, max 100)"),
			),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			chatID := int64(req.GetFloat("chat_id", 0))
			chatType := req.GetString("chat_type", "")
			query := req.GetString("query", "")
			if query == "" {
				return errResult("query is required")
			}
			limit := int(req.GetFloat("limit", 20))
			if limit <= 0 || limit > 100 {
				limit = 20
			}

			msgs, err := tg.SearchMessages(ctx, chatID, chatType, query, limit)
			if err != nil {
				return errResult("failed to search messages: %v", err)
			}
			return jsonResult(msgs)
		},
	)
}
