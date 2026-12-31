package store

import (
	"errors"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// CHRN-149: the phone's transcripts, at the store. The sets and the SQL that
// names them need no database; the rest does.

func TestDeviceRunnersAreNeverSufficientRunners(t *testing.T) {
	for _, r := range DeviceRunners {
		if slices.Contains(SufficientRunners, r) {
			t.Errorf("%q is in both sets: a phone's transcript would license deleting its own audio", r)
		}
		if !regexp.MustCompile(`^[a-z0-9][a-z0-9.-]*$`).MatchString(r) {
			t.Errorf("%q would need quoting in deviceRunnerList", r)
		}
		if !(Transcript{Model: r + "/small.en"}).FromDevice() {
			t.Errorf("%q is not recognised as a device row", r)
		}
	}
	for _, m := range []string{"whisper.cpp/small.en", "faster-whisper/large-v3", "small.en", "x/whisper.cpp-android"} {
		if (Transcript{Model: m}).FromDevice() {
			t.Errorf("%q read as a device row", m)
		}
	}
}

func TestTheDeviceRowSQLNamesExactlyTheDeviceRunners(t *testing.T) {
	for _, sql := range []string{deviceRowSQL, deviceRow("t")} {
		var named []string
		_, list, _ := strings.Cut(sql, " IN ")
		for _, m := range regexp.MustCompile(`'([^']*)'`).FindAllStringSubmatch(list, -1) {
			named = append(named, m[1])
		}
		if !slices.Equal(named, DeviceRunners) {
			t.Errorf("%s names %v, DeviceRunners = %v", sql, named, DeviceRunners)
		}
	}
}

func TestRecordDeviceTranscriptRefusesWhatCouldPassTheFloor(t *testing.T) {
	s, ctx := newTestStore(t)
	m := newTranscribableMemo(t, s, ctx, "device-refused@example.test")

	for _, c := range []struct{ name, runner, model string }{
		{"the estate's runner", "whisper.cpp", "small.en"},
		{"no runner", "", "small.en"},
		{"an unknown runner", "android-speech", "small.en"},
		{"a model with a slash", DeviceRunnerWhisperCpp, "x/small.en"},
		{"no model", DeviceRunnerWhisperCpp, ""},
		{"an upper-case model", DeviceRunnerWhisperCpp, "Small.en"},
		{"a model of 65 characters", DeviceRunnerWhisperCpp, strings.Repeat("a", 65)},
		{"a model with a trailing newline", DeviceRunnerWhisperCpp, "small.en\n"},
	} {
		_, err := s.RecordDeviceTranscript(ctx, DeviceTranscriptInput{
			MemoID: m.ID, Runner: c.runner, Model: c.model, Text: "x",
		})
		if !errors.Is(err, ErrNotDeviceRunner) {
			t.Errorf("%s: err = %v, want ErrNotDeviceRunner", c.name, err)
		}
	}
	if _, err := s.GetTranscript(ctx, m.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("a refused transcript left a row: err = %v", err)
	}
	if _, err := s.RecordDeviceTranscript(ctx, DeviceTranscriptInput{
		MemoID: uuid.New(), Runner: DeviceRunnerWhisperCpp, Model: "base.en",
	}); !errors.Is(err, ErrNotFound) {
		t.Errorf("a memo that does not exist: err = %v, want ErrNotFound", err)
	}
}

// Which row is shown, and that the two durations describe that same row.
func TestTheEstatesTranscriptIsShownBeforeThePhones(t *testing.T) {
	s, ctx := newTestStore(t)
	owner, err := s.GetOwner(ctx)
	if err != nil {
		t.Fatal(err)
	}

	type row struct {
		device, partial bool
	}
	estate, estatePartial := row{}, row{partial: true}
	device, devicePartial := row{device: true}, row{device: true, partial: true}
	for _, c := range []struct {
		name       string
		rows       []row
		wantDevice bool
	}{
		{"complete both, estate last", []row{device, estate}, false},
		{"complete both, phone last", []row{estate, device}, false},
		{"partial estate, complete phone", []row{estatePartial, device}, true},
		{"complete phone, then partial estate", []row{device, estatePartial}, true},
		{"partial both, estate last", []row{devicePartial, estatePartial}, false},
		{"partial both, phone last", []row{estatePartial, devicePartial}, false},
		{"phone only", []row{device}, true},
	} {
		m := newTranscribableMemo(t, s, ctx, strings.ReplaceAll(c.name, " ", "-")+"@example.test")
		for _, r := range c.rows {
			var err error
			if r.device {
				_, err = s.RecordDeviceTranscript(ctx, DeviceTranscriptInput{
					MemoID: m.ID, Runner: DeviceRunnerWhisperCpp, Model: "base.en", Partial: r.partial, Text: "phone",
				})
			} else {
				ms := int64(60000)
				_, err = s.RecordTranscript(ctx, TranscriptInput{
					MemoID: m.ID, Model: "whisper.cpp/small.en", Backend: "vulkan", Partial: r.partial, Text: "estate",
					AudioDurationMS: &ms,
				})
			}
			if err != nil {
				t.Fatalf("%s: %v", c.name, err)
			}
		}

		tr, err := s.GetTranscript(ctx, m.ID)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if tr.FromDevice() != c.wantDevice {
			t.Errorf("%s: shown = %s, want the phone's = %v", c.name, tr.Model, c.wantDevice)
		}

		same := func(where string, got *int64) {
			if (got == nil) != (tr.AudioDurationMS == nil) || (got != nil && *got != *tr.AudioDurationMS) {
				t.Errorf("%s: %s says %v and the shown row says %v", c.name, where, got, tr.AudioDurationMS)
			}
		}
		ms, err := s.TranscriptAudioDuration(ctx, m.ID)
		if err != nil {
			t.Fatal(err)
		}
		same("TranscriptAudioDuration", ms)

		from := StateCaptured
		for _, to := range []string{StateQueued, StateTranscribing, StateTranscribed} {
			if _, err := s.AdvanceMemoState(ctx, m.ID, from, to, ""); err != nil {
				t.Fatal(err)
			}
			from = to
		}
		if _, err := s.HoldForTriage(ctx, m.ID, owner.ID, "later"); err != nil {
			t.Fatal(err)
		}
		deferred, err := s.DeferredMemos(ctx, m.AuthorID, 10)
		if err != nil {
			t.Fatal(err)
		}
		if len(deferred) != 1 {
			t.Fatalf("%s: %d deferred memos, want 1", c.name, len(deferred))
		}
		same("the deferred list", deferred[0].TranscriptDurationMS)
	}
}

// The partial list is about the ESTATE's pass, in both directions.
func TestPartialTranscriptsIgnoresThePhone(t *testing.T) {
	s, ctx := newTestStore(t)
	send := func(m Memo, partial bool) {
		t.Helper()
		if _, err := s.RecordDeviceTranscript(ctx, DeviceTranscriptInput{
			MemoID: m.ID, Runner: DeviceRunnerWhisperCpp, Model: "base.en", Partial: partial, Text: "phone",
		}); err != nil {
			t.Fatal(err)
		}
	}

	unfinished := newTranscribableMemo(t, s, ctx, "estate-partial@example.test")
	if _, err := s.RecordTranscript(ctx, TranscriptInput{
		MemoID: unfinished.ID, Model: "whisper.cpp/small.en", Backend: "vulkan", Partial: true, Text: "est",
	}); err != nil {
		t.Fatal(err)
	}
	send(unfinished, false)
	send(newTranscribableMemo(t, s, ctx, "phone-partial@example.test"), true)

	total, list, err := s.PartialTranscripts(ctx, 10)
	if err != nil {
		t.Fatal(err)
	}
	if total != 1 || len(list) != 1 || list[0].MemoID != unfinished.ID || list[0].Model != "whisper.cpp/small.en" {
		t.Errorf("total = %d, list = %+v; want only the memo whose estate pass is partial", total, list)
	}
}
