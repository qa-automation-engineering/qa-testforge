# QA TestForge 0.2.1-dev — engineering acceptance and blockers

**Status: working research build. NOT a complete v1.0 release.** Date: 2026-12-10. This document supersedes the earlier development progress notes for the stated scope; original failure logs and earlier reports are preserved.

## What the actual executable can do

- Import a conservative supported subset of OpenAPI 3.0/3.1 JSON/YAML and Postman 2.1 JSON; never contact the listed API servers while importing.
- Build a provenance-aware plan; distinguish READY, NEEDS_DATA, NEEDS_ORACLE, UNSUPPORTED and UNSAFE_TO_RUN.
- Offer **review-only** negative, boundary, auth and body-case suggestions from explicit parameter constraints. Suggestions are never executable tests and never counted as PASS. An edited persisted plan that changes a suggestion is rejected.
- Generate standalone or patch-candidate Java 21 REST Assured / JUnit 5 / TestNG projects with SHA256 manifest; stage, diff and add new test files to an existing Maven project without overwriting user-authored files. The rollback mechanism was fault-tested in isolated Linux filesystem tests; multi-file crash consistency on all Windows filesystems is not proven.
- Generate separately user-approved multi-step business journeys with JSON ID capture, explicit HTTP status/value assertions, optional JDBC SELECT scalar check and synthetic row INSERT/DELETE. Java generator attempts all cleanup steps independently in a `finally` block and retains exceptions. **This is a best-effort cleanup**, not a guarantee of transactional rollback if the target fails or fails to provide a usable created-object ID.
- Local HTML interface: import, approve specific expected statuses, show suggestions, preview/export Java, validate/preview/export business journeys, compile/run **read-only** generated cases with explicit target consent. Mutating journeys and database writes cannot be executed from the browser.
- CLI gates: unsafe journey execution is refused without `--approve-mutations`, and DB INSERT/DELETE additionally requires `--approve-db-writes` and an exactly matching approved JDBC URL. Database test operations are for isolated, explicitly approved test systems only.
- Native JDK 21 discovery on a Windows machine with Java 17 on PATH; no system-wide changes to PATH/JAVA_HOME. Redaction of supported `TESTFORGE_*` runtime secret variables in Maven evidence.
- Portable Windows GUI package and optional per-user PowerShell install helper. This helper is **not a signed Setup.exe/MSI installer**.

## Automated verification in this exact development tree

- `go test ./... -count=1`: PASS; **86 test and subtest starts** were recorded in the verbose run; do not interpret this as 86 independent test functions or 86 full product requirements.
- `go vet ./...`: PASS.
- `go test -race -count=1 ./...`: PASS.
- `go test ./internal/forge -run='^$' -fuzz=Fuzz -fuzztime=6s -parallel=2`: PASS; 121,116 mutations in the final bounded run. This does not prove absence of all parser defects.
- `tests_e2e_review.py`: PASS for API import, demo, Java source generation, ZIP export, CSRF/Origin/Host protection, mutating journey preview/export, blocked unsafe targets and reviewed suggestions. Build host's Chromium cannot navigate directly to localhost due its sandbox; this run therefore uses HTTP-client assertions.
- `ui_review.py`: PASS via Chromium with a controlled local response bridge at 1920×1080, 1366×768 and 390×844, zero JavaScript errors/horizontal overflow in those specific screens.
- CLI mutation-approval and DB-write-approval unit tests PASS and confirm Maven was not invoked when permissions were absent.
- Generated Java source from the revised HTTP/SQL journeys has been compiled in JDK21 and Maven on Windows for both JUnit5 and TestNG; the PostgreSQL JDBC variant compiled. See device evidence below.

## Real Windows host tests (LAPTOP-SN10RD5E)

- Verified source snapshot 0.2.0-dev portable ZIP/EXE SHA256 after Google Drive transfer. Native `version`, `journey-validate`, `journey-generate` returned 0.
- Verified exact 0.2.1-dev Windows EXE SHA256 **34292cdf072b747c0c131d4772dc22fec8e4ad169d0d7a1c5dafd749c32f607e** after transfer. Native version/journey-validate/generation returned 0; `testforge build` compiled both the banking and PostgreSQL JDBC journeys **COMPILED, exit 0**. Runtime HTTP/SQL execution was not claimed for these latest generated classes.
- Initial Windows install-helper test exposed unsupported PowerShell 5.1 `New-Item -LiteralPath`; fixed to `-Path`. Follow-up test installed to isolated `QA_TestForge_Native_Review_20261210_v021\isolated-user-install`, verified the exact same EXE SHA, executed `version`, and rejected a second installation instead of overwriting. No Start Menu shortcut or system-wide installer was created during these tests.
- Native 0.2.0-dev business-journey Maven compilation returned COMPILED exit 0 for approved banking and PostgreSQL JDBC variants. These were **compile tests**, not SQL execution.
- Browser with the running native 0.2.0-dev Windows EXE on 127.0.0.1:19092: all three viewports (1920×1080, 1366×768, 390×844) passed actual import/demo, review suggestions, business journey validation and Java preview, with zero JS errors/overflow. Native Playwright script originally used an `eval`-based wait that CSP correctly blocked; test was fixed to use locators rather than weakening CSP.
- Separate prepared real Java banking chain: JUnit5 and TestNG each executed 1/1 PASS on a **synthetic loopback-only banking server**. Subsequent independent GET returned recipient balance 1000 and deleted transfer HTTP 404. Original code was generated before the final multi-cleanup revision, so do not equate this with full 0.2.1-dev fault-path verification.
- Attempts to execute the **fault-injected bank cleanup test** and **SQL INSERT/DELETE against a separately initialized localhost PostgreSQL cluster** were blocked by application security approval and redirected to the user review flow. The commands did not execute; these two gates remain NOT RUN. The isolated test PostgreSQL server was stopped, and the synthetic bank servers were stopped without touching the user's existing PostgreSQL service.

## Explicitly outstanding for 1.0

- Full-featured OpenAPI 3.0/3.1 and JSON Schema semantics including advanced refs, style/explode, deep composition, multipart and links; broader Postman 2.1 body/auth scripting behaviour; comprehensive per-version conformance fixtures.
- Independent runtime verification of DB lifecycle and fault-injection cleanup, including partial responses and multiple teardown errors.
- Real user-time benchmarking against good manual/generator baselines on two independent QA tasks. No percentage time-saving claim is presently substantiated.
- Native installation via signed Setup.exe/MSI, complete updater/uninstaller, broader Windows compatibility matrix.
- Hosted GitHub Actions run and public stable GitHub Release, third-party reproduction, and review of signed artifacts; CI YAML is authored but has not been run on GitHub.
- Generic multi-module Maven/POM integration and arbitrary existing Java coding styles.
- Complete A01–A30 acceptance: **not passed** while the above mandatory gates remain open.

## Decision

The supported limited feature-set works in actual Java/Maven projects and on native Windows. Continue QA TestForge development; do not mark it a finished full-specification product or start QA DataForge under the established acceptance gate. Never claim database writes or failure-cleanup runtime gates as PASS without actually executing them under authorized conditions.

## Superseding verified-package note

The embedded `fixtures/demo-plan.json` and `fixtures/demo-plan2.json` were regenerated to include reviewed suggestions after a stale-fixture verification failure, and a new Go regression test checks both. The Windows per-user helper was corrected for PowerShell 5.1 and functionally installed in an isolated folder. See `FINAL_VALIDATION_0.2.1_2026-12-10.md` for current accepted scope and unresolved mandatory v1.0 gates.
