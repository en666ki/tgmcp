package telegram

import (
	"context"
	"fmt"

	"github.com/gotd/td/telegram/peers"
	"github.com/gotd/td/tg"
)

// UserInfo is a simplified representation of a Telegram user.
type UserInfo struct {
	ID        int64  `json:"id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name,omitempty"`
	Username  string `json:"username,omitempty"`
	Phone     string `json:"phone,omitempty"`
	Bot       bool   `json:"bot,omitempty"`
}

// ResolveUsername resolves a @username to peer info.
func (c *Client) ResolveUsername(ctx context.Context, username string) (*UserInfo, error) {
	peer, err := c.peers.ResolveDomain(ctx, username)
	if err != nil {
		return nil, fmt.Errorf("resolve username @%s: %w", username, err)
	}

	if u, ok := peer.(peers.User); ok {
		raw := u.Raw()
		return &UserInfo{
			ID:        raw.ID,
			FirstName: raw.FirstName,
			LastName:  raw.LastName,
			Username:  raw.Username,
			Phone:     raw.Phone,
			Bot:       raw.Bot,
		}, nil
	}

	return nil, fmt.Errorf("@%s is not a user", username)
}

// GetUserInfo returns information about a user by ID.
func (c *Client) GetUserInfo(ctx context.Context, userID int64) (*UserInfo, error) {
	u, err := c.peers.ResolveUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("resolve user %d: %w", userID, err)
	}

	raw := u.Raw()
	return &UserInfo{
		ID:        raw.ID,
		FirstName: raw.FirstName,
		LastName:  raw.LastName,
		Username:  raw.Username,
		Phone:     raw.Phone,
		Bot:       raw.Bot,
	}, nil
}

// GetSelf returns the currently authenticated user.
func (c *Client) GetSelf(ctx context.Context) (*UserInfo, error) {
	user, err := c.Self(ctx)
	if err != nil {
		return nil, fmt.Errorf("get self: %w", err)
	}
	return &UserInfo{
		ID:        user.ID,
		FirstName: user.FirstName,
		LastName:  user.LastName,
		Username:  user.Username,
		Phone:     user.Phone,
		Bot:       user.Bot,
	}, nil
}

// resolvePeer resolves a peer ID to a message.Peer for the sender.
func (c *Client) resolvePeer(ctx context.Context, id int64, peerType string) (peers.Peer, error) {
	switch peerType {
	case "user":
		return c.peers.ResolveUserID(ctx, id)
	case "chat":
		return c.peers.ResolveChatID(ctx, id)
	case "channel", "supergroup":
		return c.peers.ResolveChannelID(ctx, id)
	default:
		// Try to guess type
		if p, err := c.peers.ResolveUserID(ctx, id); err == nil {
			return p, nil
		}
		if p, err := c.peers.ResolveChannelID(ctx, id); err == nil {
			return p, nil
		}
		if p, err := c.peers.ResolveChatID(ctx, id); err == nil {
			return p, nil
		}
		return nil, fmt.Errorf("cannot resolve peer %d", id)
	}
}

// resolveInputPeer resolves a peer ID to a tg.InputPeerClass.
func (c *Client) resolveInputPeer(ctx context.Context, id int64, peerType string) (tg.InputPeerClass, error) {
	peer, err := c.resolvePeer(ctx, id, peerType)
	if err != nil {
		return nil, err
	}
	return peer.InputPeer(), nil
}

// resolveInputChannel resolves a channel ID to a tg.InputChannelClass.
func (c *Client) resolveInputChannel(ctx context.Context, id int64) (tg.InputChannelClass, error) {
	ch, err := c.peers.ResolveChannelID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("resolve channel %d: %w", id, err)
	}
	return ch.InputChannel(), nil
}
