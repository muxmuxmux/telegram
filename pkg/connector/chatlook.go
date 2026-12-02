package connector

import (
	"context"
	"sync"
	"time"

	"github.com/rs/zerolog"
	"maunium.net/go/mautrix/bridgev2"

	"go.mau.fi/mautrix-telegram/pkg/gotd/tg"
)

// ChatLook is how Telegram draws a group or channel: its chat theme and wallpaper colours. Colours
// are 0xRRGGBB. Background is the wallpaper gradient, top to bottom; Bubble the user's own message
// colours. Both are empty when the chat has no theme or wallpaper.
type ChatLook struct {
	ThemeEmoticon string
	Background    []int
	Bubble        []int
}

// ChatLookObserver, when set, receives the look of each group and channel whose full info the
// connector reads. It must return quickly.
type ChatLookObserver func(ctx context.Context, login *bridgev2.UserLogin, portal *bridgev2.Portal, look ChatLook)

// chatThemes is the account's chat theme catalogue, read once per session (account.getChatThemes).
type chatThemes struct {
	mu      sync.Mutex
	themes  map[string]tg.Theme
	fetched time.Time
}

// chatThemeRetry is how long a failed catalogue read waits before the next chat asks again.
const chatThemeRetry = time.Hour

func (tc *TelegramClient) chatTheme(ctx context.Context, emoticon string) (tg.Theme, bool) {
	tc.themes.mu.Lock()
	defer tc.themes.mu.Unlock()
	if tc.themes.themes == nil && time.Since(tc.themes.fetched) > chatThemeRetry {
		tc.themes.fetched = time.Now()
		res, err := tc.client.API().AccountGetChatThemes(ctx, 0)
		if err != nil {
			zerolog.Ctx(ctx).Debug().Err(err).Msg("Failed to read the chat theme catalogue")
		} else if list, ok := res.(*tg.AccountThemes); ok {
			tc.themes.themes = make(map[string]tg.Theme, len(list.Themes))
			for _, t := range list.Themes {
				if t.Emoticon != "" {
					tc.themes.themes[t.Emoticon] = t
				}
			}
		}
	}
	t, ok := tc.themes.themes[emoticon]
	return t, ok
}

// wallpaperColors reads a wallpaper's background colours, or none.
func wallpaperColors(w tg.WallPaperClass) []int {
	var settings tg.WallPaperSettings
	switch wp := w.(type) {
	case *tg.WallPaper:
		settings = wp.Settings
	case *tg.WallPaperNoFile:
		settings = wp.Settings
	default:
		return nil
	}
	var out []int
	for _, get := range []func() (int, bool){settings.GetBackgroundColor, settings.GetSecondBackgroundColor,
		settings.GetThirdBackgroundColor, settings.GetFourthBackgroundColor} {
		if c, ok := get(); ok {
			out = append(out, c&0xFFFFFF)
		}
	}
	return out
}

// themeLook picks the day settings of a chat theme, else its first ones.
func themeLook(t tg.Theme) (background, bubble []int) {
	var pick *tg.ThemeSettings
	for i := range t.Settings {
		switch t.Settings[i].BaseTheme.(type) {
		case *tg.BaseThemeDay, *tg.BaseThemeClassic:
			pick = &t.Settings[i]
		}
		if pick != nil {
			break
		}
	}
	if pick == nil && len(t.Settings) > 0 {
		pick = &t.Settings[0]
	}
	if pick == nil {
		return nil, nil
	}
	if w, ok := pick.GetWallpaper(); ok {
		background = wallpaperColors(w)
	}
	if len(background) == 0 {
		background = []int{pick.AccentColor & 0xFFFFFF}
	}
	if colors, ok := pick.GetMessageColors(); ok {
		for _, c := range colors {
			bubble = append(bubble, c&0xFFFFFF)
		}
	}
	if len(bubble) == 0 {
		if c, ok := pick.GetOutboxAccentColor(); ok {
			bubble = []int{c & 0xFFFFFF}
		}
	}
	return background, bubble
}

// chatLookOf reads a full chat's theme and wallpaper. A channel's own wallpaper wins over its theme's.
func (tc *TelegramClient) chatLookOf(ctx context.Context, full tg.ChatFullClass) ChatLook {
	var look ChatLook
	type themed interface {
		GetThemeEmoticon() (string, bool)
	}
	if t, ok := full.(themed); ok {
		look.ThemeEmoticon, _ = t.GetThemeEmoticon()
	}
	if look.ThemeEmoticon != "" {
		if theme, ok := tc.chatTheme(ctx, look.ThemeEmoticon); ok {
			look.Background, look.Bubble = themeLook(theme)
		}
	}
	if channel, ok := full.(*tg.ChannelFull); ok {
		if w, ok := channel.GetWallpaper(); ok {
			if colors := wallpaperColors(w); len(colors) > 0 {
				look.Background = colors
			}
		}
	}
	return look
}

// attachChatLook reports a group's or channel's look once the portal is known.
func (tc *TelegramClient) attachChatLook(ctx context.Context, info *bridgev2.ChatInfo, fullChat *tg.MessagesChatFull) {
	observer := tc.main.ChatLookObserver
	if observer == nil || info == nil || fullChat == nil {
		return
	}
	look := tc.chatLookOf(ctx, fullChat.FullChat)
	login := tc.userLogin
	info.ExtraUpdates = bridgev2.MergeExtraUpdaters(info.ExtraUpdates, func(ctx context.Context, portal *bridgev2.Portal) bool {
		observer(ctx, login, portal, look)
		return false
	})
}

// UserChatLook reads a direct chat's look from the other user's full profile, which the caller
// fetched: its chat theme (resolved through the session's catalogue) and its wallpaper, which wins.
func (tc *TelegramClient) UserChatLook(ctx context.Context, full *tg.UserFull) ChatLook {
	var look ChatLook
	if full == nil {
		return look
	}
	if theme, ok := full.GetTheme(); ok {
		if t, ok := theme.(*tg.ChatTheme); ok {
			look.ThemeEmoticon = t.Emoticon
		}
	}
	if look.ThemeEmoticon != "" {
		if theme, ok := tc.chatTheme(ctx, look.ThemeEmoticon); ok {
			look.Background, look.Bubble = themeLook(theme)
		}
	}
	if w, ok := full.GetWallpaper(); ok {
		if colors := wallpaperColors(w); len(colors) > 0 {
			look.Background = colors
		}
	}
	return look
}
