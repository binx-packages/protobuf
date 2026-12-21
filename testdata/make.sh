#!/bin/sh
# Writes each .bin from its .txt with Google's protoc: what the tests
# compare BinX's encoder with. Run it again to check another protoc version.
set -eu
cd "$(dirname "$0")"
for t in small negatives full; do
  protoc --encode=binx.test.All all.proto < $t.txt > $t.bin
done
protoc --encode=binx.test.Old group.proto < group.txt > group.bin
echo "protoc $(protoc --version): wrote $(ls *.bin | tr '\n' ' ')"
