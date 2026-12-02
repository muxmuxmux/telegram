package connector

import (
	"context"

	"github.com/rs/zerolog"
	"maunium.net/go/mautrix/bridgev2"
	"maunium.net/go/mautrix/bridgev2/database"
	"maunium.net/go/mautrix/bridgev2/networkid"
	"maunium.net/go/mautrix/bridgev2/simplevent"
	"maunium.net/go/mautrix/event"

	"go.mau.fi/mautrix-telegram/pkg/connector/ids"
	"go.mau.fi/mautrix-telegram/pkg/gotd/tg"
)

// pollResultsKey carries a poll's aggregate results, as Telegram delivers them, for mux.
const pollResultsKey = "io.most.poll.results"

type pollAnswerResult struct {
	ID     string `json:"id"`
	Voters int    `json:"voters"`
	Chosen bool   `json:"chosen,omitempty"`
}

type pollResults struct {
	TotalVoters int                `json:"total_voters"`
	Closed      bool               `json:"closed,omitempty"`
	Answers     []pollAnswerResult `json:"answers"`
}

// pollResultsExtra converts Telegram's poll results, or returns nil when they carry no counts
// (results hidden until the poll closes, or not loaded).
func pollResultsExtra(poll *tg.Poll, results *tg.PollResults) *pollResults {
	if results == nil || len(results.Results) == 0 {
		return nil
	}
	out := &pollResults{TotalVoters: results.TotalVoters, Answers: make([]pollAnswerResult, 0, len(results.Results))}
	if poll != nil {
		out.Closed = poll.Closed
	}
	for _, answer := range results.Results {
		out.Answers = append(out.Answers, pollAnswerResult{
			ID:     telegramToMatrixAnswerID(nil, answer.Option),
			Voters: answer.Voters,
			// A min result omits the user's own choice.
			Chosen: answer.Chosen && !results.Min,
		})
	}
	return out
}

// onMessagePoll applies Telegram's newer poll results to the existing poll message as a quiet
// edit that replaces the results it carries. Nothing is sent to Telegram.
func (tc *TelegramClient) onMessagePoll(ctx context.Context, update *tg.UpdateMessagePoll) error {
	if update.Peer == nil || update.MsgID == 0 {
		zerolog.Ctx(ctx).Debug().Int64("poll_id", update.PollID).Msg("Poll results without a message")
		return nil
	}
	poll, hasPoll := update.GetPoll()
	var pollPtr *tg.Poll
	if hasPoll {
		pollPtr = &poll
	}
	results := pollResultsExtra(pollPtr, &update.Results)
	if results == nil && !(hasPoll && poll.Closed) {
		return nil
	}
	if results == nil {
		results = &pollResults{Closed: true, Answers: []pollAnswerResult{}}
	}
	res := tc.main.Bridge.QueueRemoteEvent(tc.userLogin, &simplevent.Message[*tg.UpdateMessagePoll]{
		EventMeta: simplevent.EventMeta{
			Type:      bridgev2.RemoteEventEdit,
			PortalKey: tc.makePortalKeyFromPeer(update.Peer, update.TopMsgID),
			Sender:    bridgev2.EventSender{ForceEditOrigSender: true},
			LogContext: func(c zerolog.Context) zerolog.Context {
				return c.Str("tg_event", "updateMessagePoll").Int("msg_id", update.MsgID)
			},
		},
		TargetMessage: ids.MakeMessageID(update.Peer, update.MsgID),
		Data:          update,
		ConvertEditFunc: func(ctx context.Context, portal *bridgev2.Portal, intent bridgev2.MatrixAPI, existing []*database.Message, data *tg.UpdateMessagePoll) (*bridgev2.ConvertedEdit, error) {
			var target *database.Message
			for _, part := range existing {
				if part.Metadata.(*MessageMetadata).Poll != nil || target == nil {
					target = part
				}
			}
			if target == nil {
				return nil, bridgev2.ErrIgnoringRemoteEvent
			}
			var part *bridgev2.ConvertedEditPart
			if hasPoll {
				converted := tc.convertPoll(ctx, &tg.MessageMediaPoll{Poll: poll, Results: data.Results})
				if converted.Extra == nil {
					converted.Extra = map[string]any{}
				}
				converted.Extra[pollResultsKey] = results
				part = converted.ToEditPart(target)
			} else {
				part = &bridgev2.ConvertedEditPart{
					Part:    target,
					Type:    event.EventMessage,
					Content: &event.MessageEventContent{MsgType: event.MsgText},
					Extra:   map[string]any{pollResultsKey: results},
				}
			}
			part.TopLevelExtra = map[string]any{"com.beeper.dont_render_edited": true}
			return &bridgev2.ConvertedEdit{ModifiedParts: []*bridgev2.ConvertedEditPart{part}}, nil
		},
	})
	return resultToError(res)
}

// groupReadOutbox reports that someone read the user's messages up to maxID in a group or
// channel. Telegram does not say who, so it is only a "read" tick (mux chat-networks.md).
func (tc *TelegramClient) groupReadOutbox(ctx context.Context, portalKey networkid.PortalKey, maxID int) {
	if handle := tc.main.GroupReadOutbox; handle != nil && maxID > 0 {
		handle(ctx, tc.userLogin, portalKey, ids.MakeMessageID(portalKey, maxID))
	}
}
