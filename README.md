# QA TestForge

**Generate Java API contract tests from OpenAPI or Postman.** Review the test plan, export a Maven project and run it against a test API from a local Windows application or CLI.

[Windows download](https://github.com/qa-automation-engineering/qa-testforge/releases/tag/v0.2.2) · [Русская версия](README_RU.md) · [Supported scope](docs/LIMITATIONS.md) · [Apache 2.0](LICENSE)

**Implementation:** Go implements the local CLI, parser, generator and web server. Generated tests use Java 21 / REST Assured with JUnit 5 or TestNG; their compilation and execution require a JDK and Maven.

## What you can do

- **Import:** OpenAPI 3.0/3.1 (JSON or supported YAML subset) and Postman Collection 2.1.
- **Review:** operations, missing test data, expected-response evidence and unsupported cases.
- **Generate:** Java 21, REST Assured, JUnit 5 or TestNG with a ready-to-build Maven project.
- **Integrate:** preview changes and add new test files without overwriting existing code.
- **Test workflows:** explicitly approved multi-request API journeys with ID extraction, assertions and cleanup attempts. Optional PostgreSQL JDBC checks use separately approved test databases.
- **Run & report:** compile and execute tests against an authorized target; export test artifacts and reports.

## Windows quick start

1. Download **QA-TestForge-Windows-0.2.2.zip** from [Releases](https://github.com/qa-automation-engineering/qa-testforge/releases/tag/v0.2.2).
2. Check its SHA-256 against the checksum file on the release page. Extract it to a new folder and run **`Start_QA_TestForge.bat`**.
3. In the browser, open the built-in example or import an API definition.
4. Review the proposed cases, choose **JUnit 5** or **TestNG**, then preview and export the Maven project.

You can use the import, planning and code-generation interface without an account, Docker or Java. **JDK 21 and Maven** are required when compiling and executing the generated tests. `Install_QA_TestForge.bat` optionally installs the portable app in a user directory without administrator privileges.

## Command-line example

From the extracted Windows folder:

```powershell
.\QA-TestForge-Windows-x64.exe plan --source fixtures\openapi-3.1.yaml --values fixtures\values.json --output plan.json
.\QA-TestForge-Windows-x64.exe generate --plan plan.json --framework junit5 --output generated
.\QA-TestForge-Windows-x64.exe build --project generated
```

The first command writes the reviewable case plan. The second creates a Maven project with a `pom.xml` and Java tests. The last compiles the project. Choose a test server explicitly before running the tests.

## Verification

The checks for 0.2.2 passed a native Windows launch, Go tests with the race detector, and generation and execution of both Java frameworks against the bundled loopback API. A separate PostgreSQL job confirmed real JDBC writes, reads and cleanup after a forced test failure.

[Windows and Java verification](https://github.com/qa-automation-engineering/qa-testforge/actions/runs/48710582085) · [PostgreSQL acceptance](https://github.com/qa-automation-engineering/qa-testforge/actions/runs/48710582177)

## Supported scope

Generated tests cover contract expectations supported by the imported definition and reviewed test data. Business rules require explicit expectations from the engineer. Postman scripts, remote `$ref` loading and full JSON Schema coverage are outside the supported scope. [Supported formats and boundaries](docs/LIMITATIONS.md) · [Architecture](docs/ARCHITECTURE.md).

Development: `go test ./...` · [GitHub Actions](https://github.com/qa-automation-engineering/qa-testforge/actions) · [Contributing](CONTRIBUTING.md).
