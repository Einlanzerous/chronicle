# Changelog

## [1.37.0](https://github.com/Einlanzerous/chronicle/compare/v1.36.0...v1.37.0) (2026-12-31)


### Features

* **api:** accept a transcript made on the phone (CHRN-149) ([#212](https://github.com/Einlanzerous/chronicle/issues/212)) ([4c9493e](https://github.com/Einlanzerous/chronicle/commit/4c9493e1c06a7a60286c1f51cb75e15723a054f6))


### Bug Fixes

* **mcp:** one shared rule for a 503 that means "off" (CHRN-169) ([#214](https://github.com/Einlanzerous/chronicle/issues/214)) ([87942c9](https://github.com/Einlanzerous/chronicle/commit/87942c943c6bc680796028e52908f7256d04ed8d))

## [1.36.0](https://github.com/Einlanzerous/chronicle/compare/v1.35.3...v1.36.0) (2026-12-26)


### Features

* **tier1:** pass source_changed_at through from the wiki's page manifest (CHRN-181) ([#209](https://github.com/Einlanzerous/chronicle/issues/209)) ([4b88668](https://github.com/Einlanzerous/chronicle/commit/4b88668c011df2b639a72186dace1f098b566f13))


### Maintenance

* **mcp:** document the MCP tools and what each costs (CHRN-168) ([#207](https://github.com/Einlanzerous/chronicle/issues/207)) ([2089f99](https://github.com/Einlanzerous/chronicle/commit/2089f996bf577f9b7aa07b112d5411fbb12a3fff))

## [1.35.3](https://github.com/Einlanzerous/chronicle/compare/v1.35.2...v1.35.3) (2026-12-12)


### Bug Fixes

* **triage:** offer the live page tree to routing and accept (CHRN-174) ([#206](https://github.com/Einlanzerous/chronicle/issues/206)) ([bfeecaf](https://github.com/Einlanzerous/chronicle/commit/bfeecafe94fa0ab515a69173dcc874f03a3acd17))


### Maintenance

* **ci:** build estate-asr on a GitHub-hosted runner (CHRN-175) ([#203](https://github.com/Einlanzerous/chronicle/issues/203)) ([e0a55dd](https://github.com/Einlanzerous/chronicle/commit/e0a55ddf0ce759bba8687322d7941a274fe3f4a6))
* **main:** release asr 0.1.5 ([#205](https://github.com/Einlanzerous/chronicle/issues/205)) ([01691e8](https://github.com/Einlanzerous/chronicle/commit/01691e89b738faa12480a334c0f233baaaf44462))

## [1.35.2](https://github.com/Einlanzerous/chronicle/compare/v1.35.1...v1.35.2) (2026-11-29)


### Maintenance

* **main:** release asr 0.1.4 ([#201](https://github.com/Einlanzerous/chronicle/issues/201)) ([535206a](https://github.com/Einlanzerous/chronicle/commit/535206a5bf067aded359d80e6c874866a4d455ae))
* **main:** release mobile 0.6.0 ([#192](https://github.com/Einlanzerous/chronicle/issues/192)) ([cb32862](https://github.com/Einlanzerous/chronicle/commit/cb32862088812fce95052e222e1f218c7b886c7b))

## [1.35.1](https://github.com/Einlanzerous/chronicle/compare/v1.35.0...v1.35.1) (2026-11-28)


### Bug Fixes

* **healthz:** report sha instead of commit on chronicle and asr (SATL-117) ([#200](https://github.com/Einlanzerous/chronicle/issues/200)) ([f2b18ae](https://github.com/Einlanzerous/chronicle/commit/f2b18aeb11798829c79817705f2e7af7084c1cb7))


### Maintenance

* **mcp:** test that an unknown email on the gateway audience is refused (CHRN-172) ([#198](https://github.com/Einlanzerous/chronicle/issues/198)) ([29c45c0](https://github.com/Einlanzerous/chronicle/commit/29c45c0cdcdf11d8f215425617a72060d2d6a05a))

## [1.35.0](https://github.com/Einlanzerous/chronicle/compare/v1.34.0...v1.35.0) (2026-11-23)


### Features

* **api:** read-only hosted tokens, refused by the API outside an enumerated allowlist (SERV-307) ([#195](https://github.com/Einlanzerous/chronicle/issues/195)) ([d0c333a](https://github.com/Einlanzerous/chronicle/commit/d0c333aca86e0dfe7b965c955c3bb11d01465fdf))


### Bug Fixes

* **web:** frontend quality pass, Firefox 160 floor (CHRN-171) ([#196](https://github.com/Einlanzerous/chronicle/issues/196)) ([8f353b7](https://github.com/Einlanzerous/chronicle/commit/8f353b73a4b9b4cb1cb915cac6d93a001abfc9ee))


### Maintenance

* **docs:** cut CLAUDE.md to the rules an agent cannot see from the code (SERV-317) ([#193](https://github.com/Einlanzerous/chronicle/issues/193)) ([382b294](https://github.com/Einlanzerous/chronicle/commit/382b294d40850f77247b2f2eca4b85d355bc99a3))

## [1.34.0](https://github.com/Einlanzerous/chronicle/compare/v1.33.0...v1.34.0) (2026-11-14)


### Features

* **auth:** accept the estate MCP gateway's Access audience as MCP-only (SERV-266) ([#191](https://github.com/Einlanzerous/chronicle/issues/191)) ([9949000](https://github.com/Einlanzerous/chronicle/commit/99490001f5ccf86341ef8de66cf651e455bb41e9))


### Maintenance

* **main:** release mobile 0.5.1 ([#189](https://github.com/Einlanzerous/chronicle/issues/189)) ([592b9c5](https://github.com/Einlanzerous/chronicle/commit/592b9c500e5b323634858a0ed07c27b169352d74))

## [1.33.0](https://github.com/Einlanzerous/chronicle/compare/v1.32.0...v1.33.0) (2026-11-04)


### Features

* **mcp:** get_thread, list_pages and list_threads (CHRN-166) ([#185](https://github.com/Einlanzerous/chronicle/issues/185)) ([9ceb543](https://github.com/Einlanzerous/chronicle/commit/9ceb543801ac1141c0e80510f095cd7dac1cb165))
* **mcp:** read_inbox, the memos awaiting triage for the account a session acts as (CHRN-167) ([#187](https://github.com/Einlanzerous/chronicle/issues/187)) ([63037b0](https://github.com/Einlanzerous/chronicle/commit/63037b0a897921b2ebf65d0475e97701ca266d18))
* **mcp:** search_notes and get_note, the first read tools (CHRN-165) ([#186](https://github.com/Einlanzerous/chronicle/issues/186)) ([f39aaab](https://github.com/Einlanzerous/chronicle/commit/f39aaabcce306e1e982fcac93eea35499f4bff76))
* **mcp:** the plumbing the read tools share, and a GET-only harness (CHRN-164) ([#183](https://github.com/Einlanzerous/chronicle/issues/183)) ([88f9528](https://github.com/Einlanzerous/chronicle/commit/88f9528c05a27ae874efe0a65656b0b8840419bc))

## [1.32.0](https://github.com/Einlanzerous/chronicle/compare/v1.31.0...v1.32.0) (2026-10-31)


### Features

* **metrics:** restore the two prune alarms CHRN-69 removed (CHRN-156) ([#180](https://github.com/Einlanzerous/chronicle/issues/180)) ([688ba71](https://github.com/Einlanzerous/chronicle/commit/688ba7194aeeecdd607400a68ecfb23320c7bd76))
* **store:** freeze tier2.users id and kind with users_guard, CH110 (CHRN-157) ([#182](https://github.com/Einlanzerous/chronicle/issues/182)) ([cf65288](https://github.com/Einlanzerous/chronicle/commit/cf65288da5a5189b6ee02d1b4aa569fbf9be7455))

## [1.31.0](https://github.com/Einlanzerous/chronicle/compare/v1.30.0...v1.31.0) (2026-10-27)


### Features

* **api:** a generated Go client for openapi.yaml, with its staleness guard (CHRN-65) ([#175](https://github.com/Einlanzerous/chronicle/issues/175)) ([7660804](https://github.com/Einlanzerous/chronicle/commit/7660804935b9af1093c6b4b0cfe997c62b0f6f5a))
* **mcp:** the MCP server — stdio as one account, hosted HTTP behind Access, both clients of the API (CHRN-65) ([#179](https://github.com/Einlanzerous/chronicle/issues/179)) ([85a622e](https://github.com/Einlanzerous/chronicle/commit/85a622e0303781161cb43646c3986cf299b79405))


### Bug Fixes

* **ops:** the restore drill copies the audio tree as root and fails on an incomplete copy (CHRN-133) ([#176](https://github.com/Einlanzerous/chronicle/issues/176)) ([ccb4a3a](https://github.com/Einlanzerous/chronicle/commit/ccb4a3a16c9edf5ab52225b6fa7a25f111900996))

## [1.30.0](https://github.com/Einlanzerous/chronicle/compare/v1.29.2...v1.30.0) (2026-10-25)


### Features

* **ops:** scripts/restore-drill.sh, the timed restore drill and its self-test (CHRN-132) ([#172](https://github.com/Einlanzerous/chronicle/issues/172)) ([9bf2eba](https://github.com/Einlanzerous/chronicle/commit/9bf2ebaedab5b55bd232a64b3f04ab0b1b5c2435))

## [1.29.2](https://github.com/Einlanzerous/chronicle/compare/v1.29.1...v1.29.2) (2026-10-17)


### Bug Fixes

* **store:** the ingest ratchet stops at the prune, like RaiseRetention (CHRN-136) ([#170](https://github.com/Einlanzerous/chronicle/issues/170)) ([8b70932](https://github.com/Einlanzerous/chronicle/commit/8b70932aef3d584f0ad5b816550ef151a8eb3fdf))


### Maintenance

* **main:** release asr 0.1.3 ([#169](https://github.com/Einlanzerous/chronicle/issues/169)) ([d713269](https://github.com/Einlanzerous/chronicle/commit/d71326952ee43dfa875e2fee22a0e8a2340b3c72))

## [1.29.1](https://github.com/Einlanzerous/chronicle/compare/v1.29.0...v1.29.1) (2026-10-16)


### Bug Fixes

* **web:** a discussion reloads by the live route after a mutation, not the thread it started on (CHRN-111) ([#166](https://github.com/Einlanzerous/chronicle/issues/166)) ([bb23427](https://github.com/Einlanzerous/chronicle/commit/bb234276a9e2aea2ddabd2afdc08451b2dbbdbe8))


### Maintenance

* **asr:** the Idempotency-Key doc no longer calls Chronicle's ingest key a header (CHRN-122) ([#167](https://github.com/Einlanzerous/chronicle/issues/167)) ([edff9be](https://github.com/Einlanzerous/chronicle/commit/edff9be715c694ceb01baf550a830335e8763eff))
* **main:** release mobile 0.5.0 ([#163](https://github.com/Einlanzerous/chronicle/issues/163)) ([8c2fde2](https://github.com/Einlanzerous/chronicle/commit/8c2fde2b6a39fa229d59719759f8ae5016891b26))
* **review:** REVIEW.md §5 sends a reviewer to policy.go for a route's guard (CHRN-129) ([#168](https://github.com/Einlanzerous/chronicle/issues/168)) ([3f0d8d4](https://github.com/Einlanzerous/chronicle/commit/3f0d8d4836a26a832babb7b2acdc697936d8aab2))

## [1.29.0](https://github.com/Einlanzerous/chronicle/compare/v1.28.0...v1.29.0) (2026-10-06)


### Features

* **auth:** the Access exchange tells a browser from the hosted MCP endpoint, and admits only people (CHRN-65) ([#157](https://github.com/Einlanzerous/chronicle/issues/157)) ([bce6f14](https://github.com/Einlanzerous/chronicle/commit/bce6f14380b6724af96a1299bee7cd99c617ed53))


### Bug Fixes

* **triage:** a refused decision is attempted again when accepted unchanged (CHRN-141) ([#155](https://github.com/Einlanzerous/chronicle/issues/155)) ([a106bd8](https://github.com/Einlanzerous/chronicle/commit/a106bd83a6898fc1e1435f57855ff592ffc7ccb2))

## [1.28.0](https://github.com/Einlanzerous/chronicle/compare/v1.27.0...v1.28.0) (2026-10-04)


### Features

* **api:** notes-only search any account may call — GET /notes/search (CHRN-116) ([#152](https://github.com/Einlanzerous/chronicle/issues/152)) ([5e3f958](https://github.com/Einlanzerous/chronicle/commit/5e3f958a1a3416901882ce4b8f975f9124059410))
* **metrics:** queue, ASR latency, routing agreement, prune volume (CHRN-69) ([#148](https://github.com/Einlanzerous/chronicle/issues/148)) ([300574f](https://github.com/Einlanzerous/chronicle/commit/300574f9f07dc4702318e58ebbc2e3fdba7b27a9))


### Bug Fixes

* **switchyard:** build ticket links from a public base, not the API address (CHRN-140) ([#153](https://github.com/Einlanzerous/chronicle/issues/153)) ([608ed32](https://github.com/Einlanzerous/chronicle/commit/608ed3203cdb8051a800f30a50c0a85aae2f492a))


### Maintenance

* **main:** release mobile 0.3.0 ([#146](https://github.com/Einlanzerous/chronicle/issues/146)) ([a8de27c](https://github.com/Einlanzerous/chronicle/commit/a8de27cbcc5578f570db84174a17eeda40675eac))

## [1.27.0](https://github.com/Einlanzerous/chronicle/compare/v1.26.0...v1.27.0) (2026-10-04)


### Features

* **api:** pin a memo's audio after the fact — raise retention from the note view (CHRN-128) ([#144](https://github.com/Einlanzerous/chronicle/issues/144)) ([7e8b33c](https://github.com/Einlanzerous/chronicle/commit/7e8b33ce10d2ae1744dd28f686c83f7a4d866ec4))

## [1.26.0](https://github.com/Einlanzerous/chronicle/compare/v1.25.0...v1.26.0) (2026-10-04)


### Features

* **web:** batch triage at a keyboard — the /triage screen (CHRN-55) ([#142](https://github.com/Einlanzerous/chronicle/issues/142)) ([0748834](https://github.com/Einlanzerous/chronicle/commit/0748834e7f8b3aea757b83b560e94f8bd6191f85))

## [1.25.0](https://github.com/Einlanzerous/chronicle/compare/v1.24.0...v1.25.0) (2026-10-03)


### Features

* **scribe:** a proposal pump that routes every transcribed memo, yielding the GPU to transcription (CHRN-126) ([#140](https://github.com/Einlanzerous/chronicle/issues/140)) ([0e4a65a](https://github.com/Einlanzerous/chronicle/commit/0e4a65a584b8bf0a6e28cc933674bbb2eefc1003))

## [1.24.0](https://github.com/Einlanzerous/chronicle/compare/v1.23.0...v1.24.0) (2026-09-27)


### Features

* **mobile:** an Android release track -- signed APKs on mobile-v* tags, with a guard that rejects --dart-define (CHRN-125) ([#134](https://github.com/Einlanzerous/chronicle/issues/134)) ([d91a825](https://github.com/Einlanzerous/chronicle/commit/d91a825eddd89858aa9254c02d1250088261933b))
* **web:** show when a memo was recorded, not when it arrived (CHRN-123) ([#130](https://github.com/Einlanzerous/chronicle/issues/130)) ([7aff29d](https://github.com/Einlanzerous/chronicle/commit/7aff29d1e6c5b3fc932fcadb08f751d775c91bfa))


### Bug Fixes

* **api:** state one duration for a memo on every surface that shows one (CHRN-85) ([#132](https://github.com/Einlanzerous/chronicle/issues/132)) ([1b3d1ec](https://github.com/Einlanzerous/chronicle/commit/1b3d1ecd0f2a88d725368001a86d621c3885c68c))


### Maintenance

* **main:** release mobile 0.2.0 ([#138](https://github.com/Einlanzerous/chronicle/issues/138)) ([baeacdd](https://github.com/Einlanzerous/chronicle/commit/baeacdd6afa1ba1e8dd8be7818ace7b65feee2a0))

## [1.23.0](https://github.com/Einlanzerous/chronicle/compare/v1.22.0...v1.23.0) (2026-09-26)


### Features

* **mobile:** prune local audio only on the server's own prune, default-off (CHRN-120) ([#128](https://github.com/Einlanzerous/chronicle/issues/128)) ([27ef45f](https://github.com/Einlanzerous/chronicle/commit/27ef45f74fe860b04b777f67086d77bd48a35bcc))

## [1.22.0](https://github.com/Einlanzerous/chronicle/compare/v1.21.0...v1.22.0) (2026-09-25)


### Features

* **api:** carry the recording time to the server, display-only, never the prune clock (CHRN-118) ([#125](https://github.com/Einlanzerous/chronicle/issues/125)) ([141d7db](https://github.com/Einlanzerous/chronicle/commit/141d7dbb68815cc00dbb7dd265a62101f2422296))
* **mobile:** dismiss an empty capture -- hide, never delete (CHRN-119) ([#126](https://github.com/Einlanzerous/chronicle/issues/126)) ([8e846f4](https://github.com/Einlanzerous/chronicle/commit/8e846f4ff4e8b6a19611ba13ce38c3f286322edd))

## [1.21.0](https://github.com/Einlanzerous/chronicle/compare/v1.20.0...v1.21.0) (2026-09-22)


### Features

* **mobile:** durable offline queue that survives a force-stop (CHRN-61) ([#123](https://github.com/Einlanzerous/chronicle/issues/123)) ([e16d9ec](https://github.com/Einlanzerous/chronicle/commit/e16d9ec0ba07be446215806a7113f3f8de3c1dc5))

## [1.20.0](https://github.com/Einlanzerous/chronicle/compare/v1.19.0...v1.20.0) (2026-09-21)


### Features

* **mobile:** one-tap capture — Ogg/Opus into a foreground service, and a salvage that destroys nothing (CHRN-60) ([#119](https://github.com/Einlanzerous/chronicle/issues/119)) ([4dc6a84](https://github.com/Einlanzerous/chronicle/commit/4dc6a8401a439165777bc0b0c3a06c7db6b6c76b))
* **web:** ship mark 2a as the favicon and touch icon (CHRN-115) ([#122](https://github.com/Einlanzerous/chronicle/issues/122)) ([80b9379](https://github.com/Einlanzerous/chronicle/commit/80b93790020ff2819257f14127019fe53afb07be))


### Bug Fixes

* **mobile:** a recovered whole capture is ready, marked recovered, and stored once (CHRN-114) ([#121](https://github.com/Einlanzerous/chronicle/issues/121)) ([ca14aa9](https://github.com/Einlanzerous/chronicle/commit/ca14aa931fa3526b9ddcb2290d8d0b6053263492))

## [1.19.0](https://github.com/Einlanzerous/chronicle/compare/v1.18.0...v1.19.0) (2026-09-20)


### Features

* **mobile:** generate the Android client's API package from openapi.yaml (CHRN-59) ([#115](https://github.com/Einlanzerous/chronicle/issues/115)) ([3fc94d7](https://github.com/Einlanzerous/chronicle/commit/3fc94d77f19892cddc8110cbb7d43b7902e0ef27))
* **mobile:** the Android app — auth against Chronicle's own tokens, and networking that says what is wrong (CHRN-59) ([#116](https://github.com/Einlanzerous/chronicle/issues/116)) ([d46a2f7](https://github.com/Einlanzerous/chronicle/commit/d46a2f72f1d88e543eaaef967534f4d65fc8a1e7))


### Bug Fixes

* **web:** guard NoteView's secondary loaders against loadSeq races (CHRN-110) ([#112](https://github.com/Einlanzerous/chronicle/issues/112)) ([b7bc8e7](https://github.com/Einlanzerous/chronicle/commit/b7bc8e7819f059ac84721e4883834e2463fd083e))

## [1.18.0](https://github.com/Einlanzerous/chronicle/compare/v1.17.0...v1.18.0) (2026-09-19)


### Features

* **web:** render a note's provenance — FROM MEMO, the source audio with its PRUNES date, and the pruned state (CHRN-109) ([#108](https://github.com/Einlanzerous/chronicle/issues/108)) ([9ae2e64](https://github.com/Einlanzerous/chronicle/commit/9ae2e64f8f9b1e9fdce0cee4e3e7e9d20941d065))


### Bug Fixes

* **switchyard:** refuse a base URL carrying a query or a fragment ([#106](https://github.com/Einlanzerous/chronicle/issues/106)) ([d1d742e](https://github.com/Einlanzerous/chronicle/commit/d1d742efb8384cdb2eaf763c34e12964a04cf33f))


### Maintenance

* **asr:** drop the last in-repo compose copy — its healthcheck could not fail (CHRN-90) ([#107](https://github.com/Einlanzerous/chronicle/issues/107)) ([e5a203b](https://github.com/Einlanzerous/chronicle/commit/e5a203b1ab7ebaaa94f27073a0548e0d0480a045))
* **main:** release asr 0.1.2 ([#110](https://github.com/Einlanzerous/chronicle/issues/110)) ([0aab0b3](https://github.com/Einlanzerous/chronicle/commit/0aab0b39dceb3fd936ae81ebbc4781be59d5a827))

## [1.17.0](https://github.com/Einlanzerous/chronicle/compare/v1.16.0...v1.17.0) (2026-09-18)


### Features

* **api:** a note's provenance over HTTP — the memo, its transcript, and whether the audio still exists (CHRN-107) ([#104](https://github.com/Einlanzerous/chronicle/issues/104)) ([c53f351](https://github.com/Einlanzerous/chronicle/commit/c53f351479a5e1136309b34e230b56b8c4fbdd1d))

## [1.16.0](https://github.com/Einlanzerous/chronicle/compare/v1.15.0...v1.16.0) (2026-09-17)


### Features

* **markdown:** render GFM tables and VitePress containers, styled on every rendered surface (CHRN-108) ([#102](https://github.com/Einlanzerous/chronicle/issues/102)) ([6e50e48](https://github.com/Einlanzerous/chronicle/commit/6e50e4895ee897d3f5efa7f914502db6ffe2826e))

## [1.15.0](https://github.com/Einlanzerous/chronicle/compare/v1.14.0...v1.15.0) (2026-09-17)


### Features

* **api:** a note's backlinks over HTTP, resolved by tier 2 from its own index (CHRN-105) ([#94](https://github.com/Einlanzerous/chronicle/issues/94)) ([ee6ad5e](https://github.com/Einlanzerous/chronicle/commit/ee6ad5ed402a76edfc8cd2278a6068caf757e091))
* **web:** account and devices — sign in, device list and revoke, add a device by QR or token (CHRN-106) ([#99](https://github.com/Einlanzerous/chronicle/issues/99)) ([00d2703](https://github.com/Einlanzerous/chronicle/commit/00d2703e58a4835d8406fe1821c6d82bf7debab9))
* **web:** discussions — threads, replies, unread and resolve (CHRN-57) ([#98](https://github.com/Einlanzerous/chronicle/issues/98)) ([0cad5f9](https://github.com/Einlanzerous/chronicle/commit/0cad5f989851e63c110e2cc608527aef9298345b))
* **web:** note view, editor and revision history, with live reference cards (CHRN-56) ([#100](https://github.com/Einlanzerous/chronicle/issues/100)) ([1cbe345](https://github.com/Einlanzerous/chronicle/commit/1cbe345faea080cb39b0a9b4dcefd83d6e566065))
* **web:** the two-tier shell — sidebar, page tree, tier-1 pane and search (CHRN-58) ([#97](https://github.com/Einlanzerous/chronicle/issues/97)) ([8188d36](https://github.com/Einlanzerous/chronicle/commit/8188d366d69d6aef405da1d56aa289630513ad08))
* **web:** Vue 3 + TypeScript skeleton, served by the Go binary under /app/ (CHRN-53) ([#96](https://github.com/Einlanzerous/chronicle/issues/96)) ([88d9192](https://github.com/Einlanzerous/chronicle/commit/88d9192adb48775c2fcc81bf623cd74cde4b1fef))

## [1.14.0](https://github.com/Einlanzerous/chronicle/compare/v1.13.0...v1.14.0) (2026-09-14)


### Features

* **api:** discussions over HTTP — threads, replies, unread and resolve (CHRN-99) ([#92](https://github.com/Einlanzerous/chronicle/issues/92)) ([7ab94ac](https://github.com/Einlanzerous/chronicle/commit/7ab94ac38b0aaa0255b100e2c6e381c5d301dcf1))
* **api:** notes, pages and search over HTTP (CHRN-98) ([#91](https://github.com/Einlanzerous/chronicle/issues/91)) ([d06f94e](https://github.com/Einlanzerous/chronicle/commit/d06f94e011612d3ad31b6f665cf129622020ba43))
* **api:** reference resolution over HTTP, and the transports registered at last (CHRN-104) ([#90](https://github.com/Einlanzerous/chronicle/issues/90)) ([7be51ba](https://github.com/Einlanzerous/chronicle/commit/7be51ba7e03f0bcdd860c2f0d9deab6382a9661e))
* **api:** the generated estate wiki over HTTP, from a read-only mount, and the tier-1 marking (CHRN-100) ([#93](https://github.com/Einlanzerous/chronicle/issues/93)) ([8d13c8c](https://github.com/Einlanzerous/chronicle/commit/8d13c8c1571562ebeb272eac82e726225802fc75))


### Bug Fixes

* **api:** two things the post-merge notes surfaced (CHRN-104) ([#88](https://github.com/Einlanzerous/chronicle/issues/88)) ([8db9925](https://github.com/Einlanzerous/chronicle/commit/8db9925e2c747250b881dd94d574d68b6e294e9e))

## [1.13.0](https://github.com/Einlanzerous/chronicle/compare/v1.12.0...v1.13.0) (2026-09-14)


### Features

* **api:** auth, accounts and uploads join the document (CHRN-97) ([#85](https://github.com/Einlanzerous/chronicle/issues/85)) ([2f9be8c](https://github.com/Einlanzerous/chronicle/commit/2f9be8c3f93fb29149dceaa5533e596f47887142))
* **api:** triage joins the document, and nothing is hand-registered any more (CHRN-97) ([#87](https://github.com/Einlanzerous/chronicle/issues/87)) ([2400439](https://github.com/Einlanzerous/chronicle/commit/2400439a5bc0cf58054984125d5086b2cc7e57ef))

## [1.12.0](https://github.com/Einlanzerous/chronicle/compare/v1.11.0...v1.12.0) (2026-09-14)


### Features

* **amber:** resolve a citation against the archive that exists, not the one the ticket imagined (CHRN-50) ([#82](https://github.com/Einlanzerous/chronicle/issues/82)) ([e7a41c6](https://github.com/Einlanzerous/chronicle/commit/e7a41c637649b83c4e91b1f3174d73f7f8f6dbfc))
* **api:** one OpenAPI document, generated routing, and five guards against drift (CHRN-97) ([#84](https://github.com/Einlanzerous/chronicle/issues/84)) ([a75efb6](https://github.com/Einlanzerous/chronicle/commit/a75efb6cfabfe130b4b558c5e138339f5a1cface))
* **resolve:** resolve a ticket reference against live Switchyard state (CHRN-49) ([#81](https://github.com/Einlanzerous/chronicle/issues/81)) ([21b3eae](https://github.com/Einlanzerous/chronicle/commit/21b3eae0da26cc0a4eec29283facd3197b7624a8))

## [1.11.0](https://github.com/Einlanzerous/chronicle/compare/v1.10.0...v1.11.0) (2026-09-12)


### Features

* **markdown:** point the reference grammar at the namespaces that exist (CHRN-48) ([#76](https://github.com/Einlanzerous/chronicle/issues/76)) ([deda144](https://github.com/Einlanzerous/chronicle/commit/deda1441a4aa2251117411e6532f17694c0319e0))
* **resolve:** the resolved-reference contract, its cache, and the states that keep it honest (CHRN-51) ([#80](https://github.com/Einlanzerous/chronicle/issues/80)) ([af8ae9c](https://github.com/Einlanzerous/chronicle/commit/af8ae9cb4329f2cf9fcf274b2e8d591f38351f6f))
* **store:** audit chronicle_tier1 against an allow-list, and refuse to serve without it (CHRN-52) ([#79](https://github.com/Einlanzerous/chronicle/issues/79)) ([c0297d2](https://github.com/Einlanzerous/chronicle/commit/c0297d297fabefa33d160631147ad5f1a4fe6453))


### Bug Fixes

* **deploy:** build the runtime on alpine 3.23, not the EOL 3.20 (SERV-170) ([#78](https://github.com/Einlanzerous/chronicle/issues/78)) ([c73eff9](https://github.com/Einlanzerous/chronicle/commit/c73eff9037250114d5a7de8a8c7799701e40e40c))

## [1.10.0](https://github.com/Einlanzerous/chronicle/compare/v1.9.0...v1.10.0) (2026-09-09)


### Features

* **triage:** NOTE and DISCUSSION land, with the verb, the target and the confirming actor (CHRN-95) ([#74](https://github.com/Einlanzerous/chronicle/issues/74)) ([bbaedf0](https://github.com/Einlanzerous/chronicle/commit/bbaedf01000d42f1ea71cbfa6583a870376946d8))

## [1.9.0](https://github.com/Einlanzerous/chronicle/compare/v1.8.0...v1.9.0) (2026-09-08)


### Features

* **discussions:** read markers per participant, and the counts derived from them (CHRN-45) ([#71](https://github.com/Einlanzerous/chronicle/issues/71)) ([dc71dfc](https://github.com/Einlanzerous/chronicle/commit/dc71dfc80cbca049372a3734903aa1fd504c3ba4))
* **discussions:** resolve a thread into a note, linked both ways (CHRN-46) ([#70](https://github.com/Einlanzerous/chronicle/issues/70)) ([d17d1bf](https://github.com/Einlanzerous/chronicle/commit/d17d1bf371c07992ec16fb76770e1ad1d0ff7abb))
* **discussions:** the agent reply path, on an explicit trigger (CHRN-47) ([#73](https://github.com/Einlanzerous/chronicle/issues/73)) ([1096377](https://github.com/Einlanzerous/chronicle/commit/1096377a31171225435895904f33a9cd6c3e6323))
* **discussions:** the Scribe as an account, and an agent that joins a thread like anybody else (CHRN-44) ([#72](https://github.com/Einlanzerous/chronicle/issues/72)) ([d8368f0](https://github.com/Einlanzerous/chronicle/commit/d8368f0bb4ad4bf74906a91ecd4516d27710cce1))
* **discussions:** threads, ordered turns, and an agent that cannot speak twice in a row (CHRN-43) ([#68](https://github.com/Einlanzerous/chronicle/issues/68)) ([815be3f](https://github.com/Einlanzerous/chronicle/commit/815be3f4b124939c77458bbcd527b4689f6bc21c))
* **notes:** restore by appending, soft delete that is journaled, and the verb set (CHRN-39) ([#65](https://github.com/Einlanzerous/chronicle/issues/65)) ([7dbeb31](https://github.com/Einlanzerous/chronicle/commit/7dbeb31882b1aa7e6d1cf5572388458f9b62d8b4))
* **scribe:** the CHRN-39 verb set and note target in the proposal contract (CHRN-94) ([#67](https://github.com/Einlanzerous/chronicle/issues/67)) ([2f76eea](https://github.com/Einlanzerous/chronicle/commit/2f76eea283c0513c530d33d66b2b11d6abc34bf9))

## [1.8.0](https://github.com/Einlanzerous/chronicle/compare/v1.7.0...v1.8.0) (2026-09-05)


### Features

* **markdown:** store raw, render on read, and leave references alone (CHRN-40) ([#57](https://github.com/Einlanzerous/chronicle/issues/57)) ([ed22837](https://github.com/Einlanzerous/chronicle/commit/ed228370d5b74cb60889c7fefeaffad79239f286))
* **notes:** backlinks derived, tags authored, and the tier line between them (CHRN-42) ([#59](https://github.com/Einlanzerous/chronicle/issues/59)) ([c07d1dd](https://github.com/Einlanzerous/chronicle/commit/c07d1dddb0583aca6e4c150a0cd46b3f8ab86fd8))
* **notes:** the note, its permanent number, and text that lives in revisions (CHRN-38) ([#56](https://github.com/Einlanzerous/chronicle/issues/56)) ([68d3697](https://github.com/Einlanzerous/chronicle/commit/68d369766dd87c4c3142abcd79d8a39686f47077))
* **pages:** the page tree, and a move that orphans nothing (CHRN-37) ([#55](https://github.com/Einlanzerous/chronicle/issues/55)) ([2d1b26c](https://github.com/Einlanzerous/chronicle/commit/2d1b26c82ff04c4bf04399fac855020b84cbeb0d))
* **search:** Postgres FTS over notes and transcripts, with no second copy (CHRN-41) ([#58](https://github.com/Einlanzerous/chronicle/issues/58)) ([9e2e3b5](https://github.com/Einlanzerous/chronicle/commit/9e2e3b55e838419fde3719e63975f7b557ab1d0d))

## [1.7.0](https://github.com/Einlanzerous/chronicle/compare/v1.6.0...v1.7.0) (2026-09-05)


### Features

* **triage:** HOLD parks a decision, DISCARD marks without destroying (CHRN-34) ([#53](https://github.com/Einlanzerous/chronicle/issues/53)) ([935317c](https://github.com/Einlanzerous/chronicle/commit/935317c4db9d9a8ded9d421f73723516fbef66c7))

## [1.6.0](https://github.com/Einlanzerous/chronicle/compare/v1.5.0...v1.6.0) (2026-09-05)


### Features

* **catalogue:** the live Switchyard project list (CHRN-31) ([#47](https://github.com/Einlanzerous/chronicle/issues/47)) ([569f838](https://github.com/Einlanzerous/chronicle/commit/569f8387f5a1afeae0f5e248397bfe83b899e2a9))
* **eval:** the routing eval set and its harness (CHRN-36) ([#44](https://github.com/Einlanzerous/chronicle/issues/44)) ([a3ea527](https://github.com/Einlanzerous/chronicle/commit/a3ea527f4be272341be987ce04502e086f17df96))
* **scribe:** routing prompt v1 on local Gemma 4, and the catalogue it renders from (CHRN-30) ([#46](https://github.com/Einlanzerous/chronicle/issues/46)) ([54998fa](https://github.com/Einlanzerous/chronicle/commit/54998fafbfe20bfc3e68d301df7e7122d479f5dd))
* **scribe:** set the pre-accept threshold from the scored eval (CHRN-36) ([#52](https://github.com/Einlanzerous/chronicle/issues/52)) ([b0efbb0](https://github.com/Einlanzerous/chronicle/commit/b0efbb0599d5316ef113aaa9ac7d77f1234b4b56))
* **triage:** propose N, accept many, survive a partial failure (CHRN-33) ([#50](https://github.com/Einlanzerous/chronicle/issues/50)) ([253fadb](https://github.com/Einlanzerous/chronicle/commit/253fadb3b50a838edb224ddd0fbc490fd96239df))

## [1.5.0](https://github.com/Einlanzerous/chronicle/compare/v1.4.0...v1.5.0) (2026-08-30)


### Features

* **scribe:** the proposal contract, and the grant that lets tier 1 read its own corpus (CHRN-32) ([#42](https://github.com/Einlanzerous/chronicle/issues/42)) ([f6f30a9](https://github.com/Einlanzerous/chronicle/commit/f6f30a910823dd107f7331fe4ba673fe077b9316))


### Bug Fixes

* **asr:** decode wav by not overwriting its own input (CHRN-84) ([#39](https://github.com/Einlanzerous/chronicle/issues/39)) ([2a1cb88](https://github.com/Einlanzerous/chronicle/commit/2a1cb887e28a1b7233e7d138bf5a02615e4fc28b))
* **publish:** one writer for :latest, and gate the sha tag on a validated version (SERV-154) ([#37](https://github.com/Einlanzerous/chronicle/issues/37)) ([4e4f732](https://github.com/Einlanzerous/chronicle/commit/4e4f7328029d13a1ed551c5a6eb1efe614c64d7e))


### Maintenance

* **main:** release asr 0.1.1 ([#41](https://github.com/Einlanzerous/chronicle/issues/41)) ([086acf8](https://github.com/Einlanzerous/chronicle/commit/086acf8d2540d85102ae1de686561c502f8841c2))

## [1.4.0](https://github.com/Einlanzerous/chronicle/compare/v1.3.0...v1.4.0) (2026-08-29)


### Features

* **asr:** publish estate-asr on main and asr-v* tags (CHRN-82) ([#34](https://github.com/Einlanzerous/chronicle/issues/34)) ([4699a44](https://github.com/Einlanzerous/chronicle/commit/4699a44a67bc1e1c4137e7d12500b435ca70da29))


### Code Refactoring

* **asr:** move the service under asr/ and seal the boundary (CHRN-82) ([#32](https://github.com/Einlanzerous/chronicle/issues/32)) ([371c150](https://github.com/Einlanzerous/chronicle/commit/371c150ca46f69f41aa33f5f76eccdbc450f3d3a))


### Maintenance

* **main:** release asr 0.1.0 ([#35](https://github.com/Einlanzerous/chronicle/issues/35)) ([5e56cb9](https://github.com/Einlanzerous/chronicle/commit/5e56cb9c64d9e12f706a86f6dffbe708c64e82e4))
* **release:** the asr package starts at 0.1.0, not 1.0.0 (CHRN-82) ([#36](https://github.com/Einlanzerous/chronicle/issues/36)) ([f746522](https://github.com/Einlanzerous/chronicle/commit/f7465224b40c214ec982d5b37589b7d6924bf445))

## [1.3.0](https://github.com/Einlanzerous/chronicle/compare/v1.2.0...v1.3.0) (2026-08-29)


### Features

* **asr:** the retry ceiling, and a failing memo that retries first (CHRN-28) ([#27](https://github.com/Einlanzerous/chronicle/issues/27)) ([352183b](https://github.com/Einlanzerous/chronicle/commit/352183bb259934030a8dd8bffd319b6ce4c7c4fb))
* **retention:** the pruner, and the model floor that gates it (CHRN-22) ([#29](https://github.com/Einlanzerous/chronicle/issues/29)) ([6cc805f](https://github.com/Einlanzerous/chronicle/commit/6cc805f6ae5af9e144ed7a5dfb14d1781a1bad8b))

## [1.2.0](https://github.com/Einlanzerous/chronicle/compare/v1.1.0...v1.2.0) (2026-08-29)


### Features

* **asr:** pinned whisper.cpp Vulkan image for the R9700 (CHRN-24) ([138af36](https://github.com/Einlanzerous/chronicle/commit/138af36348a6b96f93d200be23067e58a6a38fbb))
* **asr:** pinned whisper.cpp Vulkan image for the R9700 (CHRN-24) ([a4df9bc](https://github.com/Einlanzerous/chronicle/commit/a4df9bcb3de1625e6e3935ae1cf43f5233d612f0))
* **asr:** the index the round-robin claim reads (CHRN-26) ([c6e6010](https://github.com/Einlanzerous/chronicle/commit/c6e6010f76338b9c39b9364aaef66f85ce521e69))
* **asr:** the job table, the lease, and the reaper (CHRN-25) ([44b77b2](https://github.com/Einlanzerous/chronicle/commit/44b77b20375242b71d4e18c6212c217768de238d))
* **asr:** the resident worker and the single-flight GPU lease (CHRN-26) ([3a15894](https://github.com/Einlanzerous/chronicle/commit/3a15894b6669c6bcc16d23be25b90a47e92548ba))
* **asr:** the resident worker, the device lock and the GPU semaphore (CHRN-26) ([99af3b3](https://github.com/Einlanzerous/chronicle/commit/99af3b3c7c9e1273ee88b529139adac3fa0d719d))
* **asr:** the transcription job contract and its service (CHRN-25) ([59282e4](https://github.com/Einlanzerous/chronicle/commit/59282e4d1047aadfd7d938c1c9678a8f11070349))
* **asr:** the transcription job contract, generated and guarded (CHRN-25) ([0ce22cc](https://github.com/Einlanzerous/chronicle/commit/0ce22cc2f13e53f645b1aaa17c14810831cc1885))
* **transcribe:** a memo becomes a transcript, asynchronously (CHRN-27) ([6f25d48](https://github.com/Einlanzerous/chronicle/commit/6f25d48452038d176a6931fe612912eed977c381))
* **transcribe:** a memo becomes a transcript, asynchronously (CHRN-27) — replayed onto main ([e371182](https://github.com/Einlanzerous/chronicle/commit/e37118296192954928b0e6b0b8ad137adfe879ed))


### Bug Fixes

* **asr:** an absent model is rechecked, not remembered as unloadable (CHRN-26) ([cc5c3a5](https://github.com/Einlanzerous/chronicle/commit/cc5c3a520dcc92e8472a0b98e52ed05255afadc9))
* **asr:** the four nits from the reviewer's read of PR [#17](https://github.com/Einlanzerous/chronicle/issues/17) (CHRN-24) ([8a61132](https://github.com/Einlanzerous/chronicle/commit/8a61132b97b2348fe5f9fe6b51551e17f6ebbfe9))
* **asr:** three findings from the review of cc5c3a5 (CHRN-26) ([138c5c9](https://github.com/Einlanzerous/chronicle/commit/138c5c980d1d7ac6298dc827ac626fb180f1bc12))
* **asr:** three test defects the first CI run and five reruns found (CHRN-26) ([ff708ff](https://github.com/Einlanzerous/chronicle/commit/ff708ff20d9633b153d421b68c5b75544b26d2a3))
* **ci:** stop writing credential-shaped strings the scanner has to judge (CHRN-25) ([26b26af](https://github.com/Einlanzerous/chronicle/commit/26b26af03b3789d89087bf685ed399c7c763bf26))
* **transcribe:** four nits, two of which were comments promising more than the code did (CHRN-27) ([06584fb](https://github.com/Einlanzerous/chronicle/commit/06584fbfe0ffa130acbaa8f64cb796795f43a84e))
* **transcribe:** make retranscribe actually retry, and three nits (CHRN-27) ([2d06ac7](https://github.com/Einlanzerous/chronicle/commit/2d06ac727c0765846cc4b88b36243826897a1cf4))

## [1.1.0](https://github.com/Einlanzerous/chronicle/compare/v1.0.0...v1.1.0) (2026-08-27)


### Features

* **api:** resumable memo upload for the app queue (CHRN-20) ([469da40](https://github.com/Einlanzerous/chronicle/commit/469da40e1d38b0d5fa93c95496a9939fff134a55))
* **api:** resumable memo upload for the app queue (CHRN-20) ([7cecd47](https://github.com/Einlanzerous/chronicle/commit/7cecd47a617ce2bf2ec5409a8b62d26e98a3df03))
* **audio:** audio metadata from the Opus headers (CHRN-21) ([77844d8](https://github.com/Einlanzerous/chronicle/commit/77844d894f3b2c6e5810d1a17e851722ef5a2cd9))
* **audio:** read duration, codec and sample rate from the Opus headers (CHRN-21) ([50b4b4e](https://github.com/Einlanzerous/chronicle/commit/50b4b4e021118c4376bf1eca3c4a1cab78152a99))
* **audio:** storage layout and disk budget accounting (CHRN-23) ([bff9353](https://github.com/Einlanzerous/chronicle/commit/bff9353faaf34a4ca5688453722d5127d165eefc))
* **audio:** storage layout and disk budget accounting (CHRN-23) ([6fc6211](https://github.com/Einlanzerous/chronicle/commit/6fc6211a5161d4f5e60a79abb3007d156b20d50a))
* **store:** record what a recording is, on both ingest paths (CHRN-21) ([17f201a](https://github.com/Einlanzerous/chronicle/commit/17f201af6650533d7682a59efb63e22318a9a41a))
* **store:** the memo model and the idempotency rule (CHRN-18) ([ea1b4b0](https://github.com/Einlanzerous/chronicle/commit/ea1b4b0c5a663bbba4984921aa1603977be6d405))
* **store:** the memo model and the idempotency rule (CHRN-18) ([78b3bfb](https://github.com/Einlanzerous/chronicle/commit/78b3bfbb976d8739c1dd4e014d0a5a0454cedcde))
* **store:** upload sessions, in tier 1 (CHRN-20) ([bb64a2b](https://github.com/Einlanzerous/chronicle/commit/bb64a2bf58821cd8ab01fac6e9ad17ae091be5be))
* **watch:** the Copyparty capture seam (CHRN-19) ([2178c21](https://github.com/Einlanzerous/chronicle/commit/2178c21688a32046a52b252669cde93c67a0285e))
* **watch:** the Copyparty capture seam (CHRN-19) ([0664c55](https://github.com/Einlanzerous/chronicle/commit/0664c5574d1603c5104c850a79a42d61aa7d9277))


### Bug Fixes

* **api:** trust a signal only Traefik can produce (CHRN-75) ([fcf22f0](https://github.com/Einlanzerous/chronicle/commit/fcf22f0401413b1cd25c7e4d2b08ce860899334f))
* **api:** trust a signal only Traefik can produce (CHRN-75) ([e6976d6](https://github.com/Einlanzerous/chronicle/commit/e6976d68b98aa2cbbf4a39f660d6a83a83da5ee0))
* **audio:** the five nits from the reviewer's read of PR [#11](https://github.com/Einlanzerous/chronicle/issues/11) (CHRN-23) ([d1f6abf](https://github.com/Einlanzerous/chronicle/commit/d1f6abf5e7d83947c9aac6664c36b6be9b807297))
* **audio:** validate a page header before reading a granule (CHRN-21) ([f032177](https://github.com/Einlanzerous/chronicle/commit/f03217710c3d0cb8aeeee0865df11a9354f4c092))
* **scripts:** stop gen-schema.sh from aiming a DROP at the shared Postgres (CHRN-77) ([64657eb](https://github.com/Einlanzerous/chronicle/commit/64657eb4a6f2856dbcb02fad95db9880a613fff7))
* **scripts:** stop gen-schema.sh from aiming a DROP at the shared Postgres (CHRN-77) ([6d43763](https://github.com/Einlanzerous/chronicle/commit/6d4376310e813351a9726f5615f643aaf865dfe7))
* **store:** report the collapse instead of inferring it (CHRN-18) ([95815c4](https://github.com/Einlanzerous/chronicle/commit/95815c4f19eb2b08da07a9dc4fee5fe0537077f1))
* **upload:** do not commit a memo whose audio is not on disk (CHRN-20) ([6b3ab00](https://github.com/Einlanzerous/chronicle/commit/6b3ab000c0a14a868e9c7869c16f735ead007013))
* **watch:** the four nits from the reviewer's read of PR [#12](https://github.com/Einlanzerous/chronicle/issues/12) (CHRN-19) ([5316a47](https://github.com/Einlanzerous/chronicle/commit/5316a47844ff0f66f7f6c737554f92b069b41ff4))

## 1.0.0 (2026-08-25)


### Features

* **auth:** accounts, invites and per-device sessions ([69c7164](https://github.com/Einlanzerous/chronicle/commit/69c7164a8ef3e5e66c4f9b9fd3c6eeed6db2fd08))
* **auth:** accounts, invites and per-device sessions (CHRN-71) ([d1e3010](https://github.com/Einlanzerous/chronicle/commit/d1e3010c2773bda1ca8d7e2896578175564f755b))
* **db:** chronicle database, roles, and the up/down migration harness ([c0a7ef5](https://github.com/Einlanzerous/chronicle/commit/c0a7ef56bc2025a96c37cbbf0d5fe362b83b511f))
* **deploy:** container image, compose service, and Traefik routers ([47bfd56](https://github.com/Einlanzerous/chronicle/commit/47bfd56cdf962bdcc04765fc1785ae58a4190f72))
* repo, CLAUDE.md, and the two-tier doctrine README ([504b73d](https://github.com/Einlanzerous/chronicle/commit/504b73d0cb135dd84bbbe88ed1a0978c103d8465))
* **service:** config, health probes, structured logs, graceful shutdown ([3930641](https://github.com/Einlanzerous/chronicle/commit/3930641cd735c1adbd7b17d9e398994af6bf1da6))


### Bug Fixes

* **auth:** close the guards that did not hold under the real deployment ([c49918a](https://github.com/Einlanzerous/chronicle/commit/c49918a8b6f3e404e59ce94ec9a36820917af3d8))
* **ci:** one sha tag per build, and serialise pushes to :latest (CHRN-73) ([317dcb9](https://github.com/Einlanzerous/chronicle/commit/317dcb9282115731e3240e4aa065c6ffe86d58c4))
* **deploy:** close the three findings from the reviewer's read (CHRN-16) ([a86c1bb](https://github.com/Einlanzerous/chronicle/commit/a86c1bb7d4ec46286d4510c57038cedaae43fb31))
* **deploy:** correct the Traefik fragment against the live edge (CHRN-16) ([7544a0b](https://github.com/Einlanzerous/chronicle/commit/7544a0b2eb215619126b385d73fc9c7662ddf3c7))
* **deploy:** correct the Traefik fragment against the live edge (CHRN-16) ([fb2e79a](https://github.com/Einlanzerous/chronicle/commit/fb2e79ac98733bea43eb5cd03584d20ee5fc580f))
