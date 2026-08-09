#!/usr/bin/env bash
# Development-only live Git merge-driver smoke (real mergiraf + LLM).
# Not part of make test / CI. Requires GROQ_API_KEY (or Ollama) + mergiraf on PATH.
#
# Seed files: test/fixtures/git-smoke/{base,main,other}.ts + gitattributes
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

FIX="${ROOT}/test/fixtures/git-smoke"
for f in base.ts main.ts other.ts gitattributes; do
  if [[ ! -f "${FIX}/${f}" ]]; then
    echo "smoke-git-driver: missing fixture ${FIX}/${f}" >&2
    exit 1
  fi
done

if [[ -f .env ]]; then
  set -a
  # shellcheck disable=SC1091
  source .env
  set +a
fi

if [[ -z "${GROQ_API_KEY:-}" ]] && [[ -z "${OLLAMA_ENDPOINT:-}" ]]; then
  echo "smoke-git-driver: set GROQ_API_KEY (or configure Ollama) in the environment or .env" >&2
  exit 1
fi

if ! command -v mergiraf >/dev/null 2>&1; then
  echo "smoke-git-driver: mergiraf not found on PATH" >&2
  exit 1
fi

DRIVER="${ROOT}/git-async-driver"
if [[ ! -x "$DRIVER" ]]; then
  echo "smoke-git-driver: missing ${DRIVER}; run make build first" >&2
  exit 1
fi

rm -rf "${HOME}/.cache/async-merge/debounce/"

SMOKE="${TMPDIR:-/tmp}/am-driver-smoke"
rm -rf "$SMOKE"
mkdir -p "$SMOKE"
cd "$SMOKE"

git init -b main >/dev/null
git config user.email "smoke@async-merge.test"
git config user.name "async-merge smoke"
git config merge.async-merge.name "async-merge driver"
git config merge.async-merge.driver "$DRIVER %O %A %B %P"

cp "${FIX}/gitattributes" .gitattributes
cp "${FIX}/base.ts" greet.ts
git add .gitattributes greet.ts
git commit -m "base: greet" >/dev/null

git checkout -b other >/dev/null
cp "${FIX}/other.ts" greet.ts
git add greet.ts
git commit -m "other: hi greeting" >/dev/null

git checkout main >/dev/null
cp "${FIX}/main.ts" greet.ts
git add greet.ts
git commit -m "main: hey greeting" >/dev/null

echo "smoke-git-driver: merging in ${SMOKE} (fixtures from ${FIX})"
set +e
git merge other --no-edit
merge_exit=$?
set -e

echo "smoke-git-driver: merge exit=${merge_exit}"
echo "smoke-git-driver: greet.ts after merge:"
cat greet.ts

if [[ "$merge_exit" -ne 0 ]]; then
  echo "smoke-git-driver: FAILED (git merge exited ${merge_exit})" >&2
  git status || true
  exit "$merge_exit"
fi

if grep -qE '^(<<<<<<<|=======|>>>>>>>)' greet.ts; then
  echo "smoke-git-driver: FAILED (conflict markers remain)" >&2
  exit 1
fi

echo "smoke-git-driver: OK"
