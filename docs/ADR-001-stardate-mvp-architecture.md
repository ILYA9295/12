# ADR-001 — Базовая архитектура StarDate MVP

## 1. Название и статус

**Решение:** модульная клиент-серверная архитектура на Go и PostgreSQL с durable jobs, раздельными контурами operational data, media, evidence и analytics.

**Статус:** принято как implementation baseline для вертикальных срезов. Это не статус production readiness.

**Владельцы:** Tech Lead / Architect; Security/Privacy — защита данных; Product Owner — release scope.

**Дата:** 15.12.2026.

**Основание:** `docs/StarDate — пакет требований iOS MVP.md`, версия 1.7, раздел 38.

## 2. Контекст

StarDate обрабатывает дату, время и место рождения, сексуальную ориентацию, точную геолокацию, фотографии, личные сообщения, жалобы и платёжные идентификаторы.

Критические инварианты:

- один match и один чат на пару;
- отсутствие дублей сообщений, жалоб, показов и финансовых операций;
- актуальная двусторонняя проверка фильтров перед match;
- backend как источник истины для entitlement, лимитов и санкций;
- минимальный доступ сотрудников к персональным данным;
- удаление данных во всех активных системах и применение deletion ledger после восстановления backup.

**Допущения:**

- managed cloud и внешние data processors будут доступны юридически и финансово;
- необходимые специалисты будут привлечены до соответствующих gates;
- AWS и `us-west-2` остаются кандидатами;
- production astrology engine будет утверждён отдельно через DEC-014/DEP-01.

## 3. Требования и критерии выбора

| Параметр | Значение | Источник |
|---|---|---|
| Beta capacity | 300–500 приглашённых, ≥200 activated, 50 concurrent | Разделы 34.1, 38.6 |
| Public design target | 10 000 профилей, 500 concurrent | Раздел 34.1 |
| Основная нагрузка | `50 read + 20 write = 70 RPS` | Раздел 34.1 |
| Spike | `1,5 × 70 = 105 RPS` в течение 10 минут | Раздел 34.1 |
| Latency | P95: профиль/история ≤1 с; Like/Send ≤2 с; Discovery ≤3 с | NFR-004/005 |
| Availability | ≥99,9% за календарный месяц | NFR-003 |
| Восстановление | RPO ≤24 часа; RTO ≤4 часа | NFR-014 |
| Защита данных | TLS 1.2+, managed encryption, Keychain, Data Protection, RBAC/MFA | NFR-009–016 |
| Retention | Active data ≤30 дней на удаление; backups ≤35 дней; analytics 13 месяцев, если Legal не сократит | Разделы 33, 38.7 |
| Ресурсы | Один основатель; выделенные специалисты не подтверждены | Раздел 38.4 |
| Бюджет | До 3 000 USD/месяц — planning assumption | Раздел 38.4 |
| Delivery | Vertical slices с обязательными pre-implementation artifacts | Раздел 38.2 |

Источник NFR: `docs/StarDate — пакет требований iOS MVP.md:2313`.

## 4. Принятые архитектурные решения

### D-01. Модульный монолит на Go

Модули:

- Identity & Access;
- Profile & Preferences;
- Discovery & Matching;
- Chat;
- Astrology;
- Billing;
- Safety & Support;
- Privacy & Retention;
- Analytics;
- Platform.

Доменные правила находятся в прикладных пакетах. HTTP, WebSocket, PostgreSQL и provider adapters не содержат бизнес-решений.

**Обоснование:** транзакции match/chat/discovery/subscription требуют согласованности. На 70 RPS и 105 RPS spike распределённая система увеличила бы стоимость отказов и эксплуатацию без подтверждённой выгоды.

**Цена решения:** общий backend release и необходимость контролировать границы пакетов.

### D-02. Нативный iOS-клиент и отдельная закрытая Admin-панель

- iOS: SwiftUI, iOS 17+, StoreKit 2, Keychain, SQLite cache с Data Protection Complete.
- Admin: React + TypeScript, OIDC/SAML SSO, MFA.
- Версионированный REST client общий для будущих клиентов.

**Обоснование:** соответствует единственной мобильной платформе MVP и требованиям Apple. Backend API не зависит от SwiftUI.

### D-03. PostgreSQL/PostGIS — единый transactional core

PostgreSQL хранит:

- accounts/sessions;
- profiles/preferences;
- restricted birth data;
- discovery ledger;
- likes/matches/messages;
- subscription ledger;
- safety cases/sanctions;
- durable jobs/outbox/inbox;
- deletion ledger.

PostGIS используется для предварительного географического отбора. Окончательные взаимные проверки выполняет общий Go eligibility engine.

[`ST_DWithin`](https://postgis.net/docs/ST_DWithin.html) поддерживает географические проверки в метрах и индексный предфильтр.

**Обоснование:** ACID, уникальные ограничения и блокировки строк закрывают центральные инварианты без распределённых транзакций.

### D-04. REST/OpenAPI для команд и WebSocket для realtime

- Like, Skip, Send, Purchase, Restore, Report, Block и Delete выполняются через REST.
- WebSocket используется для получения сообщений и изменений состояний.
- История восстанавливается cursor pagination по server sequence.
- PostgreSQL `LISTEN/NOTIFY` — только сигнал проверить новые записи.
- После reconnect клиент синхронизируется по последнему server sequence.
- APNs — резервный канал с generic payload.

[`NOTIFY`](https://www.postgresql.org/docs/current/sql-notify.html) доставляется после commit, поэтому подходит как realtime wakeup. Пропущенное уведомление восстанавливается синхронизацией из БД.

**Новый контракт:** WebSocket flow — предложение до утверждения chat slice artifacts.

### D-05. Durable jobs и transactional outbox в PostgreSQL

Доменная транзакция записывает изменение и outbox/task атомарно.

Worker:

- получает задачи через `FOR UPDATE SKIP LOCKED`;
- использует lease и retry;
- обеспечивает идемпотентный consumer;
- переводит исчерпавшие попытки задачи в terminal failure;
- публикует queue lag и failure alerts.

Механизм блокировок: [PostgreSQL SELECT](https://www.postgresql.org/docs/current/sql-select.html#SQL-FOR-UPDATE-SHARE).

Доставка задач — **at-least-once**. Бизнес-эффект выполняется один раз благодаря уникальным ограничениям и dedup.

**Обоснование:** модерация, APNs, email, retention, Apple reconciliation и астрология требуют сохраняемых повторов. In-memory tasks для них недопустимы.

### D-06. Provider-neutral adapters и test doubles

Контракты:

- `PlaceSearch`;
- `TimeZoneResolver`;
- `PhotoModeration`;
- `TextModeration`;
- `MessageRisk`;
- `UrlReputation`;
- astrology calculation;
- email/push;
- analytics/crash reporting.

Открытый DEP позволяет реализовать adapter и deterministic fake для DEV/STAGING. Это подтверждает только контрактный контур и не создаёт production readiness.

**Обоснование:** снижается vendor lock-in без постановки цели быстрого multi-cloud переезда.

### D-07. Раздельное хранение profile media и safety evidence

- Приватные S3-compatible buckets/containers.
- Signed URLs с коротким сроком действия и проверкой доступа к каждому объекту.
- Оригиналы не выдаются другим пользователям.
- CDN используется только для разрешённых производных.
- Evidence находится в отдельном restricted контуре и не проходит через общий CDN.
- EXIF/GPS удаляются до модерации и публикации.

**Обоснование:** ограничивается утечка личных фотографий и материалов расследований.

### D-08. Прямая серверная интеграция с Apple

- StoreKit 2 на клиенте.
- Проверка JWS и environment на backend.
- App Store Server API для статуса и reconciliation.
- App Store Server Notifications V2 для обновлений.
- Provider event inbox с dedup и effective-time ordering.
- Не более одной `ACTIVE_ACCOUNT` связи для original transaction.
- Family Sharing off согласно DEC-016.

[App Store Server API](https://developer.apple.com/documentation/appstoreserverapi) предоставляет подписанные сведения о покупках и актуальные статусы. [Notifications V2](https://developer.apple.com/documentation/appstoreservernotifications/app-store-server-notifications-v2) поддерживает повторную доставку после ошибки.

**Обоснование:** одна подписка и сложные account-link/deletion правила проще контролировать в собственном ledger.

### D-09. Изолированный astrology calculation adapter/worker

`pyswisseph` принят только как reference/prototype candidate.

Production-контур должен реализовать:

- continuous interval root/extrema search;
- версии engine/ephemeris/timezone/calculation/content;
- скрытие `BOUNDARY_UNCERTAIN`;
- pair cache с consent/feature/birth-data состояниями;
- ограничение данных, передаваемых расчётчику.

**Обоснование:** вычисления имеют специализированный runtime и самостоятельную нагрузку. Их изоляция позволяет масштабировать расчёты без блокировки API.

**Ограничение:** production engine не выбран. Adapter/prototype не закрывает DEC-014/DEP-01.

### D-10. Управляемый контейнерный runtime в двух зонах доступности

- Минимум два stateless API-экземпляра.
- Независимые worker-экземпляры с job lease.
- Managed PostgreSQL с резервированием.
- Connection pooler и лимиты соединений для API, workers и realtime.
- Autoscaling по CPU, memory, P95, WebSocket connections и queue lag.
- AWS/`us-west-2` — candidate, окончательный выбор после проверки владельца, оплаты и data terms.

**Обоснование:** отказ одного экземпляра не должен останавливать core API. Точный сайзинг определяется нагрузочными тестами.

### D-11. Разделение operational и analytics контуров

- Operational IDs не выгружаются в общий analytics warehouse.
- Используются отдельные pseudonymous subject/correlation IDs.
- Analytics ingestion применяет allowlist и версионированные схемы.
- Неизвестные поля отклоняют весь payload без сохранения rejected body.
- Liquidity считается в operational-контуре.
- Наружу передаются только агрегаты с suppression `<20` и differencing checks.

**Обоснование:** снижается риск утечки DOB, ориентации, координат, сообщений и transaction IDs.

### D-12. Три окружения и backward-compatible delivery

- DEV — synthetic data и test doubles.
- STAGING — production-like providers, отдельные DB/buckets/keys, App Store sandbox.
- PROD — реальные данные, отдельные секреты, restricted access и audited deploy.
- Миграции по модели expand → migrate → contract.
- Backend rollback не требует немедленного отката iOS.
- Production deploy — manual approval после automated checks.

## 5. Транзакции и контракты данных

| Операция | Принятое правило |
|---|---|
| Match | В одной транзакции повторно проверяются обе стороны, ACTIVE Likes и safety. Канонический unordered pair и unique active match/thread исключают дубли |
| Send | Уникальный idempotency key в рамках sender/match. Per-match sequence назначается под сериализацией конкретного match |
| Discovery | Сериализация на аккаунте; уникальность `(viewer, candidate, local_date_LA)`; request ID возвращает прежнюю batch |
| Subscription | Provider event ID дедуплицируется; старое effective state не перезаписывает новое |
| Moderation | Report/Sanction/Appeal transitions и `REPORTED_PAIR` recalculation выполняются в одной транзакции |
| Outbox | Создаётся в той же транзакции, что и доменное изменение |
| Deletion | Сначала hide/revoke/deny, затем per-provider tasks; restore применяет deletion ledger до открытия трафика |
| API | Версионированный OpenAPI, safe error codes, server timestamps, cursor pagination, explicit idempotency keys |

## 6. Масштабирование

### Нагрузка и данные

Верхняя граница полного liquidity-перебора:

`10 000 × 9 999 / 2 = 49 995 000 неупорядоченных пар`.

Поэтому:

- географический и preference предфильтр выполняется до полной проверки;
- liquidity job разбивается на батчи с checkpoint/resume;
- тот же versioned eligibility engine используется API и batch worker;
- analytics не выполняет тяжёлые произвольные запросы к production DB.

### Горизонтальное масштабирование

- API масштабируется добавлением stateless-экземпляров.
- Workers масштабируются независимо по типу задачи.
- Астрологические расчёты имеют отдельный concurrency limit.
- Realtime-экземпляры рассылают события только локальным WebSocket-подключениям; восстановление идёт через БД.
- Approved media раздаётся через CDN.

### Условия следующего этапа масштабирования

Новый ADR требуется при подтверждённом:

- sustained saturation PostgreSQL после оптимизации планов и индексов;
- постоянном queue lag или lock contention;
- превышении realtime connection capacity;
- появлении независимых команд и требований к отдельным релизам модулей.

Тогда рассматриваются read replicas, партиционирование ledger/jobs, отдельный брокер и выделение сервисов. Эти решения не входят в стартовый контур.

## 7. Безопасность персональных данных

### Шифрование и секреты

- TLS 1.2+ для всех сетевых вызовов.
- Managed encryption для DB, buckets и backups.
- Managed secret storage и короткоживущие CI credentials/OIDC.
- Envelope encryption через managed KMS для restricted текстовых полей, auth/APNs secrets и других данных, для которых не требуется индексный поиск.
- Точные координаты для PostGIS остаются в restricted schema с service-role access и managed at-rest encryption.
- Refresh credentials и magic-link secrets хранятся как проверяемые хэши; raw values не логируются.
- iOS credentials — только Keychain device-only.

### Авторизация

- RBAC + object/case-level ABAC на каждом backend request.
- Отдельные временные permissions для DOB, orientation, message evidence и subscription identifiers.
- Case ID, назначение и reason обязательны для sensitive reveal.
- Свежая MFA/SSO не старше 5 минут для критических операций.
- Temporary sensitive grants ≤8 часов.
- Маскирование выполняется в server response.
- Audit содержит actor/action/case/reason/timestamps и state codes, но не sensitive old/new values.

Требования Admin: `docs/StarDate — пакет требований iOS MVP.md:2257`.

### Минимизация данных

- Geocoder получает место поиска без DOB/time.
- Moderation получает только необходимый контент после удаления metadata.
- APNs payload не содержит текст сообщения по умолчанию.
- Crash breadcrumbs не содержат DOB, сообщения, tokens и payment IDs.
- Rejected analytics payload не сохраняется.
- Все фактические processors вносятся в DEP-09 register с retention/deletion/export контрактами.

### Жизненный цикл данных

- Immediate hide/revoke при удалении.
- Object-level deletion tasks для originals, derivatives, provider copies и metadata.
- Legal hold ограничивается перечисленными объектами.
- Backup restore сначала применяет deletion ledger.
- Сроки RC-01–RC-12 конфигурируются и версионируются; production запуск зависит от DEC-013/DEP-04.

## 8. Отказы и восстановление

| Отказ | Поведение |
|---|---|
| Moderation provider | Обязательный контент остаётся `PENDING`; публикация запрещена |
| Astrology provider/engine | `Unavailable`; astrology score=0 с `ASTRO_UNAVAILABLE`; фиктивный контент отсутствует |
| Apple | Premium ограничен проверенным snapshot; Free chat продолжается |
| Analytics/provider | Outbox сохраняет задачу; retry не влияет на core flow |
| Worker crash | Lease истекает; другой worker повторяет задачу идемпотентно |
| WebSocket/NOTIFY gap | Клиент догоняет историю по server sequence |
| DB transaction failure | Клиент не получает ложный успех; безопасный retry с прежним key |
| Backup restore | Миграции и deletion ledger выполняются до smoke и открытия трафика |

## 9. Альтернативы

| Вариант | Преимущества | Ограничения | Итог |
|---|---|---|---|
| **Модульный монолит + PostgreSQL jobs** | Строгие транзакции, меньше инфраструктуры, единый eligibility engine | Общий backend release; PostgreSQL требует наблюдения | **Принят** |
| Микросервисы + брокер | Независимые релизы и масштабирование | Распределённые транзакции, больше отказов и стоимость эксплуатации | Отклонён для текущего MVP |
| BaaS + managed chat/billing | Быстрый старт отдельных функций | Собственные discovery/safety/deletion правила остаются сложными; больше processors и vendor lock-in | Отклонён для transactional core |
| In-memory jobs и polling | Минимум начального кода | Потеря задач при restart, слабый retry, дополнительная нагрузка | Отклонён |

## 10. Последствия

**Положительные:**

- строгая согласованность ключевых операций;
- управляемая инфраструктура для одного основателя;
- независимое масштабирование API, jobs и astrology;
- ограниченная поверхность доступа к персональным данным;
- переносимость через PostgreSQL, containers, OpenAPI, S3-compatible API и OIDC.

**Отрицательные:**

- общая PostgreSQL является критическим ресурсом;
- DB-backed jobs требуют контроля locks и queue lag;
- `LISTEN/NOTIFY` не является durable transport и требует resync;
- прямая Apple-интеграция увеличивает объём backend-работы;
- astrology worker добавляет второй runtime, если выбран `pyswisseph`;
- KMS и key rotation требуют эксплуатационной дисциплины;
- соответствие бюджету 3 000 USD/месяц нужно подтвердить тарифами и фактическим использованием.

## 11. Проверка решения

После появления кода обязательны:

- `go test ./...`, `go test -race ./...`, `go vet ./...`;
- unit/state-machine и PostgreSQL integration tests;
- concurrency tests для Match, Send, ACK, Report и subscription events;
- OpenAPI backward-compatibility checks;
- RBAC/ABAC negative tests и object-level access tests;
- payload/log/crash-breadcrumb audit;
- signed URL и evidence isolation tests;
- нагрузка 70 RPS и spike 105 RPS с публикацией p95/p99/error rate;
- отдельный WebSocket reconnect/soak test;
- restore drill: RPO ≤24 часа, RTO ≤4 часа;
- reviewer-like E2E и sandbox subscription matrix.

Public launch review дополнительно использует пороги раздела 38.8: ≥200 activated, Activation ≥60%, Match coverage ≥20%, Quality dialog ≥25%, D7 ≥20%, crash-free ≥99,5%.

## 12. Открытые вопросы и gates

| Вопрос | Блокирует |
|---|---|
| DEC-009: реальное 24/7/on-call critical coverage | External TestFlight и public launch |
| DEC-013/DEP-04: Legal/Privacy и RC-01–RC-12 | Production retention и public launch |
| DEC-014/DEP-01: astrology engine/spec/content | Production astrology acceptance |
| DEP-02/03/05–09 | Соответствующие production-интеграции и external TestFlight |
| DEP-10A | Organic public launch |
| DEP-11 | Production IAP и продажи |
| DEP-10B/DEP-12 | Paid acquisition |
| Cloud/provider ownership и стоимость | Production deployment |
| Независимый QA или отдельное PO/Release risk acceptance | App Store submission |

# Декомпозиция задач для разработчиков

Все задачи имеют статус **NOT ESTIMATED / NOT STARTED**. Роли функциональные. Последовательность рассчитана на вертикальные срезы и не является обещанием сроков.

Перед каждым срезом обязательны: scope note, data-model diff, OpenAPI diff, transaction/idempotency rules, acceptance trace matrix и ADR/`NOT REQUIRED` по разделу 38.2.

## Slice 0 — Foundation

**Связь:** DEV-01/02.  
**Роли:** Backend, iOS, DevOps, Security, QA.

| ID | Задача и результат |
|---|---|
| FND-01 | Создать repository structure для Go, iOS, Admin, OpenAPI, migrations и IaC. Зафиксировать версии toolchain и ownership пакетов |
| FND-02 | Настроить protected branches, CI checks, dependency/container/IaC scanning, short-lived CI OIDC и manual production approval |
| FND-03 | Подготовить containers и DEV/STAGING/PROD configuration с отдельными secrets, DB, buckets и keys |
| FND-04 | Настроить PostgreSQL/PostGIS, миграции, connection pooling, managed encryption, daily backups и изолированное restore-окружение |
| FND-05 | Реализовать HTTP middleware: request ID, safe errors, server timestamps, body limits, structured logging без sensitive payload |
| FND-06 | Реализовать durable jobs, outbox/inbox, leases, retry, terminal failure, scheduler и queue-lag alerts |
| FND-07 | Создать iOS foundation: navigation, OpenAPI client, Keychain, protected cache, privacy shield, offline read-only, accessibility primitives |
| FND-08 | Подключить candidate observability stack, crash reporting без sensitive breadcrumbs и четыре synthetic core checks |
| FND-09 | Подготовить IaC candidate для двух AZ, autoscaling signals и rollback runbook |
| FND-10 | Создать воспроизводимый load-test harness с dataset versioning, provider contract stubs и отдельным realtime-сценарием |

**Gate:** smoke API/iOS, worker crash/retry, synthetic alert и restore drill проходят; секреты и sensitive payload отсутствуют в репозитории и логах.

## Slice 1 — Auth/account

**Связь:** DEV-03.  
**Зависимости:** FND; DEP-04–07 для production-интеграций.

| ID | Задача и результат |
|---|---|
| AUTH-01 | Реализовать account/auth identifier модель с уникальными активными Apple subject и verified email. Автоматический merge запрещён |
| AUTH-02 | Реализовать Sign in with Apple с серверной проверкой identity payload, audience, issuer, signature и expiry |
| AUTH-03 | Реализовать magic-link challenges: hashed secret, TTL 15 минут, одноразовость, resend 60 секунд, rate limits и universal-link fallback |
| AUTH-04 | Реализовать sessions, refresh rotation, reuse revocation, Logout current/all и проверку аккаунтных ограничений при refresh |
| AUTH-05 | Реализовать age gate 18+ по LA, включая день 18-летия и правило 29 февраля |
| AUTH-06 | Реализовать legal/consent registry, версии документов и document-specific enforcement. Delete/Support доступны всегда |
| AUTH-07 | Реализовать iOS Auth/Email sent/Age gate/Underage и безопасные error states без раскрытия существования аккаунта |
| AUTH-08 | Реализовать `AUTH_IDENTIFIER_CONFLICT`, привязку/отвязку методов и Support ownership flow без auto-merge |

**Gate:** AC-AUTH и conflict/reuse/logout tests пройдены; повторный вход не создаёт дубль аккаунта.

## Slice 2 — Profile, birth data, location и photos

**Связь:** DEV-04–07.  
**Зависимости:** AUTH; DEP-02/03/04/09 для production.

| ID | Задача и результат |
|---|---|
| PRF-01 | Реализовать profile/preferences модели, server validation, inclusive matching tags, intentions и UNKNOWN lifestyle semantics |
| PRF-02 | Реализовать Astrology-forward completion: DOB, geocoded birth place и consent обязательны; birth time optional; Skip отсутствует |
| PRF-03 | Реализовать `PlaceSearch` и `TimeZoneResolver` adapters, global places с 1900, IANA/tzdata, DST gap/ambiguity и provider test doubles |
| PRF-04 | Реализовать discovery city/current location, approximate/denied/manual flows, staleness и server `distance_display_type` |
| PRF-05 | Реализовать signed upload в приватное storage, раздельные profile/evidence buckets, object metadata и orphan detection |
| PRF-06 | Реализовать media worker: magic bytes, decode, MIME, HEIC policy, EXIF/GPS stripping и derivatives |
| PRF-07 | Реализовать photo moderation lifecycle, replacement, repeat review, removal, Appeal и Approved count recalculation |
| PRF-08 | Реализовать iOS onboarding/edit/drafts/permissions/photo UI со всеми loading/error/offline states |
| PRF-09 | Настроить lifecycle deletion для removed/superseded/orphan/incomplete uploads и provider copies |

**Gate:** AC-PROF/PREF/location/photo пройдены; геокодер не получает DOB/time; metadata отсутствует в derivatives и provider payload.

## Slice 3 — Astrology

**Связь:** DEV-08/09.  
**Зависимости:** PRF; DEC-014/DEP-01 для production acceptance.

| ID | Задача и результат |
|---|---|
| AST-01 | Подготовить methodology/spec package: zodiac, houses, aspects/orbs, ranking weights, tolerances, licenses и expected values |
| AST-02 | Реализовать versioned calculation adapter и worker contract с engine/ephemeris/timezone/calculation/content versions |
| AST-03 | Реализовать continuous full-day root/extrema search, adaptive refinement, multiple roots и `BOUNDARY_UNCERTAIN` |
| AST-04 | Добавить ASTRO-CT и boundary tests: ±1 с/±1 мс, retrograde, two roots, UT rollover и DST |
| AST-05 | Реализовать Basic/Full natal results и approved content registry с limitation/applicability rules |
| AST-06 | Реализовать Short/Extended synastry, двустороннюю pair eligibility, viewer entitlement и versioned pair cache |
| AST-07 | Реализовать disable/revoke/delete/re-enable, mixed-pair privacy и остановку requested Discovery после revoke/delete |
| AST-08 | Реализовать iOS Basic/Full/Limited/Unavailable UI и release-aware paywall без R1.1-обещаний |
| AST-09 | Провести независимую astrology/technical приёмку и зафиксировать DEC-014/DEP-01 evidence |

**Gate:** production engine воспроизводит утверждённые expected values и boundary tests. Technical noon не используется как production-доказательство.

## Slice 4 — Discovery и Match

**Связь:** DEV-10–13.  
**Зависимости:** PRF; AST для astrology ranking.

| ID | Задача и результат |
|---|---|
| DSC-01 | Реализовать чистый versioned eligibility engine для взаимных age/distance/gender/intentions/lifestyle/safety проверок |
| DSC-02 | Реализовать PostGIS candidate prefilter, deterministic base/astrology score, tie-break и reason log |
| DSC-03 | Реализовать Discovery ledger: RESERVED/ACKNOWLEDGED/ACTIONED/EXPIRED, TTL, outstanding, request IDs и daily unique ACK |
| DSC-04 | Реализовать LA reset, rolling 720h repeat, независимый Like TTL, upgrade/downgrade и multi-device recovery |
| DSC-05 | Реализовать атомарный Like back/Match с повторным `MatchEligibilitySnapshot` и unique pair/thread |
| DSC-06 | Реализовать Incoming: Free `1–99/99+`, скрытые identities/photos, Premium reveal и актуальную eligibility проверку |
| DSC-07 | Реализовать iOS cards, visibility ACK ≥50% за 1 секунду, limits, empty/offline states и Like/Skip recovery |
| DSC-08 | Оптимизировать индексы и планы запросов на public dataset; провести concurrency и p95 Discovery tests |

**Gate:** пара не может получить дубли match/thread; повторные ACK не расходуют лимит; astrology не меняет eligibility.

## Slice 5 — Chat, Safety, Support и Admin

**Связь:** DEV-14–16, DEV-19–21.  
**Зависимости:** DSC; DEP-03/05/07–09; DEC-009 для external TestFlight.

| ID | Задача и результат |
|---|---|
| CHT-01 | Реализовать Send с Unicode NFC, 2 000 grapheme clusters, whitespace reject и идемпотентным Retry |
| CHT-02 | Реализовать per-match sequence, cursor pagination, SENT/DELIVERED/READ и настройки read receipts обеих сторон |
| CHT-03 | Реализовать WebSocket delivery, LISTEN/NOTIFY wakeup, reconnect/resync и realtime load/soak tests |
| CHT-04 | Реализовать APNs account+installation binding, rotation/revocation, generic payload и validated deep links |
| CHT-05 | Реализовать Block/Delete tombstones, запрет Send, history hiding и cache purge на всех устройствах |
| SAF-01 | Реализовать Report state machine, idempotency, duplicate/LATE_DUPLICATE и новый incident rules |
| SAF-02 | Реализовать Sanction/Appeal transitions, scheduler expiry и `REPORTED_PAIR` recalculation |
| SAF-03 | Реализовать TextModeration/MessageRisk/UrlReputation, anti-spam, PENDING_REVIEW и restoration по `pre_hide_visibility_state` |
| SAF-04 | Реализовать restricted evidence store, reported messages/context и legal hold |
| ADM-01 | Создать React Admin с OIDC/SAML SSO, MFA, individual identities и session revocation |
| ADM-02 | Реализовать backend RBAC/ABAC, field-level masking, temporary grants, fresh MFA и read/write audit |
| ADM-03 | Реализовать moderation queues, Support tickets, раздельные SLA clocks, breach flags и escalation |
| ADM-04 | Реализовать review-only controls с environment/test/permission checks и отдельным security audit |
| CHT-06 | Реализовать iOS Matches/Chat/Composer/Retry/Statuses/Report/Block и offline read-only режим |

**Gate:** нет дублей сообщений и жалоб; Support/Moderator получают только minimum necessary; AC-TF-14-1 отклоняет external TestFlight без полного critical coverage.

## Slice 6 — Subscription

**Связь:** DEV-17/18.  
**Зависимости:** AUTH; DEP-06/11.

| ID | Задача и результат |
|---|---|
| SUB-01 | Реализовать StoreKit product loading, trial eligibility и release-aware paywall с фактической ценой StoreKit |
| SUB-02 | Реализовать серверную проверку JWS, transaction/environment и связку original transaction с аккаунтом |
| SUB-03 | Реализовать entitlement ledger с независимыми access/auto-renew/billing/revocation/expires полями |
| SUB-04 | Реализовать Notifications V2 inbox, dedup, effective ordering, delayed events и ежедневную reconciliation |
| SUB-05 | Реализовать Restore, deleted-account tombstone, Unlink for transfer и Support ownership conflicts |
| SUB-06 | Реализовать подписанный offline entitlement snapshot с ограничением 24 часа и expires_at |
| SUB-07 | Проверить Family Sharing off в фактической App Store Connect configuration |
| SUB-08 | Реализовать Manage subscription и полный sandbox matrix: trial, purchase, cancel, pending, grace, retry, refund, expiry и Restore |

**Gate:** NFR-008 выполняется; клиент и backend имеют одинаковый доступ; Family Sharing не создаёт чужой entitlement.

## Slice 7 — Privacy, Analytics и Liquidity

**Связь:** DEV-22–25.  
**Зависимости:** все operational slices; DEC-013, DEP-04/08–10/12.

| ID | Задача и результат |
|---|---|
| PRV-01 | Реализовать account deletion orchestrator с immediate hide/revoke и per-provider deletion tasks |
| PRV-02 | Реализовать RC-01–RC-12 configuration, automatic cleanup, legal hold и deadline alerts |
| PRV-03 | Реализовать применение deletion ledger после restore и проверку отсутствия удалённых данных |
| ANL-01 | Реализовать versioned event registry/envelope, allowlist, unknown-field rejection и безопасный `analytics_schema_violation` |
| ANL-02 | Реализовать pseudonymous subject/correlation IDs, dedup, server event outbox и subject deletion |
| ANL-03 | Реализовать `discovery_requested` контракт R5-03 с request ID/type/source/result/safe error |
| ANL-04 | Реализовать rolling Activation 24h, Match coverage 168h, Quality dialog 72h, North Star WAU, D7 и mature denominators |
| ANL-05 | Реализовать dashboards с numerator, `eligible_denominator`, `report_cutoff` и `metric_definition_version` |
| LIQ-01 | Реализовать батчевый operational pair calculation с checkpoints, test exclusion и версией алгоритма |
| LIQ-02 | Реализовать aggregate-only export, suppression `<20`, merged segments и differencing checks |
| LIQ-03 | Реализовать 28-дневный baseline, PO thresholds и PAUSE/spend-stop после двух нарушений |
| GROW-01 | Реализовать channel registry и spend gate. Cross-company tracking off; ATT prompt отсутствует |
| PRV-04 | Заполнить DEP-09 provider register и проверить deletion/export/ownership runbooks |

**Gate:** sensitive payload отсутствует в analytics/logs; AC-AN, AC-LIQ и R5-02/03 пройдены.

## Slice 8 — Release readiness

**Связь:** DEV-26.  
**Зависимости:** все предыдущие срезы и внешние release gates.

| ID | Задача и результат |
|---|---|
| REL-01 | Сформировать полную FR/US/AC/DEV trace matrix и закрыть unit/integration/contract/negative tests |
| REL-02 | Выполнить beta и public load profiles, spike 105 RPS, realtime soak и анализ DB plans |
| REL-03 | Выполнить security/privacy review, RBAC/ABAC negative suite, signed URL, abuse и payload audit |
| REL-04 | Выполнить offline, accessibility, Dynamic Type, VoiceOver, Reduce Motion и device matrix QA |
| REL-05 | Провести English editor и astrology content review, проверить rights и content registry |
| REL-06 | Повторить backup restore, deletion replay, RPO/RTO и backend rollback без обязательного iOS rollback |
| REL-07 | Подготовить App Review A/B/C package и провести независимый reviewer-like QA либо оформить AS-22 risk acceptance |
| REL-08 | Проверить TF-01–14, AS-01–22, DEC/DEP, seller/payout и фактическое 24/7/on-call coverage |
| REL-09 | Сформировать beta metrics report и проверить численные public launch gates 38.8 |
| REL-10 | Проверить DEP-10A до organic launch и запретить paid acquisition до DEP-10B/DEP-12 |

## R1.1 — отдельный последующий срез

| ID | Задача и результат |
|---|---|
| R11-01 | Реализовать Rewind backend: активный Premium, последний Skip, один раз в сутки, отсутствие нового ACK и сохранение daily limit |
| R11-02 | Добавить Rewind iOS/API/paywall только после включения R1.1 scope |
| R11-03 | Подготовить reviewed additional icebreakers/date ideas, content versions и usage rights |
| R11-04 | Включить дополнительный Premium-контент через release-controlled feature flag после R1.1 evidence |
| R11-05 | Проверить AC-MATCH-04 и AC-DEC-012: R0/R1 не содержат скрытый UI и обещания, R1.1 предоставляет фактические функции |

**Общий DoD:** реализация связана с FR/US/AC, сервер повторно проверяет права и состояния, retry идемпотентен, sensitive payload отсутствует в logs/analytics, тесты и evidence привязаны к конкретной backend/iOS версии.
