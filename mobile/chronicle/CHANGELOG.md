# Changelog

## [0.8.0](https://github.com/Einlanzerous/chronicle/compare/mobile-v0.7.0...mobile-v0.8.0) (2026-12-31)


### Features

* **api:** accept a transcript made on the phone (CHRN-149) ([#212](https://github.com/Einlanzerous/chronicle/issues/212)) ([4c9493e](https://github.com/Einlanzerous/chronicle/commit/4c9493e1c06a7a60286c1f51cb75e15723a054f6))

## [0.7.0](https://github.com/Einlanzerous/chronicle/compare/mobile-v0.6.0...mobile-v0.7.0) (2026-12-26)


### Features

* **tier1:** pass source_changed_at through from the wiki's page manifest (CHRN-181) ([#209](https://github.com/Einlanzerous/chronicle/issues/209)) ([4b88668](https://github.com/Einlanzerous/chronicle/commit/4b88668c011df2b639a72186dace1f098b566f13))

## [0.6.0](https://github.com/Einlanzerous/chronicle/compare/mobile-v0.5.1...mobile-v0.6.0) (2026-11-28)


### Features

* **auth:** accept the estate MCP gateway's Access audience as MCP-only (SERV-266) ([#191](https://github.com/Einlanzerous/chronicle/issues/191)) ([9949000](https://github.com/Einlanzerous/chronicle/commit/99490001f5ccf86341ef8de66cf651e455bb41e9))


### Bug Fixes

* **healthz:** report sha instead of commit on chronicle and asr (SATL-117) ([#200](https://github.com/Einlanzerous/chronicle/issues/200)) ([f2b18ae](https://github.com/Einlanzerous/chronicle/commit/f2b18aeb11798829c79817705f2e7af7084c1cb7))

## [0.5.1](https://github.com/Einlanzerous/chronicle/compare/mobile-v0.5.0...mobile-v0.5.1) (2026-11-06)


### Bug Fixes

* **mobile:** a signed-out device can reach sign-in from capture and queue (CHRN-170) ([#188](https://github.com/Einlanzerous/chronicle/issues/188)) ([3852d51](https://github.com/Einlanzerous/chronicle/commit/3852d51c84ae9a2798dd81961ea072f81eec5881))

## [0.5.0](https://github.com/Einlanzerous/chronicle/compare/mobile-v0.4.0...mobile-v0.5.0) (2026-10-09)


### Features

* **mobile:** Home gets a Queue entry beside Record and Evening triage (CHRN-142) ([#162](https://github.com/Einlanzerous/chronicle/issues/162)) ([5cf4636](https://github.com/Einlanzerous/chronicle/commit/5cf4636e7a7a24ef1b25069f41ba70a467e01552))
* **mobile:** launcher icon is mark 2a as an adaptive icon with a themed layer (CHRN-117) ([#161](https://github.com/Einlanzerous/chronicle/issues/161)) ([84aaa2f](https://github.com/Einlanzerous/chronicle/commit/84aaa2fd8a1d6aaf13510a39b441951b168edd55))
* **mobile:** the app asks for the battery-optimisation exemption its background wake needs (CHRN-146) ([#160](https://github.com/Einlanzerous/chronicle/issues/160)) ([5ca5495](https://github.com/Einlanzerous/chronicle/commit/5ca5495d73faf1830eee00bd8f01b418fe57fe9e))


### Bug Fixes

* **mobile:** a capture already attempted is not held for a retention choice (CHRN-127) ([#164](https://github.com/Einlanzerous/chronicle/issues/164)) ([6fd45af](https://github.com/Einlanzerous/chronicle/commit/6fd45af00ec41684c217334a89f501ebfd2e244b))
* **mobile:** the recording waveform flows instead of stepping (CHRN-113) ([#159](https://github.com/Einlanzerous/chronicle/issues/159)) ([ea118c6](https://github.com/Einlanzerous/chronicle/commit/ea118c6951e4126d2ac156d2a5dfecd3bdba7edc))

## [0.4.0](https://github.com/Einlanzerous/chronicle/compare/mobile-v0.3.0...mobile-v0.4.0) (2026-10-06)


### Features

* **auth:** the Access exchange tells a browser from the hosted MCP endpoint, and admits only people (CHRN-65) ([#157](https://github.com/Einlanzerous/chronicle/issues/157)) ([bce6f14](https://github.com/Einlanzerous/chronicle/commit/bce6f14380b6724af96a1299bee7cd99c617ed53))
* **mobile:** one evening notification when memos are waiting for triage (CHRN-64) ([#154](https://github.com/Einlanzerous/chronicle/issues/154)) ([f6a0c9e](https://github.com/Einlanzerous/chronicle/commit/f6a0c9e46587a34986a86bbdbe0c3e011368f150))


### Bug Fixes

* **triage:** a refused decision is attempted again when accepted unchanged (CHRN-141) ([#155](https://github.com/Einlanzerous/chronicle/issues/155)) ([a106bd8](https://github.com/Einlanzerous/chronicle/commit/a106bd83a6898fc1e1435f57855ff592ffc7ccb2))

## [0.3.0](https://github.com/Einlanzerous/chronicle/compare/mobile-v0.2.0...mobile-v0.3.0) (2026-10-04)


### Features

* **api:** notes-only search any account may call — GET /notes/search (CHRN-116) ([#152](https://github.com/Einlanzerous/chronicle/issues/152)) ([5e3f958](https://github.com/Einlanzerous/chronicle/commit/5e3f958a1a3416901882ce4b8f975f9124059410))
* **api:** pin a memo's audio after the fact — raise retention from the note view (CHRN-128) ([#144](https://github.com/Einlanzerous/chronicle/issues/144)) ([7e8b33c](https://github.com/Einlanzerous/chronicle/commit/7e8b33ce10d2ae1744dd28f686c83f7a4d866ec4))
* **mobile:** on-device batch triage with a ticket deep link (CHRN-63) ([#147](https://github.com/Einlanzerous/chronicle/issues/147)) ([703afaf](https://github.com/Einlanzerous/chronicle/commit/703afaf34e0ea297434b4f0752293cd921d90fa9))


### Bug Fixes

* **mobile:** triage files every complete proposal, a held discard says it will discard, a refusal is a sentence (CHRN-137) ([#151](https://github.com/Einlanzerous/chronicle/issues/151)) ([24b939f](https://github.com/Einlanzerous/chronicle/commit/24b939f32a238c035e9f4aeeeea2225bea903cb1))

## 0.2.0 (2026-09-27)


### Features

* **api:** carry the recording time to the server, display-only, never the prune clock (CHRN-118) ([#125](https://github.com/Einlanzerous/chronicle/issues/125)) ([141d7db](https://github.com/Einlanzerous/chronicle/commit/141d7dbb68815cc00dbb7dd265a62101f2422296))
* **mobile:** an Android release track -- signed APKs on mobile-v* tags, with a guard that rejects --dart-define (CHRN-125) ([#134](https://github.com/Einlanzerous/chronicle/issues/134)) ([d91a825](https://github.com/Einlanzerous/chronicle/commit/d91a825eddd89858aa9254c02d1250088261933b))
* **mobile:** choose the audio's retention right after recording, and hold the undecided (CHRN-62) ([#133](https://github.com/Einlanzerous/chronicle/issues/133)) ([661ab3f](https://github.com/Einlanzerous/chronicle/commit/661ab3f1f7a4c5d3d2b91f3df849ef64594ba12c))
* **mobile:** dismiss an empty capture -- hide, never delete (CHRN-119) ([#126](https://github.com/Einlanzerous/chronicle/issues/126)) ([8e846f4](https://github.com/Einlanzerous/chronicle/commit/8e846f4ff4e8b6a19611ba13ce38c3f286322edd))
* **mobile:** durable offline queue that survives a force-stop (CHRN-61) ([#123](https://github.com/Einlanzerous/chronicle/issues/123)) ([e16d9ec](https://github.com/Einlanzerous/chronicle/commit/e16d9ec0ba07be446215806a7113f3f8de3c1dc5))
* **mobile:** generate the Android client's API package from openapi.yaml (CHRN-59) ([#115](https://github.com/Einlanzerous/chronicle/issues/115)) ([3fc94d7](https://github.com/Einlanzerous/chronicle/commit/3fc94d77f19892cddc8110cbb7d43b7902e0ef27))
* **mobile:** one-tap capture — Ogg/Opus into a foreground service, and a salvage that destroys nothing (CHRN-60) ([#119](https://github.com/Einlanzerous/chronicle/issues/119)) ([4dc6a84](https://github.com/Einlanzerous/chronicle/commit/4dc6a8401a439165777bc0b0c3a06c7db6b6c76b))
* **mobile:** prune local audio only on the server's own prune, default-off (CHRN-120) ([#128](https://github.com/Einlanzerous/chronicle/issues/128)) ([27ef45f](https://github.com/Einlanzerous/chronicle/commit/27ef45f74fe860b04b777f67086d77bd48a35bcc))
* **mobile:** the Android app — auth against Chronicle's own tokens, and networking that says what is wrong (CHRN-59) ([#116](https://github.com/Einlanzerous/chronicle/issues/116)) ([d46a2f7](https://github.com/Einlanzerous/chronicle/commit/d46a2f72f1d88e543eaaef967534f4d65fc8a1e7))
* **web:** show when a memo was recorded, not when it arrived (CHRN-123) ([#130](https://github.com/Einlanzerous/chronicle/issues/130)) ([7aff29d](https://github.com/Einlanzerous/chronicle/commit/7aff29d1e6c5b3fc932fcadb08f751d775c91bfa))


### Bug Fixes

* **api:** state one duration for a memo on every surface that shows one (CHRN-85) ([#132](https://github.com/Einlanzerous/chronicle/issues/132)) ([1b3d1ec](https://github.com/Einlanzerous/chronicle/commit/1b3d1ecd0f2a88d725368001a86d621c3885c68c))
* **mobile:** a recovered whole capture is ready, marked recovered, and stored once (CHRN-114) ([#121](https://github.com/Einlanzerous/chronicle/issues/121)) ([ca14aa9](https://github.com/Einlanzerous/chronicle/commit/ca14aa931fa3526b9ddcb2290d8d0b6053263492))
