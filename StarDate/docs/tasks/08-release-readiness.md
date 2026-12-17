# Slice 8 — Release readiness

**Статус среза:** NOT STARTED  
**Связь:** DEV-26; ADR-001, разделы 10–12  
**Роли:** QA, Tech Lead, iOS, Backend, Release, Privacy, Moderation, Support, English Editor, Astrology Reviewer  
**Предыдущий срез:** [`07-privacy-analytics-liquidity.md`](07-privacy-analytics-liquidity.md)  
**Следующий срез:** [`09-r1-1.md`](09-r1-1.md)

## Цель

Подтвердить фактическую готовность R0/R1: функциональную, нагрузочную, security/privacy, эксплуатационную, контентную, App Review и численные public launch gates.

## Предусловия

- Все предыдущие implementation gates выполнены либо имеют явно задокументированный test-double контур.
- Release gates имеют приоритет над planning dates 3–4 и 5–7 месяцев.
- External TestFlight и public launch требуют подтверждённого 24/7/on-call critical coverage.
- Независимый QA рекомендован; самопроверка основателя не является независимой.

## Pre-implementation artifacts

- [ ] Release scope R0 или R1 с перечнем включённых функций и отсутствующих R1.1-обещаний.
- [ ] Полная FR/US/AC/DEV trace matrix с build/backend versions.
- [ ] Test data: Free/Premium pairs, gender/age variants, no candidates, unknown time, blocked/deleted и review A/B/C.
- [ ] Load/security/privacy/accessibility/offline/restore plans и owners.
- [ ] DEC/DEP evidence register с фактическими статусами и ссылками.
- [ ] Deploy/rollback/incident/on-call runbooks.
- [ ] PO/Release решение по независимому QA либо отдельное AS-22 risk acceptance.

## Задачи

| Статус | ID | Задача и результат | Критерий приёмки | Зависимости |
|---|---|---|---|---|
| [ ] | REL-01 | Сформировать полную FR/US/AC/DEV trace matrix и закрыть unit/integration/contract/negative tests | Все применимые AC имеют PASS evidence; `go test ./...`, `go test -race ./...`, `go vet ./...` зелёные; R1.1 исключён из R0/R1 gate | Все implementation slices |
| [ ] | REL-02 | Выполнить beta и public load profiles, spike 105 RPS, realtime soak и анализ DB plans | Closed: 50 concurrent, 5 read/2 write RPS, 30 минут; Public: 500 concurrent, 50/20 RPS, 60 минут + 10 минут spike; P95 цели и errors <1% выполнены; release/dataset/config опубликованы | FND-10; все operational slices |
| [ ] | REL-03 | Выполнить security/privacy review, RBAC/ABAC negative suite, signed URL, abuse и payload audit | Нет неавторизованного object/case access; secrets отсутствуют; DOB/messages/orientation/coordinates отсутствуют в logs/analytics/crash breadcrumbs; rate limits подтверждены | Все security-sensitive slices |
| [ ] | REL-04 | Выполнить offline, accessibility, Dynamic Type, VoiceOver, Reduce Motion и device matrix QA | Нет ложного успеха команд; core flows доступны при largest text и без gesture-only; privacy shield и cache purge работают на поддерживаемых iPhone/iOS | FND-07; все iOS slices |
| [ ] | REL-05 | Провести English editor и astrology content review, проверить rights и content registry | TF-13 evidence существует; registry содержит version/applicability/labels/author/rights/reviewer/date; AI-only интерпретации отсутствуют; R1.1-контент не обещается | AST-05/08; Legal/Product |
| [ ] | REL-06 | Повторить backup restore, deletion replay, RPO/RTO и backend rollback без обязательного iOS rollback | RPO ≤24h и RTO ≤4h подтверждены; deletion ledger применён до smoke; удалённые records отсутствуют; старый iOS совместим с rollback backend | FND-04/09; PRV-03 |
| [ ] | REL-07 | Подготовить App Review A/B/C package и провести независимый reviewer-like QA либо оформить AS-22 risk acceptance | A/B match/chat, Limited astrology, sandbox IAP/Restore, moderation и disposable deletion C имеют PASS на чистом устройстве без помощи разработчика; review controls недоступны обычному user | Все slices; Release/External QA |
| [ ] | REL-08 | Проверить TF-01–14, AS-01–22, DEC/DEP, seller/payout и фактическое 24/7/on-call coverage | Каждый пункт имеет dated evidence и владельца; AC-TF-14-1 блокирует external/public при непокрытом SLA; DEP-11 проверен для production IAP; interim founder sign-off не подменяет specialist | Все внешние owners |
| [ ] | REL-09 | Сформировать beta metrics report и проверить численные public launch gates 38.8 | ≥200 activated non-test; Activation ≥60%; Match coverage ≥20%; Quality dialog ≥25%; D7 ≥20%; crash-free ≥99,5%; denominator/cutoff/version опубликованы; paid conversion не используется как beta gate | ANL-04/05; REL-01–08 |
| [ ] | REL-10 | Проверить DEP-10A до organic launch и запретить paid acquisition до DEP-10B/DEP-12 | DEP-10A имеет отдельный instrumentation sign-off; paid acquisition заблокировано до 28-дневного baseline, thresholds, channel evidence и отдельного paid-growth sign-off | LIQ-01–03; GROW-01 |

## External TestFlight gate

- [ ] TF-01–14 имеют evidence.
- [ ] Подтверждены реальные moderation providers и manual fallback.
- [ ] Подтверждено полное 24/7/on-call critical coverage и пройден escalation test.
- [ ] Privacy/Support URLs, mailbox, backup restore и content review работают.
- [ ] Первый external build отправлен на TestFlight App Review только после TF-14.

## Organic public launch gate

- [ ] AS-01–22 имеют evidence или явно разрешённый AS-22 risk acceptance.
- [ ] Нет открытых P0/P1 дефектов в auth, matching, chat, safety, deletion, Restore и entitlement.
- [ ] Численные gates 38.8 пройдены либо существует новое явное PO-решение с датой и обоснованием.
- [ ] DEC-009/013/014 и DEP-01–09/10A/11 закрыты в применимых областях.
- [ ] Production IAP соответствует seller/payout/territories и Family Sharing off.
- [ ] DEP-10B/DEP-12 не требуются для органической публикации, но paid acquisition заблокировано до их закрытия.

**Evidence среза:** TBD  
**Дата завершения:** TBD  
**Production status:** NOT APPROVED  
**Public launch status:** NOT APPROVED
