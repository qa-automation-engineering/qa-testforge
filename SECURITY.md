# Security policy

QA TestForge works on local operator-approved documents and test targets. Avoid importing secrets in Postman collections and environment files. Generated tests only run after explicit target approval in the controlled runner; direct Maven invocation uses TESTFORGE_BASE_URL and should never point at production. Report reproducible security issues privately to the project maintainers before publication.
