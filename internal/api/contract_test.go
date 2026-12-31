package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"

	"github.com/Einlanzerous/chronicle/internal/api/apitest"
	"github.com/Einlanzerous/chronicle/internal/api/wire"
	"github.com/Einlanzerous/chronicle/internal/markdown"
	"github.com/Einlanzerous/chronicle/internal/resolve"
	"github.com/Einlanzerous/chronicle/internal/scribe"
	"github.com/Einlanzerous/chronicle/internal/store"
	"github.com/Einlanzerous/chronicle/internal/triage"
)

// CHRN-97's guards, tested where they can actually fail.
//
// Four of the five are structural and need no test to hold -- the byte-compare
// in verify.sh, the ServerInterface assertion in router.go, the generated
// registration, the construction-time panic. What they need is a test that
// proves the STRUCTURE is still wired up: that the panic can fire, that the
// table and the document cannot disagree, and that the responses are the ones
// the document describes.

// The document declares the credential in x-chronicle-policy, and policy.go
// declares it in Go. This is the test that makes them one fact instead of two.
//
// It fails in both directions on purpose. A document operation missing from the
// table is a route that would panic at boot -- better to learn it here. A table
// entry with no operation is a route the generator will never register, so the
// wrap it names is dead code that reads like a live credential.
func TestPolicyTableMatchesTheDocument(t *testing.T) {
	documented := map[string]policy{}

	for path, item := range apitest.Doc(t).Paths.Map() {
		for method, op := range item.Operations() {
			pattern := method + " " + path

			raw, ok := op.Extensions["x-chronicle-policy"]
			if !ok {
				t.Errorf("%s (%s) declares no x-chronicle-policy in openapi.yaml", pattern, op.OperationID)
				continue
			}
			name, ok := raw.(string)
			if !ok {
				t.Errorf("%s: x-chronicle-policy is %T, want a string", pattern, raw)
				continue
			}
			documented[pattern] = policy(name)

			switch got, ok := routePolicy[pattern]; {
			case !ok:
				t.Errorf("%s is in openapi.yaml but not in routePolicy — it would panic at construction", pattern)
			case got != policy(name):
				t.Errorf("%s: openapi.yaml says %q, routePolicy says %q", pattern, name, got)
			}
		}
	}

	for pattern := range routePolicy {
		if _, ok := documented[pattern]; !ok {
			t.Errorf("%s is in routePolicy but in no operation in openapi.yaml", pattern)
		}
	}
}

// The document says who may call an operation twice over: `security: []` means
// no credential at all, and x-chronicle-policy says which credential otherwise.
// They have to agree, or the document contradicts itself and the generated
// clients believe the half this package does not read.
func TestSecurityAndPolicyAgreeOnWhatIsPublic(t *testing.T) {
	for path, item := range apitest.Doc(t).Paths.Map() {
		for method, op := range item.Operations() {
			pattern := method + " " + path

			// A nil Security inherits the document's top-level requirement; an
			// empty one overrides it to "no credential".
			public := op.Security != nil && len(*op.Security) == 0
			pol, _ := op.Extensions["x-chronicle-policy"].(string)

			// signin is credential-free too, and deliberately a different
			// policy: it is rate-limited because it MINTS a credential.
			credentialFree := pol == string(policyPublic) || pol == string(policySignIn)

			if public != credentialFree {
				t.Errorf("%s: security declares public=%v but x-chronicle-policy is %q",
					pattern, public, pol)
			}
		}
	}
}

// A route the document grows without a declared credential must stop the
// binary, not default to something. This is that panic, fired on purpose.
//
// Tested through the shim rather than by mutating the document, because the
// failure is a property of the shim: it is what happens on the next operation
// anybody adds.
func TestAnUndeclaredRoutePanicsAtConstruction(t *testing.T) {
	defer func() {
		r := recover()
		if r == nil {
			t.Fatal("registering a route with no policy did not panic; " +
				"an undeclared route would reach production with no credential")
		}
		if msg, _ := r.(string); !strings.Contains(msg, "routePolicy") {
			t.Errorf("panic did not name routePolicy, so nobody will know what to fix: %v", r)
		}
	}()

	routed := newPolicyRouter(http.NewServeMux(), &api{})
	routed.HandleFunc("GET /a-route-nobody-declared", func(http.ResponseWriter, *http.Request) {})
}

