#!/usr/bin/env sh
set -eu

go list -m -f '{{.Dir}}/docs/site' github.com/florinp/tungsten
