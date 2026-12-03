package connector

import (
	"context"
	"testing"

	"maunium.net/go/mautrix/bridgev2/networkid"

	"go.mau.fi/mautrix-telegram/pkg/gotd/tg"
)

func TestRemoveConnectionRejectsNonUserIDs(t *testing.T) {
	tc := &TelegramClient{}
	for _, id := range []networkid.UserID{"", "not-a-number", "channel-1234567", "0"} {
		if err := tc.RemoveConnection(context.Background(), id); err == nil {
			t.Fatalf("RemoveConnection(%q) must fail", id)
		}
	}
}

func TestAddConnectionRejectsNonUserIDs(t *testing.T) {
	tc := &TelegramClient{}
	for _, id := range []networkid.UserID{"", "not-a-number", "channel-1234567", "0"} {
		if err := tc.AddConnection(context.Background(), id); err == nil {
			t.Fatalf("AddConnection(%q) must fail", id)
		}
	}
}

func TestContactNameFor(t *testing.T) {
	for _, tt := range []struct {
		name      string
		ghostName string
		deleted   bool
		user      *tg.User
		first     string
		last      string
		wantErr   bool
	}{
		{name: "ghost name", ghostName: " Alice Example ", first: "Alice Example"},
		{name: "ghost name wins over user", ghostName: "Alice Example", user: &tg.User{FirstName: "Bob"}, first: "Alice Example"},
		{name: "user names", user: &tg.User{FirstName: "Bob", LastName: "Example"}, first: "Bob", last: "Example"},
		{name: "user last name only", user: &tg.User{LastName: "Example"}, first: "Example"},
		{name: "deleted ghost uses user", ghostName: "Deleted account 1234567", deleted: true, user: &tg.User{FirstName: "Bob"}, first: "Bob"},
		{name: "no names", wantErr: true},
		{name: "blank ghost and nil user", ghostName: "   ", wantErr: true},
		{name: "blank user names", user: &tg.User{FirstName: " ", LastName: ""}, wantErr: true},
		{name: "deleted user", user: &tg.User{FirstName: "Bob", Deleted: true}, wantErr: true},
		{name: "deleted ghost without user", ghostName: "Deleted account 1234567", deleted: true, wantErr: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			first, last, err := contactNameFor(tt.ghostName, tt.deleted, tt.user)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got %q %q", first, last)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if first != tt.first || last != tt.last {
				t.Fatalf("got %q %q, want %q %q", first, last, tt.first, tt.last)
			}
		})
	}
}
