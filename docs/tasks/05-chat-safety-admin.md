# Slice 5 — Chat, Safety, Support и Admin

**Статус среза:** NOT STARTED  
**Связь:** DEV-14–16, DEV-19–21; ADR D-03/04/05/06/07/11  
**Роли:** Backend, iOS, Admin, Moderation, Support, Security/Privacy, QA  
**Предыдущий срез:** [`04-discovery-match.md`](04-discovery-match.md)  
**Следующий срез:** [`06-subscription.md`](06-subscription.md)

## Цель

Реализовать бесплатный чат после match, realtime и push, а также полный контур Report/Block/Sanction/Appeal, Support и закрытой Admin-панели с минимальным доступом к данным.

## Предусловия

- Discovery/Match gate выполнен.
- DEP-03/05/07–09 открыты; production integrations требуют собственных evidence.
- DEC-009 остаётся NEEDS RESOURCE SIGN-OFF. Без подтверждённого 24/7/on-call critical coverage разрешён только контролируемый non-external closed testing contour.
- WebSocket flow остаётся предложением до утверждения chat slice artifacts.

## Pre-implementation artifacts

- [ ] Scope note: FR-CHAT/PUSH/MOD/SUP/ADMIN, разделы 29–30, 33–34 и связанные AC.
- [ ] Data-model diff: messages, device tokens, reports/cases/sanctions/appeals, evidence, support tickets и audit.
- [ ] OpenAPI/WebSocket diff: send/history/ACK/read, moderation/admin actions, safe errors и object-level auth.
- [ ] Transaction rules: idempotent Send/Report, per-match sequence, Block/Delete race, sanction recalculation и restoration.
- [ ] Security contract: RBAC/ABAC, sensitive grants, MFA freshness, evidence access, audit payload и review-only controls.
- [ ] Acceptance trace matrix: retry/reconnect/block/delete/report lifecycle/SLA/read receipts/RBAC.
- [ ] ADR для realtime и evidence contour либо `NOT REQUIRED`.

## Задачи

| Статус | ID | Задача и результат | Критерий приёмки | Зависимости |
|---|---|---|---|---|
| [ ] | CHT-01 | Реализовать Send с Unicode NFC, 2 000 grapheme clusters, whitespace reject и идемпотентным Retry | 2 000 принимается, 2 001 отклоняется; whitespace не создаёт SENT; одинаковый key возвращает прежнее сообщение; применяются rate limits | DSC-05; FND-04/05 |
| [ ] | CHT-02 | Реализовать per-match sequence, cursor pagination, SENT/DELIVERED/READ и настройки read receipts обеих сторон | Порядок стабилен по server sequence; страницы не дублируют IDs; Delivered требует device ACK; Read отсутствует при opt-out любой стороны | CHT-01 |
| [ ] | CHT-03 | Реализовать WebSocket delivery, LISTEN/NOTIFY wakeup, reconnect/resync и realtime load/soak tests | NOTIFY не содержит message body; пропущенные события восстанавливаются из БД; reconnect не дублирует историю; 500 concurrent connections входят в отдельный test scenario | CHT-02; FND-06/10 |
| [ ] | CHT-04 | Реализовать APNs account+installation binding, rotation/revocation, generic payload и validated deep links | Logout/delete/account switch удаляет старую связь; invalid token обрабатывается ≤24h; message text отсутствует в default payload; deleted match открывает neutral state | CHT-02; DEP-07/09 |
| [ ] | CHT-05 | Реализовать Block/Delete tombstones, запрет Send, history hiding и cache purge на всех устройствах | После effective Block новые сообщения запрещены; Unblock отсутствует; tombstone сначала очищает cache, затем UI; evidence сохраняется отдельно | CHT-01/02; AUTH-09; SAF-01 |
| [ ] | SAF-01 | Реализовать Report state machine, idempotency, duplicate/LATE_DUPLICATE и новый incident rules | Технический retry возвращает исходный report; duplicate не сбрасывает SLA; новый инцидент создаёт отдельное дело; CLOSED не переоткрывается автоматически | DSC-05; FND-06 |
| [ ] | SAF-02 | Реализовать Sanction/Appeal transitions, scheduler expiry и `REPORTED_PAIR` recalculation | DISMISSED/REVERSED снимает ограничение при отсутствии других оснований; MODIFIED создаёт новую версию и SUPERSEDED; CLOSED сам по себе не удерживает пару; второй reviewer обязателен | SAF-01 |
| [ ] | SAF-03 | Реализовать TextModeration/MessageRisk/UrlReputation, anti-spam, PENDING_REVIEW и restoration по `pre_hide_visibility_state` | High-risk/URL provider failure не доставляет сообщение получателю; malicious URL отклоняется; restore возвращает прежнее state/sequence; closed 72h metric не меняется задним числом | CHT-01/02; SAF-01/02; DEP-03 |
| [ ] | SAF-04 | Реализовать restricted evidence store, reported messages/context и legal hold | Moderator получает только reported IDs и отмеченный context ≤5 сообщений до/после; unrelated chat/photos не удерживаются; legal hold перечисляет конкретные objects | SAF-01–03; PRF-05; DEC-013/DEP-04/09 |
| [ ] | ADM-01 | Создать React Admin с OIDC/SAML SSO, MFA, individual identities и session revocation | Shared accounts отсутствуют; idle timeout 15 минут, absolute 12 часов; offboarding блокирует новые requests и отзывает sessions ≤5 минут | FND-01/03; DEP-08 |
| [ ] | ADM-02 | Реализовать backend RBAC/ABAC, field-level masking, temporary grants, fresh MFA и read/write audit | Support не выполняет moderation action; Moderator не снимает permanent ban; grants ≤8h; critical reveal требует fresh auth ≤5 минут; denied/read audit не содержит sensitive values | ADM-01; SAF-04 |
| [ ] | ADM-03 | Реализовать moderation queues, Support tickets, раздельные SLA clocks, breach flags и escalation | Critical triage/action и standard/appeal/support clocks не смешиваются; auto-ack не останавливает SLA; `sla_breached` не становится ticket status; очередь выдерживает ≥20 reports и ≥50 tickets/day | SAF-01/02; ADM-01/02; DEC-009 |
| [ ] | ADM-04 | Реализовать review-only controls с environment/test/permission checks и отдельным security audit | Обычный production account получает deny; controls отсутствуют в пользовательском UI/API; `is_test`, allowlist, MFA и audit проверяются для каждого запроса | ADM-01/02 |
| [ ] | CHT-06 | Реализовать iOS Matches/Chat/Composer/Retry/Statuses/Report/Block и offline read-only режим | Free chat не имеет paywall; несент message остаётся DRAFT без скрытой queue; accessibility/offline/cache purge проверены; дополнительные Premium icebreakers отсутствуют | CHT-01–05; SAF-01/02; FND-07 |

## Gate среза

- [ ] AC-CHAT/PUSH/MOD/SUP/ADMIN и AC-R2/R3 safety regressions пройдены.
- [ ] Retry/reconnect не создаёт дубли сообщений и жалоб.
- [ ] Support/Moderator получают только minimum necessary; sensitive read/write audit проверен.
- [ ] Block/Delete применяется на backend и очищает client cache.
- [ ] Review controls недоступны обычному production user.
- [ ] Зафиксирован фактический статус DEC-009; external TestFlight не разрешён без полного critical coverage.

**Evidence среза:** TBD  
**Дата завершения:** TBD  
**Разрешённый следующий шаг:** SUB-01.
