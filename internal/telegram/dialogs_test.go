package telegram

import (
	"testing"

	"github.com/gotd/td/tg"
)

func TestFormatUserName(t *testing.T) {
	tests := []struct {
		name string
		user *tg.User
		want string
	}{
		{"first only", &tg.User{FirstName: "John"}, "John"},
		{"first and last", &tg.User{FirstName: "John", LastName: "Doe"}, "John Doe"},
		{"empty", &tg.User{}, ""},
		{"last only", &tg.User{LastName: "Doe"}, " Doe"},
		{"unicode", &tg.User{FirstName: "Иван", LastName: "Петров"}, "Иван Петров"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := formatUserName(tt.user)
			if got != tt.want {
				t.Errorf("formatUserName() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestTruncate(t *testing.T) {
	tests := []struct {
		name   string
		input  string
		maxLen int
		want   string
	}{
		{"short", "hello", 10, "hello"},
		{"exact", "hello", 5, "hello"},
		{"truncated", "hello world", 5, "hello..."},
		{"empty", "", 5, ""},
		{"zero max", "hello", 0, "..."},
		{"unicode short", "привет", 10, "привет"},
		{"unicode truncated", "привет мир", 6, "привет..."},
		{"emoji", "hello 👋🌍", 7, "hello 👋..."},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := truncate(tt.input, tt.maxLen)
			if got != tt.want {
				t.Errorf("truncate(%q, %d) = %q, want %q", tt.input, tt.maxLen, got, tt.want)
			}
		})
	}
}
