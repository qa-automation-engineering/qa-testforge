# Supported scope and limitations

QA TestForge 0.2.2 is designed for local Java API test development. Its supported scope is intentionally bounded.

- **API definitions:** OpenAPI 3.0/3.1 in JSON or a supported subset of YAML; Postman Collection 2.1. Full JSON Schema, complex schema composition, OpenAPI 3.2 and arbitrary Postman scripts are not supported.
- **Test assertions:** generated tests verify explicitly supported API contract expectations. Business behavior, negative-response oracles and authorization policies require engineer review.
- **Workflow tests:** only user-approved JSON recipes are executable. HTTP mutations and database writes require explicit permission.
- **PostgreSQL:** JDBC examples cover controlled test fixtures, including INSERT/SELECT/DELETE and cleanup attempts. They are not designed for production databases.
- **Cleanup:** compensating actions run when the Java test reaches its cleanup block, but cannot guarantee recovery after process termination, network outage or external system failure.
- **Project integration:** new Java test files can be staged safely. Automatic merging of arbitrary handwritten changes and full multi-module Maven restructuring are not supported.
- **Windows distribution:** portable Windows x64 package and a per-user installation helper. No code-signed MSI or automatic updater.

No numerical claim about engineer-time savings is made without a measured comparison.
