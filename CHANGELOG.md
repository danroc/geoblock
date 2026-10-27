# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Fixed

- Retry database updates with exponential backoff (startup and daily refresh) to survive transient CDN outages
- Dump container logs when the integration test stack fails to start

## [0.7.0] - 2026-12-15

### Changed

- **BREAKING** Reject rules with no conditions instead of matching every request ([#662](https://github.com/danroc/geoblock/pull/662))
- **BREAKING** Reject ASN 0 in `autonomous_systems`, since it denotes an unknown ASN ([#662](https://github.com/danroc/geoblock/pull/662))
- Normalize HTTP method metric labels to uppercase and group methods outside the accepted set as `other` ([#662](https://github.com/danroc/geoblock/pull/662))

## [0.6.2] - 2026-10-14

### Changed

- **Note:** This release contains only internal refactoring and dependency updates.

## [0.6.1] - 2026-04-13

### Changed

- **Note:** This release contains only internal refactoring and dependency updates.

## [0.6.0] - 2026-02-23

### Changed

- **BREAKING** Change Docker default paths to `/config.yaml` and `/cache` ([#449](https://github.com/danroc/geoblock/pull/449))

## [0.5.9] - 2026-02-22

### Fixed

- Fix Docker image reporting "dev" as version ([#446](https://github.com/danroc/geoblock/pull/446))

## [0.5.8] - 2026-02-22

### Added

- Add linux/arm/v7 to Docker platforms ([#444](https://github.com/danroc/geoblock/pull/444))
- Add integration tests for reverse proxies ([#435](https://github.com/danroc/geoblock/pull/435))

### Changed

- Reposition Grafana dashboard tiles ([#443](https://github.com/danroc/geoblock/pull/443))
- Rename `New` to `NewTree` ([#425](https://github.com/danroc/geoblock/pull/425))
- Add `.dockerignore` and cache dependency layer ([#431](https://github.com/danroc/geoblock/pull/431))
- Improve healthcheck wget options ([#430](https://github.com/danroc/geoblock/pull/430))
- Update Go dependencies ([#429](https://github.com/danroc/geoblock/pull/429))

## [0.5.7] - 2026-02-13

### Changed

- Improve naming conventions across codebase ([#423](https://github.com/danroc/geoblock/pull/423))
- Replace fields with computed methods on AuthorizationResult ([#422](https://github.com/danroc/geoblock/pull/422))
- Move RequestRecord and RequestCollector to metrics package ([#421](https://github.com/danroc/geoblock/pull/421))
- Replace status map with function ([#420](https://github.com/danroc/geoblock/pull/420))
- Short-circuit rule condition evaluation ([#419](https://github.com/danroc/geoblock/pull/419))
- Add major and minor semver Docker tags ([#418](https://github.com/danroc/geoblock/pull/418))
- Add multi-platform Docker builds (amd64, arm64) ([#417](https://github.com/danroc/geoblock/pull/417))
- Select only first git tag when multiple tags point at HEAD ([#416](https://github.com/danroc/geoblock/pull/416))

## [0.5.6] - 2026-02-13

### Changed

- Simplify version management ([#414](https://github.com/danroc/geoblock/pull/414))
- Replace `Star` with allocation-free `MatchFold` ([#403](https://github.com/danroc/geoblock/pull/403))
- Rename `Compact` to `Compacted` ([#402](https://github.com/danroc/geoblock/pull/402))
- Add cache volume to compose examples ([#401](https://github.com/danroc/geoblock/pull/401))
- Small dashboard improvements ([#400](https://github.com/danroc/geoblock/pull/400))
- Improve unit tests ([#399](https://github.com/danroc/geoblock/pull/399))
- Update Go to v1.26.0 ([#412](https://github.com/danroc/geoblock/pull/412))

## [0.5.5] - 2026-02-06

### Added

- Add IP database cache to reduce startup time ([#391](https://github.com/danroc/geoblock/pull/391))

### Changed

- Create cache directory in container image ([#394](https://github.com/danroc/geoblock/pull/394))
- Rename container user from `app` to `geoblock` ([#395](https://github.com/danroc/geoblock/pull/395))
- Update Go to v1.25.7 ([#390](https://github.com/danroc/geoblock/pull/390))

## [0.5.4] - 2026-02-05

### Added

- Compact IP database by merging identical intervals ([#388](https://github.com/danroc/geoblock/pull/388))

### Changed

- Return slice from query instead of pointer in interval tree ([#386](https://github.com/danroc/geoblock/pull/386))
- Improve Grafana dashboard counter panels ([#384](https://github.com/danroc/geoblock/pull/384))

## [0.5.3] - 2026-02-04

### Changed

- Reduce allocations in interval tree query ([#380](https://github.com/danroc/geoblock/pull/380))
- Use `strings.Cut` in `parseForwardedFor` ([#381](https://github.com/danroc/geoblock/pull/381))
- Simplify initialization and log messages ([#378](https://github.com/danroc/geoblock/pull/378))
- Extract fetcher and loader into separate files ([#379](https://github.com/danroc/geoblock/pull/379))

## [0.5.2] - 2026-02-03

### Added

- Add new Prometheus metrics for rules, requests, and database updates ([#368](https://github.com/danroc/geoblock/pull/368))
- Add `ip_version` label to database entry metrics ([#372](https://github.com/danroc/geoblock/pull/372))
- Update Grafana dashboard to include new metrics ([#373](https://github.com/danroc/geoblock/pull/373))

### Changed

- Use official Prometheus client library ([#367](https://github.com/danroc/geoblock/pull/367))

## [0.5.1] - 2026-01-22

### Added

- Add graceful shutdown ([#351](https://github.com/danroc/geoblock/pull/351))

### Fixed

- Fix time.Tick leak ([#351](https://github.com/danroc/geoblock/pull/351))
- Fix version format to match git describe output ([#342](https://github.com/danroc/geoblock/pull/342))

### Changed

- Migrate to golangci-lint v2 ([#343](https://github.com/danroc/geoblock/pull/343), [#345](https://github.com/danroc/geoblock/pull/345))
- Extend Docker workflow to publish develop images ([#339](https://github.com/danroc/geoblock/pull/339))

## [0.5.0] - 2025-12-19

### Changed

- **BREAKING:** Rename `GEOBLOCK_CONFIG` environment variable to `GEOBLOCK_CONFIG_FILE` ([#308](https://github.com/danroc/geoblock/pull/308))

## [0.4.1] - 2025-12-18

### Added

- Support multiple IPs in X-Forwarded-For header ([#305](https://github.com/danroc/geoblock/pull/305))

## [0.4.0] - 2025-12-06

### Changed

- Change logging library and format ([#272](https://github.com/danroc/geoblock/pull/272))

### Removed

- **BREAKING:** Remove `/v1/metrics` endpoint (JSON format). Use `/metrics` (Prometheus format) ([#279](https://github.com/danroc/geoblock/pull/279), [#280](https://github.com/danroc/geoblock/pull/280))

## [0.3.3] - 2025-10-05

### Added

- Add Prometheus metrics support ([#237](https://github.com/danroc/geoblock/pull/237))

## [0.3.2] - 2025-08-24

### Changed

- Combine `request_allowed` and `request_valid` log fields into `request_status` ([#223](https://github.com/danroc/geoblock/pull/223))

## [0.3.1] - 2025-08-20

### Added

- Log whether requests are valid and allowed ([#199](https://github.com/danroc/geoblock/pull/199))

## [0.3.0] - 2025-08-20

### Changed

- **BREAKING:** Log in JSON format by default ([#195](https://github.com/danroc/geoblock/pull/195))

## [0.2.1] - 2025-08-13

### Changed

- **Note:** This release contains only internal refactoring and dependency updates.

## [0.2.0] - 2025-07-30

### Changed

- **BREAKING:** Change the object returned by the `/metrics` endpoint ([#181](https://github.com/danroc/geoblock/pull/181))

## [0.1.23] - 2025-07-29

### Added

- Log version during initialization ([#164](https://github.com/danroc/geoblock/pull/164))

## [0.1.22] - 2025-07-28

### Fixed

- Set a timeout when fetching updates for the IP database ([#162](https://github.com/danroc/geoblock/pull/162))

## [0.1.21] - 2025-07-25

### Added

- Log whether the source IP is from a local network ([#155](https://github.com/danroc/geoblock/pull/155))

## [0.1.20] - 2025-07-11

### Changed

- Improve error logging ([#148](https://github.com/danroc/geoblock/pull/148))

### Fixed

- Prevent possible race condition when computing the `total` metric ([#136](https://github.com/danroc/geoblock/pull/136))

## [0.1.19] - 2025-05-31

### Changed

- **Note:** This release contains only internal refactoring and dependency updates.

## [0.1.18] - 2025-04-08

### Changed

- **Note:** This release contains only internal refactoring and dependency updates.

## [0.1.17] - 2025-02-24

### Changed

- **Note:** This release contains only internal refactoring and dependency updates.

## [0.1.16] - 2025-01-09

### Added

- Add a license ([#76](https://github.com/danroc/geoblock/pull/76))

### Removed

- Don't log redundant error message ([#71](https://github.com/danroc/geoblock/pull/71))

## [0.1.15] - 2024-12-07

### Changed

- **Note:** This release contains only internal refactoring and dependency updates.

## [0.1.14] - 2024-11-28

### Changed

- **Note:** This release contains only internal refactoring and dependency updates.

## [0.1.13] - 2024-11-28

### Changed

- Optimize IP database (use interval tree) ([#47](https://github.com/danroc/geoblock/pull/47))

## [0.1.12] - 2024-11-23

### Added

- Allow wildcard domains in config ([#32](https://github.com/danroc/geoblock/pull/32), [#42](https://github.com/danroc/geoblock/pull/42))

### Changed

- **BREAKING:** Rename `requested_*` to `request_*` in logs ([#39](https://github.com/danroc/geoblock/pull/39))

## [0.1.11] - 2024-11-20

### Changed

- Increase healthcheck timeouts ([#25](https://github.com/danroc/geoblock/pull/25))
- Change default configuration path ([#29](https://github.com/danroc/geoblock/pull/29))

## [0.1.10] - 2024-11-16

### Added

- Add `/metrics` endpoint ([#19](https://github.com/danroc/geoblock/pull/19))

## [0.1.9] - 2024-11-16

### Added

- Support setting log level ([#9](https://github.com/danroc/geoblock/pull/9))

### Changed

- Run container as a non-root user ([#11](https://github.com/danroc/geoblock/pull/11), [#15](https://github.com/danroc/geoblock/pull/15))

## [0.1.8] - 2024-11-14

### Added

- Auto-update databases and auto-reload configuration ([#8](https://github.com/danroc/geoblock/pull/8))

## [0.1.7] - 2024-11-12

### Added

- Support method filtering ([#3](https://github.com/danroc/geoblock/pull/3))

### Fixed

- Handle the case where the source IP is invalid
- Log errors at the right level

## [0.1.6] - 2024-10-31

### Added

- Add health-check to Docker image

## [0.1.5] - 2024-10-31

### Changed

- Revert "Add health-check to Docker image"

## [0.1.4] - 2024-10-31

### Added

- Add health-check to Docker image
- Add health-check endpoint

## [0.1.3] - 2024-10-31

### Changed

- **Note:** This release contains only internal refactoring and dependency updates.

## [0.1.2] - 2024-10-26

### Changed

- Change databases to use GeoLite2 only

## [0.1.1] - 2024-10-26

### Changed

- **Note:** This release contains only internal refactoring and dependency updates.

## [0.1.0] - 2024-10-25

### Added

- Add timeouts to HTTP server
- Add rules engine
- Add CIDR unmarshalling and validation
- Add autonomous systems to configuration

[Unreleased]: https://github.com/danroc/geoblock/compare/v0.7.0...HEAD
[0.7.0]: https://github.com/danroc/geoblock/compare/v0.6.2...v0.7.0
[0.6.2]: https://github.com/danroc/geoblock/compare/v0.6.1...v0.6.2
[0.6.1]: https://github.com/danroc/geoblock/compare/v0.6.0...v0.6.1
[0.6.0]: https://github.com/danroc/geoblock/compare/v0.5.9...v0.6.0
[0.5.9]: https://github.com/danroc/geoblock/compare/v0.5.8...v0.5.9
[0.5.8]: https://github.com/danroc/geoblock/compare/v0.5.7...v0.5.8
[0.5.7]: https://github.com/danroc/geoblock/compare/v0.5.6...v0.5.7
[0.5.6]: https://github.com/danroc/geoblock/compare/v0.5.5...v0.5.6
[0.5.5]: https://github.com/danroc/geoblock/compare/v0.5.4...v0.5.5
[0.5.4]: https://github.com/danroc/geoblock/compare/v0.5.3...v0.5.4
[0.5.3]: https://github.com/danroc/geoblock/compare/v0.5.2...v0.5.3
[0.5.2]: https://github.com/danroc/geoblock/compare/v0.5.1...v0.5.2
[0.5.1]: https://github.com/danroc/geoblock/compare/v0.5.0...v0.5.1
[0.5.0]: https://github.com/danroc/geoblock/compare/v0.4.1...v0.5.0
[0.4.1]: https://github.com/danroc/geoblock/compare/v0.4.0...v0.4.1
[0.4.0]: https://github.com/danroc/geoblock/compare/v0.3.3...v0.4.0
[0.3.3]: https://github.com/danroc/geoblock/compare/v0.3.2...v0.3.3
[0.3.2]: https://github.com/danroc/geoblock/compare/v0.3.1...v0.3.2
[0.3.1]: https://github.com/danroc/geoblock/compare/v0.3.0...v0.3.1
[0.3.0]: https://github.com/danroc/geoblock/compare/v0.2.1...v0.3.0
[0.2.1]: https://github.com/danroc/geoblock/compare/v0.2.0...v0.2.1
[0.2.0]: https://github.com/danroc/geoblock/compare/v0.1.23...v0.2.0
[0.1.23]: https://github.com/danroc/geoblock/compare/v0.1.22...v0.1.23
[0.1.22]: https://github.com/danroc/geoblock/compare/v0.1.21...v0.1.22
[0.1.21]: https://github.com/danroc/geoblock/compare/v0.1.20...v0.1.21
[0.1.20]: https://github.com/danroc/geoblock/compare/v0.1.19...v0.1.20
[0.1.19]: https://github.com/danroc/geoblock/compare/v0.1.18...v0.1.19
[0.1.18]: https://github.com/danroc/geoblock/compare/v0.1.17...v0.1.18
[0.1.17]: https://github.com/danroc/geoblock/compare/v0.1.16...v0.1.17
[0.1.16]: https://github.com/danroc/geoblock/compare/v0.1.15...v0.1.16
[0.1.15]: https://github.com/danroc/geoblock/compare/v0.1.14...v0.1.15
[0.1.14]: https://github.com/danroc/geoblock/compare/v0.1.13...v0.1.14
[0.1.13]: https://github.com/danroc/geoblock/compare/v0.1.12...v0.1.13
[0.1.12]: https://github.com/danroc/geoblock/compare/v0.1.11...v0.1.12
[0.1.11]: https://github.com/danroc/geoblock/compare/v0.1.10...v0.1.11
[0.1.10]: https://github.com/danroc/geoblock/compare/v0.1.9...v0.1.10
[0.1.9]: https://github.com/danroc/geoblock/compare/v0.1.8...v0.1.9
[0.1.8]: https://github.com/danroc/geoblock/compare/v0.1.7...v0.1.8
[0.1.7]: https://github.com/danroc/geoblock/compare/v0.1.6...v0.1.7
[0.1.6]: https://github.com/danroc/geoblock/compare/v0.1.5...v0.1.6
[0.1.5]: https://github.com/danroc/geoblock/compare/v0.1.4...v0.1.5
[0.1.4]: https://github.com/danroc/geoblock/compare/v0.1.3...v0.1.4
[0.1.3]: https://github.com/danroc/geoblock/compare/v0.1.2...v0.1.3
[0.1.2]: https://github.com/danroc/geoblock/compare/v0.1.1...v0.1.2
[0.1.1]: https://github.com/danroc/geoblock/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/danroc/geoblock/releases/tag/v0.1.0
