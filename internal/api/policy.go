package api

import (
	"fmt"
	"net/http"
)

// The credential every route requires, declared once and enforced at
// construction (CHRN-97 ruling 1).
//
// ============================================================================
// WHY THIS EXISTS AT ALL
// ============================================================================
//
// Route registration is GENERATED from openapi.yaml, and oapi-codegen's
// std-http-server has one global middleware list with no per-operation hook --
// while this API has four different credential requirements across its routes.
// The seam is the BaseRouter: the generated code calls HandleFunc(pattern, h)
// on whatever ServeMux-shaped value it is handed, so this package hands it one
// that looks the pattern up here and wraps the handler before registering it.
//
// The wrap happens BEFORE registration, so the credential check runs ahead of
// the generated parameter binding. A 401 never costs a UUID parse, and a
// malformed id on a route you may not call answers 401 rather than telling you
// the id was malformed.
//
// ============================================================================
// A ROUTE WITH NO ENTRY HERE PANICS AT CONSTRUCTION.
// ============================================================================
//
// Not a 403, not a log line: the binary does not start. NewRouter runs at boot
// and in every router test, so an operation added to the document without a
// declared credential cannot reach production and cannot pass CI. Fail-closed
// in the shape CHRN-52 already uses for the tier-1 DSN -- a boundary that is
// merely usually enforced is not one.
//
// ============================================================================
// AND IT IS NOT A SECOND SOURCE OF TRUTH.
// ============================================================================
//
// Every operation in openapi.yaml carries `x-chronicle-policy`, and
// TestPolicyTableMatchesTheDocument compares this map against it operation by
// operation. The document is where a reviewer reads who may call what, and a
// widening is a diff there -- which is the whole point, because a widening
// hidden in Go is a widening nobody reviews.
type policy string

const (
	// policyPublic -- no credential. Exactly the two probes.
	policyPublic policy = "public"

	// policySignIn -- no credential, but rate-limited: these mint one. Both
	// unauthenticated minting endpoints are limited, because limiting one of
	// them just moves the target.
	policySignIn policy = "signin"

	// policyMember -- any account. The author is taken from the session and
	// never from anything the request carries.
	policyMember policy = "member"

	// policyOwner -- the owner account, and never an agent.
	policyOwner policy = "owner"
)

