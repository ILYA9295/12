# StarDate

Репозиторий содержит backend, iOS, Admin, API contracts, migrations и IaC.

## Toolchain

| Компонент | Версия | Источник версии |
|---|---|---|
| Go | 1.26.12 | `go.mod`, `.tool-versions` |
| Node.js | 18.19.1 | `.tool-versions`, `admin/package.json` |
| npm | 9.2.0 | `admin/package.json` |
| Terraform | 1.10.5 | `.tool-versions`, `infra/terraform/.terraform-version` |
| Xcode | 16.2 | `ios/.xcode-version` |
| Swift | 6.0.3 | `ios/.swift-version` |

Установи `asdf` и `xcodes` перед начальной настройкой. Затем выполни:

```bash
asdf plugin add golang https://github.com/asdf-community/asdf-golang.git
asdf plugin add nodejs https://github.com/asdf-vm/asdf-nodejs.git
asdf plugin add terraform https://github.com/asdf-community/asdf-hashicorp.git
asdf install
npm --prefix admin ci
```

На macOS установи и выбери Xcode:

```bash
xcodes install "$(tr -d '[:space:]' < ios/.xcode-version)"
xcodes select "$(tr -d '[:space:]' < ios/.xcode-version)"
```

## Проверка

```bash
make verify
```

Команда проверяет структуру, версии Go/Node.js/npm, Go tests, race detector и `go vet`.

Полная проверка toolchain дополнительно требует Terraform и Swift:

```bash
make verify-full
```

## DEV

Запусти DEV из корня repository:

```bash
./scripts/dev-up.sh
```

Скрипт создаёт `.env` с локальными credentials и запускает PostgreSQL/PostGIS, LocalStack, API и worker. Файл `.env` исключён из Git и Docker context. Секреты не выводятся в терминал.

Проверь API:

```bash
curl --fail http://127.0.0.1:8080/api/v1/health/live
curl --fail http://127.0.0.1:8080/api/v1/health/ready
```

Запусти PostgreSQL integration tests и encrypted backup restore drill:

```bash
./scripts/test-database.sh
./scripts/dev-backup.sh
./scripts/dev-restore-drill.sh
```

Backup service выполняет `pg_dump` при старте и каждые 24 часа. Encrypted backups хранятся в `backups/dev` до 35 дней. Restore drill использует отдельный Compose project и проверяет RPO ≤24 часов и RTO ≤4 часов.

Останови DEV:

```bash
./scripts/dev-down.sh
```

Named volumes сохраняют synthetic data между запусками. Конфигурации `deploy/environments` содержат отдельные database names, buckets, secret names и KMS aliases для DEV, STAGING и PROD.

## iOS foundation

Установи XcodeGen на macOS и создай project:

```bash
mint install yonaskolb/XcodeGen@2.43.0
./scripts/ios-generate.sh
open ios/StarDate.xcodeproj
```

Запусти unit и UI tests на simulator:

```bash
xcodebuild test \
  -project ios/StarDate.xcodeproj \
  -scheme StarDate \
  -destination 'platform=iOS Simulator,name=iPhone 16'
```

Platform-independent Swift tests можно запустить на Linux:

```bash
docker run --rm -v "$PWD/ios:/package" -w /package swift:6.0.3 swift test
```

## GitHub protection и production approval

Требуются GitHub repository, GitHub CLI с admin access и AWS OIDC role. AWS role должен разрешать только нужный repository и `production` environment.

Задай публичные configuration variables после настройки AWS role:

```bash
gh variable set AWS_REGION --repo OWNER/REPOSITORY --body us-west-2
gh variable set AWS_DEPLOY_ROLE_ARN --repo OWNER/REPOSITORY --body arn:aws:iam::ACCOUNT_ID:role/stardate-production
```

Примени ruleset и environment configuration:

```bash
GITHUB_REPOSITORY=ILYA9295/12 ./scripts/configure-github.sh
```

Reviewer по умолчанию — текущий GitHub user. `PRODUCTION_REVIEWER_LOGINS` позволяет задать других reviewers.

После настройки AWS variables проверь OIDC prerequisites:

```bash
GITHUB_REPOSITORY=ILYA9295/12 ./scripts/configure-github.sh --with-oidc
```

Скрипт назначает read-only default token permissions. Ruleset требует pull request и checks `go`, `admin`, `security`, `containers`. Production environment требует ручного approval владельца. Обязательный approve PR отключён для solo workflow.

Запусти `Production OIDC smoke` вручную после успешного CI. Workflow получает AWS credentials на 15 минут через OIDC. Долгоживущие AWS keys не используются.

## Структура и ownership

Функциональные роли обозначают зоны ответственности. Они не назначают вымышленных сотрудников.

| Путь | Назначение | Владелец |
|---|---|---|
| `cmd/api` | Composition root HTTP API | Backend |
| `cmd/worker` | Composition root durable workers | Backend |
| `internal/identity` | Identity & Access | Backend / Security |
| `internal/profile` | Profile & Preferences | Backend |
| `internal/discovery` | Discovery & Matching | Backend |
| `internal/chat` | Chat и realtime contracts | Backend |
| `internal/astrology` | Astrology contracts и versioning | Backend / Astrology Content Owner |
| `internal/billing` | Billing и entitlement | Backend |
| `internal/safety` | Safety & Support | Backend / Moderation |
| `internal/privacy` | Privacy & Retention | Backend / Privacy Owner |
| `internal/analytics` | Privacy-safe Analytics | Data / Backend |
| `internal/platform` | Technical adapter contracts | Tech Lead / Backend |
| `ios` | Native SwiftUI client | iOS |
| `admin` | Closed React Admin | Admin |
| `api/openapi` | Versioned API contracts | Tech Lead / Backend |
| `migrations/postgres` | Backward-compatible DB migrations | Backend |
| `infra/terraform` | IaC candidate | DevOps |
| `deploy` | Containers, Compose и environment configuration | DevOps / Backend |
| `.github/workflows` | CI/CD workflows | DevOps |

Доменные правила принадлежат прикладным модулям. Transport и provider adapters не содержат бизнес-решений. Универсальные пакеты `common` и `util` запрещены проверкой структуры.

Правила срезов и evidence находятся в `docs/tasks/README.md`.
