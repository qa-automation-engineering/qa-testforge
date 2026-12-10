# QA TestForge 0.1.2-dev — engineering continuation

**State: development build; NOT accepted as v1.0.** All source and build artifacts are supplied for independent verification.

## New changes relative to 0.1.1-dev

- A22: `Apply()` now rolls back ONLY files and directories created by the current invocation. `O_EXCL` protects existing files, file identity is checked before rollback, and every copied artifact is SHA-256 verified. Three fault-injection tests cover post-first-file failure, conflicting concurrent file creation, and symlink ancestor. **Scope:** successful/failed process-controlled operations; crash-atomicity and malicious OS-level races remain unproven.
- A24: Maven executable discovery now searches PATH, explicit `--mvn`, `MAVEN_HOME`, common per-user portable QAEngineering installation, and project `mvnw`. Java 21 must still be available; full Windows execution to be recorded separately.
- A12/A13: generated Java checks JSON object/array root shape as well as required first-level keys. Scalar and union root types now remain UNSUPPORTED until a validated JSON Schema engine exists.
- A04/A16: Postman literal non-sensitive headers are preserved; secret headers, HTTP transport headers and unresolved request variables are blocked from READY.
- Persisted JSON plan/approval/manifest imports now reject duplicate keys and files over 16 MiB.

## Verified in isolated Linux build environment

- `go test ./... -count=1` PASS; 50 named `Test*` functions (some may call subtests).
- `go test -race ./... -count=1` PASS.
- `go vet ./...` PASS.
- Fuzz importer 129,780 executions in 7-second test window; PASS (not proof of total safety).
- Native Linux executable built, CLI plan and both Java test packages generated. OpenAPI fixture: 2 ready, 1 unsafe, 1 unsupported.
- UI/API smoke PASS: host/CSRF/origin guard, demo, import/options, Java preview, ZIP export and external target refusal.
- Chromium via local controlled fetch bridge at 1920x1080, 1366x768, 390x844: PASS; direct HTTP navigation in Linux sandbox restricted by administrator (not a product failure).
- Windows x64 executable cross-compilation PASS. **Native Windows launch to be tested on user's device.**

## Limitations

The full v1.0 specification remains open: broad OpenAPI/JSON Schema and Postman semantics, negative/stateful/auth scenarios, arbitrary multi-module project integration and upgrades, complete clean-machine installation, repeatable time-saving comparison with other tools, and hosted CI publication. A passing test suite is not enough to claim 1.0 acceptance.
