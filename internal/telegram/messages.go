package telegram

import (
	"context"
	"crypto/rand"
	"fmt"
	"math/big"

	"github.com/gotd/td/tg"
)

// MessageInfo is a simplified representation of a Telegram message.
type MessageInfo struct {
	ID       int    `json:"id"`
	Date     int    `json:"date"`
	FromID   int64  `json:"from_id,omitempty"`
	FromName string `json:"from_name,omitempty"`
	Text     string `json:"text"`
	ReplyTo  int    `json:"reply_to,omitempty"`
	EditDate int    `json:"edit_date,omitempty"`
}

// GetMessages retrieves message history from a chat.
func (c *Client) GetMessages(ctx context.Context, peerID int64, peerType string, limit int, offsetID int) ([]MessageInfo, error) {
	inputPeer, err := c.resolveInputPeer(ctx, peerID, peerType)
	if err != nil {
		return nil, err
	}

	resp, err := c.raw.MessagesGetHistory(ctx, &tg.MessagesGetHistoryRequest{
		Peer:     inputPeer,
		Limit:    limit,
		OffsetID: offsetID,
	})
	if err != nil {
		return nil, fmt.Errorf("get messages: %w", err)
	}

	return extractMessages(resp)
}

// SendMessage sends a text message to a chat.
func (c *Client) SendMessage(ctx context.Context, peerID int64, peerType string, text string, replyTo int) (*MessageInfo, error) {
	inputPeer, err := c.resolveInputPeer(ctx, peerID, peerType)
	if err != nil {
		return nil, err
	}

	req := &tg.MessagesSendMessageRequest{
		Peer:     inputPeer,
		Message:  text,
		RandomID: randomID(),
	}
	if replyTo > 0 {
		req.ReplyTo = &tg.InputReplyToMessage{ReplyToMsgID: replyTo}
	}

	updates, err := c.raw.MessagesSendMessage(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("send message: %w", err)
	}

	return extractSentMessage(updates)
}

// EditMessage edits an existing message.
func (c *Client) EditMessage(ctx context.Context, peerID int64, peerType string, msgID int, newText string) error {
	inputPeer, err := c.resolveInputPeer(ctx, peerID, peerType)
	if err != nil {
		return err
	}

	_, err = c.raw.MessagesEditMessage(ctx, &tg.MessagesEditMessageRequest{
		Peer:    inputPeer,
		ID:      msgID,
		Message: newText,
	})
	if err != nil {
		return fmt.Errorf("edit message: %w", err)
	}
	return nil
}

// DeleteMessages deletes messages from a chat.
func (c *Client) DeleteMessages(ctx context.Context, peerID int64, peerType string, msgIDs []int) error {
	if peerType == "channel" || peerType == "supergroup" {
		inputChannel, err := c.resolveInputChannel(ctx, peerID)
		if err != nil {
			return err
		}
		_, err = c.raw.ChannelsDeleteMessages(ctx, &tg.ChannelsDeleteMessagesRequest{
			Channel: inputChannel,
			ID:      msgIDs,
		})
		return err
	}

	_, err := c.raw.MessagesDeleteMessages(ctx, &tg.MessagesDeleteMessagesRequest{
		Revoke: true,
		ID:     msgIDs,
	})
	return err
}

// ForwardMessages forwards messages between chats.
func (c *Client) ForwardMessages(ctx context.Context, fromPeerID int64, fromPeerType string, toPeerID int64, toPeerType string, msgIDs []int) error {
	fromPeer, err := c.resolveInputPeer(ctx, fromPeerID, fromPeerType)
	if err != nil {
		return fmt.Errorf("resolve from peer: %w", err)
	}
	toPeer, err := c.resolveInputPeer(ctx, toPeerID, toPeerType)
	if err != nil {
		return fmt.Errorf("resolve to peer: %w", err)
	}

	randomIDs := make([]int64, len(msgIDs))
	for i := range randomIDs {
		randomIDs[i] = randomID()
	}

	_, err = c.raw.MessagesForwardMessages(ctx, &tg.MessagesForwardMessagesRequest{
		FromPeer: fromPeer,
		ToPeer:   toPeer,
		ID:       msgIDs,
		RandomID: randomIDs,
	})
	if err != nil {
		return fmt.Errorf("forward messages: %w", err)
	}
	return nil
}

