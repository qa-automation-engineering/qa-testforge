> Updated 2026-12-10: current findings and acceptance matrix are in [REAUDIT_2026-12-10.md](REAUDIT_2026-12-10.md).

# Explicit limitations and unverified claims

This alpha is NOT the full engineering specification v1.0.

| Requirement | Status / reason |
|---|---|
| OpenAPI 3.0 / 3.1 JSON | Implemented for conservative REST operations and selected response schemas |
| OpenAPI 3.0 / 3.1 YAML | Implemented as restricted YAML subset; complex YAML 1.2 features are rejected |
| OpenAPI 3.2.1 | Explicitly rejected, no silent fallback |
| Postman 2.1 JSON | Imports basic requests and examples; scripts not interpreted |
| Postman 3.0 | Not implemented |
| All JSON Schema constructs | Not implemented; unsupported composition is diagnosed |
| Negative / auth / linked / stateful scenarios | Not implemented as runnable cases |
| Mutating HTTP methods | Listed but blocked from runnable generation by default |
| Java 21 JUnit5 + TestNG REST Assured | Implemented for READY read-only requests; verified by actual Java compilation and local test runs |
| Required response properties | Checks top-level required fields only; not deep validation |
| Maven integration in existing project | New Java test file only; POM unchanged; conflicts block apply |
| Multi-module Maven and style matching | Not implemented |
| Repeat generation and handwritten file protection | Generates stable outputs and rejects edits; no semantic three-way merge |
| CLI orchestration | Available for plan, generate, diff, apply, build, run, report, serve |
| GUI | Local working interface; not yet React/TypeScript; no persistent project history |
| English/Russian UI | Interface currently primarily Russian |
| Portable Windows binary | Native 0.1.2 CLI/UI tested; latest 0.1.3 requires independent retest |
| Windows MSI / clean-machine installation | Not completed |
| Actual engineering-time improvement vs competitors | Not measured; NO claim of reduced minutes or percentages |
| Full A01–A30 acceptance | Not completed; see VALIDATION.md |
| Public GitHub repository/release | Not published; source archive provided separately |

**Technical caveats:** safe target checks are focused on loopback and explicit allowlists; generated Java itself validates only HTTP(S) URL shape when used outside the controlled launcher. A staging manifest is an integrity check, not a cryptographic signature or proof of trust. The filesystem apply routine now uses preflight + `O_EXCL` and best-effort rollback of newly created files/directories. It is not crash-atomic and cannot prevent all adversarial OS-level filesystem races. UTF-8 YAML subset implementation does not parse all valid YAML; report unsupported cases rather than pretend full support. Secrets can still appear in arbitrary Maven output and must be redacted before public sharing. Multi-tenant network deployment is out of scope.
