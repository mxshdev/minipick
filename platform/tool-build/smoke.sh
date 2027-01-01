#!/bin/sh
set -eu
mkdir -p .scratch
card=$(mktemp -d .scratch/card.XXXXXXXX)
sh platform/tool-build/install.sh "$1" "$card"
if sh platform/tool-build/install.sh "$1" "$card"; then exit 1; fi
sh -n "$card/MiniPick/launch.sh"
installer="$card/miyoo/app/.tmp_update/install.sh"
sh -n "$installer"
mkdir "$card/App"
sed -n '/# MiniPick must move/,/^    fi$/p' "$installer" | sed "s@/mnt/SDCARD@$card@g" | sh -e
test -s "$card/App/MiniPick/minipick"
cmp dist/minipick-arm "$card/App/MiniPick/minipick"
mkdir -p "$card/Roms/GBA"
touch "$card/Roms/GBA/Fixture.gba"
dist/minipick scan "$card" | grep 'Missing 1'
echo "Checked $card"
