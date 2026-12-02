package connector

import (
	"context"
	"errors"
	"fmt"

	"maunium.net/go/mautrix/bridgev2/networkid"

	"go.mau.fi/mautrix-telegram/pkg/connector/ids"
	"go.mau.fi/mautrix-telegram/pkg/connector/store"
	"go.mau.fi/mautrix-telegram/pkg/gotd/tg"
)

// RemoveConnection removes a Telegram user from this account's contacts with
// contacts.deleteContacts. The user is resolved from the stored access hash,
// as when blocking a user.
func (tc *TelegramClient) RemoveConnection(ctx context.Context, userID networkid.UserID) error {
	peerType, id, err := ids.ParseUserID(userID)
	if err != nil {
		return fmt.Errorf("invalid Telegram user ID %q: %w", userID, err)
	} else if peerType != ids.PeerTypeUser || id == 0 {
		return fmt.Errorf("%q is not a Telegram user ID", userID)
	}
	peer, err := tc.getInputPeerUser(ctx, id)
	if errors.Is(err, store.ErrNoAccessHash) {
		return fmt.Errorf("can't resolve Telegram user %d: no access hash known: %w", id, err)
	} else if err != nil {
		return fmt.Errorf("can't resolve Telegram user %d: %w", id, err)
	}
	_, err = tc.client.API().ContactsDeleteContacts(ctx, []tg.InputUserClass{
		&tg.InputUser{UserID: peer.UserID, AccessHash: peer.AccessHash},
	})
	if err != nil {
		return tc.humaniseSendError(fmt.Errorf("failed to delete contact: %w", err))
	}
	return nil
}
