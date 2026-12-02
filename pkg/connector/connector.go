// mautrix-telegram - A Matrix-Telegram puppeting bridge.
// Copyright (C) 2024 Sumner Evans
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

package connector

import (
	"context"

	"go.mau.fi/util/dbutil"
	"maunium.net/go/mautrix/bridgev2"
	"maunium.net/go/mautrix/bridgev2/commands"
	"maunium.net/go/mautrix/bridgev2/networkid"

	"go.mau.fi/mautrix-telegram/pkg/connector/store"
	"go.mau.fi/mautrix-telegram/pkg/gotd/tg"
)

type TelegramConnector struct {
	// StoryUpdates receives story events on the account's update dispatcher.
	// Set before starting the connector. The callback must not make Telegram RPCs.
	StoryUpdates func(context.Context, *bridgev2.UserLogin, tg.Entities, tg.UpdateClass)
	// GroupReadOutbox receives "someone read up to this message" in basic groups and channels,
	// which names no reader. Set before starting the connector. It must not make Telegram RPCs.
	GroupReadOutbox func(ctx context.Context, login *bridgev2.UserLogin, portal networkid.PortalKey, upTo networkid.MessageID)
	// CallUpdates receives a 1:1 call's state after it rang: "answered" when a session accepted
	// it, "ended" when it was discarded. callID matches the ringing message's most.call_id. It
	// is read-only and must not make Telegram RPCs.
	CallUpdates func(ctx context.Context, login *bridgev2.UserLogin, callID string, state string)
	// ChatLookObserver optionally receives groups' and channels' theme and wallpaper (chatlook.go).
	ChatLookObserver ChatLookObserver

	Bridge *bridgev2.Bridge
	Config TelegramConfig
	Store  *store.Container

	useDirectMedia bool
	maxFileSize    int64
}

var _ bridgev2.NetworkConnector = (*TelegramConnector)(nil)
var _ bridgev2.MaxFileSizeingNetwork = (*TelegramConnector)(nil)

func (tc *TelegramConnector) Init(bridge *bridgev2.Bridge) {
	tc.Store = store.NewStore(bridge.DB.Database, dbutil.ZeroLogger(bridge.Log.With().Str("db_section", "telegram").Logger()))
	tc.Bridge = bridge
	tc.Bridge.Commands.(*commands.Processor).AddHandlers(cmdSyncChats, cmdEmojiPack, cmdUpgrade, cmdJoin)
}

func (tc *TelegramConnector) Start(ctx context.Context) error {
	return tc.Store.Upgrade(ctx)
}

func (tc *TelegramConnector) PreSplitPortalMigrate(ctx context.Context) error {
	return tc.Store.Upgrade(ctx)
}

func (tc *TelegramConnector) LoadUserLogin(ctx context.Context, login *bridgev2.UserLogin) (err error) {
	login.Client, err = NewTelegramClient(ctx, tc, login)
	return
}

func (tc *TelegramConnector) SetMaxFileSize(maxSize int64) {
	tc.maxFileSize = maxSize
}

func (tc *TelegramConnector) GetName() bridgev2.BridgeName {
	return bridgev2.BridgeName{
		DisplayName:          "Telegram",
		NetworkURL:           "https://telegram.org/",
		NetworkIcon:          "mxc://maunium.net/tJCRmUyJDsgRNgqhOgoiHWbX",
		NetworkID:            "telegram",
		BeeperBridgeType:     "telegram",
		DefaultPort:          29317,
		DefaultCommandPrefix: "!tg",
	}
}
