package bothandler

import (
	"strings"

	"github.com/go-telegram/bot/models"
)

// Message wrapper
type Message struct {
	*models.Message
}

func (m *Message) CommandArguments() string {
	if m.Text == "" {
		return ""
	}
	parts := strings.SplitN(m.Text, " ", 2)
	if len(parts) > 1 {
		return parts[1]
	}
	return ""
}

func (m *Message) Command() string {
	if m.Text == "" {
		return ""
	}
	if !strings.HasPrefix(m.Text, "/") {
		return ""
	}
	parts := strings.SplitN(m.Text, " ", 2)
	cmd := parts[0][1:] // Remove '/'
	// Remove bot username if present (e.g. /start@mybot)
	if idx := strings.Index(cmd, "@"); idx != -1 {
		cmd = cmd[:idx]
	}
	return cmd
}

func (m *Message) IsCommand() bool {
	if m.Text == "" {
		return false
	}
	return strings.HasPrefix(m.Text, "/")
}

// Update wrapper
type Update struct {
	*models.Update
	Message       *Message
	CallbackQuery *models.CallbackQuery
}
