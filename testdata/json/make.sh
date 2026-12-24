#!/bin/sh
# Remakes the JSON tests' files: shop.desc with Google's protoc, then each
# case's binary and Go's protojson output (make.go). Needs protoc and Go.
set -eu
cd "$(dirname "$0")"
inc=$(dirname "$(dirname "$(command -v protoc)")")/include
protoc -I . -I "$inc" --include_imports --descriptor_set_out=shop.desc shop.proto old.proto
go run make.go
echo "wrote $(ls *.bin *.json | tr '\n' ' ')"
