# Changelog

All notable changes to this project will be documented here.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [v0.11.0] - 2027-01-01

### Added

- Added an example Grafana dashboard, available in
  [`contrib/grafana`](/contrib/grafana) and on
  [grafana.com](https://grafana.com/grafana/dashboards/26203/) ([#356])
- Added `-v`/`--verbose` flag to enable debug logging, including the dish
  connection state, each request to the dish, and each scrape's result ([#366])
- The exporter now checks it can reach the dish on startup, and logs the dish's
  hardware and software versions ([#366])

### Changed

- Flags now use two dashes, for example `--dish` and `--listen` ([#363])
- Concurrent scrapes no longer wait for each other to finish ([#367])
- Updated `google.golang.org/grpc` to v1.86.0 ([#358], [#375])
- Updated dependencies ([#373], [#374])

### Deprecated

- Flags written with one dash, such as `-dish` and `-listen`, still work but
  produce a warning, and will stop working before v1.0.0. Use `--dish` and
  `--listen` instead ([#363])

### Fixed

- Fixed a panic when scraping dish history if the dish omits a history
  series (e.g. `power_in`) while reporting a non-zero current sample count
  ([#361])

- Fixed the exporter exiting immediately when stopped, which caused any
  in-progress scrape to fail. The exporter now stops accepting new connections
  and waits up to 2 seconds for in-flight scrapes to finish ([#362])

## [v0.10.1] - 2026-12-13

### Added

- Support Starlink Dishy software `2026.12.01.mr92525` (API v45) ([#346])

### Changed

- Updated Go to 1.27.5 (security) ([#344])
- Updated `golang.org/x/net` to v0.64.0 (security) ([#345])

## [v0.10.0] - 2026-11-14

### Added

- Support Starlink Dishy software `2026.10.21.mr89603.2` (API v44) ([#334])
- Support filtering `/metrics` by metric name using `name[]` query parameters,
  added upstream in `github.com/prometheus/client_golang` v1.24.0 ([#291])

### Changed

- Improved release artifact reproducibility and metadata ([#295])
- Improved installation and usage documentation ([#266])
- Updated Go to 1.27.4 (security) ([#294], [#321], [#331])
- Updated `golang.org/x/net` to v0.62.0 (security) ([#269], [#318])
- Updated `golang.org/x/crypto` to v0.59.0 (security) ([#304], [#322])
- Updated `golang.org/x/text` to v0.44.0 (security) ([#270])
- Updated `google.golang.org/grpc` to v1.85.0 (security) ([#264], [#268], [#292], [#307], [#328])
- Updated Docker runtime base image to `cgr.dev/chainguard/static@fc42af3` ([#254], [#275], [#329])
- Updated dependencies ([#245], [#263], [#273], [#281], [#284], [#291], [#315], [#326], [#327], [#333])

### Removed

- Removed `tar.zst` release archives ([#295])

## [v0.9.2] - 2026-06-08

### Added

- Support Starlink Dishy firmware `2026.05.30.cr80794` ([#241])

### Changed

- Updated Go to 1.26.4 (security) ([#236], [#237])
- Updated `golang.org/x/net` to v0.55.0 (security) ([#225])
- Updated `golang.org/x/crypto` to v0.52.0 (security) ([#224])
- Updated `github.com/prometheus/common` to v0.68.1 ([#235], [#240])

## [v0.9.1] - 2026-05-18

### Added

- Support Starlink Dishy firmware `2026.05.07.cr79787` ([#220])

### Changed

- Updated Go to 1.26.3 (security) ([#212], [#215])
- Updated `golang.org/x/net` to v0.53.0 (security) ([#214])
- Updated `google.golang.org/grpc` to v1.81.1 ([#218])
- Updated Docker runtime base image to `cgr.dev/chainguard/static@77d8b89` ([#210])
- Hardened release and CI workflows based on `zizmor` findings ([#219])

## [v0.9.0] - 2026-04-19

### Added

- Support Starlink Dishy firmware `2026.04.07.mr77639.1` ([#201])

### Fixed

- Fixed scraper race condition, deadlock and descriptor bugs ([#186], [#187])

### Changed

- Added `tar.zst` release archives alongside `tar.gz` ([#202])
- Improved build reproducibility with deterministic binary timestamps ([#202])
- Updated to Go 1.26.2 ([#200], [#199])
- Updated dependencies ([#168], [#177], [#182], [#193])

## [v0.8.0] - 2026-02-16

### Changed

- Support Starlink Dishy firmware `2026.01.31.mr72966` ([#160])
- Updated to Go 1.26 ([#159], [#151])
- Updated dependencies ([#159])

## [v0.7.4] - 2026-01-11

### Changed

- Updated dependencies ([#136], [#138], [#139])

## [v0.7.3] - 2026-01-04

### Added

- Support Starlink Dishy firmware `2025.12.07.mr69330.2` (API v42)
  ([#134])

### Changed

- Updated Go to 1.25.5 ([#123], [#124])
- Updated dependencies ([#112], [#119], [#121], [#125], [#127], [#131])

## [v0.7.1] - 2025-10-27

### Added

- Support Starlink Dishy firmware `2025.10.08.mr65265` (API v40)
  ([#97])

### Changed

- Updated Go to 1.25 ([#103])
- Updated GoReleaser configuration ([#102], [#104], [#105])

### Removed

- Removed support for `linux/arm/v7` in Docker images ([#105])

-----

_Looking for the changelog for an older version? Older releases can be found at:
https://github.com/joshuasing/starlink_exporter/releases_

[Unreleased]: https://github.com/joshuasing/starlink_exporter/compare/v0.11.0...HEAD
[v0.11.0]: https://github.com/joshuasing/starlink_exporter/compare/v0.10.1...v0.11.0
[v0.10.1]: https://github.com/joshuasing/starlink_exporter/compare/v0.10.0...v0.10.1
[v0.10.0]: https://github.com/joshuasing/starlink_exporter/compare/v0.9.2...v0.10.0
[v0.9.2]: https://github.com/joshuasing/starlink_exporter/compare/v0.9.1...v0.9.2
[v0.9.1]: https://github.com/joshuasing/starlink_exporter/compare/v0.9.0...v0.9.1
[v0.9.0]: https://github.com/joshuasing/starlink_exporter/compare/v0.8.0...v0.9.0
[v0.8.0]: https://github.com/joshuasing/starlink_exporter/compare/v0.7.4...v0.8.0
[v0.7.4]: https://github.com/joshuasing/starlink_exporter/compare/v0.7.3...v0.7.4
[v0.7.3]: https://github.com/joshuasing/starlink_exporter/compare/v0.7.1...v0.7.3
[v0.7.1]: https://github.com/joshuasing/starlink_exporter/releases/tag/v0.7.1

[#97]: https://github.com/joshuasing/starlink_exporter/pull/97
[#102]: https://github.com/joshuasing/starlink_exporter/pull/102
[#103]: https://github.com/joshuasing/starlink_exporter/pull/103
[#104]: https://github.com/joshuasing/starlink_exporter/pull/104
[#105]: https://github.com/joshuasing/starlink_exporter/pull/105
[#112]: https://github.com/joshuasing/starlink_exporter/pull/112
[#119]: https://github.com/joshuasing/starlink_exporter/pull/119
[#121]: https://github.com/joshuasing/starlink_exporter/pull/121
[#123]: https://github.com/joshuasing/starlink_exporter/pull/123
[#124]: https://github.com/joshuasing/starlink_exporter/pull/124
[#125]: https://github.com/joshuasing/starlink_exporter/pull/125
[#127]: https://github.com/joshuasing/starlink_exporter/pull/127
[#131]: https://github.com/joshuasing/starlink_exporter/pull/131
[#134]: https://github.com/joshuasing/starlink_exporter/pull/134
[#136]: https://github.com/joshuasing/starlink_exporter/pull/136
[#138]: https://github.com/joshuasing/starlink_exporter/pull/138
[#139]: https://github.com/joshuasing/starlink_exporter/pull/139
[#151]: https://github.com/joshuasing/starlink_exporter/pull/151
[#159]: https://github.com/joshuasing/starlink_exporter/pull/159
[#160]: https://github.com/joshuasing/starlink_exporter/pull/160
[#168]: https://github.com/joshuasing/starlink_exporter/pull/168
[#177]: https://github.com/joshuasing/starlink_exporter/pull/177
[#182]: https://github.com/joshuasing/starlink_exporter/pull/182
[#186]: https://github.com/joshuasing/starlink_exporter/pull/186
[#187]: https://github.com/joshuasing/starlink_exporter/pull/187
[#193]: https://github.com/joshuasing/starlink_exporter/pull/193
[#199]: https://github.com/joshuasing/starlink_exporter/pull/199
[#200]: https://github.com/joshuasing/starlink_exporter/pull/200
[#201]: https://github.com/joshuasing/starlink_exporter/pull/201
[#202]: https://github.com/joshuasing/starlink_exporter/pull/202
[#210]: https://github.com/joshuasing/starlink_exporter/pull/210
[#212]: https://github.com/joshuasing/starlink_exporter/pull/212
[#214]: https://github.com/joshuasing/starlink_exporter/pull/214
[#215]: https://github.com/joshuasing/starlink_exporter/pull/215
[#218]: https://github.com/joshuasing/starlink_exporter/pull/218
[#219]: https://github.com/joshuasing/starlink_exporter/pull/219
[#220]: https://github.com/joshuasing/starlink_exporter/pull/220
[#224]: https://github.com/joshuasing/starlink_exporter/pull/224
[#225]: https://github.com/joshuasing/starlink_exporter/pull/225
[#235]: https://github.com/joshuasing/starlink_exporter/pull/235
[#236]: https://github.com/joshuasing/starlink_exporter/pull/236
[#237]: https://github.com/joshuasing/starlink_exporter/pull/237
[#240]: https://github.com/joshuasing/starlink_exporter/pull/240
[#241]: https://github.com/joshuasing/starlink_exporter/pull/241
[#245]: https://github.com/joshuasing/starlink_exporter/pull/245
[#254]: https://github.com/joshuasing/starlink_exporter/pull/254
[#263]: https://github.com/joshuasing/starlink_exporter/pull/263
[#264]: https://github.com/joshuasing/starlink_exporter/pull/264
[#266]: https://github.com/joshuasing/starlink_exporter/pull/266
[#268]: https://github.com/joshuasing/starlink_exporter/pull/268
[#269]: https://github.com/joshuasing/starlink_exporter/pull/269
[#270]: https://github.com/joshuasing/starlink_exporter/pull/270
[#273]: https://github.com/joshuasing/starlink_exporter/pull/273
[#275]: https://github.com/joshuasing/starlink_exporter/pull/275
[#281]: https://github.com/joshuasing/starlink_exporter/pull/281
[#284]: https://github.com/joshuasing/starlink_exporter/pull/284
[#291]: https://github.com/joshuasing/starlink_exporter/pull/291
[#292]: https://github.com/joshuasing/starlink_exporter/pull/292
[#294]: https://github.com/joshuasing/starlink_exporter/pull/294
[#295]: https://github.com/joshuasing/starlink_exporter/pull/295
[#304]: https://github.com/joshuasing/starlink_exporter/pull/304
[#307]: https://github.com/joshuasing/starlink_exporter/pull/307
[#315]: https://github.com/joshuasing/starlink_exporter/pull/315
[#318]: https://github.com/joshuasing/starlink_exporter/pull/318
[#321]: https://github.com/joshuasing/starlink_exporter/pull/321
[#322]: https://github.com/joshuasing/starlink_exporter/pull/322
[#326]: https://github.com/joshuasing/starlink_exporter/pull/326
[#327]: https://github.com/joshuasing/starlink_exporter/pull/327
[#328]: https://github.com/joshuasing/starlink_exporter/pull/328
[#329]: https://github.com/joshuasing/starlink_exporter/pull/329
[#331]: https://github.com/joshuasing/starlink_exporter/pull/331
[#333]: https://github.com/joshuasing/starlink_exporter/pull/333
[#334]: https://github.com/joshuasing/starlink_exporter/pull/334
[#344]: https://github.com/joshuasing/starlink_exporter/pull/344
[#345]: https://github.com/joshuasing/starlink_exporter/pull/345
[#346]: https://github.com/joshuasing/starlink_exporter/pull/346
[#356]: https://github.com/joshuasing/starlink_exporter/pull/356
[#358]: https://github.com/joshuasing/starlink_exporter/pull/358
[#361]: https://github.com/joshuasing/starlink_exporter/pull/361
[#362]: https://github.com/joshuasing/starlink_exporter/pull/362
[#363]: https://github.com/joshuasing/starlink_exporter/pull/363
[#366]: https://github.com/joshuasing/starlink_exporter/pull/366
[#367]: https://github.com/joshuasing/starlink_exporter/pull/367
[#373]: https://github.com/joshuasing/starlink_exporter/pull/373
[#374]: https://github.com/joshuasing/starlink_exporter/pull/374
[#375]: https://github.com/joshuasing/starlink_exporter/pull/375
