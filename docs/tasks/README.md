# StarDate — задачи для разработчиков

Этот каталог является входной точкой для реализации StarDate MVP.

**Источники требований:**

- `docs/StarDate — пакет требований iOS MVP.md`, версия 1.7;
- `docs/ADR-001-stardate-mvp-architecture.md`.

Фактические статусы задач находятся в таблицах файлов срезов и разделах **Статус реализации** ниже. Функциональные роли не означают наличие отдельных сотрудников. Сроки 3–4 и 5–7 месяцев являются planning assumptions, а не обязательствами.

## С чего начать

Начинать с [`00-foundation.md`](00-foundation.md). Первый незавершённый срез является текущим. Переходить к следующему можно после выполнения gate предыдущего среза либо при явно задокументированном использовании provider adapter/test double.

## Порядок срезов

| Порядок | Файл | Результат |
|---:|---|---|
| 0 | [`00-foundation.md`](00-foundation.md) | Репозитории, CI, DEV, PostgreSQL, API/worker, iOS foundation, observability |
| 1 | [`01-auth-account.md`](01-auth-account.md) | Apple/email auth, sessions, age gate, consent, базовый deletion flow |
| 2 | [`02-profile-birth-location-photos.md`](02-profile-birth-location-photos.md) | Профиль, preferences, birth data, location, фото и модерация |
| 3 | [`03-astrology.md`](03-astrology.md) | Versioned astrology adapter, boundary checks, natal/synastry, consent lifecycle |
| 4 | [`04-discovery-match.md`](04-discovery-match.md) | Eligibility, Discovery ledger, Like/Match, Incoming |
| 5 | [`05-chat-safety-admin.md`](05-chat-safety-admin.md) | Чат, realtime, push, Report/Block, Moderation, Support, Admin |
| 6 | [`06-subscription.md`](06-subscription.md) | StoreKit, server entitlement, notifications, Restore, Family Sharing off |
| 7 | [`07-privacy-analytics-liquidity.md`](07-privacy-analytics-liquidity.md) | Retention, deletion orchestration, analytics, metrics, liquidity, spend gate |
| 8 | [`08-release-readiness.md`](08-release-readiness.md) | NFR, security/privacy, beta gates, App Review, release evidence |
| 9 | [`09-r1-1.md`](09-r1-1.md) | Rewind, дополнительные icebreakers и date ideas только для R1.1 |

## Инструкция агенту

1. Прочитай `README.md` и файл текущего среза.
2. Проверь gate предыдущего среза и фактические DEC/DEP. Не считай задачу или зависимость выполненной без evidence.
3. До кода заполни раздел **Pre-implementation artifacts** в файле среза:
   - scope и FR/US/AC;
   - data-model diff, ownership, retention и migration plan;
   - OpenAPI diff, errors, auth/RBAC;
   - transaction/idempotency/retry/out-of-order rules;
   - acceptance trace matrix и test data;
   - ADR для значимого решения либо `NOT REQUIRED`.
4. Выполняй одну задачу за раз в порядке таблицы. Не меняй утверждённые продуктовые правила самостоятельно.
5. Добавляй применимые unit-, integration-, contract- и negative tests. Проверяй фактический пользовательский сценарий end-to-end.
6. После задачи записывай результат и evidence рядом с ней: commit/PR, команды проверок, результат, environment и дату.
7. Отмечай задачу завершённой только после зелёных проверок и выполнения критерия приёмки. Открытые DEC/DEP сохраняй в статусе среза.
8. После последней задачи выполни gate среза и перейди к следующему файлу.

## Правила статусов

- `[ ]` — не начато;
- `[~]` — в работе, указать исполнителя и дату начала;
- `[x]` — завершено и подтверждено evidence;
- `BLOCKED` — указать конкретный DEC/DEP, владельца и условие разблокировки.

Нельзя заменять evidence формулировками «работает», «готово» или «проверено локально» без фактических результатов.

## Provider и production gates

- Provider-neutral adapter и deterministic test double разрешены для DEV/STAGING.
- Test double подтверждает только контрактный контур и не закрывает DEP.
- Названия AWS, PostHog, Sentry, CloudWatch, Hive, Sightengine, Google Workspace и других провайдеров являются кандидатами до отдельного evidence.
- Открытый DEP не останавливает независимые foundation/auth/profile срезы, но запрещает production-ready статус зависимого модуля.
- DEC-009 без подтверждённого 24/7/on-call critical coverage запрещает external TestFlight и public launch.
- DEC-013/DEP-04 блокирует production retention/public launch.
- DEC-014/DEP-01 блокирует production astrology acceptance.
- DEP-10A блокирует organic public launch; DEP-10B/DEP-12 блокируют paid acquisition.
- DEP-11 блокирует production IAP и продажи.

## Общий Definition of Done

Задача считается технически завершённой только когда:

