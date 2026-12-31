#!/bin/sh
# Claude Code hooks, configured in .claude/settings.json.
#   format  after an edit: format the edited Go file and check its code rules
#   check   before Claude finishes: run `task check`
# Exit code 2 sends stderr back to Claude.
set -u
cd "$CLAUDE_PROJECT_DIR" || exit 1
input=$(cat)

case "${1:-}" in
format)
	# Edit and Write send file_path. Hashline sends file, which can be relative to the session folder.
	file=$(printf '%s' "$input" | jq -r '.cwd as $cwd | .tool_input | (.file_path // .file // empty)
		| if startswith("/") then . else "\($cwd)/\(.)" end')
	case "$file" in
	"$CLAUDE_PROJECT_DIR"/*.go) ;;
	*) exit 0 ;;
	esac
	[ -f "$file" ] || exit 0
	output=$(mise exec -- task -x fmt:file -- "$file" 2>&1) &&
		output=$(CLAUDECODE=1 mise exec -- task -x rules -- "$file" 2>&1) && exit 0
	;;
check)
	# Nothing to check before the Go module exists.
	[ -f go.mod ] || exit 0
	# Claude was already sent back once. Let it finish and report what still fails.
	[ "$(printf '%s' "$input" | jq -r '.stop_hook_active')" = true ] && exit 0
	output=$(mise exec -- task -x check 2>&1) && exit 0
	;;
*)
	echo "usage: hook.sh format|check" >&2
	exit 1
	;;
esac

printf '%s\n' "$output" | grep -v '^task: Failed to run task' | awk '
	NR <= 100 { print }
	END { if (NR > 100) print NR - 100 " more lines. Run: task -x check" }' >&2
exit 2
