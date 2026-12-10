# Приёмка PostgreSQL 16 / аварийной очистки — QA TestForge 0.2.1

**Дата:** 2026-12-10. **Результат:** PASS в изолированном GitHub-hosted CI окружении.

**Источник доказательств:** [CI run 48609693515](https://github.com/qa-automation-engineering/qa-testforge/actions/runs/48609693515), job `postgres-lifecycle` (success), исходный сценарий `fixtures/journeys/postgres-seed-reconcile-approved.json` и исполняемый workflow `.github/workflows/postgres-acceptance.yml`.

| Проверка | Реальный результат |
|---|---|
| PostgreSQL 16 контейнер, отдельная база `testforge_ci` и таблица фикстур | PASS |
| Попытка запуска SQL-записей без `--approve-db-writes` | Запуск отклонён кодом 3; таблица пуста |
| Генерируемый JDBC INSERT → SELECT и `finally` DELETE | `EXECUTED_PASS`, один тест, нет ошибок; таблица пуста |
| Изменение ожидаемого SQL-результата после INSERT | `EXECUTED_FAIL`, один тест; `finally` удалил запись, таблица пуста |
| Преднамеренная ошибка первой операции очистки | `EXECUTED_FAIL`, остальные операции очистки выполнены, таблица пуста |

Из логов успешного CI: `Positive PostgreSQL JDBC lifecycle PASS`, `Injected SQL oracle failure correctly reported FAIL`, `Injected cleanup failure correctly reported FAIL`, пять подтверждений `Verified SQL cleanup: zero owned fixture rows`. Это реальные SQL-операции через PostgreSQL JDBC, **не** эмуляция или одна лишь компиляция Java.

Ограничения: опыт проводится только на созданной CI-контейнером временной базе, без пользовательских данных. Системные сбои, остановка процесса до `finally`, PostgreSQL/network partitions, production data и реальное время работы QA-инженера в эту приёмку не входят. Не делается утверждений о гарантированном восстановлении внешнего состояния и ускорении труда.
