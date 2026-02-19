package mcp

import (
	"context"
	"encoding/json"
	"io"
	"log"
	"strings"
	"testing"

	"github.com/kchernyshov/mcptg/internal/telegram"
	"github.com/mark3labs/mcp-go/client"
	"github.com/mark3labs/mcp-go/client/transport"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// setupTest creates an MCP server with a mock API and returns a connected client.
func setupTest(t *testing.T, api telegram.TelegramAPI) *client.Client {
	t.Helper()

	mcpServer := NewServer(api)

	serverReader, clientWriter := io.Pipe()
	clientReader, serverWriter := io.Pipe()

	ctx, cancel := context.WithCancel(context.Background())

	// Start stdio server in background.
	done := make(chan struct{})
	go func() {
		defer close(done)
		stdioSrv := server.NewStdioServer(mcpServer)
		stdioSrv.SetErrorLogger(log.New(io.Discard, "", 0))
		stdioSrv.Listen(ctx, serverReader, serverWriter)
	}()

	tr := transport.NewIO(clientReader, clientWriter, io.NopCloser(strings.NewReader("")))
	if err := tr.Start(ctx); err != nil {
		cancel()
		t.Fatalf("transport start: %v", err)
	}

	c := client.NewClient(tr)

	var initReq mcp.InitializeRequest
	initReq.Params.ProtocolVersion = mcp.LATEST_PROTOCOL_VERSION
	initReq.Params.ClientInfo = mcp.Implementation{Name: "test", Version: "1.0"}
	if _, err := c.Initialize(ctx, initReq); err != nil {
		cancel()
		t.Fatalf("initialize: %v", err)
	}

	t.Cleanup(func() {
		tr.Close()
		cancel()
		<-done
		serverReader.Close()
		serverWriter.Close()
		clientReader.Close()
		clientWriter.Close()
	})

	return c
}

func callTool(t *testing.T, c *client.Client, name string, args map[string]any) *mcp.CallToolResult {
	t.Helper()
	var req mcp.CallToolRequest
	req.Params.Name = name
	req.Params.Arguments = args
	result, err := c.CallTool(context.Background(), req)
	if err != nil {
		t.Fatalf("CallTool(%s): %v", name, err)
	}
	return result
}

func resultText(t *testing.T, result *mcp.CallToolResult) string {
	t.Helper()
	if len(result.Content) == 0 {
		t.Fatal("empty result content")
	}
	tc, ok := result.Content[0].(mcp.TextContent)
	if !ok {
		t.Fatalf("expected TextContent, got %T", result.Content[0])
	}
	return tc.Text
}

// --- Tests ---

func TestToolsList(t *testing.T) {
	mock := newMockAPI()
	c := setupTest(t, mock)

	var req mcp.ListToolsRequest
	result, err := c.ListTools(context.Background(), req)
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}

	expectedTools := []string{
		"list_dialogs", "get_messages", "send_message", "edit_message",
		"delete_messages", "forward_messages", "search_messages",
		"mark_as_read", "get_unread_messages",
		"resolve_username", "get_user_info",
	}

	toolNames := make(map[string]bool)
	for _, tool := range result.Tools {
		toolNames[tool.Name] = true
	}

	for _, name := range expectedTools {
		if !toolNames[name] {
			t.Errorf("tool %q not found in server", name)
		}
	}

	if len(result.Tools) != len(expectedTools) {
		t.Errorf("got %d tools, want %d", len(result.Tools), len(expectedTools))
	}
}

func TestListDialogs(t *testing.T) {
	mock := newMockAPI()
	mock.dialogs = []telegram.DialogInfo{
		{ID: 1, Type: "user", Title: "Alice", UnreadCount: 3},
		{ID: 2, Type: "channel", Title: "News", UnreadCount: 0},
	}
	c := setupTest(t, mock)

	result := callTool(t, c, "list_dialogs", map[string]any{"limit": 10.0})
	text := resultText(t, result)

	var dialogs []telegram.DialogInfo
	if err := json.Unmarshal([]byte(text), &dialogs); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(dialogs) != 2 {
		t.Errorf("got %d dialogs, want 2", len(dialogs))
	}
	if dialogs[0].Title != "Alice" {
		t.Errorf("first dialog title = %q, want Alice", dialogs[0].Title)
	}
}

