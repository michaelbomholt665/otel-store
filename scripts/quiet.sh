#!/bin/sh
# Run one command and report the result by exit code:
#   0  passed: print nothing
#   1  found problems: print only the problems
#   2  could not finish: print the command, its exit code and the cause
# Usage: quiet.sh <findings> <command> [args]
#   <findings>  the exit code the command uses for problems,
#               "list" when it exits 0 and prints the files that are not formatted,
#               or "none" when every failure means that it could not finish
set -u

# When several problems in a row are in the same file, print the path and a repeated message only once.
show() {
	printf '%s\n' "$1" | awk '
		/^#/ { last = "" }
		match($0, /^[^ :]+:[0-9]+:/) {
			path = substr($0, 1, index($0, ":") - 1)
			place = substr($0, length(path) + 1)
			match(place, /^:[0-9]+:([0-9]+:)?/)
			message = substr(place, RLENGTH + 1)
			if (path == last) {
				if (message == said) place = substr(place, 1, RLENGTH - 1)
				said = message
				printf "%*s%s\n", length(path), "", place
				next
			}
			last = path
			said = message
		}
		{ print }'
}

findings=$1
shift
output=$("$@" 2>&1)
code=$?

# go run always exits 1 and prints the real exit code on the last line.
if [ "$code" -ne 0 ] && [ "$1 ${2:-}" = "go run" ]; then
	real=$(printf '%s\n' "$output" | sed -n '$s/^exit status \([0-9]*\)$/\1/p')
	if [ -n "$real" ]; then
		code=$real
		output=$(printf '%s\n' "$output" | sed '$d')
	fi
fi

if [ "$code" -eq 0 ]; then
	[ "$findings" = list ] && [ -n "$output" ] || exit 0
	printf '%s\n' "$output" | sed 's/^/not formatted (run `task fmt`): /'
	exit 1
fi
if [ "$code" = "$findings" ]; then
	show "$output"
	exit 1
fi
printf 'could not finish: %s (exit %s)\n' "$*" "$code"
show "$output"
exit 2