// Every route this API serves, and what an anonymous caller gets from it.
//
// THE EXPECTATIONS ARE WRITTEN OUT, NOT DERIVED. Deriving them from routePolicy
// would make this test agree with the table by construction and prove nothing;
// these are the statuses the surface answered before CHRN-97 moved any of it,
// enumerated route by route. The plan's inventory table is this list.
//
// It covers the routes the generator now registers AND the ones still
// hand-registered, which is the point: the second half of this ticket moves
// them, and this is what says the move changed nothing.
func TestAnonymousGetsTheSameAnswerFromEveryRoute(t *testing.T) {
	h := testRouter(newFakeAccounts())

	// 401: a session is required. 429 is not reachable anonymously here
	// (the sign-in limiter allows a burst), so the two sign-in routes answer
	// on their own merits and are listed with what they actually return.
	cases := []struct {
		method, path string
		want         int
	}{
		{http.MethodGet, "/healthz", http.StatusOK},
		{http.MethodGet, "/readyz", http.StatusOK},

		{http.MethodDelete, "/auth/session", http.StatusUnauthorized},
		{http.MethodGet, "/auth/me", http.StatusUnauthorized},
		{http.MethodPatch, "/auth/me", http.StatusUnauthorized},
		{http.MethodPost, "/auth/invite", http.StatusUnauthorized},
		{http.MethodGet, "/auth/sessions", http.StatusUnauthorized},
		{http.MethodDelete, "/auth/sessions/" + someUUID, http.StatusUnauthorized},

		{http.MethodPost, "/admin/users", http.StatusUnauthorized},
		{http.MethodGet, "/admin/users", http.StatusUnauthorized},
		{http.MethodPost, "/admin/users/" + someUUID + "/invite", http.StatusUnauthorized},
		{http.MethodDelete, "/admin/users/" + someUUID, http.StatusUnauthorized},
		{http.MethodGet, "/admin/storage", http.StatusUnauthorized},
		{http.MethodGet, "/admin/triage", http.StatusUnauthorized},
		{http.MethodGet, "/admin/transcription", http.StatusUnauthorized},

		{http.MethodPost, "/memos/uploads", http.StatusUnauthorized},
		{http.MethodGet, "/memos/uploads/" + someUUID, http.StatusUnauthorized},
		{http.MethodPatch, "/memos/uploads/" + someUUID, http.StatusUnauthorized},
		{http.MethodDelete, "/memos/uploads/" + someUUID, http.StatusUnauthorized},

		{http.MethodGet, "/triage/batch", http.StatusUnauthorized},
		{http.MethodPost, "/triage/accept", http.StatusUnauthorized},
		{http.MethodPost, "/triage/hold", http.StatusUnauthorized},
		{http.MethodPost, "/triage/release", http.StatusUnauthorized},
		{http.MethodGet, "/triage/deferred", http.StatusUnauthorized},

		{http.MethodPost, "/references/resolve", http.StatusUnauthorized},

		{http.MethodGet, "/pages", http.StatusUnauthorized},
		{http.MethodPost, "/pages", http.StatusUnauthorized},

		{http.MethodGet, "/tier1/pages", http.StatusUnauthorized},
		{http.MethodGet, "/tier1/page?path=index", http.StatusUnauthorized},
		{http.MethodGet, "/notes", http.StatusUnauthorized},
		{http.MethodPost, "/notes", http.StatusUnauthorized},
		{http.MethodGet, "/notes/CHR-0311", http.StatusUnauthorized},
		{http.MethodGet, "/notes/CHR-0311/revisions", http.StatusUnauthorized},
		{http.MethodPost, "/notes/CHR-0311/revisions", http.StatusUnauthorized},
		{http.MethodGet, "/notes/CHR-0311/backlinks", http.StatusUnauthorized},
		{http.MethodGet, "/notes/CHR-0311/provenance", http.StatusUnauthorized},
		{http.MethodGet, "/notes/search", http.StatusUnauthorized},
		{http.MethodGet, "/search", http.StatusUnauthorized},

		// The recording behind a note (CHRN-107). Not under /memos/: see
		// policy.go, and TestTheNewMemoRoutesRegisterBesideTheUploadRoutes.
		{http.MethodGet, "/transcripts/" + someUUID, http.StatusUnauthorized},
		{http.MethodPut, "/transcripts/" + someUUID + "/device", http.StatusUnauthorized},
		{http.MethodGet, "/audio/" + someUUID, http.StatusUnauthorized},

		{http.MethodGet, "/discussions", http.StatusUnauthorized},
		{http.MethodPost, "/discussions", http.StatusUnauthorized},
		{http.MethodGet, "/discussions/unread", http.StatusUnauthorized},
		{http.MethodGet, "/discussions/DSC-0007", http.StatusUnauthorized},
		{http.MethodPost, "/discussions/DSC-0007/turns", http.StatusUnauthorized},
		{http.MethodPost, "/discussions/DSC-0007/read", http.StatusUnauthorized},
		{http.MethodPost, "/discussions/DSC-0007/resolve", http.StatusUnauthorized},
		{http.MethodPost, "/discussions/DSC-0007/participants", http.StatusUnauthorized},
		{http.MethodDelete, "/discussions/DSC-0007/participants/" + someUUID, http.StatusUnauthorized},
	}

	for _, tc := range cases {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(tc.method, tc.path, nil))
		if rec.Code != tc.want {
			t.Errorf("%s %s = %d, want %d", tc.method, tc.path, rec.Code, tc.want)
		}
	}

	// The two sign-in routes are credential-free by design, and the only two
	// that are besides the probes.
	//
	// The claim is NOT "they do not answer 401" -- a sign-in with no invite
	// legitimately does, and that is the handler doing its job. The claim is
	// that the request REACHED the handler: requireUser stamps
	// WWW-Authenticate on its refusal and the sign-in handlers never do, so an
	// empty header is the observable that separates "your credential was
	// rejected" from "you needed a credential to try".
	for _, path := range []string{"/auth/session", "/auth/sso/cloudflare"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, jsonReq(http.MethodPost, path, `{}`))
		if got := rec.Header().Get("WWW-Authenticate"); got != "" {
			t.Errorf("POST %s was refused by the credential wrapper (WWW-Authenticate: %q): "+
				"signing in now requires a session", path, got)
		}
	}

	// And the route set is closed. A path nobody declared is a 404, which is
	// what says the generated registration added no surface of its own.
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/a-route-nobody-declared", nil))
	if rec.Code != http.StatusNotFound {
		t.Errorf("GET /a-route-nobody-declared = %d, want 404", rec.Code)
	}
}

// The owner-only routes answer 403 to an ordinary member, not 200 and not 404.
func TestAMemberIsRefusedTheOwnerRoutes(t *testing.T) {
	f := newFakeAccounts()
	member := person("member@example.com", false)
	f.sessions["member-token"] = member
	h := testRouter(f)

	owned := []struct{ method, path string }{
		{http.MethodPost, "/admin/users"},
		{http.MethodGet, "/admin/users"},
		{http.MethodPost, "/admin/users/" + someUUID + "/invite"},
		{http.MethodDelete, "/admin/users/" + someUUID},
		{http.MethodGet, "/admin/storage"},
		{http.MethodGet, "/admin/triage"},
		{http.MethodGet, "/admin/transcription"},
		// Spans every author's transcripts (CHRN-98).
		{http.MethodGet, "/search"},
	}

	for _, route := range owned {
		rec := httptest.NewRecorder()
		r := httptest.NewRequest(route.method, route.path, nil)
		r.Header.Set("Authorization", "Bearer member-token")
		h.ServeHTTP(rec, r)

		if rec.Code != http.StatusForbidden {
			t.Errorf("%s %s as a member = %d, want 403", route.method, route.path, rec.Code)
		}
	}
}

// The refusals the shared wrappers produce are responses like any other, and
// the document describes them. Conform is what says so.
func TestRefusalsConformToTheDocument(t *testing.T) {
	f := newFakeAccounts()
	f.sessions["member-token"] = person("member@example.com", false)
	h := testRouter(f)

	for _, tc := range []struct {
		name, operationID, token string
		want                     int
	}{
		{"anonymous", "getStorageReport", "", http.StatusUnauthorized},
		{"member", "getStorageReport", "member-token", http.StatusForbidden},
		{"anonymous", "getTranscriptionReport", "", http.StatusUnauthorized},
		{"member", "getTranscriptionReport", "member-token", http.StatusForbidden},
	} {
		t.Run(tc.operationID+"/"+tc.name, func(t *testing.T) {
			path := "/admin/storage"
			if tc.operationID == "getTranscriptionReport" {
				path = "/admin/transcription"
			}
			rec := httptest.NewRecorder()
			r := httptest.NewRequest(http.MethodGet, path, nil)
			if tc.token != "" {
				r.Header.Set("Authorization", "Bearer "+tc.token)
			}
			h.ServeHTTP(rec, r)

			if rec.Code != tc.want {
				t.Fatalf("status = %d, want %d", rec.Code, tc.want)
			}
			apitest.Conform(t, tc.operationID, rec)

			var body wire.Error
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("body is not the documented envelope: %v", err)
			}
			if body.Code == "" {
				t.Error("the envelope carries no code, so a client has nothing to branch on")
			}
		})
	}
}

// The probes conform too, including the unready branch -- which is the one a
// deploy actually reads.
func TestProbesConformToTheDocument(t *testing.T) {
	h := testRouter(newFakeAccounts())

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	apitest.Conform(t, "getHealthz", rec)

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/readyz", nil))
	apitest.Conform(t, "getReadyz", rec)

	// Unready: the probe answers 503 naming the check, and that shape is
	// declared. A deploy that cannot tell ready from unready is worse than one
	// with no probe.
	down := NewRouter(Deps{
		DB:       fakePinger{err: errors.New("db is down")},
		Accounts: newFakeAccounts(),
		Logger:   discardLogger(),
		Version:  "test",
	})
	rec = httptest.NewRecorder()
	down.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/readyz", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("readyz with a dead database = %d, want 503", rec.Code)
	}
	apitest.Conform(t, "getReadyz", rec)
}

