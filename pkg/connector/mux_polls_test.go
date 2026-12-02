package connector

import (
	"testing"

	"go.mau.fi/mautrix-telegram/pkg/gotd/tg"
)

func TestPollResultsExtra(t *testing.T) {
	if pollResultsExtra(&tg.Poll{}, &tg.PollResults{}) != nil {
		t.Fatal("results without counts must be omitted")
	}
	got := pollResultsExtra(&tg.Poll{Closed: true}, &tg.PollResults{TotalVoters: 3, Results: []tg.PollAnswerVoters{
		{Option: []byte{0}, Voters: 2, Chosen: true}, {Option: []byte{1}, Voters: 1},
	}})
	if got == nil || !got.Closed || got.TotalVoters != 3 || len(got.Answers) != 2 ||
		got.Answers[0].ID != telegramToMatrixAnswerID(nil, []byte{0}) || got.Answers[0].Voters != 2 || !got.Answers[0].Chosen {
		t.Fatalf("results = %+v", got)
	}
	minResults := pollResultsExtra(nil, &tg.PollResults{Min: true, Results: []tg.PollAnswerVoters{{Option: []byte{0}, Voters: 1, Chosen: true}}})
	if minResults.Answers[0].Chosen {
		t.Fatal("a min result cannot claim the user's choice")
	}
}
