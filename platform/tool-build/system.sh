#!/bin/sh
set -eu
sdk=.scratch/sdk
src=$sdk/system/static
mkdir -p "$src/build/.tmp_update" "$src/dist/miyoo/app/.tmp_update"
unzip -p .scratch/research/red.zip miyoo/app/.tmp_update/install.sh > "$src/dist/miyoo/app/.tmp_update/install.sh"
bsdtar xOf "$sdk/onion.pak" .tmp_update/runtime.sh > "$src/build/.tmp_update/runtime.sh"
patch -s -f -F 0 -d "$sdk/system" -p1 < apps/os/minipick.patch
sh -n "$src/build/.tmp_update/runtime.sh"
sh -n "$src/dist/miyoo/app/.tmp_update/install.sh"
