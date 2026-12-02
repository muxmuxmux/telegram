package connector

import (
	"context"
	"testing"

	"maunium.net/go/mautrix/bridgev2/networkid"
)

func TestRemoveConnectionRejectsNonUserIDs(t *testing.T) {
	tc := &TelegramClient{}
	for _, id := range []networkid.UserID{"", "not-a-number", "channel-1234567", "0"} {
		if err := tc.RemoveConnection(context.Background(), id); err == nil {
			t.Fatalf("RemoveConnection(%q) must fail", id)
		}
	}
}