func TestListDialogsUnreadOnly(t *testing.T) {
	mock := newMockAPI()
	mock.dialogs = []telegram.DialogInfo{
		{ID: 1, Type: "user", Title: "Alice", UnreadCount: 3},
		{ID: 2, Type: "channel", Title: "News", UnreadCount: 0},
	}
	c := setupTest(t, mock)

	result := callTool(t, c, "list_dialogs", map[string]any{"unread_only": true})
	text := resultText(t, result)

	var dialogs []telegram.DialogInfo
	if err := json.Unmarshal([]byte(text), &dialogs); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(dialogs) != 1 {
		t.Errorf("got %d dialogs, want 1 (unread only)", len(dialogs))
	}
}

func TestGetMessages(t *testing.T) {
	mock := newMockAPI()
	mock.messages[123] = []telegram.MessageInfo{
		{ID: 1, Text: "hello", Date: 1700000000},
		{ID: 2, Text: "world", Date: 1700000001},
	}
	c := setupTest(t, mock)

	result := callTool(t, c, "get_messages", map[string]any{
		"chat_id": 123.0,
		"limit":   10.0,
	})
	text := resultText(t, result)

	var msgs []telegram.MessageInfo
	if err := json.Unmarshal([]byte(text), &msgs); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(msgs) != 2 {
		t.Errorf("got %d messages, want 2", len(msgs))
	}
}

func TestGetMessagesValidation(t *testing.T) {
	mock := newMockAPI()
	c := setupTest(t, mock)

	// Missing chat_id
	result := callTool(t, c, "get_messages", map[string]any{"limit": 10.0})
	if !result.IsError {
		t.Error("expected error for missing chat_id")
	}
}

func TestSendMessage(t *testing.T) {
	mock := newMockAPI()
	c := setupTest(t, mock)

	result := callTool(t, c, "send_message", map[string]any{
		"chat_id":   42.0,
		"chat_type": "user",
		"text":      "hello from test",
	})

	if result.IsError {
		t.Errorf("unexpected error: %s", resultText(t, result))
	}

	// Verify mock received the call
	if len(mock.sendCalls) != 1 {
		t.Fatalf("expected 1 send call, got %d", len(mock.sendCalls))
	}
	call := mock.sendCalls[0]
	if call.PeerID != 42 {
		t.Errorf("PeerID = %d, want 42", call.PeerID)
	}
	if call.Text != "hello from test" {
		t.Errorf("Text = %q, want %q", call.Text, "hello from test")
	}
	if call.ReplyTo != 0 {
		t.Errorf("ReplyTo = %d, want 0", call.ReplyTo)
	}
}

func TestSendMessageWithReply(t *testing.T) {
	mock := newMockAPI()
	c := setupTest(t, mock)

	callTool(t, c, "send_message", map[string]any{
		"chat_id":  42.0,
		"text":     "reply text",
		"reply_to": 100.0,
	})

	if len(mock.sendCalls) != 1 {
		t.Fatalf("expected 1 send call, got %d", len(mock.sendCalls))
	}
	if mock.sendCalls[0].ReplyTo != 100 {
		t.Errorf("ReplyTo = %d, want 100", mock.sendCalls[0].ReplyTo)
	}
}

func TestSendMessageValidation(t *testing.T) {
	mock := newMockAPI()
	c := setupTest(t, mock)

	// Missing text
	result := callTool(t, c, "send_message", map[string]any{"chat_id": 42.0})
	if !result.IsError {
		t.Error("expected error for missing text")
	}

	// Missing chat_id
	result = callTool(t, c, "send_message", map[string]any{"text": "hello"})
	if !result.IsError {
		t.Error("expected error for missing chat_id")
	}
}

