package telegram

import (
	"context"
	"testing"

	"github.com/gotd/td/tg"
)

// stubClient returns a Client with nil fields — sufficient for messageInfoFromMsg
// which only uses peers.ResolveUserID (and gracefully handles errors).
func stubClient() *Client {
	return &Client{}
}

func TestMessageInfoFromMsg(t *testing.T) {
	c := stubClient()
	ctx := context.Background()

	t.Run("basic message", func(t *testing.T) {
		msg := &tg.Message{
			ID:      123,
			Date:    1700000000,
			Message: "hello world",
		}
		info := c.messageInfoFromMsg(ctx, msg)
		if info.ID != 123 {
			t.Errorf("ID = %d, want 123", info.ID)
		}
		if info.Time == "" {
			t.Error("Time should not be empty")
		}
		if info.Text != "hello world" {
			t.Errorf("Text = %q, want %q", info.Text, "hello world")
		}
		if info.From != "" {
			t.Errorf("From = %q, want empty", info.From)
		}
		if info.ReplyTo != 0 {
			t.Errorf("ReplyTo = %d, want 0", info.ReplyTo)
		}
	})

	t.Run("message with reply", func(t *testing.T) {
		msg := &tg.Message{
			ID:      456,
			Date:    1700000000,
			Message: "reply",
			ReplyTo: &tg.MessageReplyHeader{ReplyToMsgID: 123},
		}
		info := c.messageInfoFromMsg(ctx, msg)
		if info.ReplyTo != 123 {
			t.Errorf("ReplyTo = %d, want 123", info.ReplyTo)
		}
	})

	t.Run("message with from user (unresolvable)", func(t *testing.T) {
		msg := &tg.Message{
			ID:      789,
			Date:    1700000000,
			Message: "from user",
			FromID:  &tg.PeerUser{UserID: 42},
		}
		info := c.messageInfoFromMsg(ctx, msg)
		if info.From != "user:42" {
			t.Errorf("From = %q, want %q", info.From, "user:42")
		}
	})

	t.Run("message with edit date", func(t *testing.T) {
		msg := &tg.Message{
			ID:       100,
			Date:     1700000000,
			Message:  "edited",
			EditDate: 1700001000,
		}
		info := c.messageInfoFromMsg(ctx, msg)
		if !info.Edited {
			t.Error("Edited = false, want true")
		}
	})

	t.Run("message from channel (PeerChannel)", func(t *testing.T) {
		msg := &tg.Message{
			ID:      200,
			Date:    1700000000,
			Message: "channel post",
			FromID:  &tg.PeerChannel{ChannelID: 99},
		}
		info := c.messageInfoFromMsg(ctx, msg)
		if info.From != "" {
			t.Errorf("From = %q, want empty (not a PeerUser)", info.From)
		}
	})
}

func TestExtractSentMessage(t *testing.T) {
	c := stubClient()
	ctx := context.Background()

	t.Run("UpdateShortSentMessage", func(t *testing.T) {
		updates := &tg.UpdateShortSentMessage{
			ID:   555,
			Date: 1700000000,
		}
		info, err := c.extractSentMessage(ctx, updates)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if info.ID != 555 {
			t.Errorf("ID = %d, want 555", info.ID)
		}
		if info.Time == "" {
			t.Error("Time should not be empty")
		}
	})

	t.Run("Updates with NewMessage", func(t *testing.T) {
		updates := &tg.Updates{
			Updates: []tg.UpdateClass{
				&tg.UpdateNewMessage{
					Message: &tg.Message{
						ID:      777,
						Date:    1700000000,
						Message: "sent",
					},
				},
			},
		}
		info, err := c.extractSentMessage(ctx, updates)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if info.ID != 777 {
			t.Errorf("ID = %d, want 777", info.ID)
		}
		if info.Text != "sent" {
			t.Errorf("Text = %q, want %q", info.Text, "sent")
		}
	})

	t.Run("Updates with NewChannelMessage", func(t *testing.T) {
		updates := &tg.Updates{
			Updates: []tg.UpdateClass{
				&tg.UpdateNewChannelMessage{
					Message: &tg.Message{
						ID:      888,
						Date:    1700000000,
						Message: "channel sent",
					},
				},
			},
		}
		info, err := c.extractSentMessage(ctx, updates)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if info.ID != 888 {
			t.Errorf("ID = %d, want 888", info.ID)
		}
	})

	t.Run("empty updates", func(t *testing.T) {
		updates := &tg.Updates{
			Updates: []tg.UpdateClass{},
		}
		_, err := c.extractSentMessage(ctx, updates)
		if err == nil {
			t.Error("expected error for empty updates")
		}
	})

	t.Run("unsupported update type", func(t *testing.T) {
		updates := &tg.UpdatesTooLong{}
		_, err := c.extractSentMessage(ctx, updates)
		if err == nil {
			t.Error("expected error for unsupported type")
		}
	})
}

func TestFormatTime(t *testing.T) {
	ts := formatTime(1700000000) // 2023-11-14 22:13:20 UTC
	if ts == "" {
		t.Error("formatTime returned empty string")
	}
}
