#!/usr/bin/env bash
# End-to-end check: build a fresh application module that installs this package
# from the working tree, run `go run . ziggy:generate --types` in it, diff the
# output against testdata/e2e-ziggy.{js,d.ts}, and run ziggy-js against it.
#
# Set UPDATE=1 to rewrite the expected files.
set -euo pipefail

root="$(cd "$(dirname "$0")/../.." && pwd)"
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT

cd "$work"
go mod init example.com/app >/dev/null 2>&1
cp "$root/tests/e2e/app/main.go.tmpl" main.go
go mod edit -replace "github.com/tighten/ziggy-go=$root"
go get github.com/tighten/ziggy-go go.laravel.com >/dev/null 2>&1
go mod tidy >/dev/null 2>&1

APP_URL=http://localhost:8000 APP_KEY="base64:$(head -c 32 /dev/urandom | base64)" \
    go run . ziggy:generate --types

if [[ "${UPDATE:-}" == 1 ]]; then
    cp resources/js/ziggy.js "$root/testdata/e2e-ziggy.js"
    cp resources/js/ziggy.d.ts "$root/testdata/e2e-ziggy.d.ts"
    echo "Rewrote testdata/e2e-ziggy.{js,d.ts}."
    exit 0
fi

diff -u "$root/testdata/e2e-ziggy.js" resources/js/ziggy.js
diff -u "$root/testdata/e2e-ziggy.d.ts" resources/js/ziggy.d.ts
echo "End-to-end output matches the expected files."