func TestEditMessage(t *testing.T) {
	mock := newMockAPI()
	c := setupTest(t, mock)

	result := callTool(t, c, "edit_message", map[string]any{
		"chat_id":    42.0,
		"message_id": 5.0,
		"text":       "edited text",
	})

	if result.IsError {
		t.Errorf("unexpected error: %s", resultText(t, result))
	}
	if len(mock.editCalls) != 1 {
		t.Fatalf("expected 1 edit call, got %d", len(mock.editCalls))
	}
	if mock.editCalls[0].MsgID != 5 {
		t.Errorf("MsgID = %d, want 5", mock.editCalls[0].MsgID)
	}
	if mock.editCalls[0].NewText != "edited text" {
		t.Errorf("NewText = %q, want %q", mock.editCalls[0].NewText, "edited text")
	}
}

func TestDeleteMessagesRequiresConfirm(t *testing.T) {
	mock := newMockAPI()
	c := setupTest(t, mock)

	// Without confirm
	result := callTool(t, c, "delete_messages", map[string]any{
		"chat_id":     42.0,
		"message_ids": "1,2,3",
	})
	if !result.IsError {
		t.Error("expected error without confirm=true")
	}

	// With confirm=false
	result = callTool(t, c, "delete_messages", map[string]any{
		"chat_id":     42.0,
		"message_ids": "1,2,3",
		"confirm":     false,
	})
	if !result.IsError {
		t.Error("expected error with confirm=false")
	}

	// No calls should have been made
	if len(mock.deleteCalls) != 0 {
		t.Errorf("expected 0 delete calls, got %d", len(mock.deleteCalls))
	}
}

func TestDeleteMessagesWithConfirm(t *testing.T) {
	mock := newMockAPI()
	c := setupTest(t, mock)

	result := callTool(t, c, "delete_messages", map[string]any{
		"chat_id":     42.0,
		"message_ids": "1,2,3",
		"confirm":     true,
	})

	if result.IsError {
		t.Errorf("unexpected error: %s", resultText(t, result))
	}
	if len(mock.deleteCalls) != 1 {
		t.Fatalf("expected 1 delete call, got %d", len(mock.deleteCalls))
	}
	if len(mock.deleteCalls[0].MsgIDs) != 3 {
		t.Errorf("deleted %d messages, want 3", len(mock.deleteCalls[0].MsgIDs))
	}
}

func TestForwardMessages(t *testing.T) {
	mock := newMockAPI()
	c := setupTest(t, mock)

	result := callTool(t, c, "forward_messages", map[string]any{
		"from_chat_id":   10.0,
		"from_chat_type": "user",
		"to_chat_id":     20.0,
		"to_chat_type":   "channel",
		"message_ids":    "1,2",
	})

	if result.IsError {
		t.Errorf("unexpected error: %s", resultText(t, result))
	}
	if len(mock.forwardCalls) != 1 {
		t.Fatalf("expected 1 forward call, got %d", len(mock.forwardCalls))
	}
	call := mock.forwardCalls[0]
	if call.FromID != 10 || call.ToID != 20 {
		t.Errorf("forward from %d to %d, want 10 to 20", call.FromID, call.ToID)
	}
	if call.FromType != "user" || call.ToType != "channel" {
		t.Errorf("types = %s/%s, want user/channel", call.FromType, call.ToType)
	}
}

func TestSearchMessages(t *testing.T) {
	mock := newMockAPI()
	mock.messages[123] = []telegram.MessageInfo{
		{ID: 1, Text: "hello world"},
		{ID: 2, Text: "goodbye"},
	}
	c := setupTest(t, mock)

	// Search in specific chat
	result := callTool(t, c, "search_messages", map[string]any{
		"chat_id": 123.0,
		"query":   "hello",
	})
	text := resultText(t, result)

	var msgs []telegram.MessageInfo
	if err := json.Unmarshal([]byte(text), &msgs); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(msgs) != 1 {
		t.Errorf("got %d results, want 1", len(msgs))
	}
}

func TestSearchMessagesGlobal(t *testing.T) {
	mock := newMockAPI()
	mock.messages[1] = []telegram.MessageInfo{{ID: 1, Text: "hello from chat 1"}}
	mock.messages[2] = []telegram.MessageInfo{{ID: 2, Text: "hello from chat 2"}}
	c := setupTest(t, mock)

	// Global search (no chat_id)
	result := callTool(t, c, "search_messages", map[string]any{
		"query": "hello",
	})
	text := resultText(t, result)

	var msgs []telegram.MessageInfo
	if err := json.Unmarshal([]byte(text), &msgs); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(msgs) != 2 {
		t.Errorf("got %d global results, want 2", len(msgs))
	}
}

