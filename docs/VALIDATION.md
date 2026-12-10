> **Superseded for current code.** See [0.1.1-dev Reaudit](REAUDIT_2026-12-10.md) for all regression fixes and updated gate statuses. This file records the original pre-fix 0.1.0-dev acceptance.

# QA TestForge 0.1.0-dev — verification and acceptance record

Date: **2026-12-10**. This document distinguishes actual execution from projected features. **This is not acceptance of specification 1.0.**

## Build and static checks (Linux build host)

- Go `go1.23.2 linux/amd64`, Go standard library implementation, `go test ./...` **PASS**, **14** Go unit test functions/groups in `internal/forge/forge_test.go`.
- `go vet ./...` **PASS**; `go test -race -count=1 ./...` **PASS**.
- Real OpenAPI 3.1 YAML with `--values fixtures/values.json`: **2 READY, 1 UNSAFE, 1 UNSUPPORTED**. Without explicit values, **1 READY, 1 NEEDS_DATA**; an OpenAPI path `example` is not treated as an approved fixture.
- OpenAPI 3.0 JSON without path value: **1 READY, 1 NEEDS_DATA**. Postman 2.1: **1 NEEDS_ORACLE, 1 UNSUPPORTED**.
- Explicit refusal of OpenAPI 3.2 and external `$ref`/unsupported YAML anchor.
- JUnit 5/TestNG generation deterministic in unit tests; generated Java SHA256 **80047423c7d7167217e46792b4fceba8a74889165b34e0e6841dd432b0c5f584** (JUnit5) and **9f9f120f198dc7b51dc155110a29dde69078b152c3a086767c7f03b7f0061100** (TestNG). These hashes match the byte-for-byte Java sources transferred to Windows for real execution.
- ZIP export, SHA256 manifest verification, tamper detection and write-conflict rejection: **PASS in automated tests**.

## Actual Windows Java + Maven verification

**Device:** LAPTOP-SN10RD5E, Windows x64, Java 21.0.13.1 (Temurin), Maven 3.9.16, REST Assured 5.5.7, JUnit 5.12.2, TestNG 7.12.0.

