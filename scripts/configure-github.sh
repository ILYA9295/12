#!/usr/bin/env bash
set -euo pipefail

root_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$root_dir"

fail() {
	printf 'FAIL: %s\n' "$*" >&2
	exit 1
}

command -v gh >/dev/null 2>&1 || fail "GitHub CLI is required"
command -v jq >/dev/null 2>&1 || fail "jq is required"
[[ "${GITHUB_REPOSITORY:-}" =~ ^[^/]+/[^/]+$ ]] || fail "GITHUB_REPOSITORY must use owner/repository"
[[ "${PRODUCTION_REVIEWER_LOGINS:-}" =~ ^[A-Za-z0-9-]+(,[A-Za-z0-9-]+)*$ ]] || fail "PRODUCTION_REVIEWER_LOGINS must contain comma-separated GitHub usernames"

repo="$GITHUB_REPOSITORY"
gh variable get AWS_REGION --repo "$repo" >/dev/null
gh variable get AWS_DEPLOY_ROLE_ARN --repo "$repo" >/dev/null

reviewers='[]'
IFS=',' read -r -a logins <<< "$PRODUCTION_REVIEWER_LOGINS"
for login in "${logins[@]}"; do
	reviewer_id="$(gh api "users/$login" --jq .id)"
	[[ "$reviewer_id" =~ ^[0-9]+$ ]] || fail "GitHub returned an invalid reviewer ID"
	reviewers="$(jq --argjson id "$reviewer_id" '. + [{"type":"User","id":$id}]' <<< "$reviewers")"
done

gh api --method PUT "repos/$repo/actions/permissions/workflow" \
	-f default_workflow_permissions=read \
	-F can_approve_pull_request_reviews=false >/dev/null

ruleset_id="$(gh api "repos/$repo/rulesets" --jq '.[] | select(.name == "main protection") | .id' | sed -n '1p')"
if [[ -n "$ruleset_id" ]]; then
	gh api --method PUT "repos/$repo/rulesets/$ruleset_id" \
		--input .github/repository/ruleset-main.json >/dev/null
else
	gh api --method POST "repos/$repo/rulesets" \
		--input .github/repository/ruleset-main.json >/dev/null
fi

jq -n --argjson reviewers "$reviewers" '{
	wait_timer: 0,
	prevent_self_review: true,
	reviewers: $reviewers,
	deployment_branch_policy: {
		protected_branches: true,
		custom_branch_policies: false
	}
}' | gh api --method PUT "repos/$repo/environments/production" --input - >/dev/null

printf 'PASS: read-only token default, main protection and production reviewer approval configured\n'
