package api

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/Einlanzerous/chronicle/internal/api/apitest"
	"github.com/Einlanzerous/chronicle/internal/api/wire"
	"github.com/Einlanzerous/chronicle/internal/store"
)

// CHRN-149's HTTP contract over a fake store. What the row then does to the
// pruner, the pump and the readers is transcription_device_db_test.go's.

const recordDevice = "recordDeviceTranscript"

// deviceBody is a valid request with the given keys replaced. A nil value drops
// the key; json.RawMessage("null") sends a null.
func deviceBody(t *testing.T, change map[string]any) string {
	t.Helper()
	body := map[string]any{
		"engine": "whisper_cpp_android", "model": "base.en", "partial": false,
		"text": "a thought, spoken", "segments": []map[string]any{{"start_ms": 0, "end_ms": 1440, "text": "a thought, spoken"}},
	}
	for k, v := range change {
		if v == nil {
			delete(body, k)
			continue
		}
		body[k] = v
	}
	out, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

func putDevice(h http.Handler, id, token, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	r := jsonReq(http.MethodPut, "/transcripts/"+id+"/device", body)
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	h.ServeHTTP(rec, r)
	return rec
}

func (rig *memoRig) rows(m store.Memo) int {
	rig.memos.mu.Lock()
	defer rig.memos.mu.Unlock()
	return len(rig.memos.transcripts[m.ID])
}

func TestAnAbsentOrNullKeyIsNeverReadAsAnAnswer(t *testing.T) {
	rig := newMemoRig(t)
	m := rig.memo(t, rig.author, "a thought")
	null := json.RawMessage("null")

	for name, change := range map[string]map[string]any{
		"no partial":    {"partial": nil},
		"null partial":  {"partial": null},
		"no text":       {"text": nil},
		"null text":     {"text": null},
		"no segments":   {"segments": nil},
		"null segments": {"segments": null},
		"no engine":     {"engine": nil},
	} {
		rec := putDevice(rig.h, m.ID.String(), "author-token", deviceBody(t, change))
		mustStatus(t, rec, http.StatusBadRequest, recordDevice)
		if code := decodeInto[wire.Error](t, rec).Code; code != codeMissingField {
			t.Errorf("%s: code = %q, want %q", name, code, codeMissingField)
		}
	}
	if n := rig.rows(m); n != 0 {
		t.Fatalf("%d rows written by refused bodies", n)
	}

	// EMPTY TEXT IS AN ANSWER: there was no speech.
	rec := putDevice(rig.h, m.ID.String(), "author-token", deviceBody(t, map[string]any{"text": "", "segments": []any{}}))
	mustStatus(t, rec, http.StatusOK, recordDevice)
	if n := rig.rows(m); n != 1 {
		t.Errorf("rows = %d after an empty transcript, want 1", n)
	}
}

// The handler decodes into its own struct; this is what stops the two drifting.
func TestTheLocalBodyHasTheGeneratedTypesKeys(t *testing.T) {
	keys := func(v any) []string {
		var out []string
		typ := reflect.TypeOf(v)
		for i := range typ.NumField() {
			out = append(out, strings.Split(typ.Field(i).Tag.Get("json"), ",")[0])
		}
		slices.Sort(out)
		return out
	}
	local, generated := keys(deviceTranscriptBody{}), keys(wire.DeviceTranscriptRequest{})
	if !slices.Equal(local, generated) {
		t.Errorf("local keys = %v, generated = %v", local, generated)
	}
}

// The document's enum, the handler's map and the store's set are one list, and
// the document states the pattern the store enforces.
func TestEveryDocumentedEngineMapsToADeviceRunner(t *testing.T) {
	schema := apitest.Doc(t).Components.Schemas["DeviceTranscriptRequest"].Value
	enum := schema.Properties["engine"].Value.Enum
	if len(enum) == 0 || len(enum) != len(deviceRunnerFor) {
		t.Fatalf("the document has %d engines and the handler maps %d", len(enum), len(deviceRunnerFor))
	}
	var image []string
	for _, v := range enum {
		runner, ok := deviceRunnerFor[wire.DeviceTranscriptRequestEngine(v.(string))]
		if !ok {
			t.Errorf("engine %q is documented and maps to no runner", v)
		}
		image = append(image, runner)
	}
	slices.Sort(image)
	want := slices.Sorted(slices.Values(store.DeviceRunners))
	if !slices.Equal(image, want) {
		t.Errorf("the map's runners = %v, store.DeviceRunners = %v", image, want)
	}
	if got := schema.Properties["model"].Value.Pattern; got != store.DeviceModelPattern {
		t.Errorf("documented model pattern = %q, enforced = %q", got, store.DeviceModelPattern)
	}
}

func TestTheTwoRefusalsCarryTheirOwnCodes(t *testing.T) {
	rig := newMemoRig(t)
	m := rig.memo(t, rig.author, "a thought")

	for _, c := range []struct {
		name, code string
		change     map[string]any
	}{
		{"another engine", codeUnknownEngine, map[string]any{"engine": "android_speech"}},
		{"a runner in place of an engine", codeUnknownEngine, map[string]any{"engine": "whisper.cpp"}},
		{"an empty engine", codeUnknownEngine, map[string]any{"engine": ""}},
		{"no model", codeInvalidModel, map[string]any{"model": nil}},
		{"an empty model", codeInvalidModel, map[string]any{"model": ""}},
		{"a model with a slash", codeInvalidModel, map[string]any{"model": "whisper.cpp/small.en"}},
		{"an upper-case model", codeInvalidModel, map[string]any{"model": "Small.en"}},
		{"65 characters", codeInvalidModel, map[string]any{"model": strings.Repeat("a", 65)}},
	} {
		rec := putDevice(rig.h, m.ID.String(), "author-token", deviceBody(t, c.change))
		mustStatus(t, rec, http.StatusUnprocessableEntity, recordDevice)
		if code := decodeInto[wire.Error](t, rec).Code; code != c.code {
			t.Errorf("%s: code = %q, want %q", c.name, code, c.code)
		}
	}
	if n := rig.rows(m); n != 0 {
		t.Errorf("%d rows written by refused bodies", n)
	}
	mustStatus(t, putDevice(rig.h, m.ID.String(), "author-token",
		deviceBody(t, map[string]any{"model": strings.Repeat("a", 64)})), http.StatusOK, recordDevice)
}

// The memo's author ALONE. The owner may read these words and may not write
// them, and is told exactly what a stranger is told.
func TestOnlyTheAuthorMayWriteADeviceTranscript(t *testing.T) {
	rig := newMemoRig(t)
	m := rig.memo(t, rig.author, "a thought")
	body := deviceBody(t, nil)

	for _, token := range []string{"owner-token", "other-token", "agent-token"} {
		nothing := putDevice(rig.h, uuid.NewString(), token, body)
		mustStatus(t, nothing, http.StatusNotFound, recordDevice)
		rec := putDevice(rig.h, m.ID.String(), token, body)
		mustStatus(t, rec, http.StatusNotFound, recordDevice)
		if rec.Body.String() != nothing.Body.String() {
			t.Errorf("%s: body = %s, want byte-identical to an unknown id (%s)", token, rec.Body, nothing.Body)
		}
	}
	if n := rig.rows(m); n != 0 {
		t.Errorf("%d rows written by callers who are not the author", n)
	}

	rec := putDevice(rig.h, m.ID.String(), "", body)
	mustStatus(t, rec, http.StatusUnauthorized, recordDevice)
}

func TestTheDeviceDoorsOtherRefusals(t *testing.T) {
	rig := newMemoRig(t)
	m := rig.memo(t, rig.author, "a thought")
	id := m.ID.String()

	want := func(rec *httptest.ResponseRecorder, status int, code string) {
		t.Helper()
		mustStatus(t, rec, status, recordDevice)
		if got := decodeInto[wire.Error](t, rec).Code; got != code {
			t.Errorf("%d: code = %q, want %q", status, got, code)
		}
	}
	want(putDevice(rig.h, "not-a-uuid", "author-token", deviceBody(t, nil)), http.StatusBadRequest, codeInvalidParameter)
	want(putDevice(rig.h, id, "author-token", `{"engine":`), http.StatusBadRequest, codeInvalidBody)
	// The client may not name a runner: an unknown key is refused.
	want(putDevice(rig.h, id, "author-token", deviceBody(t, map[string]any{"runner": "whisper.cpp"})),
		http.StatusBadRequest, codeInvalidBody)
	want(putDevice(rig.h, id, "author-token",
		deviceBody(t, map[string]any{"text": strings.Repeat("a", maxDeviceTranscriptBody)})),
		http.StatusRequestEntityTooLarge, codeBodyTooLarge)

	rec := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPut, "/transcripts/"+id+"/device", strings.NewReader(deviceBody(t, nil)))
	r.Header.Set("Authorization", "Bearer author-token")
	r.Header.Set("Content-Type", "text/plain")
	rig.h.ServeHTTP(rec, r)
	want(rec, http.StatusUnsupportedMediaType, codeUnsupportedMedia)

	f := newFakeAccounts()
	f.signIn(person("member@example.com", false), "member-token")
	want(putDevice(testRouter(f), id, "member-token", deviceBody(t, nil)),
		http.StatusServiceUnavailable, codeMemosUnconfigured)

	rig.memos.mu.Lock()
	rig.memos.recordErr = errors.New("connection reset by peer")
	rig.memos.mu.Unlock()
	want(putDevice(rig.h, id, "author-token", deviceBody(t, nil)), http.StatusInternalServerError, codeInternal)

	rig.memos.mu.Lock()
	rig.memos.err = errors.New("connection reset by peer")
	rig.memos.mu.Unlock()
	want(putDevice(rig.h, id, "author-token", deviceBody(t, nil)), http.StatusInternalServerError, codeInternal)
}

