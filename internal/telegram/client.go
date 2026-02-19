package telegram

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/gotd/contrib/middleware/floodwait"
	"github.com/gotd/contrib/middleware/ratelimit"
	"github.com/gotd/td/session"
	"github.com/gotd/td/telegram"
	"github.com/gotd/td/telegram/auth"
	"github.com/gotd/td/telegram/message"
	"github.com/gotd/td/telegram/peers"
	"github.com/gotd/td/tg"
	"github.com/kchernyshov/mcptg/internal/config"
	"golang.org/x/time/rate"
)

// Client wraps the gotd Telegram client with higher-level helpers.
type Client struct {
	cfg    config.Config
	client *telegram.Client
	waiter *floodwait.Waiter

	// Initialized inside Run callback.
	raw    *tg.Client
	peers  *peers.Manager
	sender *message.Sender
}

func NewClient(cfg config.Config) *Client {
	storage := &session.FileStorage{
		Path: cfg.SessionPath(),
	}

	waiter := floodwait.NewWaiter().WithCallback(func(ctx context.Context, wait floodwait.FloodWait) {
		slog.Warn("flood wait", "duration", wait.Duration)
	})

	client := telegram.NewClient(cfg.AppID, cfg.AppHash, telegram.Options{
		SessionStorage: storage,
		Middlewares: []telegram.Middleware{
			waiter,
			ratelimit.New(rate.Every(100*time.Millisecond), 5),
		},
	})

	return &Client{
		cfg:    cfg,
		client: client,
		waiter: waiter,
	}
}

// Run starts the telegram client, initializes peer manager, and executes fn.
// All API calls must happen inside fn. Requires active authentication.
func (c *Client) Run(ctx context.Context, fn func(ctx context.Context) error) error {
	return c.client.Run(ctx, func(ctx context.Context) error {
		c.raw = c.client.API()
		c.sender = message.NewSender(c.raw)
		c.peers = peers.Options{}.Build(c.raw)

		return c.waiter.Run(ctx, func(ctx context.Context) error {
			slog.Info("initializing peer manager")
			if err := c.peers.Init(ctx); err != nil {
				return fmt.Errorf("peers init: %w", err)
			}
			return fn(ctx)
		})
	})
}

// RunUnauthenticated starts the telegram client without peer manager init.
// Used for auth flows where the user is not yet logged in.
func (c *Client) RunUnauthenticated(ctx context.Context, fn func(ctx context.Context) error) error {
	return c.client.Run(ctx, func(ctx context.Context) error {
		c.raw = c.client.API()
		return fn(ctx)
	})
}

// Auth returns the auth client for login flows.
func (c *Client) Auth() *auth.Client {
	return c.client.Auth()
}

// Self returns the currently authenticated user.
func (c *Client) Self(ctx context.Context) (*tg.User, error) {
	return c.client.Self(ctx)
}

// API returns the raw tg.Client for direct MTProto calls.
func (c *Client) API() *tg.Client {
	return c.raw
}

// Peers returns the peer manager.
func (c *Client) Peers() *peers.Manager {
	return c.peers
}

// Sender returns the message sender helper.
func (c *Client) Sender() *message.Sender {
	return c.sender
}
