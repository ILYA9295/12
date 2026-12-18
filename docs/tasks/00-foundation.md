# Slice 0 — Foundation

**Статус среза:** IN PROGRESS  
**Связь:** DEV-01/02; ADR D-01/03/04/05/10/12  
**Роли:** Backend, iOS, DevOps, Security, QA  
**Следующий срез:** [`01-auth-account.md`](01-auth-account.md)

## Цель

Создать воспроизводимый технический контур: репозитории, CI, DEV/STAGING/PROD configuration, PostgreSQL/PostGIS, API/worker, iOS foundation, observability, backups и load-test harness.

## Предусловия

- Production code и существующие миграции/OpenAPI считаются не предоставленными до inventory.
- AWS и named providers являются кандидатами.
- Локальная разработка использует containers, synthetic data и deterministic test doubles.
- Секреты в репозиторий и клиент не добавляются.

## Pre-implementation artifacts

- [x] Scope note: включённые/исключённые компоненты, FR/NFR, R0 scope.
- [x] Data-model diff: infrastructure metadata, ownership, RC classes и migration policy.
- [x] OpenAPI skeleton: versioning, errors, request ID, auth placeholders без фиктивной бизнес-логики.
- [x] Transaction rules: durable jobs, outbox/inbox, lease, retry и idempotent consumer.
- [x] Acceptance trace matrix: smoke, worker crash, migration, restore и synthetic alerts.
- [x] ADR-001 принят как baseline; дополнительные решения оформлены отдельно.

### Scope note

**Связь:** DEV-01/02; FND-01–FND-10; NFR-001/003/007/009/010/014/015/017/018/019.

В R0 входят:

- модульный Go API и worker;
- нативный iOS-проект с iOS 17+;
- закрытая Admin-панель на React и TypeScript;
- версионированный REST/OpenAPI contract;
- PostgreSQL/PostGIS migrations;
- durable jobs, outbox и inbox;
- DEV/STAGING/PROD configuration;
- IaC candidate и проверки эксплуатации.

Из текущего среза исключены прикладные функции аккаунтов, профилей, matching и чата. Production-подключения требуют отдельные DEP evidence. FND-01 создаёт только структуру, ownership и toolchain manifests.

### Data-model diff и migration policy

Новых прикладных таблиц на старте нет. Логические сущности следующих задач:

| Entity | Владелец | Данные и retention | План |
|---|---|---|---|
| Migration ledger | Platform | Версия и время применения; без персональных данных | Создаёт migration tool в FND-04 |
| Durable job | Platform и модуль-источник | Идентификаторы, тип, состояние, lease и retry; RC определяет доменная задача | Схема и индексы появятся в FND-06 |
| Outbox event | Модуль-источник | Allowlisted event envelope и correlation IDs; RC источника | Записывается в доменной транзакции |
| Inbox receipt | Platform | Consumer, event ID и payload hash; без payload | Создаётся в FND-06 для dedup |

Job payload содержит только необходимые ссылки и параметры. Sensitive payload запрещён в общих job logs и analytics. Production retention зависит от DEC-013/DEP-04.

Миграции применяют модель expand → migrate → contract. Каждая миграция получает монотонную версию и отдельный SQL-файл. Новый backend сохраняет совместимость с предыдущей схемой. Destructive contract выполняется после подтверждённого обновления consumers.

### OpenAPI skeleton и contract-test plan

Контракт находится в `api/openapi/v1/openapi.yaml`.

- Base path: `/api/v1`.
- Формат: OpenAPI 3.1 и JSON.
- Версия контракта независима от версии backend release.
- Каждый ответ содержит `X-Request-ID` и `X-Server-Time`.
- Ошибка содержит только safe code, request ID и server timestamp.
- `SessionAuth` резервирует HTTP Bearer contract для AUTH.
- Health endpoints не создают прикладное состояние.
- Request body limits и safe logging проверит FND-05.

Contract tests проверят schema, response headers, safe errors и backward compatibility. Проверки появятся вместе с handlers в FND-05.

### Transaction, idempotency и retry rules

- Доменное изменение и outbox event фиксируются одной PostgreSQL-транзакцией.
- Worker получает задачи через `FOR UPDATE SKIP LOCKED`.
- Lease ограничивает владение задачей и позволяет повтор после worker crash.
- Доставка использует модель at-least-once.
- Consumer создаёт inbox receipt до подтверждения обработки.
- Уникальный `(consumer, event_id)` запрещает повторный бизнес-эффект.
- Retry использует прежний idempotency key и сохраняет attempt count.
- Out-of-order events не перезаписывают более новое состояние.
- Terminal failure сохраняет safe error и создаёт alert.
- Retry parameters и alerts получат версионированную конфигурацию в FND-06/FND-08.

