# QA TestForge – product scope and human roles

**User:** Java QA Automation Engineer / SDET who wants to start or extend REST Assured tests with minimal manual scaffolding.

**Work sequence:** import approved OpenAPI 3.0/3.1 or Postman 2.1 → inspect covered operations → provide *real* path fixtures and *approved* expected HTTP outcomes → generate source into new directory → inspect diff → run Maven compile in approved workspace → run tests on authorized localhost/staging origin → export evidence.

**Execution roles:** Product Owner approves success criteria and prioritization; Principal Architect maintains IR/safety guarantees; Go Engineer maintains importer, plan, CLI, GUI; Java SDET validates generated test idioms; QA Verification Engineer establishes independent oracle and real compilation/execution; Security Engineer audits target authorization and file safety; Release Engineer validates portable binaries/installation; Technical Writer documents limitations. One developer may fill multiple roles, but unperformed independent acceptance is not claimed complete.

**Value hypothesis:** reduce active engineer time to obtain safe maintainable Java contract tests in existing Maven codebase versus experienced use of OpenAPI Generator, Schemathesis, REST Assured templates. This is a hypothesis, NOT a measured result. Gate: perform two independent blinded tasks with measured setup/review/fix/maintenance times and track missed defects.

**Exclusions in initial dev build:** full OpenAPI 3.2, Postman script execution, arbitrary auth, negative / destructive tests, stateful business verification, advanced schema constraints, comprehensive Maven integration, signed MSI, multi-user server, AI cloud dependencies.