// routePolicy is keyed by the exact pattern the generated registration emits:
// "METHOD /path". Adding a route to openapi.yaml without adding it here is a
// panic at construction; adding it here without the document is a test failure.
var routePolicy = map[string]policy{
	"GET /healthz": policyPublic,
	"GET /readyz":  policyPublic,

	// The two unauthenticated endpoints that MINT a credential. Limiting only
	// one of them just moves the target: /auth/sso/cloudflare drives a JWKS
	// fetch and a database write per call.
	"POST /auth/session":        policySignIn,
	"POST /auth/sso/cloudflare": policySignIn,

	"DELETE /auth/session":       policyMember,
	"GET /auth/me":               policyMember,
	"PATCH /auth/me":             policyMember,
	"POST /auth/invite":          policyMember,
	"GET /auth/sessions":         policyMember,
	"DELETE /auth/sessions/{id}": policyMember,

	// Account administration. Owner only, and never an agent.
	"POST /admin/users":             policyOwner,
	"GET /admin/users":              policyOwner,
	"POST /admin/users/{id}/invite": policyOwner,
	"DELETE /admin/users/{id}":      policyOwner,

	// Memo ingest (CHRN-20). requireUser and not requireOwner: every account
	// records its own memos, and the author comes from the session rather than
	//anything the request carries.
	//
	// Deliberately NOT policySignIn. That bucket exists for unauthenticated
	// endpoints that mint a credential; a 20-per-minute cap on a chunked upload
	// would throttle ingest and nothing else. What bounds this surface instead
	// is the per-account cap on open sessions and the declared-size limit, both
	// in internal/upload.
	"POST /memos/uploads":        policyMember,
	"GET /memos/uploads/{id}":    policyMember,
	"PATCH /memos/uploads/{id}":  policyMember,
	"DELETE /memos/uploads/{id}": policyMember,

	// TRIAGE (CHRN-33) — the one place derived state becomes authored state.
	//
	// requireUser and not requireOwner: every account triages its own memos.
	// The author scoping is applied inside the service, PER ITEM on the POST as
	// well as on the GET, because a list that merely hides a memo is not access
	// control — a client naming an id directly never went through the list.
	"GET /triage/batch":    policyMember,
	"POST /triage/accept":  policyMember,
	"POST /triage/hold":    policyMember,
	"POST /triage/release": policyMember,
	"GET /triage/deferred": policyMember,

	"GET /admin/storage":       policyOwner,
	"GET /admin/transcription": policyOwner,
	// Spans every author's corpus, so owner rather than member.
	"GET /admin/triage": policyOwner,

	// REFERENCES (CHRN-104). Member and not owner: every account reads notes,
	// and a card is a read. What bounds this surface is the cap of fifty per
	// call and the resolver's own budget, not the sign-in limiter.
	"POST /references/resolve": policyMember,

	// THE WIKI (CHRN-98): pages, notes and search. Member and not owner:
	// every account reads and writes notes, and the one rule about WHO may
	// confirm authored text — a person, never an agent — is the store's
	// (CH041), answered by requirePerson before the round trip and by the
	// guard after it. Not this table's to express. It reaches the two
	// revision writes and NOT POST /pages: a page is a container with no
	// authored text and no confirming person, so an agent session may
	// create one, and the document says so.
	"GET /pages":                  policyMember,
	"POST /pages":                 policyMember,
	"GET /notes":                  policyMember,
	"POST /notes":                 policyMember,
	"GET /notes/{ref}":            policyMember,
	"GET /notes/{ref}/revisions":  policyMember,
	"POST /notes/{ref}/revisions": policyMember,
	"GET /notes/{ref}/backlinks":  policyMember,
	"GET /notes/{ref}/provenance": policyMember,
	// THE NOTES-ONLY SEARCH (CHRN-116). Member, agents included: notes are the
	// shared corpus the rows above already serve, and store.SearchNotes runs a
	// statement that names the notes tables and nothing else, so there is no
	// transcript in it to scope. A literal segment beside GET /notes/{ref},
	// which the mux ranks above the wildcard.
	"GET /notes/search": policyMember,
	// SEARCH SPANS EVERY AUTHOR'S TRANSCRIPTS, so owner rather than member --
	// GET /admin/triage's reasoning, and the triage batch's: "a list that
	// merely hides a memo is not access control." store.Search takes no actor
	// and its transcript half has no author predicate, so TRANSCRIPT SEARCH
	// STAYS OWNER-ONLY. The member-visible search over the shared notes is
	// GET /notes/search above (CHRN-116); a member-visible search of
	// transcripts would need a scoped query and a ruling on whose transcripts
	// an agent may see, and neither exists. The transcript half is what sets
	// the policy for this one operation.
	"GET /search": policyOwner,

	// DISCUSSIONS (CHRN-99). Member and not owner, agents included: an agent
	// posts a turn through the same door as a person, and what it may not do
	// — reply to itself, open a thread, resolve one, carry a marker, add a
	// participant — is the store's to refuse, per turn, not this table's.
	"GET /discussions":                            policyMember,
	"POST /discussions":                           policyMember,
	"GET /discussions/unread":                     policyMember,
	"GET /discussions/{ref}":                      policyMember,
	"POST /discussions/{ref}/turns":               policyMember,
	"POST /discussions/{ref}/read":                policyMember,
	"POST /discussions/{ref}/resolve":             policyMember,
	"POST /discussions/{ref}/participants":        policyMember,
	"DELETE /discussions/{ref}/participants/{id}": policyMember,

	// THE RECORDING BEHIND A NOTE (CHRN-107). Member and not owner, and
	// SCOPED IN THE HANDLER — triage's rule, stated there and applying here
	// for the same reason: "a list that merely hides a memo is not access
	// control, because a client naming an id directly never went through the
	// list." Metadata about a recording goes to every member who can read the
	// note it fed (GET /notes/{ref}/provenance, above, under the wiki's
	// group); the transcript's words and the audio's bytes go to the memo's
	// author and to the owner, and anybody else gets the answer an id that
	// names nothing gets. mayReadMemo is the whole of it.
	//
	// The paths are not under /memos/ because Go's ServeMux would panic
	// registering GET /memos/{id}/audio beside the shipped
	// GET /memos/uploads/{id} — see openapi.yaml, and the router test that
	// asserts construction with all three of these succeeds.
	"GET /transcripts/{memo_id}": policyMember,
	// CHRN-149: the phone's own transcript. Member, narrowed in the handler to
	// the memo's author ALONE: the owner may read those words, not write them.
	"PUT /transcripts/{memo_id}/device": policyMember,
	"GET /audio/{memo_id}":              policyMember,
	// CHRN-128: the pin. Member, narrowed in the handler to the memo's author
	// and the owner by the same mayReadMemo the two reads above use.
	"PUT /audio/{memo_id}/retention": policyMember,

	// TIER 1 (CHRN-100): the generated estate wiki, read from a mount. Member
	// and not owner: the pane sits beside every account's notes, and a read
	// of generated content is the least sensitive read this service has.
	// Nothing under this tag writes, so there is no policy stricter than
	// "signed in" to express.
	"GET /tier1/pages": policyMember,
	"GET /tier1/page":  policyMember,
}