1. Изменение связано с FR/US/AC и не выходит за scope среза.
2. Backend повторно проверяет auth, object access, eligibility, entitlement и state transitions.
3. Retry идемпотентен; concurrency и out-of-order cases проверены там, где применимо.
4. Клиент не показывает ложный успех Like, Send, Purchase, Restore, Report, Block или Delete.
5. Sensitive payload отсутствует в logs, analytics, crash breadcrumbs и общих audit events.
6. Personal data access ограничен ролью, объектом и назначением; sensitive reveal аудируется.
7. Миграции backward-compatible; backend rollback не требует мгновенного отката iOS.
8. Для UI проверены English copy, Loading/Content/Empty/Error/Offline/Restricted, Dynamic Type, VoiceOver и Reduce Motion.
9. Проверки фактически запущены, результаты и test evidence связаны с backend/iOS build.
10. R1.1-функции отсутствуют в R0/R1 UI, paywall, Store-facing materials и аналитических обещаниях.

## Базовые проверки backend

После появления Go-кода применяются:

```bash
go test ./...
go test -race ./...
go vet ./...
```

Дополнительно запускаются PostgreSQL integration/migration tests, concurrency tests, OpenAPI compatibility checks, security/privacy tests и нагрузочные сценарии из соответствующего среза.

## Статус реализации

### Завершено

- **FND-01:** создана структура repository, назначены владельцы пакетов и зафиксированы версии toolchain.
- **FND-03:** добавлены контейнеры, изолированные конфигурации окружений и запуск DEV с PostgreSQL, LocalStack, API и worker.
- **FND-04:** реализованы миграции, connection pools, encrypted backups и изолированный restore. Финальный drill: RPO 0 секунд, RTO 9 секунд.
- **FND-05:** реализованы request ID, safe errors, server timestamps, body limits и structured logging без sensitive payload.
- **FND-06:** реализованы durable jobs, outbox/inbox, leases, retry, terminal failure и queue-lag alerts. Crash/concurrency/dedup tests прошли.
- **Git:** локальная и remote history объединены без force. Вложенная дублирующая копия удалена; актуальный проект находится в корне repository и отправлен в `main`.

### Частично реализовано

- **FND-02:** remote CI, solo-safe ruleset и manual production approval подтверждены. OIDC smoke acceptance отложен решением пользователя до появления AWS role и repository variables.
- **FND-07:** реализованы SwiftUI navigation, OpenAPI client, Keychain, protected cache, privacy shield, offline read-only и accessibility primitives. Linux Swift tests: 6/6 PASS. Требуется macOS Simulator acceptance с unit/UI tests и проверками Keychain, protected cache, privacy shield, Dynamic Type, VoiceOver и Reduce Motion.

### Следующие задачи

1. **FND-08:** подключить monitoring и crash reporting. Добавить четыре synthetic checks. Настроить critical alert после трёх failures за не более чем 15 минут.
2. **FND-09:** подготовить инфраструктуру для двух availability zones. Добавить independent autoscaling и rollback runbook.
3. **FND-10:** подготовить beta/public/spike/realtime сценарии. Измерить p95, p99 и error rate.
4. **AUTH-01–AUTH-09:** после Foundation реализовать account identifiers, Sign in with Apple, magic link, sessions, age gate, consent, iOS auth, ownership flow и базовый deletion flow по [`01-auth-account.md`](01-auth-account.md).

Отложенные проверки:

- **FND-02:** выполнить OIDC smoke acceptance после появления AWS role и repository variables.
- **FND-07:** выполнить macOS Simulator acceptance.

## Как работает текущий код

Сейчас реализован **технический foundation**. Он запускает инфраструктуру приложения, но не выполняет продуктовые астрологические расчёты.

1. `dev-up.sh` создаёт локальные credentials и запускает PostgreSQL, LocalStack, API и worker в контейнерах.
2. Миграции создают служебные таблицы и проверяют свои checksum перед повторным применением.
3. API отвечает на health requests и проверяет PostgreSQL. Middleware добавляет request ID, server time и безопасные ошибки.
4. Worker получает durable job по lease. Handler выполняет бизнес-эффект в одной транзакции с inbox receipt и job state.
5. При сбое worker повторяет задачу по retry rules. Inbox не позволяет повторить бизнес-эффект.
6. Backup scheduler ежедневно создаёт encrypted database dump. Restore проверяется в отдельном окружении.
7. iOS-каркас содержит navigation, OpenAPI client, Keychain, protected cache, offline read-only и privacy shield.

## Когда появится натальная карта

Расчёт натальной карты **ещё не реализован**. Он относится к Slice 3 в [`03-astrology.md`](03-astrology.md).

Планируемый путь: birth data → historical timezone → versioned calculation engine → положения планет и аспекты → проверка нестабильных границ при неизвестном времени → reviewed content.

Production engine и методология остаются неутверждёнными: DEC-014/DEP-01. Текущий код не вычисляет и не хранит натальные карты.

## Текущая отправная точка

**Ближайшая задача — `FND-08`. Затем выполняются `FND-09`, `FND-10` и Slice 1 с `AUTH-01`. OIDC smoke acceptance отложен явным решением пользователя. macOS Simulator acceptance остаётся открытым в [`00-foundation.md`](00-foundation.md).**
