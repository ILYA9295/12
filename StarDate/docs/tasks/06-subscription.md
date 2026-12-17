# Slice 6 — Subscription

**Статус среза:** NOT STARTED  
**Связь:** DEV-17/18; ADR D-02/03/05/08  
**Роли:** Backend, iOS, Release Owner, QA  
**Предыдущий срез:** [`05-chat-safety-admin.md`](05-chat-safety-admin.md)  
**Следующий срез:** [`07-privacy-analytics-liquidity.md`](07-privacy-analytics-liquidity.md)

## Цель

Реализовать месячную подписку с trial, серверный entitlement, Apple notifications/reconciliation, Restore и конфликты владения без расхождения доступа между клиентом и backend.

## Предусловия

- Auth и account deletion flow доступны; Discovery/Incoming используют entitlement contract.
- DEP-06 открыт для Apple configuration; DEP-11 блокирует production IAP и продажи.
- Family Sharing off утверждён для MVP, но фактическая конфигурация проверяется отдельно.
- R0/R1 paywall не содержит Rewind, date ideas, дополнительные icebreakers или Family Sharing.

## Pre-implementation artifacts

- [ ] Scope note: FR-SUB-01–06, разделы 8, 28, 35.9, DEC-001/003/012/016 и AC.
- [ ] Data-model diff: subscription, entitlement, provider inbox, original transaction link, tombstone и audit.
- [ ] OpenAPI diff: purchase/restore/status/manage и safe errors.
- [ ] Apple security contract: JWS verification, environment, key storage, App Store Server API auth и notifications endpoint.
- [ ] Transaction rules: provider dedup, effective ordering, unique ACTIVE_ACCOUNT link, Restore transfer и reconciliation.
- [ ] Acceptance trace matrix: sandbox TF-05, conflict, deleted account, out-of-order и offline snapshot.
- [ ] ADR для Apple integration либо ссылка на ADR-001 D-08.

## Задачи

| Статус | ID | Задача и результат | Критерий приёмки | Зависимости |
|---|---|---|---|---|
| [ ] | SUB-01 | Реализовать StoreKit product loading, trial eligibility и release-aware paywall с фактической ценой StoreKit | Цена/валюта не захардкожены; trial скрывается при ineligibility; Continue неактивен до product load; paywall содержит Terms/Privacy/Restore/Cancel и только R0/R1-функции | FND-07; DEP-06 |
| [ ] | SUB-02 | Реализовать серверную проверку JWS, transaction/environment и связку original transaction с аккаунтом | Unverified/cancelled не включает Premium; sandbox и production не смешиваются; один original transaction имеет не более одной ACTIVE_ACCOUNT link | AUTH-01; SUB-01 |
| [ ] | SUB-03 | Реализовать entitlement ledger с независимыми access/auto-renew/billing/revocation/expires полями | CANCELLED сохраняет Premium до expires_at; refund/revocation закрывает по effective time; grace/retry различаются; Free chat не зависит от ledger | SUB-02; FND-04 |
| [ ] | SUB-04 | Реализовать Notifications V2 inbox, dedup, effective ordering, delayed events и ежедневную reconciliation | Повтор provider ID не создаёт новый эффект; старое событие не перезаписывает новое; delayed event сверяется с Apple; failed notification допускает retry | SUB-02/03; FND-06; DEP-06 |
| [ ] | SUB-05 | Реализовать Restore, deleted-account tombstone, Unlink for transfer и Support ownership conflicts | Restore без покупки возвращает not_found; активная связь с другим аккаунтом блокирует auto-transfer; tombstone-only restore требует явного подтверждения; email не доказывает ownership | AUTH-04/08/09; SUB-02–04 |
| [ ] | SUB-06 | Реализовать подписанный offline entitlement snapshot с ограничением 24 часа и expires_at | Через 25 часов offline Premium не расширяется; device clock не продлевает доступ; Free сценарии остаются доступны | SUB-03; FND-07 |
| [ ] | SUB-07 | Проверить Family Sharing off в фактической App Store Connect configuration | Член семьи без собственной покупки не получает Premium; UI/metadata не обещают семейный доступ; configuration evidence связано с environment | SUB-01/02; DEP-06 |
| [ ] | SUB-08 | Реализовать Manage subscription и полный sandbox matrix: trial, purchase, cancel, pending, grace, retry, refund, expiry и Restore | Все TF-05 scenarios пройдены; клиент/backend совпадают в 100% verified transitions; interrupted backend recovery не требует второй покупки | SUB-01–07; DEP-06 |

## Gate среза

- [ ] AC-SUB-01–06, AC-DEC-012/016 и NFR-008 пройдены.
- [ ] Повторные и out-of-order события не создают дубли эффектов и не откатывают актуальное состояние.
- [ ] Restore/conflict/deletion scenarios проверены end-to-end.
- [ ] Family Sharing off подтверждён фактической конфигурацией перед production.
- [ ] Production IAP и продажи не включены без DEP-11.
- [ ] R1.1-функции и Family Sharing не обещаются в R0/R1.

**Evidence среза:** TBD  
**Дата завершения:** TBD  
**Разрешённый следующий шаг:** PRV-01.
