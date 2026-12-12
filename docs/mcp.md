# Chronicle's MCP tools

What the server offers an agent, and what each call costs. The registry and the
caps are in `internal/mcp/` (`Tools()` in `registry.go`, the limits in
`read.go`); where this page and the code disagree, the code is right. Setting up
a transport and a token is in
[`deploy/README.md`](../deploy/README.md#the-mcp-server-chrn-65).

There are seven tools. **All of them read; none changes anything** (the writes
are CHRN-67), so every session is offered all seven: stdio as a person, stdio as
an agent, and hosted. Reading a thread does not mark it read.

## What applies to every tool

- **One HTTP request per call** to Chronicle's API, as the session's account. No
  upstream (Switchyard, Amber) is dialled: references stay as written.
- **A limit is clamped, never refused.** Over the cap it is lowered; 0 or less
  means the default. The answer echoes the `limit` used, with `limit_clamped`
  when that is not what was asked for.
- **A limit that cuts matches is not flagged.** `search_notes` and `read_inbox`
  have no cursor and no "there is more" field. Read a full list as possibly
  incomplete.
- **The result is sent twice.** It is returned as `structuredContent` and again
  as a JSON text block, so the whole `CallToolResult` on the wire is a little
  over twice the sizes below. Which of the two reaches the model is the client's
  choice.
- **The definitions cost context too.** `tools/list` for all seven is about
  15.5 KB of JSON (names, descriptions, input and output schemas).

## The tools

Sizes are bytes of the result's JSON text, measured on 2026-12-12 against a
local app with invented, short content (CHRN-168; the raw results are on
CHRN-66). They show the shape of the cost, not what a real corpus will return.

| tool | arguments | returns | bound | measured | definition |
|---|---|---|---|---|---|
| `whoami` | none | the account, its kind, the transport, `may_write` | fixed | 179 | 1.2 KB |
| `search_notes` | `query`, `limit` | ref, title, snippet, rank, date; best first | 10 by default, 100 at most; no cursor | 306 for 1 hit; 2.2 KB for 10; 2.7 KB for 12 | 2.4 KB |
| `get_note` | `ref` | title, page, markdown body, revision, references, the threads it concluded from | body cut at 20 000 characters; **`references` is not cut** | 874 for a short note; 36.9 KB for a cut one | 3.9 KB |
| `list_pages` | none | every page path, sorted | **none**: grows with the tree | 67 for 3 pages | 0.8 KB |
| `list_threads` | `page`, `limit`, `cursor` | ref, title, resolved, date; oldest first | 10 by default, 200 at most; `next_cursor` | 1.0 KB for 10; 1.2 KB for 12 | 1.8 KB |
| `get_thread` | `ref` | title, page, resolved, turns in order | newest 100 turns; **no cap on a turn's length** | 606 for 3 turns; 17.5 KB for 100 | 2.2 KB |
| `read_inbox` | `limit` | untriaged memos, oldest first, with a transcript excerpt and the proposal's state | 10 by default, 25 at most; no cursor; excerpt at most 400 characters | 240 empty; 2.8 KB for 10; 6.4 KB for 25 | 3.1 KB |

### Choosing one

- Holding a ref: `get_note` (`CHR-…`) or `get_thread` (`DSC-…`).
- Looking for a note by what it says: `search_notes`. It searches written notes
  only, never a transcript.
- Looking for a thread nobody gave you: `list_pages`, then `list_threads` for a
  page. A thread filed on no page cannot be listed.
- "What is waiting?": `read_inbox`.

### Things that are easy to get wrong

- **`read_inbox` is the inbox of the account the session acts as.** The owner
  sees every author's waiting memos; any other account sees only its own. An
  agent account captures no memos today, so its empty answer (which says so in
  `note`) says nothing about the owner's inbox. It is also the one tool that
  puts transcript text in front of a model.
- **`get_note` on a long note** returns `truncated: true` and `body_chars`, the
  full length. There is no way to fetch the rest. `references` still covers the
  whole body, one entry per occurrence, so it can name pointers that are not in
  the text returned and can be nearly as large as the body (CHRN-178).
- **`get_thread` on a long thread** drops the oldest turns, the opening one
  included, and says how many in `turns_omitted`. `author` is absent for someone
  who is not a participant, which includes an agent that replied; `author_kind`
  is always there.

## Answers that are not a result

"Nothing by that ref", "withdrawn" and "off in this deployment" are results, not
tool errors. The field that says which differs by tool:

| tool | field | values |
|---|---|---|
| `search_notes` | `availability` | `ok`, `unconfigured` |
| `get_note` | `availability` | `ok`, `not_found`, `withdrawn` (with who and when), `unconfigured` |
| `get_thread`, `list_threads` | `status` | `ok`, `not_found`, `unconfigured` |
| `list_pages` | `status` | `ok`, `unconfigured` |
| `read_inbox` | `unconfigured: true` | set when triage is off; the only one of these a real deployment can produce today |

A 503 counts as "off" only when Chronicle's own error code says so; any other
503 is a tool error asking for a retry. A refused argument (400) is a tool
error: `search_notes` and `get_note` give Chronicle's reason, `get_thread` and
`list_threads` only the status (CHRN-179).