### Acceptance trace matrix и test data

| Задача | Проверка | Тестовые данные и evidence |
|---|---|---|
| FND-01 | Structure check; Go tests/race/vet; toolchain check | Synthetic repository; вывод команд и версии |
| FND-02 | CI checks, scans, OIDC и manual approval | Pull request и redacted CI logs |
| FND-03 | Clean DEV startup; environment isolation | Synthetic config; container health output |
| FND-04 | Migration repeat, pool limits и restore drill | Synthetic DB; RPO/RTO report |
| FND-05 | Middleware contract и sensitive-log negative tests | DOB/email/message/token canaries |
| FND-06 | Crash, lease expiry, retry, dedup и terminal alert | Synthetic jobs; DB state и alert evidence |
| FND-07 | Keychain, offline commands, privacy shield и accessibility | Simulator/device matrix в FND-07 |
| FND-08 | Три failures вызывают critical alert за ≤15 минут | Synthetic checks из двух monitoring regions |
| FND-09 | Independent scaling и rollback | IaC validation и rollback runbook evidence |
| FND-10 | Beta/public/spike profiles и realtime scenario | Versioned synthetic dataset; p95/p99/error rate |

Все datasets содержат только synthetic data. Negative tests проверяют отсутствие sensitive payload в logs и analytics.

### ADR

ADR-001 принят как implementation baseline. Для FND-01 дополнительный ADR: **NOT REQUIRED**. Выбор cloud и providers остаётся открытым и не получает production-ready статус.

## Задачи

| Статус | ID | Задача и результат | Критерий приёмки | Зависимости |
|---|---|---|---|---|
| [x] | FND-01 | Создать repository structure для Go API/worker, iOS, Admin, OpenAPI, migrations и IaC. Зафиксировать toolchain versions и ownership пакетов | Структура соответствует ADR; отсутствуют универсальные `common/util`; toolchain воспроизводимо устанавливается | Slice artifacts |
| BLOCKED | FND-02 | Настроить protected branches, CI checks, dependency/container/IaC scanning, short-lived CI OIDC и manual production approval | CI запускает `go test ./...`, `go test -race ./...`, `go vet ./...`; production требует ручного approval; secrets отсутствуют в логах | FND-01 |
| [x] | FND-03 | Подготовить containers и DEV/STAGING/PROD configuration с отдельными secrets, DB, buckets и keys | DEV поднимается из чистого checkout; окружения имеют разные конфигурации и не разделяют credentials | FND-01 |
| [x] | FND-04 | Настроить PostgreSQL/PostGIS, миграции, connection pooling, managed encryption, daily backups и изолированное restore-окружение | Миграции повторно применяются штатно; pool ограничен; backup восстанавливается в изолированном окружении; RPO/RTO evidence создан | FND-03 |
| [x] | FND-05 | Реализовать HTTP middleware: request ID, safe errors, server timestamps, body limits и structured logging без sensitive payload | Ошибки имеют safe codes; request ID сквозной; DOB/message/tokens/email отсутствуют в тестовых логах | FND-01/04 |
| [x] | FND-06 | Реализовать durable jobs, outbox/inbox, leases, retry, terminal failure, scheduler и queue-lag alerts | При worker crash задача повторяется; retry не дублирует side effect; terminal failure создаёт alert; in-memory job не используется | FND-04/05 |
| BLOCKED | FND-07 | Создать iOS foundation: navigation, OpenAPI client, Keychain, protected cache, privacy shield, offline read-only и accessibility primitives | Ключи только в Keychain; offline запрещает команды; privacy shield скрывает sensitive screen; VoiceOver labels присутствуют | FND-01/05 |
| [ ] | FND-08 | Подключить candidate observability stack, crash reporting без sensitive breadcrumbs и четыре synthetic core checks | Три подряд failure создают critical alert не позднее 15 минут; breadcrumbs не содержат sensitive payload | FND-03/05; DEP-08 для production |
| [ ] | FND-09 | Подготовить IaC candidate для двух AZ, autoscaling signals и rollback runbook | API и worker имеют независимые конфигурации масштабирования; rollback проверен; AWS не считается подключённым без evidence | FND-02/03/04 |
| [ ] | FND-10 | Создать воспроизводимый load-test harness с dataset versioning, provider contract stubs и отдельным realtime-сценарием | Поддерживаются closed beta 5 read/2 write RPS и public 50/20 RPS, spike 1,5×; фиксируются p95/p99/error rate/release/dataset | FND-05/06 |

