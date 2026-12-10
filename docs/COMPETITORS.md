# Competitor positioning (research baseline)

- OpenAPI Generator: mature generation of clients, servers and selected templates; QA TestForge is **not** a substitute.
- Schemathesis: property-based / negative / stateful API testing from OpenAPI, with substantially broader schema coverage than QA TestForge 0.1.0. Documentation: https://schemathesis.readthedocs.io/en/stable/
- Postman CLI / Newman: execution and collection workflow; our Postman import is an explicit limited adapter for Java test planning, not general collection compatibility.
- REST Assured: execution and assertion library; TestForge emits standard REST Assured Java tests rather than replacing it.
- Existing Banking E2E Automation: already includes Java TestNG, JUnit5, REST Assured, Selenium/Selenide and its own orchestration. The source project was read-only during this activity.

**Untested hypothesis:** a workflow that integrates ready-to-run Java tests into an existing Maven project with explicit oracle provenance, preflight diff and compilation might reduce active QA engineering effort. Without controlled baseline comparisons, that claim remains unverified. It is not claimed to be a unique capability.
