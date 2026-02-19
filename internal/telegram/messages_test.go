package telegram

import (
	"testing"

	"github.com/gotd/td/tg"
)

func TestMessageInfoFromMsg(t *testing.T) {
	t.Run("basic message", func(t *testing.T) {
		msg := &tg.Message{
			ID:      123,
			Date:    1700000000,
			Message: "hello world",
		}
		info := messageInfoFromMsg(msg)
		if info.ID != 123 {
			t.Errorf("ID = %d, want 123", info.ID)
		}
		if info.Date != 1700000000 {
			t.Errorf("Date = %d, want 1700000000", info.Date)
		}
		if info.Text != "hello world" {
			t.Errorf("Text = %q, want %q", info.Text, "hello world")
		}
		if info.FromID != 0 {
			t.Errorf("FromID = %d, want 0", info.FromID)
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
		info := messageInfoFromMsg(msg)
		if info.ReplyTo != 123 {
			t.Errorf("ReplyTo = %d, want 123", info.ReplyTo)
		}
	})

	t.Run("message with from user", func(t *testing.T) {
		msg := &tg.Message{
			ID:      789,
			Date:    1700000000,
			Message: "from user",
			FromID:  &tg.PeerUser{UserID: 42},
		}
		info := messageInfoFromMsg(msg)
		if info.FromID != 42 {
			t.Errorf("FromID = %d, want 42", info.FromID)
		}
	})

	t.Run("message with edit date", func(t *testing.T) {
		msg := &tg.Message{
			ID:       100,
			Date:     1700000000,
			Message:  "edited",
			EditDate: 1700001000,
		}
		info := messageInfoFromMsg(msg)
		if info.EditDate != 1700001000 {
			t.Errorf("EditDate = %d, want 1700001000", info.EditDate)
		}
	})

	t.Run("message from channel (PeerChannel)", func(t *testing.T) {
		msg := &tg.Message{
			ID:      200,
			Date:    1700000000,
			Message: "channel post",
			FromID:  &tg.PeerChannel{ChannelID: 99},
		}
		info := messageInfoFromMsg(msg)
		// PeerChannel is not PeerUser, so FromID should remain 0
		if info.FromID != 0 {
			t.Errorf("FromID = %d, want 0 (not a PeerUser)", info.FromID)
		}
	})
}

func TestExtractSentMessage(t *testing.T) {
	t.Run("UpdateShortSentMessage", func(t *testing.T) {
		updates := &tg.UpdateShortSentMessage{
			ID:   555,
			Date: 1700000000,
		}
		info, err := extractSentMessage(updates)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if info.ID != 555 {
			t.Errorf("ID = %d, want 555", info.ID)
		}
		if info.Date != 1700000000 {
			t.Errorf("Date = %d, want 1700000000", info.Date)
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
		info, err := extractSentMessage(updates)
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
		info, err := extractSentMessage(updates)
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
		_, err := extractSentMessage(updates)
		if err == nil {
			t.Error("expected error for empty updates")
		}
	})

	t.Run("unsupported update type", func(t *testing.T) {
		updates := &tg.UpdatesTooLong{}
		_, err := extractSentMessage(updates)
		if err == nil {
			t.Error("expected error for unsupported type")
		}
	})
}