// bindError is the generated wrapper's error handler, and the reason it is
// supplied at all: its default answers text/plain with the parser's own words.
//
// Nothing in this half of the ticket binds a parameter -- the four migrated
// operations take none -- so this exercises it directly. The second half brings
// the {id} routes, and Conform covers a malformed one per operation there.
func TestBindErrorAnswersTheDocumentedEnvelopeAndLeaksNothing(t *testing.T) {
	handle := bindError(discardLogger())

	leaky := &wire.InvalidParamFormatError{
		ParamName: "id",
		Err:       errors.New("invalid UUID length: 5"),
	}

	for _, tc := range []struct {
		name string
		err  error
	}{
		{"malformed", leaky},
		{"missing", &wire.RequiredParamError{ParamName: "id"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			handle(rec, httptest.NewRequest(http.MethodGet, "/admin/storage", nil), tc.err)

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400", rec.Code)
			}
			if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
				t.Fatalf("Content-Type = %q, want application/json — the default answers text/plain", ct)
			}

			var body wire.Error
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("body is not the documented envelope: %v", err)
			}
			if body.Code != codeInvalidParameter {
				t.Errorf("code = %q, want %q", body.Code, codeInvalidParameter)
			}

			// The regression this replaces: pathUUID answers a flat message
			// "rather than leaking the shape of the id space through a lookup",
			// while the generated text says "invalid UUID length: 5".
			if strings.Contains(body.Message, "UUID") || strings.Contains(body.Message, "length") {
				t.Errorf("message %q relays the parser's own words", body.Message)
			}
		})
	}
}

// Not a guard so much as a readable record: what the document currently
// describes. A route joining it without a policy fails the test above; this one
// makes the set itself visible in a diff.
func TestDocumentedOperations(t *testing.T) {
	var got []string
	for name := range apitest.Operations(t) {
		got = append(got, name)
	}
	sort.Strings(got)

	want := []string{
		"abandonUpload", "acceptTriage", "addParticipant", "appendChunk", "appendRevision",
		"appendTurn", "createNote", "createPage", "createSelfInvite", "createSession",
		"createSessionFromAccess", "createUser", "createUserInvite", "deleteSession",
		"deleteUser", "getDiscussion", "getHealthz", "getMe", "getMemoAudio",
		"getMemoTranscript", "getNote", "getNoteProvenance", "getReadyz",
		"getStorageReport", "getTier1Page", "getTranscriptionReport", "getTriageBatch",
		"getTriageReport", "getUpload", "holdMemo", "listDeferred", "listDiscussions",
		"listNoteBacklinks", "listNoteRevisions", "listNotes", "listPages", "listSessions", "listTier1Pages",
		"listUnread", "listUsers", "markRead", "openDiscussion", "openUpload", "raiseMemoRetention",
		"recordDeviceTranscript", "releaseMemo", "removeParticipant", "resolveDiscussion", "resolveReferences", "revokeSession",
		"search", "searchNotes", "updateMe",
	}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("operations = %v, want %v.\nAll 53 routes are in the document now; a change here is a change to the surface.", got, want)
	}
}

const someUUID = "6f1b2c3d-4e5f-4a7b-8c9d-0e1f2a3b4c5d"

// The other two directions of criterion 6's matrix.
//
// The anonymous row is the one above, written out status by status. These two
// cannot be: a credentialed caller's status depends on the handler and on what
// the deployment has configured -- 200, 400, 415, 503 are all correct answers
// here -- so the claim is narrower and is the one that matters for a
// credential migration: THE WRAPPER LET IT THROUGH. A 401 or a 403 from the
// shared wrappers is identifiable by its code, so the assertion is precise
// rather than a status range.
//
// It is what PR 2 leans on. Moving 22 routes onto the generated registration
// must not change who gets past the wrapper, and "anonymous still gets 401" is
// only half of that.
func TestACredentialedCallerIsNotRefusedByTheWrappers(t *testing.T) {
	f := newFakeAccounts()
	member := f.signIn(person("member@example.com", false), "member-token")
	owner := f.signIn(person("owner@example.com", true), "owner-token")
	h := testRouter(f)

	// Every route, with the credential that should reach its handler. The
	// owner-only seven are checked with the owner; the rest with a plain
	// member, since a member reaching them is the wider claim.
	routes := []struct {
		method, path string
		as           store.User
		token        string
	}{
		{http.MethodDelete, "/auth/session", member, "member-token"},
		{http.MethodGet, "/auth/me", member, "member-token"},
		{http.MethodPatch, "/auth/me", member, "member-token"},
		{http.MethodPost, "/auth/invite", member, "member-token"},
		{http.MethodGet, "/auth/sessions", member, "member-token"},
		{http.MethodDelete, "/auth/sessions/" + someUUID, member, "member-token"},

		{http.MethodPost, "/admin/users", owner, "owner-token"},
		{http.MethodGet, "/admin/users", owner, "owner-token"},
		{http.MethodPost, "/admin/users/" + someUUID + "/invite", owner, "owner-token"},
		{http.MethodDelete, "/admin/users/" + someUUID, owner, "owner-token"},
		{http.MethodGet, "/admin/storage", owner, "owner-token"},
		{http.MethodGet, "/admin/triage", owner, "owner-token"},
		{http.MethodGet, "/admin/transcription", owner, "owner-token"},

		{http.MethodPost, "/memos/uploads", member, "member-token"},
		{http.MethodGet, "/memos/uploads/" + someUUID, member, "member-token"},
		{http.MethodPatch, "/memos/uploads/" + someUUID, member, "member-token"},
		{http.MethodDelete, "/memos/uploads/" + someUUID, member, "member-token"},

		{http.MethodGet, "/triage/batch", member, "member-token"},
		{http.MethodPost, "/triage/accept", member, "member-token"},
		{http.MethodPost, "/triage/hold", member, "member-token"},
		{http.MethodPost, "/triage/release", member, "member-token"},
		{http.MethodGet, "/triage/deferred", member, "member-token"},

		{http.MethodPost, "/references/resolve", member, "member-token"},

		{http.MethodGet, "/pages", member, "member-token"},
		{http.MethodPost, "/pages", member, "member-token"},
		{http.MethodGet, "/notes", member, "member-token"},
		{http.MethodPost, "/notes", member, "member-token"},
		{http.MethodGet, "/notes/CHR-0311", member, "member-token"},
		{http.MethodGet, "/notes/CHR-0311/revisions", member, "member-token"},
		{http.MethodPost, "/notes/CHR-0311/revisions", member, "member-token"},
		{http.MethodGet, "/notes/CHR-0311/backlinks", member, "member-token"},
		{http.MethodGet, "/notes/CHR-0311/provenance", member, "member-token"},
		// The notes-only search, as a MEMBER (CHRN-116): the row beside it is
		// the owner's because the owner is the only one /search admits.
		{http.MethodGet, "/notes/search?q=x", member, "member-token"},
		{http.MethodGet, "/search", owner, "owner-token"},

		// A MEMBER REACHES BOTH MEMO ROUTES' HANDLERS, and is then scoped
		// inside them (CHRN-107 ruling 2). The policy table says `member`
		// because the credential is a session; whose memo it is, is
		// mayReadMemo's to answer, and a 404 rather than a wrapper's 403 is
		// what says so.
		{http.MethodGet, "/transcripts/" + someUUID, member, "member-token"},
		{http.MethodPut, "/transcripts/" + someUUID + "/device", member, "member-token"},
		{http.MethodGet, "/audio/" + someUUID, member, "member-token"},

		{http.MethodGet, "/discussions", member, "member-token"},
		{http.MethodPost, "/discussions", member, "member-token"},
		{http.MethodGet, "/discussions/unread", member, "member-token"},
		{http.MethodGet, "/discussions/DSC-0007", member, "member-token"},
		{http.MethodPost, "/discussions/DSC-0007/turns", member, "member-token"},
		{http.MethodPost, "/discussions/DSC-0007/read", member, "member-token"},
		{http.MethodPost, "/discussions/DSC-0007/resolve", member, "member-token"},
		{http.MethodPost, "/discussions/DSC-0007/participants", member, "member-token"},
		{http.MethodDelete, "/discussions/DSC-0007/participants/" + someUUID, member, "member-token"},
	}

	for _, route := range routes {
		// RE-ESTABLISHED EACH TIME, because one of these routes revokes the
		// credential it was called with: DELETE /auth/session is a sign-out,
		// and it deletes the token from the fake exactly as it deletes the
		// session from the store. Without this the first row would
		// unauthenticate every row after it and the test would read as
		// fourteen broken wrappers -- which is what it did.
		f.sessions[route.token] = route.as

		rec := httptest.NewRecorder()
		r := jsonReq(route.method, route.path, `{}`)
		r.Header.Set("Authorization", "Bearer "+route.token)
		h.ServeHTTP(rec, r)

		if rec.Code != http.StatusUnauthorized && rec.Code != http.StatusForbidden {
			continue
		}
		// A 401/403 here is only a failure if the WRAPPER produced it. A
		// handler may legitimately refuse -- removing the owner account is
		// 403 by design -- so the code is what separates the two.
		var body wire.Error
		_ = json.Unmarshal(rec.Body.Bytes(), &body)
		if body.Code == codeUnauthorized || body.Code == codeOwnerOnly {
			t.Errorf("%s %s as %s = %d %s: the credential wrapper refused a caller that should reach the handler",
				route.method, route.path, route.as.Email, rec.Code, body.Code)
		}
	}

	// And the owner reaches the member routes too -- the owner is an account,
	// not a separate kind of caller.
	f.sessions["owner-token"] = owner
	rec := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/auth/me", nil)
	r.Header.Set("Authorization", "Bearer owner-token")
	h.ServeHTTP(rec, r)
	if rec.Code != http.StatusOK {
		t.Errorf("GET /auth/me as the owner = %d, want 200", rec.Code)
	}
}

