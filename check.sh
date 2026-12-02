#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/student-service"
go vet ./...
go test -race -v -coverprofile=coverage.out ./...
go tool cover -func=coverage.out | tail -1
dist=$(mktemp -d)
trap 'rm -rf "$dist"' EXIT
for target in linux/amd64 darwin/arm64 windows/amd64; do
 os=${target%/*}; arch=${target#*/}; suffix=
 if [[ "$os" == windows ]]; then suffix=.exe; fi
 name="student-service-$os-$arch$suffix"
 GOOS="$os" GOARCH="$arch" CGO_ENABLED=0 go build -trimpath -o "$dist/$name" ./cmd
 printf '%s: ' "$name"
 file -b "$dist/$name" | cut -d, -f1-2
done