### FND-01 evidence

- **Дата:** 15.12.2026.
- **Commit/PR:** NOT AVAILABLE. Каталог `.git` не содержит Git metadata.
- **Environment:** Linux; Go 1.24.2; Node.js 18.19.1; npm 9.2.0.
- **Структура:** созданы Go API/worker, десять модулей ADR, iOS, Admin, OpenAPI, migrations и IaC paths.
- **Ownership:** зафиксирован в `README.md`.
- **Toolchain:** версии закреплены в `.tool-versions`, `go.mod`, `admin/package.json`, `ios` и `infra/terraform`.
- `./scripts/verify-foundation.sh` — PASS для структуры и Go/Node.js/npm; универсальные `common/util` отсутствуют.
- `make verify` — PASS; включает `go test ./...`, `go test -race ./...` и `go vet ./...`.
- `npm --prefix admin ci --ignore-scripts` — PASS; lockfile воспроизводим; уязвимости не найдены.
- OpenAPI YAML check — PASS; проверены base path, health operations и 18 local references.
- `./scripts/verify-foundation.sh --require-all` — EXPECTED FAIL; Terraform и Swift отсутствуют на host.
- **Ограничение:** установка Terraform и Xcode/Swift не проверялась. Полная host-проверка требует установленные pinned versions.

### FND-02 evidence

- **Дата:** 15.12.2026.
- **Статус:** BLOCKED для remote acceptance. Локальные конфигурации готовы.
- **Commit/PR:** NOT AVAILABLE. Каталог `.git` не содержит Git metadata.
- **CI:** `.github/workflows/ci.yml` запускает Go tests/race/vet, `govulncheck`, npm audit, dependency review и Trivy.
- **Security:** actions закреплены commit SHA; Trivy использует версию 0.77.0; Dependabot отслеживает Go, npm и actions.
- **Branch protection:** `.github/repository/ruleset-main.json` требует pull request, review и checks `go`, `admin`, `security`.
- **Production approval:** `.github/workflows/production-oidc.yml` использует `production` environment и AWS OIDC на 15 минут.
- **Configuration:** `scripts/configure-github.sh` задаёт read-only token default, ruleset и reviewer approval.
- `actionlint 1.7.7` — PASS для обоих workflows.
- `shellcheck 0.10.0` — PASS для обоих scripts.
- `make verify` — PASS; включает `go test ./...`, `go test -race ./...` и `go vet ./...`.
- `govulncheck 1.1.4` — PASS; уязвимости в вызываемом коде не найдены.
- `npm ci` и `npm audit --audit-level=high` — PASS; уязвимости не найдены.
- `Trivy 0.77.0 fs` — PASS; vulnerabilities/secrets/misconfigurations не обнаружены. Config files пока не обнаружены.
- GitHub configuration simulation — PASS; проверены reviewers payload и вызовы ruleset/environment.
- **Блокер:** GitHub repository, admin access, GitHub CLI, AWS OIDC role и production reviewer не предоставлены.
- **Владельцы разблокировки:** Tech Lead / DevOps / Release Owner.
- **Условие разблокировки:** применить `scripts/configure-github.sh`, получить зелёные remote CI checks и успешный `Production OIDC smoke`.
- **Remote evidence:** NOT AVAILABLE. DEP-07/08/09 остаются открытыми.
- **Решение 16.12.2026:** GitHub/GitLab publication и remote configuration отложены пользователем. Разработка продолжается локально.

### FND-03 evidence

- **Дата:** 16.12.2026.
- **Commit/PR:** NOT AVAILABLE. Каталог `.git` не содержит Git metadata.
- **Environment:** Linux; Docker 28.5.1; Go 1.26.12; PostgreSQL 17/PostGIS 3.5; LocalStack 4.9.2.
- **Containers:** добавлены API/worker Dockerfiles и `deploy/compose/dev.yaml`. Processes используют UID 10001 и dropped capabilities.
- **API:** health endpoints возвращают server time и request ID. Graceful shutdown подтверждён logs.
- **DEV:** чистый `./scripts/dev-up.sh` запустил PostgreSQL, LocalStack, API и worker. Health checks прошли.
- **Resources:** созданы `stardate-dev-profile`, `stardate-dev-evidence` и `alias/stardate/dev/data`. Init повторяется без дублей.
- **Isolation:** `scripts/verify-environments.sh` подтвердил отдельные DB, buckets, secret names и KMS aliases для DEV/STAGING/PROD.
- **Secrets:** `.env` создаётся локально с random credentials и исключён из Git/Docker context. Secret fields отсутствуют в environment examples.
- `make verify` — PASS; config/health unit tests, race detector и `go vet` прошли.
- `govulncheck 1.11.0` — PASS; vulnerabilities не найдены.
- `actionlint 1.7.7` и `shellcheck 0.10.0` — PASS.
- `Trivy 0.77.0 fs` — PASS; HIGH/CRITICAL findings отсутствуют.
- `Trivy 0.77.0 image` для API/worker — PASS; OS и Go binary имеют ноль HIGH/CRITICAL findings.
- **CI:** добавлен required `containers` job для Compose validation, image builds и image scans.
- **Ограничение:** STAGING/PROD deployment не выполнялся. LocalStack подтверждает только DEV test-double контур; DEP-07/08/09 открыты.
- **Cleanup:** synthetic containers, volumes и локальный `.env` удалены после проверок.

