# Slice 7 — Privacy, Analytics и Liquidity

**Статус среза:** NOT STARTED  
**Связь:** DEV-22–25; ADR D-03/05/06/11  
**Роли:** Backend, Data, iOS, Privacy, Growth, DevOps, QA  
**Предыдущий срез:** [`06-subscription.md`](06-subscription.md)  
**Следующий срез:** [`08-release-readiness.md`](08-release-readiness.md)

## Цель

Завершить сквозной retention/deletion контур, privacy-safe analytics, численные product metrics, operational liquidity и spend gates.

## Предусловия

- Operational slices создают свои deletion hooks и server-authoritative events.
- DEC-013/DEP-04 требуют Legal/Privacy sign-off для production retention/public launch.
- DEP-08/09/10A/10B/12 остаются открытыми до собственных evidence.
- Cross-company tracking отключён, ATT prompt не показывается.

## Pre-implementation artifacts

- [ ] Scope note: FR-SET-03, FR-AN-01–03, FR-GROW-01, разделы 32–35, 38.7–38.9 и AC.
- [ ] Data-model diff: deletion tasks, retention triggers, analytics subjects/events, liquidity snapshots и provider register.
- [ ] OpenAPI/job contracts: deletion status/export, analytics ingestion, metrics reports и PAUSE controls.
- [ ] Privacy contract: allowlist, pseudonymous IDs, small-cell policy, differencing checks и rejected payload handling.
- [ ] Transaction/job rules: provider deletion retries, event dedup, mature cohorts, checkpoints и spend-stop.
- [ ] Acceptance trace matrix: AC-SET/AN/LIQ, R5-02/03, restore и provider ownership cases.
- [ ] ADR для analytics/liquidity destination либо `NOT REQUIRED`.

## Задачи

| Статус | ID | Задача и результат | Критерий приёмки | Зависимости |
|---|---|---|---|---|
| [ ] | PRV-01 | Реализовать account deletion orchestrator с immediate hide/revoke и per-provider deletion tasks | Каждая обязательная task имеет PENDING/COMPLETED/FAILED; completion невозможен при обязательной FAILED; FAILED через 24h создаёт high-priority alert; повтор идемпотентен | AUTH-09; все provider adapters |
| [ ] | PRV-02 | Реализовать RC-01–RC-12 configuration, automatic cleanup, legal hold и deadline alerts | Сроки версионируются и не считаются Legal-approved без DEC-013; cleanup ежедневный; hold ограничен перечисленными objects; unrelated data не удерживается | PRV-01; DEC-013/DEP-04 |
| [ ] | PRV-03 | Реализовать применение deletion ledger после restore и проверку отсутствия удалённых данных | Restore сначала применяет ledger и миграции, затем smoke/трафик; удалённые profile/messages/media не появляются; RPO/RTO фиксируются | PRV-01/02; FND-04 |
| [ ] | ANL-01 | Реализовать versioned event registry/envelope, allowlist, unknown-field rejection и безопасный `analytics_schema_violation` | Неизвестное поле/enum отклоняет весь payload до warehouse; rejected body не сохраняется; violation содержит только event_name/violated_field_name | FND-05/06; DEP-08 |
| [ ] | ANL-02 | Реализовать pseudonymous subject/correlation IDs, dedup, server event outbox и subject deletion | Raw account/match/message/transaction IDs отсутствуют в warehouse; `(source,environment,event_id)` дедуплицируется; same ID/different payload отклоняется; deletion не требует sensitive export | ANL-01; PRV-01 |
| [ ] | ANL-03 | Реализовать `discovery_requested` контракт R5-03 с request ID/type/source/result/safe error | `request_type=INITIAL/RETURNING`, `source=DISCOVERY`, `result=ACCEPTED/REJECTED`; rejected request не активирует пользователя; IDs псевдонимны | DSC-02/03; ANL-01/02 |
| [ ] | ANL-04 | Реализовать rolling Activation 24h, Match coverage 168h, Quality dialog 72h, North Star WAU, D7 и mature denominators | Правые границы 24h/168h включены; незакрытые окна исключены из обеих частей; Quality dialog учитывает только visible messages; North Star и diagnostic не смешиваются | ANL-01–03; CHT-02; SUB-04 |
| [ ] | ANL-05 | Реализовать dashboards с numerator, `eligible_denominator`, `report_cutoff` и `metric_definition_version` | Каждый gate имеет фактический denominator/version/cutoff; test/demo profiles исключены; выборка <200 помечается недостаточной для статистически надёжного launch evidence | ANL-04 |
| [ ] | LIQ-01 | Реализовать батчевый operational pair calculation с checkpoints, test exclusion и версией алгоритма | Используется тот же eligibility engine, что Discovery; неупорядоченные пары уникальны; повтор snapshot/version воспроизводит результат; raw pairs не экспортируются | DSC-01; PRV-01 |
| [ ] | LIQ-02 | Реализовать aggregate-only export, suppression `<20`, merged segments и differencing checks | 19 profiles даёт `SUPPRESSED_SMALL_SEGMENT`; 20 публикуется только после Privacy/Data checks; complementary totals не раскрывают малую ячейку | LIQ-01; DEP-10A |
| [ ] | LIQ-03 | Реализовать 28-дневный baseline, PO thresholds и PAUSE/spend-stop после двух нарушений | Baseline использует 28 полных дней real non-test data; проверяются 80%/50%, profiles 100, pairs 500, median 10; второй daily breach останавливает affected spend; test profile вызывает immediate stop | LIQ-01/02; DEP-10B |
| [ ] | GROW-01 | Реализовать channel registry и spend gate. Cross-company tracking off; ATT prompt отсутствует | Расход невозможен без DEP-10B/DEP-12 и владельцев/permissions/creatives/UTM; новый tracking требует отдельного sign-off; отозванное permission останавливает канал | LIQ-03; DEP-12 |
| [ ] | PRV-04 | Заполнить DEP-09 provider register и проверить deletion/export/ownership runbooks | Каждый фактический provider имеет owner/purpose/RC/region/subprocessors/deletion/export contact и dated tests; auth/Restore conflicts не используют auto-merge | Все предыдущие задачи; DEP-09 |

## Implementation gate

- [ ] AC-SET/AN/LIQ, AC-R2-04/06/07/08 и R5-02/03 пройдены на synthetic/test data.
- [ ] Sensitive payload отсутствует в analytics/logs/crash breadcrumbs и общих audit events.
- [ ] Restore применяет deletion ledger до smoke и открытия трафика.
- [ ] Метрики имеют mature denominators и воспроизводимые versions.
- [ ] PAUSE работает на test data; ATT prompt отсутствует.

## Production/release gates

- [ ] DEC-013/DEP-04 подписаны Legal/Privacy.
- [ ] DEP-08/09 закрыты фактическими provider tests.
- [ ] DEP-10A имеет отдельный Data/Privacy/Tech Lead sign-off до organic launch.
- [ ] DEP-10B/DEP-12 имеет отдельные paid-growth evidence до расходов.

**Evidence среза:** TBD  
**Дата завершения:** TBD  
**Разрешённый следующий шаг:** REL-01.
