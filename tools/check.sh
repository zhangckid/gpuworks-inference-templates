#!/usr/bin/env bash
# Compile against GPUWorks' internal loader without adding a fork of its schema.
set -euo pipefail
tools_dir=$(cd "$(dirname "$0")" && pwd)
trusted=$(dirname "$tools_dir")
source_dir=$(cd "${1:?pass the pinned GPUWorks checkout}" && pwd)
candidate=$(cd "${2:-$trusted}" && pwd)
output=${3:-"$candidate/dist"}
[[ $(git -C "$source_dir" rev-parse HEAD) == "$(cat "$trusted/UPSTREAM")" ]] ||
        { echo 'GPUWorks revision differs from UPSTREAM' >&2; exit 1; }
git -C "$source_dir" diff --quiet HEAD -- || { echo 'GPUWorks checkout has local edits' >&2; exit 1; }
work=$(mktemp -d "$source_dir/cmd/catalog-check.XXXXXXXX")
stage=""
trap 'rm -rf "$work"; if [[ -n "$stage" ]]; then rm -rf "$stage"; fi' EXIT
[[ ! -e "$output" && ! -L "$output" ]] || { echo 'Output already exists' >&2; exit 1; }
mkdir -p "$(dirname "$output")"
stage=$(mktemp -d "$output.stage.XXXXXXXX")
cp "$tools_dir/check.go" "$work/main.go"
cp "$tools_dir/public.go" "$tools_dir/hardware.go" "$work/"
(
    cd "$source_dir"
    export SEED_CATALOG_PUBLISHED_AT="$(cat "$trusted/policy/seed-published-at")"
    unset SEED_CATALOG_MANIFEST
    CGO_ENABLED=0 ./scripts/seed_catalog.sh build -mod=readonly -buildvcs=false -o "$work/check" "./cmd/$(basename "$work")"
)
"$work/check" "$source_dir" "$trusted" "$candidate" "$stage/dist"
mv -T "$stage/dist" "$output"