### FND-04 evidence

- **Дата:** 16.12.2026.
- **Commit/PR:** NOT AVAILABLE. Каталог `.git` не содержит Git metadata.
- **Database:** PostgreSQL 17/PostGIS 3.5; `pgx/v5 5.13.0`.
- **Pool:** DEV max/min = 4/1; STAGING = 10/2; PROD = 20/5. Lifetime и idle timeout ограничены конфигурацией.
- **Migrations:** `000001_enable_postgis.sql`, embedded FS, advisory lock, transaction и SHA-256 ledger.
- `scripts/test-database.sh` — PASS; первый запуск применил migration, повтор применил ноль, ledger содержит одну запись.
- Modified checksum negative test — PASS; изменённая applied migration отклонена.
- **Readiness:** при PostgreSQL outage `/health/ready` вернул 503, `/health/live` вернул 200; readiness восстановился после запуска DB.
- **Backup:** scheduler запускает encrypted `pg_dump` при старте и каждые 24 часа; retention = 35 дней.
- **Encryption:** DEV использует AES-256-CBC с PBKDF2 и отдельный local test key. Key и backup permissions = 0600.
- Backup service использует UID/GID host user; управление files не требует elevated privileges.
- **Restore:** отдельный `stardate-restore` Compose project; synthetic marker, PostGIS и migration ledger проверены после restore.
- Финальный `scripts/dev-restore-drill.sh` — PASS; **RPO = 0 секунд**, **RTO = 9 секунд** при порогах 86400/14400.
- `make verify` — PASS; unit tests, race detector и `go vet` прошли.
- `govulncheck 1.11.0` — PASS; vulnerabilities не найдены.
- `actionlint 1.7.7` и `shellcheck 0.10.0` — PASS.
- `Trivy 0.77.0` — PASS для filesystem и API/worker/migrate images; HIGH/CRITICAL findings отсутствуют.
- **CI:** containers job запускает integration tests и restore drill после image scans.
- **Ограничение:** managed production encryption и managed backup storage не развёрнуты; DEP-08/09 открыты. DEV key подтверждает только test-double контур.
- **Cleanup:** synthetic backups, credentials, containers, volumes и test caches удалены.

### FND-05 evidence

- **Дата:** 16.12.2026.
- **Commit/PR:** NOT AVAILABLE. Разработка выполняется локально.
- **Middleware:** `internal/platform/httpapi` содержит Headers, Logging, Recovery и BodyLimit.
- **Request ID:** входной ID валидируется или заменяется generated ID. Один ID сохраняется в context, response и logs.
- **Server time:** каждый JSON response и headers содержат UTC timestamp.
- **Errors:** safe error codes не содержат dependency errors, payload или panic value. OpenAPI включает 413 contract.
- **Body limit:** default 1 MiB; ранний `Content-Length` reject и streaming `MaxBytesReader` проверены.
- **Logging:** записываются method, route pattern, status, duration и request ID. Raw path, query, body и headers не записываются.
- **Negative tests:** body limit, panic recovery, safe 404/500 и JSON marshal fallback прошли.
- **Sensitive canaries:** DOB, email, token и message отсутствуют в unit-test logs и фактических API logs.
- **E2E:** health request сохранил `fnd05-smoke`; unknown route вернул safe 404; oversized request вернул safe 413.
- `make verify` — PASS; unit tests, race detector и `go vet` прошли.
- `govulncheck 1.11.0` — PASS; vulnerabilities не найдены.
- `Trivy 0.77.0` filesystem и API image — PASS; HIGH/CRITICAL findings отсутствуют.
- OpenAPI YAML, 413 responses и 23 local references — PASS.
- **Cleanup:** synthetic containers, volumes, backups и credentials удалены.

### FND-06 evidence

