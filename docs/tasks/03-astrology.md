# Slice 3 — Astrology

**Статус среза:** NOT STARTED  
**Связь:** DEV-08/09; ADR D-06/09/11  
**Роли:** Backend, iOS, Astrology Content Owner, English Editor, Security/Privacy, QA  
**Предыдущий срез:** [`02-profile-birth-location-photos.md`](02-profile-birth-location-photos.md)  
**Следующий срез:** [`04-discovery-match.md`](04-discovery-match.md)

## Цель

Создать версионированный astrology calculation контур с доказуемыми unknown-time boundary checks, Basic/Full natal chart, Short/Extended synastry и полным consent lifecycle.

## Предусловия

- Profile/birth-data gate выполнен.
- `pyswisseph` является только reference/prototype candidate.
- DEC-014/DEP-01 остаются открытыми до независимой astrology/technical приёмки.
- Для перехода к Discovery допускается versioned adapter/test double. Production astrology acceptance требует AST-09 и всех внешних evidence.
- R1.1 additional icebreakers/date ideas не входят в этот срез R0/R1.

## Pre-implementation artifacts

- [ ] Scope note: FR-ASTRO-01–07, DEC-002/007/012/014 и связанные AC.
- [ ] Data-model diff: birth input, calculation result, content registry, pair cache, versions и retention/deletion.
- [ ] OpenAPI diff: natal/synastry/results/status/errors и viewer entitlement.
- [ ] Calculation contract: engine/ephemeris/timezone/calculation/content versions, tolerances и root-search rules.
- [ ] Transaction/job rules: recalculation, stale snapshots, pair cache invalidation, revoke/delete и retry.
- [ ] Acceptance trace matrix: ASTRO-CT, continuous boundaries, mixed pairs и consent lifecycle.
- [ ] ADR для production engine/worker либо статус `BLOCKED BY DEC-014`.

## Задачи

| Статус | ID | Задача и результат | Критерий приёмки | Зависимости |
|---|---|---|---|---|
| [ ] | AST-01 | Подготовить methodology/spec package: zodiac, houses, aspects/orbs, ranking weights, tolerances, licenses и expected values | Пакет версионирован; содержит ASTRO-CT, continuous boundary rules, content rights и независимых reviewers; draft не отмечен production-approved | PRF-02/03; DEC-014 |
| [ ] | AST-02 | Реализовать versioned calculation adapter и worker contract с engine/ephemeris/timezone/calculation/content versions | Adapter имеет deterministic test double; результат содержит версии/limitation flags; worker retry идемпотентен; restricted input не попадает в logs | AST-01; FND-06 |
| [ ] | AST-03 | Реализовать continuous full-day root/extrema search, adaptive refinement, multiple roots и `BOUNDARY_UNCERTAIN` | Поиск не ограничен часовыми samples; обрабатывает кратные/близкие корни и numerical tolerances; нестабильный элемент скрывается | AST-01/02; DEC-014 для production |
| [ ] | AST-04 | Добавить ASTRO-CT и boundary tests: ±1 с/±1 мс, retrograde, two roots, UT rollover и DST | Выбранный engine воспроизводит expected values в tolerances; границы проверены непосредственно до/после; hourly-only/noon proof отклоняется | AST-02/03 |
| [ ] | AST-05 | Реализовать Basic/Full natal results и approved content registry с limitation/applicability rules | Basic содержит только разрешённые элементы; Full требует viewer Premium; отсутствующий reviewed текст даёт Unavailable; registry хранит version/locale/rights/reviewer/approval date | AST-01–04; DEP-01/04 |
| [ ] | AST-06 | Реализовать Short/Extended synastry, двустороннюю pair eligibility, viewer entitlement и versioned pair cache | Free получает Short, Premium Extended независимо от подписки второго участника; mixed pair не вызывает engine; cache key включает состояния и версии обеих сторон | AST-02–05 |
| [ ] | AST-07 | Реализовать disable/revoke/delete/re-enable, mixed-pair privacy и остановку requested Discovery после revoke/delete | Revoke/delete останавливает новые расчёты и requested Discovery; personal results получают deletion tasks; account/matches/chat/Support/Delete сохраняются; re-enable создаёт новую версию | AST-06; AUTH-09; PRV-заготовки |
| [ ] | AST-08 | Реализовать iOS Basic/Full/Limited/Unavailable UI и release-aware paywall | Persistent limitation labels видны; условный Asc/MC/houses не показывается; paywall не обещает unavailable или R1.1-контент; offline не создаёт ложный результат | AST-05–07; FND-07 |
| [ ] | AST-09 | Провести независимую astrology/technical приёмку и зафиксировать DEC-014/DEP-01 evidence | Есть подписанные spec, engine/license, expected values, boundary results, weights, content registry и reviewer sign-off. Interim founder sign-off не засчитывается как independent | AST-01–08; внешние specialists |

## Implementation gate

- [ ] Adapter/test double и versioned API работают на synthetic data.
- [ ] Basic/Full/Limited/Unavailable и mixed-pair scenarios проверены.
- [ ] Consent revoke/delete не удаляет account/matches/chat и не оставляет активные pair jobs.
- [ ] R1.1-контент отсутствует в R0/R1 UI/paywall/tracking.
- [ ] Открытые DEC-014/DEP-01 явно сохранены; следующий срез использует согласованный astrology contract.

## Production astrology gate

- [ ] AST-09 завершён независимыми специалистами.
- [ ] Continuous interval search и boundary suite пройдены на production engine.
- [ ] Контент, права и English/astrology review подтверждены.

**Evidence среза:** TBD  
**Дата завершения:** TBD  
**Разрешённый следующий шаг:** DSC-01 с versioned astrology adapter/test double.