// SearchMessages searches messages in a specific chat or globally.
func (c *Client) SearchMessages(ctx context.Context, peerID int64, peerType string, query string, limit int) ([]MessageInfo, error) {
	if peerID == 0 {
		resp, err := c.raw.MessagesSearchGlobal(ctx, &tg.MessagesSearchGlobalRequest{
			Q:          query,
			Limit:      limit,
			Filter:     &tg.InputMessagesFilterEmpty{},
			OffsetPeer: &tg.InputPeerEmpty{},
		})
		if err != nil {
			return nil, fmt.Errorf("global search: %w", err)
		}
		return extractMessages(resp)
	}

	inputPeer, err := c.resolveInputPeer(ctx, peerID, peerType)
	if err != nil {
		return nil, err
	}

	resp, err := c.raw.MessagesSearch(ctx, &tg.MessagesSearchRequest{
		Peer:   inputPeer,
		Q:      query,
		Limit:  limit,
		Filter: &tg.InputMessagesFilterEmpty{},
	})
	if err != nil {
		return nil, fmt.Errorf("search: %w", err)
	}
	return extractMessages(resp)
}

// MarkAsRead marks all messages in a chat as read.
func (c *Client) MarkAsRead(ctx context.Context, peerID int64, peerType string) error {
	if peerType == "channel" || peerType == "supergroup" {
		inputChannel, err := c.resolveInputChannel(ctx, peerID)
		if err != nil {
			return err
		}
		_, err = c.raw.ChannelsReadHistory(ctx, &tg.ChannelsReadHistoryRequest{
			Channel: inputChannel,
			MaxID:   0,
		})
		return err
	}

	inputPeer, err := c.resolveInputPeer(ctx, peerID, peerType)
	if err != nil {
		return err
	}
	_, err = c.raw.MessagesReadHistory(ctx, &tg.MessagesReadHistoryRequest{
		Peer:  inputPeer,
		MaxID: 0,
	})
	return err
}

func extractMessages(resp tg.MessagesMessagesClass) ([]MessageInfo, error) {
	var tgMsgs []tg.MessageClass
	switch r := resp.(type) {
	case *tg.MessagesMessages:
		tgMsgs = r.Messages
	case *tg.MessagesMessagesSlice:
		tgMsgs = r.Messages
	case *tg.MessagesChannelMessages:
		tgMsgs = r.Messages
	default:
		return nil, fmt.Errorf("unexpected response type: %T", resp)
	}

	var result []MessageInfo
	for _, m := range tgMsgs {
		msg, ok := m.(*tg.Message)
		if !ok {
			continue
		}
		result = append(result, messageInfoFromMsg(msg))
	}
	return result, nil
}

func messageInfoFromMsg(msg *tg.Message) MessageInfo {
	info := MessageInfo{
		ID:       msg.ID,
		Date:     msg.Date,
		Text:     msg.Message,
		EditDate: msg.EditDate,
	}

	if msg.ReplyTo != nil {
		if reply, ok := msg.ReplyTo.(*tg.MessageReplyHeader); ok {
			info.ReplyTo = reply.ReplyToMsgID
		}
	}

	if from, ok := msg.FromID.(*tg.PeerUser); ok {
		info.FromID = from.UserID
	}

	return info
}

func extractSentMessage(updates tg.UpdatesClass) (*MessageInfo, error) {
	switch u := updates.(type) {
	case *tg.Updates:
		for _, upd := range u.Updates {
			if newMsg, ok := upd.(*tg.UpdateNewMessage); ok {
				if msg, ok := newMsg.Message.(*tg.Message); ok {
					info := messageInfoFromMsg(msg)
					return &info, nil
				}
			}
			if newMsg, ok := upd.(*tg.UpdateNewChannelMessage); ok {
				if msg, ok := newMsg.Message.(*tg.Message); ok {
					info := messageInfoFromMsg(msg)
					return &info, nil
				}
			}
		}
	case *tg.UpdateShortSentMessage:
		info := MessageInfo{
			ID:   u.ID,
			Date: u.Date,
		}
		return &info, nil
	}
	return nil, fmt.Errorf("could not extract sent message from updates")
}

func randomID() int64 {
	n, _ := rand.Int(rand.Reader, big.NewInt(1<<62))
	return n.Int64()
}
