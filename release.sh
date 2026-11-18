#!/usr/bin/env bash
# Asks the Go module proxy to fetch a tagged version so it's available to
# `go get` and shows up on pkg.go.dev. Push the tag first:
#   git tag v0.9.0 && git push origin v0.9.0 && ./release.sh v0.9.0
set -euo pipefail

version="${1:?usage: ./release.sh vX.Y.Z}"
GOPROXY=proxy.golang.org go list -m "github.com/spcoder/rumble@${version}"