// Every generated route went through the policy path, and with which wrap.
//
// This is what policyRouter.seen is FOR, and the assertion the map alone cannot
// make: routePolicy containing an entry says nothing about whether the
// registration consulted it. Run the generated registration against a shim of
// this test's own and read back what it recorded.
func TestEveryGeneratedRouteIsRegisteredThroughThePolicyPath(t *testing.T) {
	routed := newPolicyRouter(http.NewServeMux(), &api{accounts: newFakeAccounts()})
	wire.HandlerWithOptions(&api{}, wire.StdHTTPServerOptions{
		BaseRouter:       routed,
		ErrorHandlerFunc: bindError(discardLogger()),
	})

	// THE NON-TRIVIAL HALF IS routePolicy ⊆ seen. The other direction is true by
	// construction — the shim populates `seen` from its own lookups — but this
	// one says every declared route was actually REGISTERED, which catches a
	// table entry the generator never reaches: dead code that reads like a live
	// credential. Together with TestPolicyTableMatchesTheDocument, which ties
	// the table to the document in both directions, that closes the loop
	// without any list here to keep in step with three other places.
	for pattern, pol := range routePolicy {
		got, ok := routed.seen[pattern]
		if !ok {
			t.Errorf("%s is in routePolicy but the generator registered no such route — "+
				"the wrap it names is dead code", pattern)
			continue
		}
		if got != pol {
			t.Errorf("%s registered as %q, want %q", pattern, got, pol)
		}
	}
	if len(routed.seen) != len(routePolicy) {
		t.Errorf("registered %d routes through the policy path, table has %d",
			len(routed.seen), len(routePolicy))
	}
	// And the count is the document's, so a route that reached neither is still
	// a failure rather than a smaller green test.
	if n := len(apitest.Operations(t)); len(routed.seen) != n {
		t.Errorf("registered %d routes, but openapi.yaml declares %d operations",
			len(routed.seen), n)
	}
}