// readOnlyRoutes is the ENUMERATED set of routes a read-only credential may
// call (SERV-307, plan SERV-293 Row 2). Every route NOT listed is refused with
// 403 `read_only_session` by requireUser, before the handler or any parameter
// binding runs.
//
// IT IS A LIST AND NOT A RULE. "Every GET" would have been shorter and wrong: a
// GET that reads a surface no MCP read tool offers (every author's transcripts,
// audio bytes, the account's device list, the owner's storage report) would be
// handed to a credential that a hosted conversation holds in memory. Each entry
// below is a route the offered MCP read tools actually call, found by reading
// internal/mcp, plus the two the transport itself needs.
//
// FAIL-CLOSED: a route added to openapi.yaml is absent from here, so a
// read-only credential is refused on it until somebody lists it on purpose --
// the opposite default from "it is a GET, so it must be fine".
//
// WHO HOLDS ONE: every hosted MCP session (MintHostedSession), for a person
// today and for an agent's service-token principal after SERV-308. A cookie
// session and an invite-redeemed session are not read-only and this table never
// applies to them.
//
// WHICH TOOLS: read_inbox's route, GET /triage/batch, is listed because a
// person's hosted session is offered read_inbox. Withholding read_inbox from an
// agent's session is the tool registry's call (SERV-308), not this table's: the
// credential is the same kind either way.
var readOnlyRoutes = map[string]bool{
	// The transport's own two calls. GET /auth/me is how the hosted transport
	// learns who the session is (internal/mcp.resolve) before it registers a
	// single tool; DELETE /auth/session is how it revokes its token when the
	// conversation ends, which a read-only credential must still be able to do.
	"GET /auth/me":         true,
	"DELETE /auth/session": true,

	// search_notes, get_note, list_pages, list_threads, get_thread, read_inbox.
	"GET /notes/search":      true,
	"GET /notes/{ref}":       true,
	"GET /pages":             true,
	"GET /discussions":       true,
	"GET /discussions/{ref}": true,
	"GET /triage/batch":      true,
}

// policyRouter is the ServeMux the generated registration writes into.
//
// It satisfies wire.ServeMux (HandleFunc + ServeHTTP) and delegates to a real
// *http.ServeMux. Since CHRN-97's third PR there is no second way in: every
// route this service serves is registered through here, so there is no longer a
// path by which one can be added without a credential.
type policyRouter struct {
	mux *http.ServeMux
	api *api

	// seen is what was actually registered through here, so a test can assert
	// the generated route set rather than trusting this file's map to describe
	// it.
	seen map[string]policy
}

func newPolicyRouter(mux *http.ServeMux, a *api) *policyRouter {
	return &policyRouter{mux: mux, api: a, seen: map[string]policy{}}
}

// HandleFunc wraps by declared policy, then registers.
func (p *policyRouter) HandleFunc(pattern string, h func(http.ResponseWriter, *http.Request)) {
	pol, ok := routePolicy[pattern]
	if !ok {
		// The document grew a route and nobody said who may call it. Refusing
		// to start is the only answer that cannot be ignored: a default of
		// "public" ships an open route, and a default of "owner" ships a route
		// nobody can reach and that somebody then widens in a hurry.
		panic(fmt.Sprintf(
			"api: %q is in openapi.yaml but has no entry in routePolicy. "+
				"Every route declares its credential in both places; see internal/api/policy.go.",
			pattern))
	}

	p.seen[pattern] = pol
	p.mux.HandleFunc(pattern, p.wrap(pol, h))
}

func (p *policyRouter) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	p.mux.ServeHTTP(w, r)
}

// wrap applies the policy's middleware.
func (p *policyRouter) wrap(pol policy, h http.HandlerFunc) http.HandlerFunc {
	switch pol {
	case policyPublic:
		return h
	case policySignIn:
		return p.api.limitSignIn(h)
	case policyMember:
		return p.guarded(p.api.requireUser, h)
	case policyOwner:
		return p.guarded(p.api.requireOwner, h)
	default:
		// Unreachable while policy is a closed set, and a panic rather than a
		// fallthrough for the reason above: there is no safe default.
		panic(fmt.Sprintf("api: unknown policy %q", pol))
	}
}

// guarded applies a credential wrapper, or refuses the route when there is no
// credential surface to apply it with.
//
// Deps.Accounts is nil only in a test that builds a probes-only router; setup()
// always supplies it. Before the generated registration, such a router simply
// had no /admin routes and they answered 404. Now every operation in the
// document is registered, so the honest answer is 503 naming the reason -- the
// same shape an absent audio store and an absent transcription store already
// use, and for the same stated reason: "not configured here" and "wrong URL"
// are different facts.
//
// What it must never be is unguarded. Registering the bare handler when there
// is nothing to check the credential with would serve owner-only reports to
// anybody, which is why this returns a refusal rather than skipping the wrap.
func (p *policyRouter) guarded(wrapper func(http.HandlerFunc) http.HandlerFunc, h http.HandlerFunc) http.HandlerFunc {
	if p.api.accounts == nil {
		return func(w http.ResponseWriter, r *http.Request) {
			writeError(w, http.StatusServiceUnavailable, codeAccountsUnconfigured,
				"this deployment has no credential surface, so no authenticated route can be served")
		}
	}
	return wrapper(h)
}
