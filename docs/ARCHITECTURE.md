# QA TestForge 0.1.1-dev architecture

The product is implemented in Go standard library with no runtime Go module dependencies. The web interface is embedded in the binary using `embed.FS` and vanilla HTML/CSS/JavaScript. The previous technical specification proposed React/TypeScript; this initial build uses static assets to reduce dependencies and its frontend is not yet a React application.

`cmd/testforge` → `internal/forge` (model, parser, constrained YAML importer, planner, generator, report, filesystem changes, Maven runner) → `internal/webui` (local web interface, session management and API).

**Workflow:** document bytes → structural parse → normalized Operations → Case Plan with Oracle provenance and safety status → Java generation into a new staging directory → SHA-256 manifest → diff/apply OR isolated standalone Maven project → actual Maven build/run → evidence.

Key rules: imported examples do not become approved business expectations; mutating methods are blocked by default; unknown/unsupported features produce review statuses; no network during import; compiler and runner are separate phases; existing files are never silently replaced.

`CasePlan`, `Manifest`, and `BuildResult` are serialized JSON structures under `internal/forge/model.go` and `runner.go`, with `schema_version = "0.2"`. Semantic schema files and backward compatibility policy are still to be completed.

Go core imports OpenAPI 3.0.x and 3.1.x in JSON and a constrained safe subset of YAML. JSON Pointer local `$ref` resolution is available for selected parameter, request-body and response schema positions, bounded by a depth limit. Remote references are rejected. The parser does **not** implement full JSON Schema semantics; unsupported composition keywords are surfaced.

A local web server binds `127.0.0.1` or `::1` only. It guards mutating routes with a random per-process token, Origin validation, Fetch Metadata and response security headers. Server-side import has 4 MiB limit, generation is deterministic and Maven invocation uses `exec.CommandContext` without a shell. Users can compile from the GUI in a new disposable Maven workspace or manually use the generated ZIP.

**Java structure:** a generated `GeneratedApiContractTest` class with one method per ready case, explicit `TESTFORGE_BASE_URL`, no hard-coded secrets, REST Assured status assertion, JSON content-type and direct required field assertions. Both JUnit 5 and TestNG share the same case plan. Unknown business semantics intentionally stay in `CASE_PLAN.json`.

**Known shortcomings:** insufficient schema semantics for business-grade automatic generation, no generated repository-to-project style matching beyond package option, no supported extraction/merging of handwritten Java, no versioned approvals, no generated negative cases, no multi-module-aware POM patching, and only limited resource budgets on Maven processes. See LIMITATIONS.md.


### Plan format compatibility

0.1.1-dev writes `schema_version: "0.2"` because response contracts are now selected per HTTP status and stage validation was hardened. Archived `0.1` plan and manifest files are intentionally refused by the current executable; re-import the original OpenAPI/Postman source and regenerate all staged files. This is not a backward-compatible migration.
