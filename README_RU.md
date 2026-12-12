# QA TestForge

**Генератор Java-тестов API по OpenAPI и Postman.** Позволяет проверить план, получить Maven-проект и запустить тесты на стенде. Работает локально на Windows через браузерный интерфейс и CLI.

[Скачать для Windows](https://github.com/qa-automation-engineering/qa-testforge/releases/tag/v0.2.2) · [English](README.md) · [Ограничения](docs/LIMITATIONS.md) · [Лицензия Apache 2.0](LICENSE)

**Реализация:** Go — локальный CLI, парсер, генератор и веб-сервер. Генерируемые тесты используют Java 21 / REST Assured с JUnit 5 или TestNG; для их сборки и запуска нужны JDK и Maven.

## Возможности

- **Импорт:** OpenAPI 3.0/3.1 (JSON и поддерживаемая часть YAML), Postman Collection 2.1.
- **Анализ:** список операций, недостающие данные, происхождение ожидаемых ответов и причины блокировки.
- **Генерация:** Java 21, REST Assured, JUnit 5 или TestNG, готовая структура Maven-проекта.
- **Интеграция:** просмотр изменений и добавление тестов без перезаписи существующих файлов.
- **Бизнес-сценарии:** утверждённые цепочки HTTP-запросов с передачей ID, проверками и попытками очистки. Отдельно поддерживаются согласованные проверки PostgreSQL через JDBC.
- **Запуск и отчёты:** компиляция, выполнение на разрешённом тестовом стенде и сохранение результатов.

## Установка и запуск

1. Скачайте **QA-TestForge-Windows-0.2.2.zip** на [странице релизов](https://github.com/qa-automation-engineering/qa-testforge/releases/tag/v0.2.2).
2. Сверьте SHA-256 с файлом контрольных сумм на странице релиза и распакуйте архив.
3. Запустите **`Start_QA_TestForge.bat`** — откроется локальный интерфейс в браузере.
4. Откройте встроенный пример либо импортируйте OpenAPI/Postman.
5. Проверьте тестовые сценарии, выберите **JUnit 5** или **TestNG**, просмотрите Java-код и сохраните Maven-проект.

Для импорта и генерации Java, Docker, регистрация и облачные сервисы не требуются. **JDK 21 и Maven** нужны для компиляции и запуска автотестов. `Install_QA_TestForge.bat` позволяет установить программу в пользовательскую папку без прав администратора.

## Пример командной строки

```powershell
.\QA-TestForge-Windows-x64.exe plan --source fixtures\openapi-3.1.yaml --values fixtures\values.json --output plan.json
.\QA-TestForge-Windows-x64.exe generate --plan plan.json --framework junit5 --output generated
.\QA-TestForge-Windows-x64.exe build --project generated
```

Первая команда сохраняет план тестов. Вторая создаёт `pom.xml` и Java-тесты. Третья компилирует проект. Перед запуском проверок укажите тестовый сервер.

## Что проверено

Для версии 0.2.2 прошли запуск на Windows, тесты Go с детектором гонок, генерация и выполнение тестов JUnit 5 и TestNG против комплектного локального API. Отдельный прогон с PostgreSQL подтвердил запись и чтение через JDBC и очистку данных после принудительного сбоя теста.

[Проверки Windows и Java](https://github.com/qa-automation-engineering/qa-testforge/actions/runs/48710582085) · [Приёмка PostgreSQL](https://github.com/qa-automation-engineering/qa-testforge/actions/runs/48710582177)

## Поддерживаемые сценарии

Генератор строит контрактные проверки по поддерживаемым правилам из описания API и проверенным тестовым данным. Ожидаемое поведение для бизнес-сценариев задаёт инженер. Скрипты Postman, загрузка внешних `$ref` и полное покрытие JSON Schema выходят за рамки поддерживаемых сценариев. [Подробности](docs/LIMITATIONS.md) · [Архитектура](docs/ARCHITECTURE.md).

Исходный код и тесты доступны в репозитории. [GitHub Actions](https://github.com/qa-automation-engineering/qa-testforge/actions) · [Участие в разработке](CONTRIBUTING.md).
