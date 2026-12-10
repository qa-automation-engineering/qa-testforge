# Changelog

## 0.2.1 — 2026-12-10
- Stable limited-scope release following tested 0.2.1-rc.3; no additional product functionality.
- Corrected the bundled PostgreSQL fixture to match the owned local test API.
- Verified PostgreSQL 16 JDBC INSERT/SELECT/DELETE, two injected failure paths and independently observed zero residual fixture rows in an ephemeral GitHub Actions database.
- Added regression CI for write-approval refusal, fault-triggered cleanup, and continued cleanup after one failure.
- Updated product documentation to match real publication and verified limits; no unmeasured speedup claims.

## 0.2.1-rc.3 — 2026-12-10
- Release scope frozen: no new product modules or API formats.
- Disabled automatic HTTP redirects in both generated Java contract and approved journey requests, preventing unreviewed off-origin requests after a test server responds with 3xx. Added regression test.
- Re-ran Go tests, race detector, static analysis, API and browser acceptance; native Java verification required before final release.
- PostgreSQL SQL write execution remains unverified and is explicitly outside the verified release claims.


## 0.2.1-dev — 2026-12-10
- Updated both bundled `demo-plan*.json` files to match v0.2 suggestion integrity checks; added regression test preventing stale sample plans in future bundles.
- Native Windows PowerShell 5.1 install-helper test exposed unsupported New-Item -LiteralPath; fixed to -Path and rechecked with an isolated destination.
- Hardened Maven execution evidence: redact runtime secrets from all supported TESTFORGE_* credential variables, including JDBC passwords and URL-encoded representations.
- Updated generated business journeys to try every cleanup action independently, preserve the original failure and attach any subsequent cleanup errors.
- Added CLI-level tests proving mutating workflows and database writes are blocked before starting Maven without distinct explicit consent.
- Completed review-only OAS boundary/enum/auth/test-idea generation, report/GUI presentation and integrity checks against tampered plans.
- Bounded integration includes real native Windows JDK21 compilation, positive synthetic bank workflow on JUnit5/TestNG and GUI checks; JDBC execution and failure-mode cleanup run remain unverified where remote approval was needed.


## 0.1.3-dev — 2026-12-10
- Native Windows x64 binary/CLI and headless GUI tested on LAPTOP-SN10RD5E using a SHA-256 verified Google Drive transfer. Headless UI checked at 1920, 1366, 390 px, zero JS errors/overflow.
- Native Windows build exposed a previously hidden toolchain bug: Maven found outside PATH used default Java 17 and failed to compile Java 21 test code. The run adapter now locates installed Java 21+ in the user's QAEngineering tools and configures only the Maven child process, without changing user PATH/JAVA_HOME. Includes regression tests and explicit configuration diagnostics.
- CLI doctor reports Maven and known Java21 installation even when absent from PATH.
- **Not v1.0:** full API schema semantics, full Postman, stateful/negative testing, actual installer, speed-comparison and hosted CI still incomplete.

## 0.1.2-dev — 2026-12-10
- Added test-backed rollback of new Java files and newly created folders after a mid-apply failure; preserved concurrent/manual edits and rejected symlink ancestors. Best-effort multi-file transaction, not crash-atomic.
- Added portable Maven discovery from Maven Home and the established QAEngineering tools directory; explicit `--mvn` still takes precedence.
- Added structural assertions for JSON object/array responses, and blocked JSON-root unions/scalars where schema validation is unavailable.
- Preserved safe literal Postman headers, rejected credential/control headers and unresolved template variables in headers or request bodies.
- Hardened persisted JSON artifacts with duplicate-key and 16 MiB guards.
- Added repeatable negative acceptance tests for each change. These improvements do NOT complete full OpenAPI, Postman or GUI acceptance.

## 0.1.1-dev — 2026-12-10
- Adversarial QA: blocked forged unsafe plans and secret-bearing header generation.
- Per-status response validation, required nullable JSON fields and writeOnly semantics fixed.
- Postman auth/script inheritance, explicit noauth and duplicate body JSON handling fixed.
- Stale Surefire reports cannot be counted as newly executed tests.
- Symlink parent protection for staging manifests and duplicate JSON-key rejection.
- UI overflow fixes, local Host guard, safer Windows launcher and PID-scoped stop.
- Added regression tests, fuzzing, Java/Windows experimental evidence and CI candidate workflows.
- Still NOT the completed specification v1.0; see docs/REAUDIT_2026-12-10.md.

## 0.1.0-dev — 2026-12-10
- Initial Go-based CLI and local web interface.
- Conservative OpenAPI 3.0/3.1 JSON/YAML and Postman 2.1 import.
- Provenance-aware case planning with explicit blocked statuses.
- Safe JUnit5/TestNG generation, staged diff/apply and SHA-256 manifests.
- Maven build/run integration with local target gates; autonomous HTML report.
- Synthetic local API lab, unit and end-to-end validations.
- Not a stable release; known limitations in docs/LIMITATIONS.md.
