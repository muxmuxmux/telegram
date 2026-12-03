package connector

import (
	"context"
	"errors"
	"fmt"
	"strings"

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

// AddConnection adds a Telegram user to this account's contacts with
// contacts.addContact. The user is resolved from the stored access hash, as in
// RemoveConnection. The contact name is the bridged ghost's display name, or
// the user's own first and last name when the ghost has no usable name. No
// phone number is sent and the account's own phone number is never shared.
func (tc *TelegramClient) AddConnection(ctx context.Context, userID networkid.UserID) error {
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
	var ghostName string
	var ghostDeleted bool
	ghost, err := tc.main.Bridge.GetExistingGhostByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("failed to get ghost for Telegram user %d: %w", id, err)
	} else if ghost != nil {
		ghostName = ghost.Name
		if meta, ok := ghost.Metadata.(*GhostMetadata); ok && meta != nil {
			ghostDeleted = meta.Deleted
		}
	}
	var user *tg.User
	if strings.TrimSpace(ghostName) == "" || ghostDeleted {
		userClass, err := tc.getSingleUser(ctx, id)
		if err != nil {
			return fmt.Errorf("failed to get Telegram user %d: %w", id, err)
		}
		user, _ = userClass.(*tg.User)
	}
	firstName, lastName, err := contactNameFor(ghostName, ghostDeleted, user)
	if err != nil {
		return fmt.Errorf("can't add Telegram user %d as a contact: %w", id, err)
	}
	_, err = tc.client.API().ContactsAddContact(ctx, &tg.ContactsAddContactRequest{
		AddPhonePrivacyException: false,
		ID:                       &tg.InputUser{UserID: peer.UserID, AccessHash: peer.AccessHash},
		FirstName:                firstName,
		LastName:                 lastName,
		Phone:                    "",
	})
	if err != nil {
		return tc.humaniseSendError(fmt.Errorf("failed to add contact: %w", err))
	}
	return nil
}

var errNoContactName = errors.New("no name is known for this user; open the chat with them first")

// contactNameFor picks the first and last name for contacts.addContact. A
// stored, non-deleted ghost name is sent whole as the first name. Otherwise the
// user's own first and last name are used. A placeholder name is never sent.
func contactNameFor(ghostName string, ghostDeleted bool, user *tg.User) (firstName, lastName string, err error) {
	if name := strings.TrimSpace(ghostName); name != "" && !ghostDeleted {
		return name, "", nil
	}
	if user != nil && !user.Deleted {
		firstName = strings.TrimSpace(user.FirstName)
		lastName = strings.TrimSpace(user.LastName)
		if firstName == "" && lastName != "" {
			firstName, lastName = lastName, ""
		}
		if firstName != "" {
			return firstName, lastName, nil
		}
	}
	return "", "", errNoContactName
}
