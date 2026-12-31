# Changelog

## [0.1.6](https://github.com/Einlanzerous/chronicle/compare/asr-v0.1.5...asr-v0.1.6) (2026-12-31)


### Bug Fixes

* **asr:** run on this host's CPU, and restart a child that dies starting (CHRN-183) ([#213](https://github.com/Einlanzerous/chronicle/issues/213)) ([4ea9780](https://github.com/Einlanzerous/chronicle/commit/4ea97807ab4bd0f1764405b71fa2577a03188ac6))

## [0.1.5](https://github.com/Einlanzerous/chronicle/compare/asr-v0.1.4...asr-v0.1.5) (2026-12-12)


### Maintenance

* **ci:** build estate-asr on a GitHub-hosted runner (CHRN-175) ([#203](https://github.com/Einlanzerous/chronicle/issues/203)) ([e0a55dd](https://github.com/Einlanzerous/chronicle/commit/e0a55ddf0ce759bba8687322d7941a274fe3f4a6))

## [0.1.4](https://github.com/Einlanzerous/chronicle/compare/asr-v0.1.3...asr-v0.1.4) (2026-11-28)


### Bug Fixes

* **healthz:** report sha instead of commit on chronicle and asr (SATL-117) ([#200](https://github.com/Einlanzerous/chronicle/issues/200)) ([f2b18ae](https://github.com/Einlanzerous/chronicle/commit/f2b18aeb11798829c79817705f2e7af7084c1cb7))

## [0.1.3](https://github.com/Einlanzerous/chronicle/compare/asr-v0.1.2...asr-v0.1.3) (2026-10-17)


### Maintenance

* **asr:** the Idempotency-Key doc no longer calls Chronicle's ingest key a header (CHRN-122) ([#167](https://github.com/Einlanzerous/chronicle/issues/167)) ([edff9be](https://github.com/Einlanzerous/chronicle/commit/edff9be715c694ceb01baf550a830335e8763eff))

## [0.1.2](https://github.com/Einlanzerous/chronicle/compare/asr-v0.1.1...asr-v0.1.2) (2026-09-19)


### Maintenance

* **asr:** drop the last in-repo compose copy — its healthcheck could not fail (CHRN-90) ([#107](https://github.com/Einlanzerous/chronicle/issues/107)) ([e5a203b](https://github.com/Einlanzerous/chronicle/commit/e5a203b1ab7ebaaa94f27073a0548e0d0480a045))

## [0.1.1](https://github.com/Einlanzerous/chronicle/compare/asr-v0.1.0...asr-v0.1.1) (2026-08-30)


### Bug Fixes

* **asr:** decode wav by not overwriting its own input (CHRN-84) ([#39](https://github.com/Einlanzerous/chronicle/issues/39)) ([2a1cb88](https://github.com/Einlanzerous/chronicle/commit/2a1cb887e28a1b7233e7d138bf5a02615e4fc28b))

## 0.1.0 (2026-08-29)


### Features

* **asr:** publish estate-asr on main and asr-v* tags (CHRN-82) ([#34](https://github.com/Einlanzerous/chronicle/issues/34)) ([4699a44](https://github.com/Einlanzerous/chronicle/commit/4699a44a67bc1e1c4137e7d12500b435ca70da29))


### Code Refactoring

* **asr:** move the service under asr/ and seal the boundary (CHRN-82) ([#32](https://github.com/Einlanzerous/chronicle/issues/32)) ([371c150](https://github.com/Einlanzerous/chronicle/commit/371c150ca46f69f41aa33f5f76eccdbc450f3d3a))
