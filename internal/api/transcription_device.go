package api

import (
	"context"
	"errors"
	"net/http"

	"github.com/google/uuid"

	"github.com/Einlanzerous/chronicle/internal/api/wire"
	"github.com/Einlanzerous/chronicle/internal/store"
)

// The phone's own transcript (CHRN-149, row 2 of CHRN-81's plan).
//
// THIS DOOR CANNOT WRITE A ROW THE PRUNER ACCEPTS. The client names an engine and
// never a runner; the map below turns it into one of store.DeviceRunners, and
// store.RecordDeviceTranscript refuses anything else whoever calls it. The file
// is named `transcription_device` so that `sensitive_paths` in pr-review.yml
// matches it.

// maxDeviceTranscriptBody bounds the body. Forty minutes of speech is about
// 36 KB of text, and its segments roughly triple that.
const maxDeviceTranscriptBody = 1 << 20

// deviceRunnerFor is the wire's engine -> the runner its transcripts are stored
// under. Closed: an engine missing here is refused. A test holds it equal to the
// document's enum on one side and store.DeviceRunners on the other.
var deviceRunnerFor = map[wire.DeviceTranscriptRequestEngine]string{
	wire.WhisperCppAndroid: store.DeviceRunnerWhisperCpp,
}

// deviceTranscriptBody is wire.DeviceTranscriptRequest with pointers. The
// generated type cannot tell an absent `partial` from `false`, and `false` would
// store an unfinished transcript as complete, which no later send can upgrade.
// An absent `engine` is a client bug, and must not read as unknown_engine, which
// tells the phone to wait for a newer server. A nil Segments is absent or null;
// `[]` decodes to an empty slice. A test holds the two types' keys equal.
type deviceTranscriptBody struct {
	Engine   *wire.DeviceTranscriptRequestEngine `json:"engine"`
	Model    string                              `json:"model"`
	Partial  *bool                               `json:"partial"`
	Text     *string                             `json:"text"`
	Segments []wire.TranscriptSegment            `json:"segments"`
}

// RecordDeviceTranscript stores a transcript the phone made and answers the row
// that is now stored, which on a re-send may be the earlier one.
//
// The order is RaiseMemoRetention's: a malformed request is refused whoever sent
// it, before anything about the memo is read.
func (a *api) RecordDeviceTranscript(w http.ResponseWriter, r *http.Request, memoID wire.MemoId) {
	if a.memosUnavailable(w) {
		return
	}
	var req deviceTranscriptBody
	if !decodeJSONLimit(w, r, &req, maxDeviceTranscriptBody) {
		return
	}
	if req.Engine == nil || req.Partial == nil || req.Text == nil || req.Segments == nil {
		writeError(w, http.StatusBadRequest, codeMissingField,
			"engine, partial, text and segments are all required, and none may be null")
		return
	}
	runner, ok := deviceRunnerFor[*req.Engine]
	if !ok {
		writeError(w, http.StatusUnprocessableEntity, codeUnknownEngine,
			"this server does not accept transcripts from that engine")
		return
	}
	if !store.ValidDeviceModel(req.Model) {
		writeError(w, http.StatusUnprocessableEntity, codeInvalidModel,
			"model must be a bare model name")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), memoTimeout)
	defer cancel()

	m, ok := a.authoredMemo(w, r, ctx, memoID)
	if !ok {
		return
	}

	segments := make([]store.Segment, 0, len(req.Segments))
	for _, s := range req.Segments {
		segments = append(segments, store.Segment{StartMS: s.StartMs, EndMS: s.EndMs, Text: s.Text})
	}
	t, err := a.memos.RecordDeviceTranscript(ctx, store.DeviceTranscriptInput{
		MemoID: m.ID, Runner: runner, Model: req.Model,
		Partial: *req.Partial, Text: *req.Text, Segments: segments,
	})
	if errors.Is(err, store.ErrNotFound) {
		// The memo went away between the read above and the write.
		writeError(w, http.StatusNotFound, codeNotFound, "no such memo")
		return
	}
	if err != nil {
		a.serverError(w, r, "record device transcript", err)
		return
	}

	// NEVER THE WORDS: sizes only. `model` and `partial` are the stored row's.
	a.logger.InfoContext(r.Context(), "device transcript recorded",
		"memo", m.ID.String(), "model", t.Model, "partial", t.Partial,
		"text_bytes", len(*req.Text), "segments", len(req.Segments))
	writeJSON(w, http.StatusOK, toMemoTranscript(t))
}

// authoredMemo resolves a memo id to a memo this caller recorded.
//
// A SIBLING OF readableMemo AND NOT A FLAG ON IT. That one is the read rule and
// admits the owner; putting words into somebody's memo is the author's alone. A
// boolean would leave the write rule one argument away from the read rule at
// every call site. The refusal is the same bytes for the same reason.
func (a *api) authoredMemo(w http.ResponseWriter, r *http.Request, ctx context.Context, id uuid.UUID) (store.Memo, bool) {
	m, err := a.memos.GetMemo(ctx, id)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		a.serverError(w, r, "get memo", err)
		return store.Memo{}, false
	}
	if err != nil || userFrom(r.Context()).ID != m.AuthorID {
		writeError(w, http.StatusNotFound, codeNotFound, "no such memo")
		return store.Memo{}, false
	}
	return m, true
}