**Audit / logs location (read-only research workspace):**
`C:\Users\макс\Documents\QA_Engineering_Research\QA_TestForge_Compile_Check_20261210\`

| Scenario | Verified result | Evidence on Windows |
|---|---|---|
| Generated JUnit5 `mvn -o -B -ntp -DskipTests test-compile` | `BUILD SUCCESS` | `junit5-compile-557.log` |
| Generated TestNG `mvn -o -B -ntp -DskipTests test-compile` | `BUILD SUCCESS` | `testng-compile-557.log` |
| JUnit5 against local synthetic API `127.0.0.1:18381` | **2 tests; 0 failures, 0 errors, 0 skipped; BUILD SUCCESS** | `junit5-execution.log` |
| TestNG against same API | **2 tests; 0 failures, 0 errors, 0 skipped; BUILD SUCCESS** | `testng-execution.log` |
| Deliberately broken HTTP 200 response missing mandatory `status` field (`127.0.0.1:18382`) | **2 JUnit5 tests; 1 assertion failure, Maven exit 1** | `junit5-fault-detection.log`, Java line 31 |
| Existing banking project isolated integration | Maven `test-compile` **BUILD SUCCESS**, 17 production Java and 15 test Java sources compiled | `QA_TestForge_Integration_20261210\banking-copy-test-compile.log` |

Initial offline Maven test using REST Assured **5.5.6** failed because json-path/xml-path 5.5.6 were absent in local cache; corrected dependency to **5.5.7**, verified cached JARs, both real Maven builds and runs succeeded. Original failure retained; do not hide it.

**Original project remains untouched:** `C:\Users\макс\Documents\QA_Engineering_Projects\banking-e2e-automation\pom.xml` SHA256 before and after isolated integration: **C4FD841CBC61A3FB5FD7DDE2F81F4FB8893CF644C60D0292CA51A1A5D22950E4**. All new integration code was copied into a separate research directory.

## UI and HTTP guardrails

- Embedded frontend exercised in Chromium at **1920×1080, 1366×768, 390×844**, no horizontal overflow in those checks; screenshots saved under `dist/ui-dashboard-*.png`. Browser GUI loaded with `page.set_content` and a controlled local Python `requests`-backed fetch bridge due to browser network restrictions in build sandbox; this was **not a native Windows browser acceptance run**.
- Local HTTP API: built-in demo, source preview, generated ZIP export, framework change, Java preview **PASS** in request-based smoke.
- CSRF token absent: **403**, foreign Origin: **403**, unauthorized external HTTP target: **403**, missing Maven binary: **422**.
- UI is local-only, **127.0.0.1**, single-user and non-persistent; React/TypeScript target not implemented.

## Acceptance matrix against the full technical specification

Use **PASS** only when the exact gate was actually executed to the stated scope. `PARTIAL` is NOT PASS. `NOT RUN` is NOT PASS.

| ID | Gate | Status and precise scope |
|---|---|---|
| A01 | OpenAPI 3.0 JSON | PARTIAL: supported conservative fixture, not complete spec |
| A02 | OpenAPI 3.1 YAML | PARTIAL: restricted subset accepted; no full YAML 1.2 |
| A03 | OpenAPI 3.2 | PASS (explicit unsupported version, no false conversion) |
| A04 | Postman 2.1 | PARTIAL: requests imported, scripts flagged; limited body/auth semantics |
| A05 | Postman 3.0 rejection | NOT RUN as distinct acceptance fixture |
| A06 | Local `$ref` | PARTIAL: known schema fixture resolved, not every allowed position |
| A07 | External `$ref` | PASS: not fetched, explicit unsupported diagnostic |
| A08 | Recursive refs/large YAML | PARTIAL: bounds implemented; stress refusal not separately accepted |
| A09 | path/query/header encoding | PARTIAL: path tested; other serialized styles not verified |
| A10 | HTTP 201 and 204 exact treatment | NOT RUN as execution acceptance |
| A11 | Unknown negative status | PARTIAL: uncertainty handled in rules; full oracle suite absent |
| A12 | readOnly/writeOnly | NOT RUN |
| A13 | oneOf, enum, nullable | PARTIAL: unsupported features diagnosed; not full validation |
| A14 | duplicate operation IDs | NOT RUN |
| A15 | unsafe POST transfer | PASS: not emitted as executable test by default |
| A16 | token secrecy | PARTIAL: runtime env supported, complete auth adapter not built |
| A17 | TestNG Java21 Maven | PASS: real native Windows compile and 2 HTTP tests |
| A18 | JUnit5 Java21 Maven | PASS: real native Windows compile and 2 HTTP tests |
| A19 | integration in Maven project | PARTIAL: isolated copy compiled; generic multi-module style matching absent |
| A20 | deterministic regeneration | PASS: unit diff/reproducibility and manual edit preservation |
| A21 | conflict existing class | PASS: unit conflict and preserved content |
| A22 | forced apply failure rollback | NOT RUN: no comprehensive transactional rollback |
| A23 | target without approval | PASS: loopback guard/foreign origin/CLI confirmation checks |
| A24 | missing Java/Maven | PARTIAL: missing Maven tested; missing Java distinct test absent |
| A25 | genuinely failing assertion | PASS: real local synthetic HTTP 200 with missing field causes failure |
| A26 | zero test discovery | PARTIAL: guard implemented; direct full integration acceptance absent |
| A27 | partially unsupported API | PASS for explicit OpenAPI fixture; not full spec semantics |
| A28 | standalone offline HTML | PARTIAL: generated standalone HTML inspected; multi-browser offline acceptance absent |
| A29 | Cyrillic/space path | PASS: Maven compiled Java in user profile Cyrillic path |
| A30 | GUI 1366×768 / 1920×1080 | PARTIAL: tested via bridged Chromium, native Windows acceptance absent |

**Conclusion:** a functional early engineering build exists. Full gate A01–A30 is NOT passed. The Windows application binary is cross-compiled but **not yet natively executed on Windows**. No MSI installer, no public repository/release, and no controlled measurements of engineer-time savings. Do not market as finished v1.0 or as outperforming competitors.
