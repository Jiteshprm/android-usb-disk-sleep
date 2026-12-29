#!/bin/sh
# Builds spin for the box: build/arm/spin and build/arm64/spin. Needs Go 1.21 or later, on any computer.
set -e
cd "$(dirname "$0")"
for arch in arm arm64; do
  CGO_ENABLED=0 GOOS=linux GOARCH=$arch GOARM=7 go build -trimpath -ldflags='-s -w' -o "build/$arch/spin" .
  echo "build/$arch/spin"
done
