# QA TestForge 0.1.3-dev — native Windows verification and toolchain repair

**Status: ongoing development, not 1.0-ready.**

## Windows evidence available before version 0.1.3

Transferred the 0.1.2 portable archive via existing Google Drive/ChatGPT_Transfer and verified SHA-256 `188b548fae4287068e42c5abb59a02809b37b308a2a6bb42ad60a1b66e336bd6` on LAPTOP-SN10RD5E. Extracted in the user's `Documents\QA_Engineering_Research\QA_TestForge_Native_Review_20261210` in a new directory without touching existing banking repositories. The native EXE SHA-256 was `007eec18f1bff2fb045150e2f959b6bfb10de9ec70806c059badea3221a05b61`.

- Native Windows `version` exit 0; `plan` exit 0 (2 READY/1 UNSUPPORTED/1 UNSAFE); `generate` exit 0.
- Native Windows `serve --addr 127.0.0.1:19091` returned HTTP 200 and local QA TestForge UI.
- Windows Playwright Python 1.58.0 using installed Chromium: **PASS** at 1920x1080, 1366x768, 390x844 for Demo, Case Plan, Java Preview, no page JS exceptions and no overflow. Local PNGs and `native-ui-results.json` saved in the isolated review directory. Headless only, no Citrix UI interaction.
- Native `build` on same portable 0.1.2 build **FAILED**, because Maven outside PATH was discovered but default JDK 17 could not compile `release 21`. This failure is retained, not counted as successful test generation.

## 0.1.3 repair

- `Maven` now checks whether the project's POM requests Java 21, locates an installed JDK21+ in JAVA_HOME/TESTFORGE_JAVA_HOME or the previously installed QAEngineering tools directory, and passes JAVA_HOME/PATH only to its child Maven process.
- Explicit invalid `TESTFORGE_JAVA_HOME` is rejected rather than ignored.
- `doctor` reports Maven and Java21 found outside PATH.
- Test fixtures cover Java21 selection over Java17 and explicit invalid selection.

## Remaining gate

Run native version 0.1.3 Maven build without changing global PATH or JAVA_HOME, run actual JUnit5/TestNG against localhost, inspect runner evidence. Update this document with observed results. Full 1.0 features and comparison benchmarks still NOT RUN.
