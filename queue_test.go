package main

import (
	"context"
	"testing"
	"time"

	"github.com/mymmrac/telego"
)

func TestTelegramChatName(t *testing.T) {
	tests := []struct {
		name string
		chat telego.Chat
		want string
	}{
		{
			name: "chat title takes precedence",
			chat: telego.Chat{Title: "Team Chat", FirstName: "Alice", Username: "alice"},
			want: "Team Chat",
		},
		{
			name: "private chat full name",
			chat: telego.Chat{FirstName: "Alice", LastName: "Smith"},
			want: "Alice Smith",
		},
		{
			name: "private chat first name only",
			chat: telego.Chat{FirstName: "Alice", Username: "alice"},
			want: "Alice",
		},
		{
			name: "username fallback",
			chat: telego.Chat{Username: "alice"},
			want: "@alice",
		},
		{
			name: "empty chat metadata",
			chat: telego.Chat{Type: telego.ChatTypePrivate},
			want: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := telegramChatName(tt.chat); got != tt.want {
				t.Fatalf("telegramChatName() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestTelegramQueueFlow(t *testing.T) {
	tp := &TelegramPlugin{
		channels:     make(map[string]struct{}),
		idleTimers:   make(map[string]*time.Timer),
		queues:       make(map[string][]telego.Update),
		isProcessing: make(map[string]bool),
	}

	tp.setChannel("123456")
	tp.clearChannel("123456")
	if tp.hasChannel("123456") {
		t.Fatalf("expected channel not to exist")
	}

	// Test processQueue with empty queue terminates loop immediately
	tp.processQueue(context.Background(), "123456")
	tp.mu.Lock()
	processing := tp.isProcessing["123456"]
	tp.mu.Unlock()
	if processing {
		t.Fatalf("expected processing=false for empty queue")
	}
}
