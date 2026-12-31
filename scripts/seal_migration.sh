#!/bin/sh
# Seal every migration, in development and production. A sealed migration is never changed again:
#   .sqlfluffignore        sqlfluff no longer formats or lints it
#   sealed.sha256          "check" fails if it is changed, whichever tool changed it
#   .claude/settings.json  Claude cannot edit it with its built-in tools
# Existing entries are kept.
# Usage: seal_migration.sh [check]
#   check  only check that sealed migrations are unchanged. Exit code 1 if not
set -eu
cd "$(dirname "$0")/.."
ignore=.sqlfluffignore
settings=.claude/settings.json
sums=assets/migrations/sealed.sha256

check() {
	[ -f "$sums" ] || return 0
	changed=$(LC_ALL=C sha256sum --check --quiet "$sums" 2>/dev/null | sed 's/: FAILED.*//')
	[ -n "$changed" ] || return 0
	echo "$changed" | while read -r file; do
		echo "$file: a sealed migration was changed or deleted. Restore it, and put the change in a new migration"
	done
	return 1
}

check || exit 1
[ "${1:-}" != check ] || exit 0

[ -f "$ignore" ] || echo '# Migrations are added by task sql:seal.' >"$ignore"
for file in assets/migrations/*/*.sql; do
	[ -f "$file" ] || continue
	if ! grep -qxF "$file" "$ignore"; then
		# Do not join the entry to a last line without a newline.
		[ -z "$(tail -c 1 "$ignore")" ] || echo >>"$ignore"
		echo "$file" >>"$ignore"
		echo "ignored by sqlfluff: $file"
	fi

	if ! { [ -f "$sums" ] && grep -qF "  $file" "$sums"; }; then
		sha256sum "$file" >>"$sums"
		echo "checksum saved: $file"
	fi

	if [ ! -f "$settings" ]; then
		mkdir -p .claude
		echo '{}' >"$settings"
	fi
	rule="Edit(/$file)"
	if ! jq -e --arg rule "$rule" '.permissions.deny // [] | index([$rule])' "$settings" >/dev/null; then
		updated=$(jq --arg rule "$rule" '.permissions.deny += [$rule]' "$settings")
		printf '%s\n' "$updated" >"$settings"
		echo "locked for Claude: $file"
	fi
done
