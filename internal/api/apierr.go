package api

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/Einlanzerous/chronicle/internal/api/wire"
)

// The error shape, once, for every route in openapi.yaml (CHRN-97).
//
// `code` is the stable machine token a client branches on; `message` is the
// sentence a person reads and may change without notice. Two fields and no
// third: a details bag is where a handler leaks the shape of the id space one
// convenience at a time, which is the regression pathUUID's comment already
// refuses.
//
// These constants are the whole vocabulary. Adding one means adding it to the
// document in the same commit, because apitest.Conform validates every response
// this package produces against openapi.yaml and an undeclared shape fails
// there rather than in production.
const (
	codeUnauthorized = "unauthorized"
	codeOwnerOnly    = "owner_only"
	// codeReadOnlySession is a read-only credential (SERV-307) on a route outside
	// readOnlyRoutes.
	codeReadOnlySession = "read_only_session"
	codeRateLimited     = "rate_limited"
	codeInternal        = "internal"

	// codeInvalidParameter is the GENERATED wrapper's error, not a handler's.
	// See bindError.
	codeInvalidParameter = "invalid_parameter"

	// The three "configured elsewhere, or not at all" refusals. They are 503
	// and not 404 on the house rule this codebase states in four places: "not
	// configured here" and "wrong URL" are different facts and a client should
	// be able to tell them apart.

	// The codes the shared decoder and the credential surface answer with.
	// They are a client's branch points, so they are stable even when the
	// sentence beside them is not.
	codeUnsupportedMedia = "unsupported_media_type"
	codeBodyTooLarge     = "body_too_large"
	codeInvalidBody      = "invalid_body"
	codeFieldTooLong     = "field_too_long"
	codeInvalidInvite    = "invalid_invite"
	codeMissingField     = "missing_field"
	codeEmailTaken       = "email_taken"
	codeNotFound         = "not_found"
	codeOwnerImmutable   = "owner_immutable"
	codeAuthorHasMemos   = "author_has_memos"

	// Uploads. Every one is a client-visible answer with a specific remedy —
	// a phone deciding whether to resend, wait, or give up needs to tell "we
	// disagree about the offset" from "those were the wrong bytes".
	codeTriageUnconfigured = "triage_unconfigured"
	codeNotDeferrable      = "not_deferrable"

	codeUploadsUnconfigured = "uploads_unconfigured"
	codeLengthRequired      = "length_required"
	codeKeyReused           = "idempotency_key_reused"
	codeTooManyOpen         = "too_many_open_uploads"
	codeHashMismatch        = "content_hash_mismatch"
	codeOversend            = "oversend"

	// References (CHRN-104). Two refusals a client acts on differently: a
	// token that is not a reference is a client that sent prose, and a
	// descriptor that disagrees with its token is a client that edited what
	// the note payload handed it -- or is trying to pick an upstream.
	codeInvalidReference       = "invalid_reference"
	codeReferenceMismatch      = "reference_mismatch"
	codeReferencesUnconfigured = "references_unconfigured"

	// The wiki (CHRN-98). person_required is CH041 on the wire: authored text
	// needs a confirming person. slug_taken is two rows claiming one path.
	codeWikiUnconfigured = "wiki_unconfigured"
	codePersonRequired   = "person_required"
	codeSlugTaken        = "slug_taken"

	// The estate wiki (CHRN-100): this router was assembled with no tier-1
	// corpus behind it. serve always supplies one or refuses to boot.
	codeTier1Unconfigured = "tier1_unconfigured"

	// Discussions (CHRN-99). The three 409s on a turn are the store's rules
	// on the wire; the two 403s on a marker are CHRN-45's rulings 8 and 4.
	codeThreadsUnconfigured = "threads_unconfigured"
	codeAgentAfterAgent     = "agent_after_agent"
	codeDiscussionResolved  = "discussion_resolved"
	codeThreadBusy          = "thread_busy"
	codeNotAParticipant     = "not_a_participant"
	codeAgentHasNoMarker    = "agent_has_no_marker"
	codeResolutionFixed     = "resolution_fixed"
	codeNoteDeleted         = "note_deleted"

	// The recording behind a note (CHRN-107). Six codes, each one a branch a
	// client acts on differently -- and one deliberately NOT added:
	// `memo_not_readable` does not exist, because another account's memo
	// answers `not_found`, which is the whole reason for not adding it.
	//
	// No CHxxx joins them, and the absence is the point: three read-only
	// operations create no table, add no column and write nothing, so there is
	// no rule for a table guard to enforce. The next free block is CH120.

	// codeAudioPruned is the invariant on the wire: the recording was deleted
	// by policy and the transcript remains. Distinct from not_found because
	// DELETED and NEVER EXISTED are different facts, and 404 collapses them
	// into the one that reads like a bug.
	codeAudioPruned = "audio_pruned"

	// codeAudioMissing is CHRN-23's `missing`: the memo expects its audio and
	// the file is not there. 500 rather than 404 or 410 -- both of those would
	// tell a client the absence is expected, and it is not.
	codeAudioMissing = "audio_missing"

	// codeRetentionLowered and codeMemoDiscarded are raiseMemoRetention's two
	// 409s (CHRN-128): the level asked for is below the current one, or there
	// is no kept recording to speak of. A pruned memo answers codeAudioPruned,
	// the same fact getMemoAudio reports.
	codeRetentionLowered = "retention_lowered"
	codeMemoDiscarded    = "memo_discarded"

	// codeNoTranscript is a readable memo with no transcript row yet. Distinct
	// from not_found because the remedy is WAIT rather than "you have the
	// wrong id".
	codeNoTranscript = "no_transcript"

	// recordDeviceTranscript's two 422s (CHRN-149), two codes because a phone acts
	// differently on them. codeUnknownEngine is this server not admitting an
	// engine, which is what an OLDER server answers a newer app: keep the
	// transcript, offer it again. codeInvalidModel is a malformed name, which no
	// wait fixes: stop offering it.
	codeUnknownEngine = "unknown_engine"
	codeInvalidModel  = "invalid_model"

	// The two http.ServeContent can answer. Both are written in this API's
	// envelope by errorEnvelopeWriter; http.Error's text/plain would ship a
	// second error shape inside one document.
	codeRangeNotSatisfiable = "range_not_satisfiable"
	codePreconditionFailed  = "precondition_failed"

	// codeMemosUnconfigured is the memos group's guard, on
	// wiki_unconfigured's exact pattern.
	codeMemosUnconfigured = "memos_unconfigured"

	codeAudioUnconfigured         = "audio_unconfigured"
	codeTranscriptionUnconfigured = "transcription_unconfigured"
	codeAccountsUnconfigured      = "accounts_unconfigured"
	codeMetricsUnconfigured       = "metrics_unconfigured"
)

