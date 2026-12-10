# QA TestForge 0.2.1 release-candidate scope and stop rule

**Frozen scope.** No new capabilities or interface screens are added in this release. New proposals are not acceptance blockers.

## In-scope and testable

- Windows x64 portable CLI and localhost GUI; user-level installer helper (no MSI, no code signature).
- OpenAPI 3.0/3.1 *supported subset*, Postman 2.1 *supported subset*, explicit refusal of unsupported constructs.
- Provenance-aware, read-only Java 21 REST Assured generation for JUnit5/TestNG with real Maven compilation/execution against an owned synthetic HTTP lab.
- Review-only suggestions; no self-authorizing negative test oracle.
- Explicitly approved multi-step HTTP journey generation with capture, assertions and compensating cleanup. No automatic redirect following.
- Generation of JDBC/PostgreSQL test code, with compilation; **executing SQL writes is an experimental, separately approved feature NOT covered by release acceptance**.
- Conflict-safe addition of new test Java files; no overwrite of existing code; best-effort rollback on error.
- Local HTML/JSON evidence from real Maven test runs, redacting configured credential variables.

## Deliberate exclusions (not failed in-scope features)

Full JSON Schema, arbitrary Postman JavaScript or auth, automatic negative/stateful test generation, database provisioning, cross-platform GUI installers, MSI signature, performance claims, and multi-module Maven integration are outside this release.

## Stop/go criteria

1. `go test -count=1 ./...`, `go vet ./...`, `go test -race -count=1 ./...` PASS.
2. Import / export / guard API tests and Chromium UI tests PASS.
3. Native Windows x64 EXE starts, import/generate/build works, and generated JUnit5/TestNG tests compile and run against a synthetic loopback API.
4. Negative HTTP response yields actual FAIL, and an approved mutating HTTP journey leaves no synthetic residue.
5. Windows installer helper installs to a new directory without admin and refuses overwrite.
6. ZIP hash, contents and clean rebuild are verified. No P0/P1 in-scope defect remains open.
7. Release facts are accurately documented. Public GitHub publication and hosted CI need **independent confirmation**; without confirmation they remain open, not claimed PASS.

**Important:** a release candidate is not the final public stable release. Do not silently relabel its SQL-writing or unverified integrations as tested.

## Experiment gate

The active engineer-time saving is not yet measured. We do not claim a percentage or minutes saved. Such a measurement is optional marketing evidence, not a feature-development permission.
