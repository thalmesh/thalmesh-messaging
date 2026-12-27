#!/usr/bin/env bash
# Downloads the pinned code generators and the official .NET SDK into
# .tools/ (never system-wide) and verifies them: buf and protoc by SHA-256,
# the .NET SDK by the SHA-512 Microsoft publishes in its release metadata,
# swift-protobuf by commit, protoc-gen-go through the Go checksum database.
# Idempotent: a tool already at its pinned version is kept.
# Usage: scripts/tools.sh   then   export PATH="$PWD/.tools/bin:$PATH"
set -euo pipefail

BUF_VERSION=1.76.0
PROTOC_VERSION=37.1
PROTOC_GEN_GO_VERSION=v1.36.12
SWIFT_PROTOBUF_VERSION=1.44.0
SWIFT_PROTOBUF_COMMIT=d872f9c7082449ce9319f7c427afc411422be4de
# Must match global.json's feature band. Hashes: SHA-512 from
# https://builds.dotnet.microsoft.com/dotnet/release-metadata/10.0/releases.json
DOTNET_SDK_VERSION=10.0.405

root="$(cd "$(dirname "$0")/.." && pwd)"
tools="$root/.tools"
bin="$tools/bin"
mkdir -p "$bin" "$tools/dl"

# buf: from the release's sha256.txt. protoc: computed from the release
# assets when pinned (GitHub publishes no checksum file for protoc).
case "$(uname -s)/$(uname -m)" in
  Darwin/arm64)
    buf_asset=buf-Darwin-arm64; buf_sha=e911a56bc976944429e4435e754a7bcd2431354e797be622eeed891611f2664c
    protoc_asset=protoc-$PROTOC_VERSION-osx-aarch_64.zip; protoc_sha=54960dc0dd71d714d653ec2050bd3f3b0e8393f4c3f174dffc89445e5cee601f
    dotnet_rid=osx-arm64; dotnet_sha512=4930fde3d05c805ea811953d18fdad639dc5b06d865a24a5cbfa19552ec136b5cd30795d73c9cac5df4ec7e3f8c9236df154d2edb3ee3adbee0156f674cf4543 ;;
  Darwin/x86_64)
    buf_asset=buf-Darwin-x86_64; buf_sha=53ebb24b13a1d9073c1b0880d4becf506409188d5a7292c1b093c5fc51e2c4a6
    protoc_asset=protoc-$PROTOC_VERSION-osx-x86_64.zip; protoc_sha=47eb86a5ea0eed207916b81534774ab046036a66c2678cc3c2310c41cda9c2ed
    dotnet_rid=osx-x64; dotnet_sha512=7bfabbb3225bf94932bbc22e2bd736b4198c4411845de25e0f20c890acc018d3748932e243110a378d328e4fef46869e484d74078b180fbf596f5ded22db77e5 ;;
  Linux/x86_64)
    buf_asset=buf-Linux-x86_64; buf_sha=a5207dc47826c273d84ce310b803e802c44d5de7d00e999ab3f240905696a0b8
    protoc_asset=protoc-$PROTOC_VERSION-linux-x86_64.zip; protoc_sha=46f17ec11a31c78aee697c1e588924b8a3c85d72ffbd10690f6b617a331e4bd8
    dotnet_rid=linux-x64; dotnet_sha512=04194d97c08e371b9a91fa0617ad23dc6b228d3f7c776201c01af1433d569f95f3f30c88c6617c3bbc70f54eb8b4c4333a8b02bdb3ec80fb684dce54e2a37da5 ;;
  Linux/aarch64)
    buf_asset=buf-Linux-aarch64; buf_sha=fdb1d5ab6aedbc5b87974e6266ac45c34335fc68675682809871185d0df8ed49
    protoc_asset=protoc-$PROTOC_VERSION-linux-aarch_64.zip; protoc_sha=9a7af4dd2e1fbfd72d84cf8c98733198d0aae28966871e57dca5e90236cc7462
    dotnet_rid=linux-arm64; dotnet_sha512=edd11c67120c01ca567547f5eaf018fbff6dad7f3bf09b2528b81f4e52c99aec931be3a486552578b988937ef3fabf7a097e9d9fdc91473c79503ae3cee8d7bb ;;
  *) echo "tools.sh: unsupported platform $(uname -s)/$(uname -m)" >&2; exit 1 ;;
