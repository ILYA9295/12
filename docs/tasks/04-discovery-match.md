# Slice 4 — Discovery и Match

**Статус среза:** NOT STARTED  
**Связь:** DEV-10–13; ADR D-01/03/04/05  
**Роли:** Backend, iOS, Data, QA  
**Предыдущий срез:** [`03-astrology.md`](03-astrology.md)  
**Следующий срез:** [`05-chat-safety-admin.md`](05-chat-safety-admin.md)

## Цель

Реализовать единый eligibility engine, детерминированную Discovery, расход лимитов, Like/Match и Incoming без дублей при параллельных запросах.

## Предусловия

- Profile gate выполнен; astrology adapter/test double доступен.
- Общий eligibility engine используется Discovery, Like back и последующим liquidity job.
- Астрология влияет только на ranking и не меняет eligibility.
- Rewind относится к R1.1 и не реализуется в R0/R1.

## Pre-implementation artifacts

- [ ] Scope note: FR-DISC/MATCH, разделы 25–27, DEC-003/005/006/010/011/012 и AC.
- [ ] Data-model diff: batch/issued/action/like/match/thread, ranking versions и diagnostic reason log.
- [ ] OpenAPI diff: batch, ACK, Like/Skip, Incoming и safe conflict errors.
- [ ] Transaction rules: account/pair serialization, unique constraints, idempotency и outbox.
- [ ] Index/query plan: PostGIS prefilter, candidate superset и public dataset.
- [ ] Acceptance trace matrix: multi-device ACK, repeat, expiry, двусторонние filters и match race.
- [ ] ADR для transaction/realtime деталей либо `NOT REQUIRED`.

## Задачи

| Статус | ID | Задача и результат | Критерий приёмки | Зависимости |
|---|---|---|---|---|
| [ ] | DSC-01 | Реализовать чистый versioned eligibility engine для взаимных age/distance/gender/intentions/lifestyle/safety проверок | Каждая сторона проверяется независимо; UNKNOWN lifestyle проходит; Block/REPORTED_PAIR/sanction исключают; одинаковый вход/version даёт одинаковый результат | PRF-01/02/04 |
| [ ] | DSC-02 | Реализовать PostGIS candidate prefilter, deterministic base/astrology score, tie-break и reason log | Предфильтр не заменяет Go eligibility; astrology score 0–20 только при enabled; tie-break полностью детерминирован; batch содержит versions/reasons/position | DSC-01; AST adapter |
| [ ] | DSC-03 | Реализовать Discovery ledger: RESERVED/ACKNOWLEDGED/ACTIONED/EXPIRED, TTL, outstanding, request IDs и daily unique ACK | Batch ≤5; outstanding ≤5; reservation TTL 10 минут; `(viewer,candidate,local_date)` уникально; два устройства не списывают лимит дважды; retry возвращает прежние issued IDs | DSC-02; FND-04 |
| [ ] | DSC-04 | Реализовать LA reset, rolling 720h repeat, независимый Like TTL, upgrade/downgrade и multi-device recovery | Repeat только от `server_actioned_at+720h` при нехватке новых; Like TTL отдельный; Premium→Free не выдаёт новые карты при ≥10 ACK; DST 23/25h обработан | DSC-03 |
| [ ] | DSC-05 | Реализовать атомарный Like back/Match с повторным `MatchEligibilitySnapshot` и unique pair/thread | В одной транзакции проверяются ACTIVE Likes, profiles, filters и safety; одновременные Like создают один match/thread; изменение filters позже не разрывает match | DSC-01/03/04 |
| [ ] | DSC-06 | Реализовать Incoming: Free `1–99/99+`, скрытые identities/photos, Premium reveal и актуальная eligibility проверка | При 0 — neutral empty; при 100 — `99+`; Free не получает identities/photos; Premium Like back повторно проверяет обе стороны и не расходует Discovery ACK | DSC-05; SUB contract при наличии |
| [ ] | DSC-07 | Реализовать iOS cards, visibility ACK ≥50% за 1 секунду, limits, empty/offline states и Like/Skip recovery | RESERVED не считается показом; ACK отправляется один раз; offline Like/Skip не показывает успех; конфликт восстанавливается с сервера; R1.1 UI отсутствует | DSC-03–06; FND-07 |
| [ ] | DSC-08 | Оптимизировать индексы и планы запросов на public dataset; провести concurrency и p95 Discovery tests | Public dataset соответствует 34.1; готовая batch P95 ≤3 с; 5xx+timeout <1%; планы и результаты связаны с release/dataset | DSC-01–05; FND-10 |

## Gate среза

- [ ] AC-DISC/MATCH и AC-DEC-010/011/012 пройдены.
- [ ] Concurrency tests не создают дубли ACK, match или thread.
- [ ] Изменённые filters учитываются при Like back, но не разрывают существующий match.
- [ ] Free Incoming раскрывает только разрешённый count; чат после match не имеет paywall.
- [ ] Discovery P95 и error rate подтверждены фактическим тестом на требуемом dataset.
- [ ] Rewind и R1.1-обещания отсутствуют в R0/R1.

**Evidence среза:** TBD  
**Дата завершения:** TBD  
**Разрешённый следующий шаг:** CHT-01.
