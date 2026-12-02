package connector

import (
	"context"
	"testing"

	"go.mau.fi/mautrix-telegram/pkg/gotd/tg"
)

func TestChatLookReadsThemeAndWallpaperColours(t *testing.T) {
	var ws tg.WallPaperSettings
	ws.SetBackgroundColor(0x112233)
	ws.SetSecondBackgroundColor(0x445566)
	if got := wallpaperColors(&tg.WallPaperNoFile{Settings: ws}); len(got) != 2 || got[0] != 0x112233 || got[1] != 0x445566 {
		t.Fatalf("wallpaper colours = %x", got)
	}
	if wallpaperColors(nil) != nil {
		t.Fatal("no wallpaper, no colours")
	}

	night := tg.ThemeSettings{BaseTheme: &tg.BaseThemeNight{}, AccentColor: 0x000001}
	day := tg.ThemeSettings{BaseTheme: &tg.BaseThemeDay{}, AccentColor: 0x0000FF}
	day.SetMessageColors([]int{0xFF8800, 0xFF0088})
	day.SetWallpaper(&tg.WallPaperNoFile{Settings: ws})
	bg, bubble := themeLook(tg.Theme{Emoticon: "🌊", Settings: []tg.ThemeSettings{night, day}})
	if len(bg) != 2 || bg[0] != 0x112233 || len(bubble) != 2 || bubble[0] != 0xFF8800 {
		t.Fatalf("day settings: bg %x bubble %x", bg, bubble)
	}
	plain := tg.ThemeSettings{BaseTheme: &tg.BaseThemeTinted{}, AccentColor: 0x00FF00}
	plain.SetOutboxAccentColor(0x0000AA)
	if bg, bubble = themeLook(tg.Theme{Settings: []tg.ThemeSettings{plain}}); len(bg) != 1 || bg[0] != 0x00FF00 || len(bubble) != 1 || bubble[0] != 0x0000AA {
		t.Fatalf("fallbacks: bg %x bubble %x", bg, bubble)
	}

	// A channel's own wallpaper wins; a chat without a theme reads none, without asking Telegram.
	tc := &TelegramClient{}
	channel := &tg.ChannelFull{}
	channel.SetWallpaper(&tg.WallPaperNoFile{Settings: ws})
	if look := tc.chatLookOf(context.Background(), channel); look.ThemeEmoticon != "" || len(look.Background) != 2 {
		t.Fatalf("channel wallpaper look = %+v", look)
	}
	if look := tc.chatLookOf(context.Background(), &tg.ChatFull{}); look.ThemeEmoticon != "" || look.Background != nil {
		t.Fatalf("plain chat look = %+v", look)
	}
}

func TestUserChatLookReadsTheDirectChatsWallpaper(t *testing.T) {
	var ws tg.WallPaperSettings
	ws.SetBackgroundColor(0xABCDEF)
	full := &tg.UserFull{}
	full.SetWallpaper(&tg.WallPaperNoFile{Settings: ws})
	tc := &TelegramClient{}
	if look := tc.UserChatLook(context.Background(), full); len(look.Background) != 1 || look.Background[0] != 0xABCDEF {
		t.Fatalf("direct chat wallpaper: %+v", look)
	}
	if look := tc.UserChatLook(context.Background(), nil); look.Background != nil {
		t.Fatalf("no profile, no look: %+v", look)
	}
}
