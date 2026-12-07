#!/bin/sh
# The two benchmarks, for this machine's Docker (linux) and as static ARMv7 binaries for the devices: out/bin/.
set -e
cd "$(dirname "$0")"
D=$PWD
docker run --rm -v "$D":/w -v eink-gomod:/go/pkg/mod -v eink-gocache:/root/.cache/go-build -w /w/cmd/stardict golang:1.26 sh -c '
  [ -f go.mod ] || { go mod init stardictbench >/dev/null 2>&1; go get github.com/ianlewis/go-dictzip@latest; }
  go mod tidy >/dev/null
  CGO_ENABLED=0 go build -trimpath -o /w/out/bin/stardict-linux .
  CGO_ENABLED=0 GOOS=linux GOARCH=arm GOARM=7 go build -trimpath -ldflags "-s -w" -o /w/out/bin/stardict-armv7 .'
docker run --rm -v "$D":/w -v eink-dict-cargo:/usr/local/cargo/registry -w /w/cmd/odict eink-rust:1.96 sh -c '
  cargo build -q --release && cp target/release/odict-bench /w/out/bin/odict-linux
  CARGO_TARGET_ARMV7_UNKNOWN_LINUX_MUSLEABIHF_LINKER=rust-lld RUSTFLAGS="-C target-feature=+neon" \
    cargo build -q --release --target armv7-unknown-linux-musleabihf
  cp target/armv7-unknown-linux-musleabihf/release/odict-bench /w/out/bin/odict-armv7'
ls -l out/bin