- **Дата:** 16.12.2026.
- **Commit/PR:** NOT AVAILABLE. Разработка выполняется локально.
- **Schema:** migration `000002_durable_jobs.sql` создаёт jobs, outbox_events, inbox_receipts и operational_alerts.
- **Atomicity:** `EnqueueTx` сохраняет job и outbox в одной транзакции. Duplicate outbox rollback не оставляет job.
- **Claim:** worker использует `FOR UPDATE SKIP LOCKED`, lease owner и lease expiry.
- **Processing:** handler effect, inbox receipt, outbox state и job state фиксируются одной транзакцией.
- **Retry:** exponential backoff; retry integration test завершился SUCCEEDED на attempt 2 с одним effect.
- **Concurrency:** два workers обработали один job с одним handler call, effect и inbox receipt.
- **Crash recovery:** expired lease вернул crashed job в PENDING; recovery worker завершил его с одним effect.
- **Dedup:** два jobs с одним dedup key создали один handler effect и один inbox receipt.
- **Terminal failure:** FAILED job и outbox, safe error code и CRITICAL durable alert созданы без sensitive error text.
- **Unknown handler:** regression test подтвердил немедленный terminal failure и alert.
- **Scheduler:** queue-lag alert создан один раз при повторном maintenance; duplicate alert отсутствует.
- **Worker loop:** фактический `cmd/worker` обработал synthetic unknown job и создал durable alert без processing errors.
- `scripts/test-database.sh` — PASS для PostgreSQL migrations, retry, concurrency, crash, dedup, atomicity и alerts.
- Restore после migration 000002 — PASS; **RPO = 0 секунд**, **RTO = 10 секунд**.
- `make verify` — PASS; unit tests, race detector и `go vet` прошли.
- `govulncheck 1.11.0` — PASS; vulnerabilities не найдены.
- `Trivy 0.77.0` filesystem и worker image — PASS; HIGH/CRITICAL findings отсутствуют.
- **Ограничение:** external alert delivery относится к FND-08. FND-06 создаёт durable operational alerts в PostgreSQL.
- **Cleanup:** synthetic jobs, alerts, backups, credentials, containers и volumes удалены.

### FND-07 evidence

- **Дата:** 16.12.2026.
- **Статус:** BLOCKED для iOS simulator acceptance. Локальная реализация и Linux checks завершены.
- **Navigation:** SwiftUI `TabView` и `NavigationStack` для Discovery, Matches и Settings.
- **OpenAPI client:** actor-based client, request IDs, body limit, HealthResponse и safe server errors.
- **Keychain:** generic passwords используют `WhenUnlockedThisDeviceOnly`; synchronization отключена.
- **Protected cache:** atomic writes, `NSFileProtectionComplete` и excluded-from-backup resources.
- **Offline:** NWPathMonitor, read-only banner и disabled offline commands.
- **Privacy shield:** inactive/background overlay скрывает app content.
- **Accessibility:** VoiceOver labels/hints, 44 pt touch target, Dynamic Type и Reduce Motion policy.
- **Project:** `ios/project.yml` описывает app, unit-test и UI-test targets для iOS 17; XcodeGen 2.43.0 закреплён.
- `docker run ... swift:6.0.3 swift test` — PASS; 6 tests, 0 failures для OpenAPI client и policy primitives.
- `swiftc -frontend -parse` — PASS для app, iOS frameworks и test sources.
- XcodeGen YAML validation — PASS; targets, scheme и iOS 17 contract проверены.
- `shellcheck` для `scripts/ios-generate.sh` — PASS.
- **Блокер:** host Linux не предоставляет Xcode и iOS Simulator.
- **Владельцы разблокировки:** iOS / QA.
- **Условие разблокировки:** на macOS выполнить `scripts/ios-generate.sh` и `xcodebuild test`; затем проверить Keychain, file protection, privacy shield, Dynamic Type, VoiceOver и Reduce Motion.
- **Не выполнялось:** Xcode project generation, app typecheck, simulator unit/UI tests и device accessibility matrix.
- **Cleanup:** SwiftPM `.build` удалён.

## Gate среза

- [ ] Чистый DEV запускает PostgreSQL, API, worker и iOS contract test environment.
- [ ] Миграции, unit/integration tests и CI проходят.
- [x] Worker crash/retry не создаёт потерю или дубль бизнес-эффекта.
- [ ] Synthetic alert и restore drill фактически пройдены.
- [ ] Логи и CI output не содержат секреты и sensitive payload.
- [ ] Infrastructure candidate не помечен production-ready без DEP-07/08/09 evidence.

**Evidence среза:** TBD  
**Дата завершения:** TBD  
**Разрешённый следующий шаг:** AUTH-01.
