package auth

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/gotd/td/telegram/auth"
	"github.com/gotd/td/tg"
	"github.com/kchernyshov/mcptg/internal/telegram"
)

// RunAuth performs interactive authentication via stdin.
func RunAuth(ctx context.Context, client *telegram.Client) error {
	return client.RunUnauthenticated(ctx, func(ctx context.Context) error {
		status, err := client.Auth().Status(ctx)
		if err != nil {
			return fmt.Errorf("auth status: %w", err)
		}
		if status.Authorized {
			user, _ := client.Self(ctx)
			fmt.Printf("Already authenticated as %s %s\n", user.FirstName, user.LastName)
			return nil
		}

		phone, err := prompt("Phone number (with country code): ")
		if err != nil {
			return err
		}

		flow := auth.NewFlow(
			termAuth{phone: phone},
			auth.SendCodeOptions{},
		)
		if err := flow.Run(ctx, client.Auth()); err != nil {
			return fmt.Errorf("auth flow: %w", err)
		}

		user, err := client.Self(ctx)
		if err != nil {
			return fmt.Errorf("self: %w", err)
		}
		fmt.Printf("Authenticated as %s %s\n", user.FirstName, user.LastName)
		return nil
	})
}

type termAuth struct {
	phone string
}

func (a termAuth) Phone(_ context.Context) (string, error) {
	return a.phone, nil
}

func (a termAuth) Password(_ context.Context) (string, error) {
	pw, err := prompt("2FA password: ")
	if err != nil {
		return "", err
	}
	return pw, nil
}

func (a termAuth) Code(_ context.Context, _ *tg.AuthSentCode) (string, error) {
	code, err := prompt("Verification code: ")
	if err != nil {
		return "", err
	}
	return code, nil
}

func (a termAuth) AcceptTermsOfService(_ context.Context, tos tg.HelpTermsOfService) error {
	return &auth.SignUpRequired{TermsOfService: tos}
}

func (a termAuth) SignUp(_ context.Context) (auth.UserInfo, error) {
	return auth.UserInfo{}, fmt.Errorf("sign up not supported, please register via official Telegram app first")
}

func prompt(msg string) (string, error) {
	fmt.Print(msg)
	s, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(s), nil
}
