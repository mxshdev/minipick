#!/bin/sh
set -eu
if [ "$#" -ne 2 ] || [ ! -d "$2" ] || [ ! -f "$1" ]; then
    echo 'Usage: sh platform/tool-build/install.sh dist/MiniPick.zip /Volumes/EMPTY_CARD' >&2
    exit 2
fi
card=$(cd "$2" && pwd -P)
for entry in "$card"/* "$card"/.[!.]* "$card"/..?*; do
    if [ ! -e "$entry" ] && [ ! -L "$entry" ]; then continue; fi
    case "${entry##*/}" in
        .DS_Store|.Spotlight-V100|.Trashes|.fseventsd) continue ;;
    esac
    echo "Card must be empty. Found $entry" >&2
    exit 1
done
unzip -tq "$1"
unzip -nq "$1" -d "$card"
for file in .tmp_update/updater miyoo/app/MainUI miyoo354/app/MainUI miyoo/app/.tmp_update/onion.pak RetroArch/retroarch.pak MiniPick/minipick MiniPick/launch.sh; do
    test -s "$card/$file" || exit 1
done
sync
echo "SD files ready. Eject the card before removing it."