// ============================================================================
// WHAT STILL ANSWERS text/plain, AND WHOSE IT IS.
// ============================================================================
//
// Plan criterion 8 -- "no response from any route, generated or hand-written,
// carries a text/plain body" -- is met for the four operations this half of
// CHRN-97 migrated, and DEFERRED for the other 22. The shared wrappers above
// are converted, so every 401/403/429 they produce is the envelope; 44
// handler-level `http.Error` calls are not, and two of them are on the surface
// a client meets first:
//
//	session.go   POST /auth/session   401 "invalid or already-used invite"
//	session.go   DELETE /admin/users/{id}   403 "the owner account cannot be removed"
//
// They are left alone deliberately rather than overlooked. Converting them
// means declaring each status on each operation in openapi.yaml, which is the
// second half's work by ruling 2 -- and a handler answering the envelope on a
// route the document does not yet describe would be a shape nothing validates.
// The remaining counts, so a later reader can tell progress from drift:
// session.go 15, triage.go 9, upload.go 20.
//
// THE DEFERRAL IS ENFORCED RATHER THAN PROMISED, which is the part a comment
// alone could not do. Three of those calls are in SHARED code --
// decodeJSONLimit's 415, 413 and 400 -- and
// TestEveryOperationDeclaresWhatItsSharedCodeCanAnswer requires any operation
// with a request body to DECLARE all three. apitest.Conform then requires the
// body to match what was declared. So the half that declares those 22
// operations cannot declare them without converting these calls, and cannot
// convert them without declaring: neither half of the pair can ship alone.

// writeError answers with the documented envelope.
func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, wire.Error{Code: code, Message: message})
}

// bindError answers the generated ServerInterfaceWrapper's parameter-binding
// failures.
//
// IT IS SUPPLIED BECAUSE THE DEFAULT UNDOES THE ERROR-SHAPE DECISION.
// oapi-codegen's HandlerWithOptions installs this when ErrorHandlerFunc is nil:
//
//	http.Error(w, err.Error(), http.StatusBadRequest)
//
// which is text/plain, and reachable on the shipped surface the moment a route
// binds a parameter -- a malformed {id}, or an unparseable Upload-Offset. That
// code lives in wire.gen.go, so it is not "a handler" and every other guard in
// this package passes while it answers.
//
// IT DOES NOT RELAY err.Error(). The generated text is
// `Invalid format for parameter id: invalid UUID length: 5`, where pathUUID
// answers a flat "invalid id" and says why in its comment: "rather than leaking
// the shape of the id space through a lookup". The code carries the
// machine-readable part; the message stays as flat as the handler's.
//
// The cause is logged, at warn, because a client sending malformed parameters
// is worth seeing and the response deliberately does not describe itself.
func bindError(logger *slog.Logger) func(http.ResponseWriter, *http.Request, error) {
	return func(w http.ResponseWriter, r *http.Request, err error) {
		logger.WarnContext(r.Context(), "request parameter did not bind",
			"http.url", r.URL.Path, "error", err)

		// Required-parameter failures are a different fact from malformed ones
		// -- one is a client that did not send something, the other a client
		// that sent nonsense -- and a client can act on the difference.
		var required *wire.RequiredParamError
		var requiredHeader *wire.RequiredHeaderError
		if errors.As(err, &required) || errors.As(err, &requiredHeader) {
			writeError(w, http.StatusBadRequest, codeInvalidParameter,
				"a required parameter is missing")
			return
		}
		writeError(w, http.StatusBadRequest, codeInvalidParameter,
			"a parameter is missing or malformed")
	}
}
