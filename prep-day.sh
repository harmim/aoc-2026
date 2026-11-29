#!/usr/bin/env bash
set -euo pipefail

if [[ $# != 1 || ! ${1:-} =~ ^([1-9]|0[1-9]|1[0-9]|2[0-5])$ ]]; then
    echo "Usage: $0 DAY (1–25)" >&2
    exit 2
fi

cd -- "$(dirname -- "$0")"
day=$((10#$1))
printf -v nn '%02d' "$day"
mkdir -p "day$nn" input input-test

if [[ ! -e day$nn/main.go ]]; then
    if [[ ! -e day$nn/solve.go ]]; then
        cat > "day$nn/solve.go" <<'EOF'
package main

func part1(input string) string {
	return "TODO"
}

func part2(input string) string {
	return "TODO"
}
EOF
    fi

    cat > "day$nn/main.go" <<EOF
package main

import "aoc-2026/internal/aoc"

func main() {
	aoc.Run("$nn", part1, part2)
}
EOF
fi
: >> "input-test/$nn.txt"
echo "Day $nn ready in day$nn/"

input="input/$nn.txt"
if [[ -e $input ]]; then
    exit 0
fi
if [[ ! -s .session ]]; then
    echo "For personal input, save it to $input or add your session cookie to .session and rerun."
    exit 0
fi

session=$(<.session)
if [[ ! $session =~ ^[[:alnum:]]+$ ]]; then
    echo "Expected the session cookie value on a single line in .session." >&2
    exit 1
fi
tmp=$(mktemp "input/.day$nn.XXXXXX")
trap 'rm -f -- "$tmp"' EXIT
# Pass the session on stdin so it stays out of curl's command line.
status=$(printf 'Cookie: session=%s\n' "$session" | curl --disable --fail --silent --show-error \
    --max-time 30 --header @- --output "$tmp" --write-out '%{http_code}' \
    "https://adventofcode.com/2026/day/$day/input")
if [[ $status != 200 || ! -s $tmp ]]; then
    echo "Could not download day $nn input (HTTP $status)." >&2
    exit 1
fi
ln "$tmp" "$input"
echo "Saved personal input to $input"