// Every operation declares the responses its SHARED CODE can produce, not only
// the ones its own handler writes on purpose.
//
// ============================================================================
// THIS IS THE PART OF strict-server THAT HAD TO BE REPLACED BY HAND.
// ============================================================================
//
// Ruling 1 declined `strict-server`, whose stated cost was that "every status
// any handler can answer must be enumerated per operation before the code
// compiles". The plan traded that for `apitest.Conform` at test time -- and
// Conform can only judge a response some test actually drove. Nothing in this
// package drove a 500, so both migrated operations shipped able to answer one
// and declaring none, which is a client generated against a document with no
// branch for the answer it gets when Postgres blinks.
//
// So the enumeration is a rule over the document instead of a property of the
// Go types. It is checkable without running a handler, which is what makes it
// carry to every operation the epic adds rather than only the ones somebody
// remembered to test.
//
// ============================================================================
// THE RULES FOLLOW REACHABILITY OF THE SHARED CODE, NOT THE POLICY NAME.
// ============================================================================
//
// The first version of this test gated the 500 on `member || owner`, and a
// review found the hole before PR 2 could fall into it: both sign-in handlers
// call `serverError` DIRECTLY -- session.go:273 on a failed invite redemption,
// and :335/:364/:374 in the Cloudflare Access path -- so `signin` can answer
// 500 without ever reaching `requireUser`. A rule keyed on the policy name
// would have passed the first sign-in operation with no 500 declared, on the
// route apierr.go itself calls "the surface a client meets first".
//
// Keyed on reachability instead, the same table also covers what the shared
// JSON decoder answers on any body-taking route -- which is what stops PR 2
// rediscovering this 22 operations at a time.
func TestEveryOperationDeclaresWhatItsSharedCodeCanAnswer(t *testing.T) {
	// Each rule names the shared function that produces the status, because
	// that is why the obligation belongs to the document rather than to
	// whoever writes the next handler.
	type rule struct {
		code    int
		applies func(pol string, params int, hasBody bool) bool
		why     string
	}
	credentialed := func(pol string) bool {
		return pol == string(policyMember) || pol == string(policyOwner)
	}

	// A GROUP'S OWN SHARED REFUSAL PATH, which the rules below could not see.
	//
	// The table keys on what the WRAPPERS answer — requireUser, requireOwner,
	// limitSignIn, bindError, decodeJSONLimit — and every one of those is
	// reachable from a policy or from the operation's own shape. A group can
	// also have a refusal of its own that no rule above knows about: an
	// availability guard the whole group passes through, answering 503 when
	// this deployment has not configured the thing behind it.
	//
	// That gap is not hypothetical and it is not mine to have found. The
	// reviewer named it on CHRN-97 after PR 2, from the fact that `uploadError`
	// — shared across four operations — is in none of these rules, which is how
	// getUpload shipped declaring neither the 422 nor the 409 that
	// Status→finalise can answer. It warned that the triage group converts
	// against the same rule and has its own shared path, "so the gap applies
	// there before it is written rather than after".
	//
	// It did not bite: the triage operations all declare their 503. But they do
	// so because somebody remembered, which is the state this whole table
	// exists to replace — so the guard is keyed on the TAG, and the next group
	// to arrive cannot forget.
	groupGuard := map[string]string{
		"triage":        "triageUnavailable",
		"uploads":       "uploadsReady",
		"memos":         "memosUnavailable",
		"storage":       "the nil audio store check",
		"transcription": "the nil transcription store check",
		"references":    "referencesUnavailable",
		"pages":         "wikiUnavailable",
		"notes":         "wikiUnavailable",
		"search":        "wikiUnavailable",
		"discussions":   "threadsUnavailable",
		"tier1":         "tier1Unavailable",
	}
	rules := []rule{
		{
			code:    http.StatusInternalServerError,
			applies: func(pol string, _ int, _ bool) bool { return pol != string(policyPublic) },
			why: "serverError is reachable on every route but the two probes: requireUser answers " +
				"it when the session lookup fails, and the sign-in handlers call it directly",
		},
		{
			code:    http.StatusUnauthorized,
			applies: func(pol string, _ int, _ bool) bool { return credentialed(pol) },
			why:     "requireUser answers it",
		},
		{
			code:    http.StatusForbidden,
			applies: func(pol string, _ int, _ bool) bool { return pol == string(policyOwner) },
			why:     "requireOwner answers it",
		},
		{
			code:    http.StatusTooManyRequests,
			applies: func(pol string, _ int, _ bool) bool { return pol == string(policySignIn) },
			why:     "limitSignIn answers it",
		},
		{
			code: http.StatusBadRequest,
			applies: func(_ string, params int, hasBody bool) bool {
				return params > 0 || hasBody
			},
			why: "the generated wrapper answers it through bindError when a parameter does not " +
				"bind, pathUUID when a {id} is not a UUID, and decodeJSONLimit on a body that " +
				"is not JSON or a field that is too long",
		},
		{
			code:    http.StatusUnsupportedMediaType,
			applies: func(_ string, _ int, hasBody bool) bool { return hasBody },
			why: "decodeJSONLimit refuses a body that is not application/json -- which is what " +
				"closes login CSRF, so no body-taking route is exempt",
		},
		{
			code:    http.StatusRequestEntityTooLarge,
			applies: func(_ string, _ int, hasBody bool) bool { return hasBody },
			why:     "decodeJSONLimit caps every body, and MaxBytesReader answers it",
		},
	}

	for path, item := range apitest.Doc(t).Paths.Map() {
		for method, op := range item.Operations() {
			pattern := method + " " + path
			pol, _ := op.Extensions["x-chronicle-policy"].(string)
			params := len(op.Parameters) + len(item.Parameters)
			hasBody := op.RequestBody != nil

			declares := func(code int) bool {
				if op.Responses == nil {
					return false
				}
				ref := op.Responses.Status(code)
				return ref != nil && ref.Value != nil
			}

			for _, r := range rules {
				if r.applies(pol, params, hasBody) && !declares(r.code) {
					t.Errorf("%s declares no %d: %s", pattern, r.code, r.why)
				}
			}

			// SERV-307: requireUser answers 403 read_only_session on every
			// credentialed route outside readOnlyRoutes, so each of those
			// declares a 403. The listed routes cannot answer it and are not
			// required to.
			if credentialed(pol) && !readOnlyRoutes[pattern] && !declares(http.StatusForbidden) {
				t.Errorf("%s declares no 403: requireUser refuses a read-only session on every "+
					"route outside readOnlyRoutes", pattern)
			}

			// The group's own guard, if it has one.
			for _, tag := range op.Tags {
				fn, ok := groupGuard[tag]
				if !ok {
					continue
				}
				if op.Responses == nil || op.Responses.Status(http.StatusServiceUnavailable) == nil {
					t.Errorf("%s is tagged %q and declares no 503: %s answers one for every "+
						"operation in that group when the deployment has not configured it",
						pattern, tag, fn)
				}
			}

			// A `default` response would satisfy every rule above while
			// telling a client nothing, and it would turn Conform into a
			// catch-all that accepts any status this API ever answers. If one
			// is ever wanted it should be argued, not arrived at.
			if op.Responses != nil {
				if d := op.Responses.Default(); d != nil && d.Value != nil {
					t.Errorf("%s declares a `default` response: it satisfies every rule here "+
						"while describing nothing, and it makes apitest.Conform accept any status", pattern)
				}
			}
		}
	}
}

// And the 500 is not only declared, it is driven -- so Conform judges the real
// response rather than a schema nobody has produced.
func TestAFailingStoreAnswersTheDocumented500(t *testing.T) {
	h := transcriptionRouter(t, &fakeTranscription{statesErr: errors.New("connection reset by peer")}, true)

	rec := getTranscription(t, h, "chr_owner")
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500: %s", rec.Code, rec.Body.String())
	}
	apitest.Conform(t, "getTranscriptionReport", rec)

	var body wire.Error
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("body is not the documented envelope: %v", err)
	}
	if body.Code != codeInternal {
		t.Errorf("code = %q, want %q", body.Code, codeInternal)
	}
	// The cause belongs in the log, not in a body that may cross the WAN.
	if strings.Contains(body.Message, "connection reset") {
		t.Errorf("message %q relays the underlying error", body.Message)
	}
}