func TestTheDeviceTranscriptLogLineCarriesNoWords(t *testing.T) {
	rig := newMemoRig(t)
	m := rig.memo(t, rig.author, "a thought")
	const text, segment = "xylophone-in-the-text", "marzipan-in-a-segment"

	rec := putDevice(rig.h, m.ID.String(), "author-token", deviceBody(t, map[string]any{
		"text": text, "partial": true,
		"segments": []map[string]any{{"start_ms": 0, "end_ms": 10, "text": segment}},
	}))
	mustStatus(t, rec, http.StatusOK, recordDevice)

	logs := rig.logs.String()
	if strings.Contains(logs, "xylophone") || strings.Contains(logs, "marzipan") {
		t.Errorf("the transcript's words reached the log: %s", logs)
	}
	var lines []map[string]any
	for sc := bufio.NewScanner(bytes.NewReader([]byte(logs))); sc.Scan(); {
		var line map[string]any
		if err := json.Unmarshal(sc.Bytes(), &line); err != nil {
			t.Fatal(err)
		}
		if line["msg"] == "device transcript recorded" {
			lines = append(lines, line)
		}
	}
	if len(lines) != 1 {
		t.Fatalf("%d log lines, want 1", len(lines))
	}
	for k, v := range map[string]any{
		"level": "INFO", "memo": m.ID.String(), "model": "whisper.cpp-android/base.en",
		"partial": true, "text_bytes": float64(len(text)), "segments": float64(1),
	} {
		if lines[0][k] != v {
			t.Errorf("%s = %v, want %v", k, lines[0][k], v)
		}
	}
}