esac

stamp_ok() { [ -f "$tools/$1.version" ] && [ "$(cat "$tools/$1.version")" = "$2" ]; }
stamp() { echo "$2" > "$tools/$1.version"; }

# verify FILE HASH [BITS]: exits non-zero on mismatch (SHA-256 by default).
verify() {
  local got
  got="$(shasum -a "${3:-256}" "$1" | awk '{print $1}')"
  if [ "$got" != "$2" ]; then
    echo "tools.sh: checksum mismatch for $1: got $got, want $2" >&2
    exit 1
  fi
}

if ! stamp_ok buf "$BUF_VERSION-$buf_sha"; then
  curl -fsSL -o "$tools/dl/$buf_asset" "https://github.com/bufbuild/buf/releases/download/v$BUF_VERSION/$buf_asset"
  verify "$tools/dl/$buf_asset" "$buf_sha"
  install -m 0755 "$tools/dl/$buf_asset" "$bin/buf"
  stamp buf "$BUF_VERSION-$buf_sha"
fi

if ! stamp_ok protoc "$PROTOC_VERSION-$protoc_sha"; then
  curl -fsSL -o "$tools/dl/$protoc_asset" "https://github.com/protocolbuffers/protobuf/releases/download/v$PROTOC_VERSION/$protoc_asset"
  verify "$tools/dl/$protoc_asset" "$protoc_sha"
  mkdir -p "$tools/protoc"
  unzip -oq "$tools/dl/$protoc_asset" -d "$tools/protoc"
  ln -sf "$tools/protoc/bin/protoc" "$bin/protoc"
  stamp protoc "$PROTOC_VERSION-$protoc_sha"
fi

if ! stamp_ok protoc-gen-go "$PROTOC_GEN_GO_VERSION"; then
  # go install checks the module against sum.golang.org (GOSUMDB default).
  GOBIN="$bin" GOFLAGS=-mod=mod go install "google.golang.org/protobuf/cmd/protoc-gen-go@$PROTOC_GEN_GO_VERSION"
  stamp protoc-gen-go "$PROTOC_GEN_GO_VERSION"
fi

if ! stamp_ok protoc-gen-swift "$SWIFT_PROTOBUF_COMMIT"; then
  src="$tools/src/swift-protobuf"
  if [ ! -d "$src" ]; then
    git clone -q --branch "$SWIFT_PROTOBUF_VERSION" https://github.com/apple/swift-protobuf.git "$src"
  fi
  git -C "$src" fetch -q origin "$SWIFT_PROTOBUF_COMMIT"
  git -C "$src" checkout -q --detach "$SWIFT_PROTOBUF_COMMIT"
  if [ "$(git -C "$src" rev-parse HEAD)" != "$SWIFT_PROTOBUF_COMMIT" ]; then
    echo "tools.sh: swift-protobuf is not at $SWIFT_PROTOBUF_COMMIT" >&2
    exit 1
  fi
  swift build -c release --package-path "$src" --product protoc-gen-swift
  ln -sf "$src/.build/release/protoc-gen-swift" "$bin/protoc-gen-swift"
  stamp protoc-gen-swift "$SWIFT_PROTOBUF_COMMIT"
fi

if ! stamp_ok dotnet "$DOTNET_SDK_VERSION-$dotnet_rid"; then
  archive="dotnet-sdk-$DOTNET_SDK_VERSION-$dotnet_rid.tar.gz"
  curl -fsSL -o "$tools/dl/$archive" "https://builds.dotnet.microsoft.com/dotnet/Sdk/$DOTNET_SDK_VERSION/$archive"
  verify "$tools/dl/$archive" "$dotnet_sha512" 512
  mkdir -p "$tools/dotnet"
  tar -xzf "$tools/dl/$archive" -C "$tools/dotnet"
  stamp dotnet "$DOTNET_SDK_VERSION-$dotnet_rid"
fi

echo "tools ready in $bin"