// Every operation that binds a parameter, called with a malformed one.
//
// This is criterion 9's last clause, and it is live for the first time: PR 1
// migrated four operations that bind nothing, so `bindError` could only be
// tested directly. These six bind an `{id}`, and one binds a header too.
//
// What it holds: the generated wrapper answers BEFORE the handler runs, from
// code inside wire.gen.go that is not "a handler" — so every other guard in
// this package passes while it answers text/plain. Conform is what says the
// body is the documented envelope, and the loop is what stops a future
// operation opting out by simply not being tested.
func TestEveryParameterBindingOperationRefusesAMalformedOne(t *testing.T) {
	f := newFakeAccounts()
	owner := f.signIn(person("owner@example.com", true), "owner-token")
	_ = owner
	h := testRouter(f)

	cases := []struct {
		operationID  string
		method, path string
		token        string
		headers      map[string]string
	}{
		{"revokeSession", http.MethodDelete, "/auth/sessions/not-a-uuid", "owner-token", nil},
		{"createUserInvite", http.MethodPost, "/admin/users/not-a-uuid/invite", "owner-token", nil},
		{"deleteUser", http.MethodDelete, "/admin/users/not-a-uuid", "owner-token", nil},
		{"getUpload", http.MethodGet, "/memos/uploads/not-a-uuid", "owner-token", nil},
		{"abandonUpload", http.MethodDelete, "/memos/uploads/not-a-uuid", "owner-token", nil},
		{"appendChunk", http.MethodPatch, "/memos/uploads/not-a-uuid", "owner-token",
			map[string]string{"Upload-Offset": "0", "Content-Type": "application/octet-stream"}},
		// The header parameter, malformed rather than the path one — a
		// different binder, the same envelope.
		{"appendChunk", http.MethodPatch, "/memos/uploads/" + someUUID, "owner-token",
			map[string]string{"Upload-Offset": "not-a-number", "Content-Type": "application/octet-stream"}},

		// The two query binders. `?limit=` with an EMPTY value is one of these:
		// the key is present and unparseable, where before CHRN-97 it read as
		// absent and took the default. Pinned here so the change is a test
		// rather than something a client discovers.
		{"getTriageBatch", http.MethodGet, "/triage/batch?limit=not-a-number", "owner-token", nil},
		{"getTriageBatch", http.MethodGet, "/triage/batch?limit=", "owner-token", nil},
		{"listDeferred", http.MethodGet, "/triage/deferred?limit=not-a-number", "owner-token", nil},

		// The wiki's binders (CHRN-98): two query limits, a cursor that is
		// merely a string, and two REQUIRED query parameters whose absence is
		// the binder's 400 rather than the handler's.
		{"listNotes", http.MethodGet, "/notes?page=estate&limit=not-a-number", "owner-token", nil},
		{"listNotes", http.MethodGet, "/notes", "owner-token", nil},
		{"listNoteRevisions", http.MethodGet, "/notes/CHR-0311/revisions?limit=not-a-number", "owner-token", nil},
		{"listNoteBacklinks", http.MethodGet, "/notes/CHR-0311/backlinks?limit=not-a-number", "owner-token", nil},
		{"search", http.MethodGet, "/search?q=pruner&limit=not-a-number", "owner-token", nil},
		{"search", http.MethodGet, "/search", "owner-token", nil},
		{"searchNotes", http.MethodGet, "/notes/search?q=pruner&limit=not-a-number", "owner-token", nil},
		{"searchNotes", http.MethodGet, "/notes/search", "owner-token", nil},

		// The recording behind a note (CHRN-107): the two {memo_id} binders.
		// getNoteProvenance's own 400 is noteRef's rather than the generated
		// binder's, so it runs after the availability guard and is driven in
		// memos_test.go against a router that has a store — same envelope,
		// different producer.
		{"getMemoTranscript", http.MethodGet, "/transcripts/not-a-uuid", "owner-token", nil},
		{"getMemoAudio", http.MethodGet, "/audio/not-a-uuid", "owner-token", nil},
		{"recordDeviceTranscript", http.MethodPut, "/transcripts/not-a-uuid/device", "owner-token", nil},

		// Discussions (CHRN-99): the page list's binders and the one {id}.
		{"listDiscussions", http.MethodGet, "/discussions?page=estate&limit=not-a-number", "owner-token", nil},
		{"listDiscussions", http.MethodGet, "/discussions", "owner-token", nil},
		{"removeParticipant", http.MethodDelete, "/discussions/DSC-0007/participants/not-a-uuid", "owner-token", nil},
	}

	for _, tc := range cases {
		t.Run(tc.operationID+" "+tc.path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			r := httptest.NewRequest(tc.method, tc.path, nil)
			r.Header.Set("Authorization", "Bearer "+tc.token)
			for k, v := range tc.headers {
				r.Header.Set(k, v)
			}
			h.ServeHTTP(rec, r)

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400: %s", rec.Code, rec.Body.String())
			}
			apitest.Conform(t, tc.operationID, rec)

			var body wire.Error
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("body is not the documented envelope: %v", err)
			}
			if body.Code != codeInvalidParameter {
				t.Errorf("code = %q, want %q", body.Code, codeInvalidParameter)
			}
			// The regression bindError exists to prevent: pathUUID answered a
			// flat message "rather than leaking the shape of the id space
			// through a lookup", where the generated text says
			// "invalid UUID length: 10".
			if strings.Contains(body.Message, "UUID") || strings.Contains(body.Message, "length") {
				t.Errorf("message %q relays the parser's own words", body.Message)
			}
		})
	}
}

// Every field the domain types put on the wire reaches the document, and the
// document declares no field they cannot send.
//
// ============================================================================
// THE GUARD triagewire.go's HEADER CLAIMS, MADE REAL.
// ============================================================================
//
// That file argues against pointing `x-go-type` at internal/triage on the
// grounds that the document would then describe whatever the Go struct happened
// to say — "a guard that cannot fail is not one". Transcribing instead buys the
// separation, and costs a different failure: the transcription can simply be
// WRONG, in the same direction, in both the schema and the mapper. `Conform`
// cannot see that, because it validates responses against the document and both
// halves agree.
//
// Which is not hypothetical. The first version of this PR dropped three fields
// off `scribe.Proposal` — `target_note`, `body` and `opening_post`, the ones a
// person needs in order to confirm an append or read a drafted note — and
// declared one on `BatchItem` that no type can set. Everything was green: the
// build, the staleness guard, `Conform`, all 26 operations' response rules.
//
// So the two are compared directly. Not by aliasing the types, which is what
// the header refuses — by asserting that a struct which was serialised straight
// to the wire before CHRN-97 still has every one of its fields described.
func TestEveryTriageFieldReachesTheDocument(t *testing.T) {
	schemas := apitest.Doc(t).Components.Schemas

	// The domain types that WERE the wire before this epic, each beside the
	// schema that now describes it. A type here is a promise that the document
	// covers it; adding a field to one of them and not to openapi.yaml fails.
	//
	// ONE PROPERTY IS THE PROJECTION'S AND NOT THE DOMAIN'S. A proposal's
	// `generated` is the tier-1 marking (CHRN-100): stamped by toProposal on
	// the way out, because it is a fact about which store the row lives in
	// and not a field the Scribe emits or the tier-1 store keeps. It is
	// named here so the third direction of the check still holds for
	// everything else — a property nothing sets is still a failure.
	wireOnly := map[string]map[string]bool{
		"Proposal": {"generated": true},
	}
	cases := []struct {
		schema string
		value  any
	}{
		{"BatchItem", triage.BatchItem{}},
		{"Proposal", scribe.Proposal{}},
		{"ClearedField", scribe.ClearedField{}},
		{"LinkState", triage.LinkState{}},
		{"TriageDecision", triage.Item{}},
		{"Override", triage.Override{}},
		{"TriageResult", triage.Result{}},
		{"DeferredItem", triage.DeferredItem{}},
		{"TriageReport", triage.AdminReport{}},
		{"BacklogReport", triage.BacklogReport{}},
	}

	for _, tc := range cases {
		t.Run(tc.schema, func(t *testing.T) {
			ref, ok := schemas[tc.schema]
			if !ok || ref.Value == nil {
				t.Fatalf("openapi.yaml has no schema %q", tc.schema)
			}

			onTheType := map[string]bool{}
			rt := reflect.TypeOf(tc.value)
			for i := range rt.NumField() {
				tag := rt.Field(i).Tag.Get("json")
				if tag == "" || tag == "-" {
					continue
				}
				onTheType[strings.Split(tag, ",")[0]] = true
			}

			for name := range onTheType {
				if _, ok := ref.Value.Properties[name]; !ok {
					t.Errorf("%s.%s is serialised by the domain type and the document does not describe it — "+
						"a client generated from openapi.yaml will never see it", tc.schema, name)
				}
			}
			for name := range ref.Value.Properties {
				if wireOnly[tc.schema][name] {
					continue
				}
				if !onTheType[name] {
					t.Errorf("%s declares %q, which no domain field can set — "+
						"every response will omit it, and a generated client gets a field that is always absent",
						tc.schema, name)
				}
			}
		})
	}
}

