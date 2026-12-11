# QA TestForge

**Локальный генератор Java-автотестов API для QA Automation Engineer и SDET.**

[Скачать для Windows](https://github.com/qa-automation-engineering/qa-testforge/releases/latest) · [English](README.md) · [Ограничения](docs/LIMITATIONS.md) · [Лицензия Apache 2.0](LICENSE)

QA TestForge помогает создавать проверяемые автотесты API по OpenAPI и Postman. Программа отделяет готовые тесты от сценариев, для которых необходимо уточнить данные или ожидаемый результат.

**Выбор языков:** само приложение написано на Go: CLI, парсер, генератор и встроенный локальный веб-сервер поставляются в виде самостоятельного Windows-приложения. HTML/CSS/JavaScript используются для интерфейса. Java 21 — язык создаваемых автотестов на REST Assured, JUnit 5 или TestNG. Для генерации JVM не требуется; сборка и исполнение тестов требуют JDK и Maven.

## Возможности

- **Импорт:** OpenAPI 3.0/3.1 (JSON и поддерживаемая часть YAML), Postman Collection 2.1.
- **Анализ:** список операций, недостающие данные, происхождение ожидаемых ответов и причины блокировки.
- **Генерация:** Java 21, REST Assured, JUnit 5 или TestNG, готовая структура Maven-проекта.
- **Интеграция:** просмотр изменений и добавление тестов без перезаписи существующих файлов.
- **Бизнес-сценарии:** утверждённые цепочки HTTP-запросов с передачей ID, проверками и попытками очистки. Отдельно поддерживаются согласованные проверки PostgreSQL через JDBC.
- **Запуск и отчёты:** компиляция, выполнение на разрешённом тестовом стенде и сохранение результатов.

## Установка и запуск

1. Скачайте **QA-TestForge-Windows-0.2.2.zip** на [странице релизов](https://github.com/qa-automation-engineering/qa-testforge/releases/latest).
2. Распакуйте архив в новую папку.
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

Запускать тесты следует только на собственном или разрешённом стенде после проверки ожидаемых результатов. Изменяющие HTTP-операции и SQL-записи требуют отдельных подтверждений.

## Ограничения

Программа создаёт **основу контрактных автотестов**, а не определяет самостоятельно бизнес-правила. Она не исполняет скрипты Postman, не загружает внешние `$ref` и не поддерживает все конструкции OpenAPI/JSON Schema. [Подробности](docs/LIMITATIONS.md) · [Архитектура](docs/ARCHITECTURE.md).

Исходный код и тесты доступны в репозитории. [GitHub Actions](https://github.com/qa-automation-engineering/qa-testforge/actions) · [Участие в разработке](CONTRIBUTING.md).