func TestMarkAsRead(t *testing.T) {
	mock := newMockAPI()
	c := setupTest(t, mock)

	result := callTool(t, c, "mark_as_read", map[string]any{
		"chat_id":   42.0,
		"chat_type": "user",
	})

	if result.IsError {
		t.Errorf("unexpected error: %s", resultText(t, result))
	}
	if len(mock.readCalls) != 1 || mock.readCalls[0] != 42 {
		t.Errorf("expected mark_as_read for chat 42, got %v", mock.readCalls)
	}
}

func TestGetUnreadMessages(t *testing.T) {
	mock := newMockAPI()
	mock.dialogs = []telegram.DialogInfo{
		{ID: 1, Type: "user", Title: "Alice", UnreadCount: 2},
		{ID: 2, Type: "user", Title: "Bob", UnreadCount: 0},
	}
	mock.messages[1] = []telegram.MessageInfo{
		{ID: 10, Text: "unread 1"},
		{ID: 11, Text: "unread 2"},
	}
	c := setupTest(t, mock)

	result := callTool(t, c, "get_unread_messages", map[string]any{})
	text := resultText(t, result)

	// Should contain messages only from Alice (the unread dialog)
	if !strings.Contains(text, "unread 1") {
		t.Error("expected unread messages in result")
	}
	if !strings.Contains(text, "Alice") {
		t.Error("expected dialog title in result")
	}
}

func TestResolveUsername(t *testing.T) {
	mock := newMockAPI()
	mock.users[42] = &telegram.UserInfo{
		ID:        42,
		FirstName: "John",
		Username:  "johndoe",
	}
	c := setupTest(t, mock)

	result := callTool(t, c, "resolve_username", map[string]any{
		"username": "johndoe",
	})
	text := resultText(t, result)

	var user telegram.UserInfo
	if err := json.Unmarshal([]byte(text), &user); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if user.ID != 42 {
		t.Errorf("ID = %d, want 42", user.ID)
	}
	if user.FirstName != "John" {
		t.Errorf("FirstName = %q, want John", user.FirstName)
	}
}

func TestResolveUsernameNotFound(t *testing.T) {
	mock := newMockAPI()
	c := setupTest(t, mock)

	result := callTool(t, c, "resolve_username", map[string]any{
		"username": "nonexistent",
	})
	if !result.IsError {
		t.Error("expected error for nonexistent username")
	}
}

func TestGetUserInfo(t *testing.T) {
	mock := newMockAPI()
	mock.users[42] = &telegram.UserInfo{
		ID:        42,
		FirstName: "Jane",
		LastName:  "Doe",
	}
	c := setupTest(t, mock)

	result := callTool(t, c, "get_user_info", map[string]any{
		"user_id": 42.0,
	})
	text := resultText(t, result)

	var user telegram.UserInfo
	if err := json.Unmarshal([]byte(text), &user); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if user.FirstName != "Jane" || user.LastName != "Doe" {
		t.Errorf("user = %+v, want Jane Doe", user)
	}
}

func TestResourceMe(t *testing.T) {
	mock := newMockAPI()
	mock.self = &telegram.UserInfo{
		ID:        99,
		FirstName: "Test",
		LastName:  "User",
		Username:  "testuser",
	}
	c := setupTest(t, mock)

	var req mcp.ReadResourceRequest
	req.Params.URI = "telegram://me"
	result, err := c.ReadResource(context.Background(), req)
	if err != nil {
		t.Fatalf("ReadResource: %v", err)
	}

	if len(result.Contents) == 0 {
		t.Fatal("empty resource contents")
	}

	text, ok := result.Contents[0].(mcp.TextResourceContents)
	if !ok {
		t.Fatalf("expected TextResourceContents, got %T", result.Contents[0])
	}

	var user telegram.UserInfo
	if err := json.Unmarshal([]byte(text.Text), &user); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if user.Username != "testuser" {
		t.Errorf("username = %q, want testuser", user.Username)
	}
}
