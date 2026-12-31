package api

import (
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/Einlanzerous/chronicle/internal/api/wire"
	"github.com/Einlanzerous/chronicle/internal/store"
)

// CHRN-149 through the real door and over the real store, because the claim that
// matters is about SQL: no row this route writes satisfies DurableClause.

func (rig *memoDBRig) put(t *testing.T, m store.Memo, change map[string]any) wire.MemoTranscript {
	t.Helper()
	rec := putDevice(rig.h, m.ID.String(), rig.ownerTok, deviceBody(t, change))
	mustStatus(t, rec, http.StatusOK, recordDevice)
	return decodeInto[wire.MemoTranscript](t, rec)
}

// row is the memo's one stored transcript, read past the API: its id, and how
// many rows the memo holds.
func (rig *memoDBRig) row(t *testing.T, m store.Memo) (store.Transcript, int) {
	t.Helper()
	tr, err := rig.st.GetTranscript(rig.ctx, m.ID)
	if err != nil {
		t.Fatalf("GetTranscript: %v", err)
	}
	var n int
	if err := rig.st.Pool().QueryRow(rig.ctx,
		`SELECT count(*) FROM tier2.transcripts WHERE memo_id = $1`, m.ID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return tr, n
}

func TestADeviceTranscriptIsStoredUnderAServerAssignedRunner(t *testing.T) {
	rig := realMemos(t)
	m := rig.memo(t, rig.owner, "a thought, spoken", "capture.ogg")

	got := rig.put(t, m, nil)
	if got.Source != wire.Device || got.Model != "whisper.cpp-android/base.en" || got.Backend != "device" ||
		got.Partial || got.Text != "a thought, spoken" || len(got.Segments) != 1 || got.Segments[0].EndMs != 1440 {
		t.Errorf("answer = %+v", got)
	}
	if got.AudioDurationMs != nil || got.CoveredMs != nil {
		t.Errorf("durations = %v, %v; nothing measured this audio", got.AudioDurationMs, got.CoveredMs)
	}
	first, n := rig.row(t, m)
	if n != 1 || first.Model != "whisper.cpp-android/base.en" || first.Backend != "device" ||
		first.AudioDurationMS != nil || first.CoveredMS != nil {
		t.Errorf("rows = %d, stored = %+v", n, first)
	}

	// A REPLAY is the same row, on the wire and in the table.
	again := rig.put(t, m, nil)
	second, n := rig.row(t, m)
	if !again.TranscribedAt.Equal(got.TranscribedAt) || again.Text != got.Text || second.ID != first.ID || n != 1 {
		t.Errorf("a replay answered %+v; stored id %s then %s, %d rows", again, first.ID, second.ID, n)
	}
}

// The answer is what is stored, never an echo.
func TestAResendAnswersWithTheStoredRow(t *testing.T) {
	rig := realMemos(t)
	m := rig.memo(t, rig.owner, "a thought, spoken", "capture.ogg")

	for _, step := range []struct {
		name, send  string
		sendPartial bool
		want        string
		wantPartial bool
	}{
		{"the first partial", "a tho", true, "a tho", true},
		{"a partial over a partial keeps the first", "a thought", true, "a tho", true},
		{"a complete one upgrades it", "a thought, spoken", false, "a thought, spoken", false},
		{"a partial over a complete changes nothing", "a", true, "a thought, spoken", false},
		{"a second complete one changes nothing", "a thought, misheard", false, "a thought, spoken", false},
	} {
		got := rig.put(t, m, map[string]any{"text": step.send, "partial": step.sendPartial})
		if got.Text != step.want || got.Partial != step.wantPartial {
			t.Errorf("%s: answered %q partial=%v, want %q partial=%v",
				step.name, got.Text, got.Partial, step.want, step.wantPartial)
		}
		stored, n := rig.row(t, m)
		if stored.Text != step.want || stored.Partial != step.wantPartial || n != 1 {
			t.Errorf("%s: stored %q partial=%v in %d rows", step.name, stored.Text, stored.Partial, n)
		}
	}
}

// THE CLAIM THIS DOOR RESTS ON. Every engine it admits, crossed with every model
// name the floor trusts from the estate, on a memo old enough to prune: the audio
// stays. The control in the same sweep is what says the sweep would have taken it.
func TestNoDeviceTranscriptLicensesAPrune(t *testing.T) {
	rig := realMemos(t)
	const window = time.Nanosecond

	estate := rig.memo(t, rig.owner, "the control", "control.ogg")
	rig.transcribe(t, estate, "the control", "whisper.cpp/small.en", false, 1000)

	type variant struct {
		name string
		memo store.Memo
	}
	var variants []variant
	for engine := range deviceRunnerFor {
		for _, model := range []string{"small.en", "medium.en", "large-v3", "base.en"} {
			name := string(engine) + "/" + model
			m := rig.memo(t, rig.owner, name, "capture.ogg")
			rig.put(t, m, map[string]any{"engine": string(engine), "model": model})
			variants = append(variants, variant{name, m})
		}
	}

	rows, err := rig.st.PrunableAudio(rig.ctx, window, 100)
	if err != nil {
		t.Fatalf("PrunableAudio: %v", err)
	}
	prunable := map[uuid.UUID]bool{}
	for _, r := range rows {
		prunable[r.MemoID] = true
	}
	if !prunable[estate.ID] {
		t.Fatal("the control is not prunable, so an absence below would prove nothing")
	}
	for _, v := range variants {
		durable, err := rig.st.HasDurableTranscript(rig.ctx, v.memo.ID)
		if err != nil {
			t.Fatal(err)
		}
		status, _, err := rig.st.RetentionStatus(rig.ctx, v.memo.ID, window)
		if err != nil {
			t.Fatal(err)
		}
		if durable || prunable[v.memo.ID] || status != store.RetentionAwaitingTranscript {
			t.Errorf("%s: durable=%v prunable=%v status=%q; a phone's word would delete the recording",
				v.name, durable, prunable[v.memo.ID], status)
		}
	}
}

func TestTheReadNamesWhoMadeTheTranscript(t *testing.T) {
	rig := realMemos(t)
	m := rig.memo(t, rig.owner, "a thought, spoken", "capture.ogg")
	rig.put(t, m, map[string]any{"text": "what the phone heard"})

	read := func() wire.MemoTranscript {
		t.Helper()
		return decodeInto[wire.MemoTranscript](t,
			rig.get(t, "/transcripts/"+m.ID.String(), rig.ownerTok, "getMemoTranscript", http.StatusOK))
	}
	if got := read(); got.Source != wire.Device || got.Text != "what the phone heard" {
		t.Errorf("with only the phone's row: %+v", got)
	}
	rig.transcribe(t, m, "what the estate heard", "whisper.cpp/small.en", false, 1000)
	if got := read(); got.Source != wire.Estate || got.Text != "what the estate heard" {
		t.Errorf("once the estate has a complete row: %+v", got)
	}
}

func TestADeviceTranscriptChangesNothingAboutTheMemo(t *testing.T) {
	rig := realMemos(t)
	path := []string{store.StateCaptured, store.StateQueued, store.StateTranscribing, store.StateTranscribed, store.StateHeld}
	for _, steps := range []int{0, 3, 4} {
		state := path[steps]
		m := rig.memo(t, rig.owner, "in "+state, "capture.ogg")
		for i := range steps {
			reason := ""
			if path[i+1] == store.StateHeld {
				reason = "routing ambiguous"
			}
			if _, err := rig.st.AdvanceMemoState(rig.ctx, m.ID, path[i], path[i+1], reason); err != nil {
				t.Fatalf("%s -> %s: %v", path[i], path[i+1], err)
			}
		}
		before, err := rig.st.GetMemo(rig.ctx, m.ID)
		if err != nil {
			t.Fatal(err)
		}
		if before.State != state {
			t.Fatalf("fixture is %q, want %q", before.State, state)
		}
		rig.put(t, m, nil)
		after, err := rig.st.GetMemo(rig.ctx, m.ID)
		if err != nil {
			t.Fatal(err)
		}
		if after.State != before.State || after.Retention != before.Retention || after.AudioPrunedAt != nil {
			t.Errorf("%s: before %+v, after %+v", state, before, after)
		}
	}
}
