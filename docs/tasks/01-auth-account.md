# Slice 1 — Auth/account

**Статус среза:** NOT STARTED  
**Связь:** DEV-03; ADR D-01/02/03/06/07/11  
**Роли:** Backend, iOS, Security, QA  
**Предыдущий срез:** [`00-foundation.md`](00-foundation.md)  
**Следующий срез:** [`02-profile-birth-location-photos.md`](02-profile-birth-location-photos.md)

## Цель

Реализовать регистрацию и вход через Apple и email magic link, безопасные sessions, age gate 18+, legal/consent registry и базовый account deletion flow.

## Предусловия

- Foundation gate выполнен.
- DEP-04–07 открыты: adapters/test doubles допускаются, production readiness зависит от фактических providers и документов.
- Email не является ключом автоматического объединения аккаунтов.
- Delete account и Support должны быть доступны при любом reacceptance scope.

## Pre-implementation artifacts

- [ ] Scope note: FR-AUTH-01–04, FR-SET-01/02, UF-01/02/17 и связанные AC.
- [ ] Data-model diff: account, auth identifier, challenge, session family, consent, deletion request и RC classes.
- [ ] OpenAPI diff: auth, refresh/logout, consent, deletion и safe errors.
- [ ] Security contract: access/refresh TTL, algorithms, key rotation, reauth, Keychain accessibility и rate limits.
- [ ] Transaction rules: identifier uniqueness, challenge consume, refresh reuse, deletion workflow и idempotency.
- [ ] Acceptance trace matrix: Apple/email/conflict/reuse/age/offline/deletion cases.
- [ ] ADR для session/security contract либо ссылка на утверждённый slice decision.

## Задачи

| Статус | ID | Задача и результат | Критерий приёмки | Зависимости |
|---|---|---|---|---|
| [ ] | AUTH-01 | Реализовать account/auth identifier модель с уникальными активными Apple subject и verified email | Повторный вход не создаёт дубль; один identifier не связан с двумя ACTIVE accounts; automatic merge отсутствует | FND-04/05 |
| [ ] | AUTH-02 | Реализовать Sign in with Apple с серверной проверкой identity payload, audience, issuer, signature и expiry | Валидный payload создаёт/находит аккаунт; invalid/expired/wrong audience отклоняется; cancel не создаёт аккаунт | AUTH-01; DEP-06 для production |
| [ ] | AUTH-03 | Реализовать magic-link challenges: hashed secret, TTL 15 минут, одноразовость, resend 60 секунд и universal-link fallback | Повтор/expiry отклоняется; ≤5 писем/email/час и ≤20 requests/IP/час; error не раскрывает аккаунт; raw secret отсутствует в БД/логах | AUTH-01; FND-06; DEP-05/07 |
| [ ] | AUTH-04 | Реализовать sessions, refresh rotation, reuse revocation, Logout current/all и проверку аккаунтных ограничений при refresh | Reuse отзывает session family; logout current не завершает другие sessions; logout all отзывает все; revoked/deleted/banned не обновляет session | AUTH-01–03 |
| [ ] | AUTH-05 | Реализовать age gate 18+ по LA, включая день 18-летия и правило 29 февраля | 18 лет в текущий день допускается; underage получает только Delete/Support; DOB отсутствует в analytics/logs | AUTH-01 |
| [ ] | AUTH-06 | Реализовать legal/consent registry, версии документов и document-specific enforcement | Сохраняются version/accepted_at/scope; material astrology update останавливает только astrology processing; Delete/Support остаются доступными | AUTH-01; DEP-04 |
| [ ] | AUTH-07 | Реализовать iOS Auth/Email sent/Age gate/Underage и безопасные error states | Все Loading/Empty/Error/Offline states работают; universal link без приложения не создаёт browser session; accessibility checks пройдены | AUTH-02–06; FND-07 |
| [ ] | AUTH-08 | Реализовать `AUTH_IDENTIFIER_CONFLICT`, привязку/отвязку методов и Support ownership flow | Привязка требует fresh auth ≤5 минут; конфликт не меняет аккаунты и не раскрывает чужой identifier; последний метод не отвязывается | AUTH-02–04; DEP-09 |
| [ ] | AUTH-09 | Реализовать базовый deletion entry point: reauth, DELETE confirmation, immediate hide/revoke/deny и durable deletion workflow | Повтор идемпотентен; профиль сразу скрыт, sessions отозваны, новые сообщения запрещены; active subscription warning показан; полный cleanup передаётся в PRV-задачи | AUTH-04/06; FND-06; DEV-22 |

## Gate среза

- [ ] AC-AUTH-01–04 и дополнительные auth AC пройдены.
- [ ] Apple/email/conflict/reuse/logout/underage scenarios проверены end-to-end.
- [ ] Sensitive identifiers, secrets и DOB отсутствуют в analytics/logs.
- [ ] Account deletion немедленно скрывает профиль и отзывает sessions; provider cleanup остаётся отдельной задачей.
- [ ] Production integrations не помечены готовыми без DEP-04–07 evidence.

**Evidence среза:** TBD  
**Дата завершения:** TBD  
**Разрешённый следующий шаг:** PRF-01.
