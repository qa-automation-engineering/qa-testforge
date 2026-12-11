# Development and verification

Run the Go unit and integration tests:

```sh
go test ./...
go vet ./...
go test -race ./...
```

For Java integration, install JDK 21 and Maven. Generate contract tests from the included example, compile both JUnit 5 and TestNG variants and execute them against the local synthetic API in `labs/simple-api`.

Automated [GitHub Actions](https://github.com/qa-automation-engineering/qa-testforge/actions) cover Go, Windows and Java. A separate workflow exercises PostgreSQL JDBC operations in a disposable PostgreSQL 16 container, including error handling and cleanup. No production service or personal database is required.
