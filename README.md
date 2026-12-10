# QA TestForge — QA Sprint Toolkit

**Status: frozen stable release v0.2.1 (limited scope, not the full 1.0 specification).** [Русская версия](README_RU.md).

A local-first tool that imports OpenAPI 3.0/3.1 (JSON or constrained YAML) and Postman Collection 2.1 (JSON), plans API contract tests, tracks the evidence behind every expected result, and generates Java 21 / REST Assured / JUnit 5 or TestNG test sources. It never silently invents business expectations, overwrites existing test files, or contacts imported API servers without an explicit authorized run. A path parameter `example` is **not** treated as evidence that the resource exists; an operator must supply an approved fixture value.

## Business journeys and review-only test ideas (0.2.1 release scope)

The `journey-validate` / `journey-generate` commands and **Business journeys** UI panel accept explicit user-approved JSON recipes with HTTP request chains, response ID extraction, assertion provenance, optional PostgreSQL `SELECT`, synthetic single-row `INSERT` fixtures and scoped `DELETE` cleanup. No mutating operation can be executed in the browser. The CLI `run` requires an approved local/staging target, `--confirm`, and separately `--approve-mutations` and `--approve-db-writes` when applicable. Generated Java includes a `finally` cleanup attempt; cleanup is not guaranteed if the upstream API fails before providing a usable identifier. DB tests require the exact approved JDBC URL. See `fixtures/journeys/`.

The new review-only **Test ideas** section proposes required-parameter, enum, min/max, regex, auth and body-negative coverage from explicit OpenAPI constraints. These suggestions have NO authoritative negative HTTP oracle and are not executable or counted as PASS. The importer remains a documented conservative subset rather than full OAS/JSON Schema compliance.

## Quick start

On Windows extract the portable release and run `Start_QA_TestForge.bat`. Optionally run `Install_QA_TestForge.bat` for a per-user Start Menu entry; the script never overwrites an existing installation and is not a signed MSI installer. Alternatively:

```sh
./testforge serve --addr 127.0.0.1:19090
./testforge plan --source fixtures/openapi-3.1.yaml --values fixtures/values.json --output plan.json
./testforge generate --plan plan.json --output generated --framework junit5
./testforge build --project generated
```

The local web interface includes a synthetic demo, import, ready/needs-review/blocked plan, optional approved HTTP status input, Java preview, Maven ZIP export, and controlled build/run actions. Java and Maven are only required for compilation and execution, not document analysis or code preview.

## Safety model

- Local-only UI, session CSRF token, restricted Origin and Content Security Policy.
- No network calls from OpenAPI/Postman import. Remote `$ref` is unsupported; scripts are never executed.
- Only contract-proven safe-method cases are emitted into runnable Java code.
- Postman response examples are suggestions, never authoritative oracles until the operator explicitly approves them.
- Explicit `--confirm` plus approved target origin is required for test execution.
- Stage/diff/apply does not overwrite existing Java files; hash-backed manifest verifies staged artifacts.
- Report phases PLANNED/GENERATED/COMPILED/EXECUTED_PASS/EXECUTED_FAIL/ERROR are kept distinct.

## Scope and limits

This version generates **starter API contract tests** and optional user-approved business journeys. It does NOT generate an exhaustive set of negative, authorization, workflow, and business scenarios without an independent oracle. Postman scripts, arbitrary YAML, OpenAPI 3.2, complex request schemas, and deep JSON Schema validation are not implemented. Review `docs/LIMITATIONS.md` before applying to complex projects. No measured claim of engineering-time savings has been established.

## Verification

Go unit tests: `go test ./...`; static analysis: `go vet ./...`. Actual Java 21 + Maven compilation was verified for both JUnit5 and TestNG; positive local HTTP runs and a deliberate negative-contract run were recorded. The QA TestForge 0.2.1 Windows build was verified against its frozen scope on LAPTOP-SN10RD5E, imported/validated and generated business-journey artifacts, and compiled JUnit5 banking and PostgreSQL JDBC projects through its built-in build command. The per-user installer script was tested in an isolated folder and refused an overwrite. The binary is unsigned. Published GitHub Actions [Go, Windows smoke, Java contract](https://github.com/qa-automation-engineering/qa-testforge/actions/runs/48569855527) passed all three jobs. [Isolated PostgreSQL 16 acceptance](https://github.com/qa-automation-engineering/qa-testforge/actions/runs/48609693515) also passed the real JDBC lifecycle and two fault-injection cleanup cases.

The PostgreSQL test is limited to a disposable GitHub-hosted CI database; it is not permission or evidence for production SQL writes. Human engineer-time savings are not measured and no speedup is claimed.

Details: [Current Reaudit](docs/REAUDIT_2026-12-10.md) · [Earlier Validation](docs/VALIDATION.md) · [Architecture](docs/ARCHITECTURE.md) · [Limitations](docs/LIMITATIONS.md) · [Competitors](docs/COMPETITORS.md).

License: Apache-2.0 for original Go and frontend source. Java dependencies remain under their respective licenses.


**Plan format:** schema version `0.2` is intentionally incompatible with earlier `0.1` plans. Re-import the original API definition and regenerate stages; do not copy old case plans directly into the new runner.

**Bundled plan fixture regression:** The built-in `fixtures/demo-plan*.json` files are regenerated for the current 0.2 schema, and an automated test checks that they pass integrity validation and Java generation. The Windows 0.2.1 user-level install helper was functionally tested after a PowerShell 5.1 compatibility fix; it is not a signed MSI installer.
