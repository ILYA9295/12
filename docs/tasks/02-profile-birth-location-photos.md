# Slice 2 — Profile, birth data, location и photos

**Статус среза:** NOT STARTED  
**Связь:** DEV-04–07; ADR D-03/06/07/11  
**Роли:** Backend, iOS, Moderation, Security/Privacy, QA  
**Предыдущий срез:** [`01-auth-account.md`](01-auth-account.md)  
**Следующий срез:** [`03-astrology.md`](03-astrology.md)

## Цель

Реализовать Astrology-forward профиль, взаимные preferences, глобальные birth data, discovery location и безопасный жизненный цикл фотографий.

## Предусловия

- Auth gate выполнен.
- DOB, geocoded birth place и versioned astrology consent обязательны для complete profile; birth time optional; Skip astrology отсутствует.
- DEP-02/03/04/09 открыты. Provider adapters/test doubles допускаются; реальный UGC требует настоящего moderation-контура.
- Лос-Анджелес — маркетинговый фокус, не geofence.

## Pre-implementation artifacts

- [ ] Scope note: FR-PROF/PREF, UF-03–07, DEC-002/006 и связанные AC.
- [ ] Data-model diff: public/private/restricted fields, place data, photo objects, provider metadata и RC classes.
- [ ] OpenAPI diff: profile/preferences/places/uploads/moderation outcomes и safe errors.
- [ ] Transaction rules: profile completion, photo replacement, Approved count, deletion tasks и provider retries.
- [ ] Privacy review: geocoder без DOB/time, EXIF stripping, signed URLs и evidence isolation.
- [ ] Acceptance trace matrix: completion, DST, approximate location, upload/replace/appeal/delete cases.
- [ ] ADR для provider/media решений либо `NOT REQUIRED`.

## Задачи

| Статус | ID | Задача и результат | Критерий приёмки | Зависимости |
|---|---|---|---|---|
| [ ] | PRF-01 | Реализовать profile/preferences модели, server validation, inclusive matching tags, intentions и UNKNOWN lifestyle semantics | SELF_DESCRIBED требует явные matching tags; orientation не становится hard filter; UNKNOWN проходит lifestyle filter; Premium expiry сохраняет, но отключает lifestyle constraints | AUTH; FND-04/05 |
| [ ] | PRF-02 | Реализовать Astrology-forward completion: DOB, geocoded birth place и consent обязательны; birth time optional; Skip отсутствует | Пустое/default place или отсутствующий consent даёт `profile_complete=false`; requested Discovery недоступен; `profile_completed` создаётся только после server confirmation | AUTH-05/06; PRF-01/03 |
| [ ] | PRF-03 | Реализовать `PlaceSearch` и `TimeZoneResolver` adapters, global places с 1900, IANA/tzdata, DST gap/ambiguity и provider test doubles | Место выбирается из provider results; DST gap отклоняется, ambiguous time требует offset; geocoder не получает DOB/time; tzdata version сохраняется | FND-05/06; DEP-02 |
| [ ] | PRF-04 | Реализовать discovery city/current location, approximate/denied/manual flows, staleness и server `distance_display_type` | Denied ведёт к ручному geocoded city; координата старше 7 дней требует подтверждения; backend использует км, UI miles; approximate/stale возвращает `DISCOVERY_CITY`; LA не ограничивает регистрацию | PRF-03 |
| [ ] | PRF-05 | Реализовать signed upload в приватное storage, раздельные profile/evidence buckets, object metadata и orphan detection | URL короткоживущий и авторизованный; originals непубличны; evidence недоступно через общий CDN; повтор upload completion идемпотентен | FND-03/06; DEP-09 |
| [ ] | PRF-06 | Реализовать media worker: magic bytes, decode, MIME, HEIC policy, EXIF/GPS stripping и derivatives | Недекодируемый/неподдерживаемый файл получает `REJECTED_TECHNICAL`; derivatives и provider payload не содержат EXIF/GPS; original не выдаётся | PRF-05 |
| [ ] | PRF-07 | Реализовать photo moderation lifecycle, replacement, repeat review, removal, Appeal и Approved count recalculation | Pending непубличен; rejected replacement сохраняет старое Approved; удаление при остатке <2 исключает Discovery, но сохраняет chat; Appeal REVERSED требует повторного Approved | PRF-06; DEP-03 |
| [ ] | PRF-08 | Реализовать iOS onboarding/edit/drafts/permissions/photo UI со всеми loading/error/offline states | Сохранённый сервером профиль не теряется при сбое; draft локален; offline не заявляет успех; Dynamic Type/VoiceOver/Reduce Motion проверены | PRF-01–07; FND-07 |
| [ ] | PRF-09 | Настроить lifecycle deletion для removed/superseded/orphan/incomplete uploads и provider copies | Каждый object имеет due_at/tasks; REMOVED/SUPERSEDED/REJECTED_TECHNICAL удаляются в active systems в течение 24h без hold; retry не дублирует side effects; evidence сохраняется только по approved RC | PRF-05–07; AUTH-09; DEC-013/DEP-04/09 |

## Gate среза

- [ ] AC-PROF/PREF/location/photo и AC-DEC-002/006 пройдены.
- [ ] Complete profile невозможен без обязательных birth data/consent и двух Approved photos.
- [ ] Геокодер не получает DOB/time; derivatives/provider payload не содержат EXIF/GPS.
- [ ] Photo replacement/moderation/deletion/appeal scenarios проверены end-to-end.
- [ ] Реальный UGC не публикуется на основании deterministic fake moderation.
- [ ] Production readiness зависимых модулей не заявлен без DEP-02/03/04/09.

**Evidence среза:** TBD  
**Дата завершения:** TBD  
**Разрешённый следующий шаг:** AST-01.
