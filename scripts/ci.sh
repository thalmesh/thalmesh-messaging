#!/usr/bin/env bash
# The whole check, for CI (.github/workflows/ci.yml) or a local run:
#   tools -> generated code up to date -> buf lint + breaking -> Go, C#, Swift tests
#   -> C# native AOT smoke.
# Needs: go 1.26, swift 6, git, curl, unzip, tar, shasum. The .NET SDK is
# Microsoft's official build, downloaded by scripts/tools.sh into .tools/dotnet;
# NuGet packages go to .tools/nuget-packages, never the machine-wide cache, so
# lock-file hashes always come from nuget.org packages (see nuget.config).
# Env:
#   THALMESH_BREAKING_AGAINST git ref to compare protos with (default: origin/main).
#                             A ref that does not resolve fails the run; skip the
#                             check explicitly with THALMESH_SKIP=breaking.
#   THALMESH_SKIP             space-separated steps to skip: go csharp swift aot breaking
set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
cd "$root"
export PATH="$root/.tools/bin:$PATH"
export DOTNET_CLI_TELEMETRY_OPTOUT=1 DOTNET_NOLOGO=1 DOTNET_SKIP_FIRST_TIME_EXPERIENCE=1
export DOTNET_ROOT="$root/.tools/dotnet"
export NUGET_PACKAGES="$root/.tools/nuget-packages"
dotnet="$DOTNET_ROOT/dotnet"
against="${THALMESH_BREAKING_AGAINST:-origin/main}"
skip=" ${THALMESH_SKIP:-} "

step() { printf '\n== %s\n' "$*"; }
skipped() { [[ "$skip" == *" $1 "* ]]; }

step tools
scripts/tools.sh

step "generated code is up to date"
scripts/gen.sh
if ! git diff --quiet -- . || [ -n "$(git ls-files --others --exclude-standard)" ]; then
  git status --short
  echo "ci: generated code differs from the commit; run scripts/gen.sh and commit" >&2
  exit 1
fi

step "buf lint"
buf lint

if ! skipped breaking; then
  step "buf breaking against $against"
  if ! git rev-parse --verify --quiet "$against^{commit}" >/dev/null; then
    echo "ci: breaking-change base $against does not resolve; fetch it or set THALMESH_SKIP=breaking" >&2
    exit 1
  fi
  if git cat-file -e "$against:proto" 2>/dev/null; then
    buf breaking --against ".git#ref=$against,subdir=proto"
  else
    echo "$against has no proto/ yet; nothing to compare"
  fi
fi

if ! skipped go; then
  step "go"
  go mod tidy -diff
  go vet ./...
  go test ./...
  (cd tools/subjectgen && go mod tidy -diff && go vet ./...)
fi

if ! skipped csharp; then
  step "csharp"
  "$dotnet" --version
  "$dotnet" restore csharp/Thalmesh.Messaging.slnx --locked-mode
  "$dotnet" test csharp/Thalmesh.Messaging.slnx -c Release --no-restore -nodeReuse:false -p:UseSharedCompilation=false
fi

if ! skipped aot; then
  step "csharp native AOT smoke"
  rid="$("$dotnet" --info | awk '/ RID:/ {print $2; exit}')"
  out="$root/csharp/AotSmoke/publish/$rid"
  "$dotnet" publish csharp/AotSmoke -c Release -r "$rid" -o "$out" -nodeReuse:false -p:UseSharedCompilation=false
  # Parses, compares and prints (ToString) every golden case under native AOT.
  "$out/AotSmoke" "$root"
fi

if ! skipped swift; then
  step "swift"
  swift test
fi

step "tree unchanged by the run"
if ! git diff --quiet -- . || [ -n "$(git ls-files --others --exclude-standard)" ]; then
  git status --short
  echo "ci: the run changed tracked files (lock files?); commit the result" >&2
  exit 1
fi

step "ci passed"
