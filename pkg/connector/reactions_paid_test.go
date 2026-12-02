package connector

import (
	"context"
	"testing"

	"go.mau.fi/mautrix-telegram/pkg/gotd/tg"
)

func TestPaidReactionDoesNotFailTheList(t *testing.T) {
	list := []tg.MessagePeerReaction{
		{Reaction: &tg.ReactionEmoji{Emoticon: "👍"}},
		{Reaction: &tg.ReactionPaid{}},
		{Reaction: &tg.ReactionCustomEmoji{DocumentID: 42}},
	}
	ids := reactionCustomEmojiIDs(context.Background(), list)
	if len(ids) != 1 || ids[0] != 42 {
		t.Fatalf("custom emoji IDs = %v", ids)
	}
	if _, _, err := computeEmojiAndID(&tg.ReactionPaid{}, nil); err == nil {
		t.Fatal("a paid reaction is still reported per reaction, so callers skip it")
	}
}
