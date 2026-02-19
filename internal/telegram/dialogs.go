package telegram

import (
	"context"
	"fmt"

	"github.com/gotd/td/telegram/query/dialogs"
	"github.com/gotd/td/tg"
)

// DialogInfo is a simplified representation of a Telegram dialog.
type DialogInfo struct {
	ID          int64  `json:"id"`
	Type        string `json:"type"`
	Title       string `json:"title"`
	UnreadCount int    `json:"unread_count"`
	LastMessage string `json:"last_message,omitempty"`
	LastDate    int    `json:"last_date,omitempty"`
}

// ListDialogs returns a list of dialogs with optional filtering.
func (c *Client) ListDialogs(ctx context.Context, limit int, unreadOnly bool) ([]DialogInfo, error) {
	qb := dialogs.NewQueryBuilder(c.raw)
	iter := qb.GetDialogs().BatchSize(100).Iter()

	var result []DialogInfo
	for iter.Next(ctx) {
		if limit > 0 && len(result) >= limit {
			break
		}

		elem := iter.Value()
		d := elem.Dialog
		plain, ok := d.(*tg.Dialog)
		if !ok {
			continue
		}

		if unreadOnly && plain.UnreadCount == 0 {
			continue
		}

		info := c.dialogInfoFromElem(ctx, elem, plain)
		result = append(result, info)
	}
	if err := iter.Err(); err != nil {
		return nil, fmt.Errorf("list dialogs: %w", err)
	}

	return result, nil
}

func (c *Client) dialogInfoFromElem(_ context.Context, elem dialogs.Elem, d *tg.Dialog) DialogInfo {
	info := DialogInfo{
		UnreadCount: d.UnreadCount,
	}

	// Extract ID and type from InputPeerClass
	switch p := elem.Peer.(type) {
	case *tg.InputPeerUser:
		info.ID = p.UserID
		info.Type = "user"
		// Try to get name from peer manager cache
		if u, err := c.peers.ResolveUserID(context.Background(), p.UserID); err == nil {
			raw := u.Raw()
			info.Title = formatUserName(raw)
		}
	case *tg.InputPeerChat:
		info.ID = p.ChatID
		info.Type = "chat"
		if ch, err := c.peers.ResolveChatID(context.Background(), p.ChatID); err == nil {
			info.Title = ch.Raw().Title
		}
	case *tg.InputPeerChannel:
		info.ID = p.ChannelID
		info.Type = "channel"
		if ch, err := c.peers.ResolveChannelID(context.Background(), p.ChannelID); err == nil {
			raw := ch.Raw()
			info.Title = raw.Title
			if raw.Megagroup {
				info.Type = "supergroup"
			}
		}
	}

	if msg, ok := elem.Last.(*tg.Message); ok {
		info.LastMessage = truncate(msg.Message, 200)
		info.LastDate = msg.Date
	}

	return info
}

func formatUserName(u *tg.User) string {
	name := u.FirstName
	if u.LastName != "" {
		name += " " + u.LastName
	}
	return name
}

func truncate(s string, maxLen int) string {
	runes := []rune(s)
	if len(runes) <= maxLen {
		return s
	}
	return string(runes[:maxLen]) + "..."
}