// The same guard for the reference types, which were never on the wire before
// CHRN-104 and so carry no json tags to compare.
//
// The projection is therefore stated as a table -- Go field to wire property --
// and checked in three directions: every exported field of the domain type is
// in the table, every table entry names a property the schema declares, and
// every schema property is the image of some field. A field added to
// resolve.Resolution and not to openapi.yaml fails the first; a property
// declared that nothing sets fails the third. The one deliberate projection is
// Ref onto its token, which holds because a token is unique within one scan's
// output and echoing all five fields back would restate the request per card.
func TestEveryResolutionFieldReachesTheDocument(t *testing.T) {
	schemas := apitest.Doc(t).Components.Schemas

	// "-" is a field DELIBERATELY not on the wire, and the table has to say so
	// rather than leave it out: a tombstone withholds a note's title and page
	// on purpose, and the guard should read as that decision rather than as a
	// gap. `computed` names properties no field backs — a page's path is a
	// fact about ancestry, produced at read time.
	cases := []struct {
		schema   string
		value    any
		wire     map[string]string // Go field -> property, or "-"
		computed []string
	}{
		{"Resolution", resolve.Resolution{}, map[string]string{
			"Ref": "token", "State": "state", "Upstream": "upstream",
			"FetchedAt": "fetched_at", "LastResolvedAt": "last_resolved_at", "Explain": "explain",
		}, nil},
		{"ResolutionUpstream", resolve.Upstream{}, map[string]string{
			"Key": "key", "Outcome": "outcome", "DisplayName": "display_name",
			"Title": "title", "URL": "url", "Recoverable": "recoverable",
		}, nil},
		{"ReferenceDescriptor", markdown.Reference{}, map[string]string{
			"System": "system", "Key": "key", "Target": "target", "Token": "token", "Number": "number",
		}, nil},

		// CHRN-98's transcriptions of E5.
		{"Page", store.Page{}, map[string]string{
			"ID": "id", "ParentID": "parent_id", "Slug": "slug", "CreatedAt": "created_at", "UpdatedAt": "updated_at",
		}, []string{"path"}},
		{"Revision", store.NoteRevision{}, map[string]string{
			"ID": "id", "NoteID": "-", "Seq": "seq", "Title": "title", "Body": "body", "MemoID": "memo_id",
			"AuthorID": "author_id", "CreatedAt": "created_at", "ConfirmedBy": "confirmed_by",
			"Verb": "verb", "RestoredFrom": "restored_from",
		}, nil},
		{"NoteTombstone", store.Note{}, map[string]string{
			"ID": "-", "Number": "ref", "PageID": "-", "CurrentRevisionID": "-", "AuthorID": "-",
			"CreatedAt": "-", "UpdatedAt": "-", "DeletedAt": "deleted_at", "DeletedBy": "deleted_by",
		}, nil},
		{"DiscussionSummary", store.Discussion{}, map[string]string{
			"ID": "-", "Number": "ref", "PageID": "-", "Title": "title", "CreatedAt": "-",
			"ResolvedAt": "resolved_at", "ResolvedBy": "-", "ResolvedNoteID": "-",
		}, nil},
		// CHRN-105: the id stays off the wire as on every note payload; the
		// page id becomes the path it names, as Page's does.
		{"Backlink", store.Backlink{}, map[string]string{
			"NoteID": "-", "Number": "ref", "Title": "title", "PageID": "page",
		}, nil},
		{"SearchHit", store.SearchHit{}, map[string]string{
			"Kind": "kind", "NoteID": "-", "Number": "ref", "Title": "title", "PageID": "-",
			"MemoID": "memo_id", "Model": "model", "Snippet": "snippet", "Rank": "rank", "CreatedAt": "created_at",
		}, nil},
		// CHRN-116: the notes-only hit. No memo and no model on either side,
		// and a field added to store.NoteHit fails here until it is placed.
		{"NoteSearchHit", store.NoteHit{}, map[string]string{
			"NoteID": "-", "Number": "ref", "Title": "title", "PageID": "-",
			"Snippet": "snippet", "Rank": "rank", "CreatedAt": "created_at",
		}, nil},

		// CHRN-99's transcriptions of E6. The three resolution columns fold
		// into one `resolved` object; a turn's html and references are
		// computed from its body at read time.
		{"Discussion", store.Discussion{}, map[string]string{
			"ID": "-", "Number": "ref", "PageID": "page", "Title": "title", "CreatedAt": "created_at",
			"ResolvedAt": "resolved", "ResolvedBy": "resolved", "ResolvedNoteID": "resolved",
		}, nil},
		{"Turn", store.DiscussionTurn{}, map[string]string{
			"ID": "id", "DiscussionID": "-", "Seq": "seq", "AuthorID": "author_id", "AuthorKind": "author_kind",
			"Body": "body", "CreatedAt": "created_at", "ComposedAt": "composed_at", "MemoID": "memo_id",
		}, []string{"html", "references"}},
		{"Participant", store.DiscussionParticipant{}, map[string]string{
			"DiscussionID": "-", "UserID": "user_id", "Kind": "kind", "DisplayName": "display_name",
			"AddedAt": "added_at", "AddedBy": "added_by", "RemovedAt": "removed_at", "RemovedBy": "removed_by",
			"LastReadSeq": "last_read_seq", "LastReadAt": "last_read_at",
		}, nil},
	}

	for _, tc := range cases {
		t.Run(tc.schema, func(t *testing.T) {
			ref, ok := schemas[tc.schema]
			if !ok || ref.Value == nil {
				t.Fatalf("openapi.yaml has no schema %q", tc.schema)
			}
			// A composite (`allOf`) declares its properties across its parts;
			// Revision is RevisionMeta plus its text, and the guard has to see
			// through that or it judges an empty property set.
			declared := schemaProperties(ref.Value)

			images := map[string]bool{}
			rt := reflect.TypeOf(tc.value)
			for i := range rt.NumField() {
				f := rt.Field(i)
				if !f.IsExported() {
					continue
				}
				prop, ok := tc.wire[f.Name]
				if !ok {
					t.Errorf("%s.%s is on the domain type and the projection table does not say where it goes — "+
						"add it to openapi.yaml and to the table, or the generated clients never see it", rt.Name(), f.Name)
					continue
				}
				if prop == "-" {
					continue
				}
				if !declared[prop] {
					t.Errorf("%s.%s maps to %q, which schema %s does not declare", rt.Name(), f.Name, prop, tc.schema)
				}
				images[prop] = true
			}
			for _, name := range tc.computed {
				images[name] = true
			}
			for name := range declared {
				if !images[name] {
					t.Errorf("%s declares %q, which no domain field maps to — every response will omit it, "+
						"and a generated client gets a field that is always absent", tc.schema, name)
				}
			}
		})
	}
}

// schemaProperties flattens a schema's properties through its allOf parts.
func schemaProperties(s *openapi3.Schema) map[string]bool {
	out := map[string]bool{}
	for name := range s.Properties {
		out[name] = true
	}
	for _, part := range s.AllOf {
		if part.Value == nil {
			continue
		}
		for name := range schemaProperties(part.Value) {
			out[name] = true
		}
	}
	return out
}

