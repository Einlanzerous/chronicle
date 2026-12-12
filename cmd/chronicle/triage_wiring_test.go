package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/Einlanzerous/chronicle/internal/config"
	"github.com/Einlanzerous/chronicle/internal/store"
	"github.com/Einlanzerous/chronicle/internal/switchyard"
	"github.com/Einlanzerous/chronicle/internal/triage"
)

// CHRN-174: through the composition serve builds, the router's prompt offers
// the live page tree and an accept naming an existing page files the note.
// Before it, both read a catalogue whose page list was always empty.
func TestServesTriageCompositionSeesThePageTree(t *testing.T) {
	s, ctx := retranscribeStore(t)

	owner, err := s.GetOwner(ctx)
	if err != nil {
		t.Fatal(err)
	}
	root, err := s.CreatePage(ctx, nil, "workshop")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreatePage(ctx, &root.ID, "dinghy"); err != nil {
		t.Fatal(err)
	}

	const text = "the dinghy wants new varnish before spring"
	sum := sha256.Sum256([]byte(text))
	res, err := s.IngestMemo(ctx, store.Arrival{
		AuthorID: owner.ID, ContentHash: hex.EncodeToString(sum[:]), ByteSize: int64(len(text)),
		Source: store.SourceUpload, SourceRef: "test",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.RecordTranscript(ctx, store.TranscriptInput{
		MemoID: res.Memo.ID, Text: text, Model: "whisper.cpp/small.en", Backend: "vulkan",
	}); err != nil {
		t.Fatal(err)
	}
	for _, step := range [][2]string{
		{store.StateCaptured, store.StateQueued},
		{store.StateQueued, store.StateTranscribing},
		{store.StateTranscribing, store.StateTranscribed},
	} {
		if _, err := s.AdvanceMemoState(ctx, res.Memo.ID, step[0], step[1], ""); err != nil {
			t.Fatal(err)
		}
	}

	tracker := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"items": []map[string]any{{"key": "CHRN", "name": "Chronicle", "description": "notes"}},
			"page":  map[string]any{"has_more": false},
		})
	}))
	t.Cleanup(tracker.Close)

	var mu sync.Mutex
	var prompt string
	answer, err := json.Marshal(map[string]any{
		"reason": "a note about the boat", "destination": "NOTE", "confidence": 0.95,
		"verb": "create", "title": "Varnish the dinghy", "body": text,
		"page_path": "workshop/dinghy", "nearest_page": nil,
	})
	if err != nil {
		t.Fatal(err)
	}
	ollama := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/tags" {
			_, _ = w.Write([]byte(`{"models":[{"name":"m","digest":"sha256:feed"}]}`))
			return
		}
		var req struct {
			Prompt string `json:"prompt"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		mu.Lock()
		prompt = req.Prompt
		mu.Unlock()
		_ = json.NewEncoder(w).Encode(map[string]any{
			"response": string(answer), "done_reason": "stop", "prompt_eval_count": 100, "eval_count": 50,
		})
	}))
	t.Cleanup(ollama.Close)

	sw, err := switchyard.New(tracker.URL, "tok")
	if err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{SwitchyardURL: tracker.URL}
	cfg.ScribeOllamaURL, cfg.ScribeModel = ollama.URL, "m"
	cfg.ScribeMaxAttempts, cfg.ScribePreacceptMin = 3, 0.8
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	triager, proposals, err := buildTriage(cfg, s, store.NewTier1(s.Pool()), sw, false, logger)
	if err != nil {
		t.Fatal(err)
	}

	proposals.Tick(context.Background())
	mu.Lock()
	sent := prompt
	mu.Unlock()
	if !strings.Contains(sent, "- workshop/dinghy") {
		t.Fatalf("the router was not offered the page:\n%s", sent)
	}

	batch, err := triager.Batch(ctx, owner, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(batch) != 1 || !batch[0].PreAcceptable {
		t.Fatalf("want one ready card, got %+v", batch)
	}
	card := batch[0]
	out, err := triager.Apply(ctx, owner, []triage.Item{{
		MemoID: card.MemoID, Proposer: proposals.Proposer(), Generation: card.Generation,
	}})
	if err != nil {
		t.Fatal(err)
	}
	link, err := s.MemoLinkFor(ctx, res.Memo.ID)
	if err != nil || link.NoteID == nil {
		t.Fatalf("no note was filed: %v; results %+v", err, out)
	}
}
