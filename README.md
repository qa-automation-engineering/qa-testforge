# QA TestForge

**Local Java API test generation for QA Automation Engineers and SDETs.**

[Windows download](https://github.com/qa-automation-engineering/qa-testforge/releases/latest) · [Русская версия](README_RU.md) · [Supported scope](docs/LIMITATIONS.md) · [Apache 2.0](LICENSE)

QA TestForge turns supported OpenAPI and Postman definitions into reviewable Java API contract tests. It keeps generated tests, test execution and unverified suggestions clearly separated.

**Language choices:** the tool itself is written in Go: its CLI, parser, generator and embedded local web server are delivered as a standalone Windows executable. HTML/CSS/JavaScript implement the browser interface. Java 21 is the language of the generated tests, with REST Assured, JUnit 5 or TestNG. The generator can operate without a JVM; compiling and running its output requires a JDK and Maven.

## Features

- **Import:** OpenAPI 3.0/3.1 (JSON or supported YAML subset) and Postman Collection 2.1.
- **Review:** operations, missing test data, expected-response evidence and unsupported cases.
- **Generate:** Java 21, REST Assured, JUnit 5 or TestNG with a ready-to-build Maven project.
- **Integrate:** preview changes and add new test files without overwriting existing code.
- **Test workflows:** explicitly approved multi-request API journeys with ID extraction, assertions and cleanup attempts. Optional PostgreSQL JDBC checks use separately approved test databases.
- **Run & report:** compile and execute tests against an authorized target; export test artifacts and reports.

## Windows quick start

1. Download **QA-TestForge-Windows-0.2.2.zip** from [Releases](https://github.com/qa-automation-engineering/qa-testforge/releases/latest).
2. Extract it to a new folder and run **`Start_QA_TestForge.bat`**.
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

Run the generated tests only after reviewing their expectations and approving a test server. Mutating API requests and database writes require explicit additional authorization.

## Scope and safety

QA TestForge generates **starter contract tests**, not automatically proven business rules. It does not execute Postman scripts, download remote `$ref` definitions or support every OpenAPI/JSON Schema feature. It must not be pointed at production systems without appropriate authorization. See [limitations](docs/LIMITATIONS.md) and [architecture](docs/ARCHITECTURE.md).

Development: `go test ./...` · [GitHub Actions](https://github.com/qa-automation-engineering/qa-testforge/actions) · [Contributing](CONTRIBUTING.md).