// ONLY OWNER OPERATIONS CAN ANSWER A SearchHit (CHRN-116).
//
// SearchHit is the one schema in the document that can describe a transcript
// hit: it has `memo_id`, `model` and `kind: transcript`. The notes-only search
// answers NoteSearchHit, which has none of them, and the real-store test
// proves that route says nothing of a transcript today. This is the part that
// speaks to operations NOBODY HAS WRITTEN YET: a member operation that
// declares a response reaching SearchHit fails here, in the document, before a
// handler exists to be wrong.
//
// "Reaches" is transitive — through `$ref`, `properties`, `items`,
// `additionalProperties`, `allOf`, `oneOf` and `anyOf`, to any depth — because
// SearchHit is only ever reachable through a wrapper (`SearchResults.items`).
// A walk one level deep would see no operation answering it and pass for
// every document; so the walk is first shown to find it from `search`.
func TestOnlyOwnerOperationsAnswerASearchHit(t *testing.T) {
	doc := apitest.Doc(t)
	target, ok := doc.Components.Schemas["SearchHit"]
	if !ok || target.Value == nil {
		t.Fatal("openapi.yaml has no SearchHit schema; this guard has lost its subject")
	}
	reaches := func(ref *openapi3.SchemaRef) bool {
		return schemaReaches(ref, target.Value, map[*openapi3.Schema]bool{})
	}

	// Every schema an operation can answer with, on any status and media type.
	answers := func(op *openapi3.Operation) []*openapi3.SchemaRef {
		var out []*openapi3.SchemaRef
		if op.Responses == nil {
			return out
		}
		for _, resp := range op.Responses.Map() {
			if resp == nil || resp.Value == nil {
				continue
			}
			for _, media := range resp.Value.Content {
				if media != nil && media.Schema != nil {
					out = append(out, media.Schema)
				}
			}
		}
		return out
	}
	ok200 := func(op *openapi3.Operation) *openapi3.SchemaRef {
		resp := op.Responses.Status(http.StatusOK)
		if resp == nil || resp.Value == nil {
			return nil
		}
		media := resp.Value.Content.Get("application/json")
		if media == nil {
			return nil
		}
		return media.Schema
	}

	ops := apitest.Operations(t)

	// THE WALK CAN SEE A WRAPPER. If it cannot find SearchHit from `search`'s
	// own 200, every absence below is the walk's blindness and not a fact.
	search, ok := ops["search"]
	if !ok {
		t.Fatal("the document has no `search` operation")
	}
	if s := ok200(search); s == nil || !reaches(s) {
		t.Fatal("the walk does not find SearchHit from search's 200 schema; it is too shallow to guard anything")
	}

	// The notes-only search does not answer it.
	notes, ok := ops["searchNotes"]
	if !ok {
		t.Fatal("the document has no `searchNotes` operation")
	}
	s := ok200(notes)
	if s == nil {
		t.Fatal("searchNotes declares no 200 JSON schema")
	}
	if reaches(s) {
		t.Error("searchNotes's 200 schema reaches SearchHit: a member route can describe a transcript hit")
	}

	// And nothing else that is not the owner's does, now or later.
	var holders []string
	for name, op := range ops {
		pol, _ := op.Extensions["x-chronicle-policy"].(string)
		for _, schema := range answers(op) {
			if !reaches(schema) {
				continue
			}
			holders = append(holders, name)
			if pol != string(policyOwner) {
				t.Errorf("%s is %q and can answer a SearchHit; only an owner operation may — "+
					"a hit that can carry memo_id and kind: transcript is every author's transcripts", name, pol)
			}
			break
		}
	}
	sort.Strings(holders)
	if strings.Join(holders, ",") != "search" {
		t.Errorf("operations answering a SearchHit = %v, want only search. "+
			"If this is a new owner operation, say so here.", holders)
	}
}

// The walk itself, over schemas built by hand: one per edge it claims to
// follow, a chain of them, a cycle, and a tree with no target in it. Without
// this the test above rests on the document happening to exercise each edge.
func TestSchemaReachesFollowsEveryEdge(t *testing.T) {
	target := &openapi3.Schema{Description: "the needle"}
	hit := &openapi3.SchemaRef{Ref: "#/components/schemas/SearchHit", Value: target}
	wrap := map[string]func(inner *openapi3.SchemaRef) *openapi3.SchemaRef{
		"$ref": func(inner *openapi3.SchemaRef) *openapi3.SchemaRef {
			return &openapi3.SchemaRef{Ref: "#/components/schemas/Alias", Value: inner.Value}
		},
		"properties": func(inner *openapi3.SchemaRef) *openapi3.SchemaRef {
			return &openapi3.SchemaRef{Value: &openapi3.Schema{Properties: openapi3.Schemas{"hit": inner}}}
		},
		"items": func(inner *openapi3.SchemaRef) *openapi3.SchemaRef {
			return &openapi3.SchemaRef{Value: &openapi3.Schema{Items: inner}}
		},
		"additionalProperties": func(inner *openapi3.SchemaRef) *openapi3.SchemaRef {
			return &openapi3.SchemaRef{Value: &openapi3.Schema{
				AdditionalProperties: openapi3.AdditionalProperties{Schema: inner}}}
		},
		"allOf": func(inner *openapi3.SchemaRef) *openapi3.SchemaRef {
			return &openapi3.SchemaRef{Value: &openapi3.Schema{AllOf: openapi3.SchemaRefs{inner}}}
		},
		"oneOf": func(inner *openapi3.SchemaRef) *openapi3.SchemaRef {
			return &openapi3.SchemaRef{Value: &openapi3.Schema{OneOf: openapi3.SchemaRefs{inner}}}
		},
		"anyOf": func(inner *openapi3.SchemaRef) *openapi3.SchemaRef {
			return &openapi3.SchemaRef{Value: &openapi3.Schema{AnyOf: openapi3.SchemaRefs{inner}}}
		},
	}
	reaches := func(ref *openapi3.SchemaRef) bool { return schemaReaches(ref, target, map[*openapi3.Schema]bool{}) }

	if !reaches(hit) {
		t.Error("the target does not reach itself")
	}
	chain := hit
	for name, w := range wrap {
		if !reaches(w(hit)) {
			t.Errorf("the walk does not follow %s", name)
		}
		chain = w(chain)
	}
	if !reaches(chain) {
		t.Error("the walk does not follow all seven edges nested inside one another")
	}

	// No target anywhere, and a cycle: terminates, and answers no.
	loop := &openapi3.Schema{}
	loop.Properties = openapi3.Schemas{"self": {Value: loop}, "other": {Value: &openapi3.Schema{Items: &openapi3.SchemaRef{Value: loop}}}}
	if reaches(&openapi3.SchemaRef{Value: loop}) {
		t.Error("a tree with no SearchHit in it reaches one")
	}
	if reaches(nil) || reaches(&openapi3.SchemaRef{}) {
		t.Error("an empty schema reaches SearchHit")
	}
	// A cycle WITH the target past it is still found.
	loop.Properties["hit"] = hit
	if !reaches(&openapi3.SchemaRef{Value: loop}) {
		t.Error("a cycle hid the target behind it")
	}
}

// schemaReaches reports whether target is ref's schema or is reachable from
// it. Identity is the resolved *Schema: the loader resolves every `$ref` to
// the one value its component holds, so a schema reached by any spelling of
// the reference is the same pointer. visited makes a cycle terminate.
func schemaReaches(ref *openapi3.SchemaRef, target *openapi3.Schema, visited map[*openapi3.Schema]bool) bool {
	if ref == nil || ref.Value == nil {
		return false
	}
	s := ref.Value
	if s == target {
		return true
	}
	if visited[s] {
		return false
	}
	visited[s] = true

	next := []*openapi3.SchemaRef{s.Items, s.AdditionalProperties.Schema}
	for _, p := range s.Properties {
		next = append(next, p)
	}
	next = append(next, s.AllOf...)
	next = append(next, s.OneOf...)
	next = append(next, s.AnyOf...)
	for _, n := range next {
		if schemaReaches(n, target, visited) {
			return true
		}
	}
	return false
}
