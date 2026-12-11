# Architecture

QA TestForge is a self-contained Go application with an embedded HTML/CSS/JavaScript interface. No cloud service is required.

```text
OpenAPI / Postman
       |
       v
Importer -> normalized operations -> reviewed case plan
                                     |
                                     v
                            Java / Maven generator
                                     |
                          stage / diff / safe apply
                                     |
                         optional compile and run
                                     |
                            execution evidence
```

- **`cmd/testforge`** provides the command-line interface.
- **`internal/forge`** contains parsing, planning, generation, file-integrity checks and Maven execution.
- **`internal/webui`** serves the browser interface on loopback.
- **`fixtures`** contains examples. **`labs`** provides synthetic local API servers for development and testing.

The importer does not make API requests. Each generated assertion is tied to an explicit expected response or operator-approved value. Unsupported operations and unconfirmed expectations are not silently reported as passing tests.

A case plan is written before generation. Generated files are staged with checksums, and existing project files are not silently overwritten. Compilation and execution are separate result phases.

Approved business journeys can capture response identifiers and include cleanup attempts. PostgreSQL JDBC operations require an exact approved test database URL; mutations and SQL writes require separate permissions. Cleanup in `finally` is best-effort, not a crash-proof transaction rollback.

The local server validates request origin and session tokens and applies browser security headers. Test execution uses a selected authorized target, not an imported specification's server URL.
