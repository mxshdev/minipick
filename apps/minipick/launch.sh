#!/bin/sh
cd /mnt/SDCARD/App/MiniPick || exit 1
export PATH="/mnt/SDCARD/.tmp_update/bin:$PATH"
export SSL_CERT_FILE="$PWD/ca.pem" GOMEMLIMIT=40MiB GOMAXPROCS=1
summary=$(./minipick scan /mnt/SDCARD 2>/tmp/minipick.log) || {
    infoPanel -t MiniPick -m "Check Roms and /tmp/minipick.log" --ok
    exit 1
}
prompt -t MiniPick -m "$summary" "Fetch missing covers" "Close" || exit 0
prompt --dialog -t MiniPick -m 'Send game titles to Libretro over Wi-Fi?\nUse a computer for large collections.' "Start" "Cancel" || exit 0
touch /tmp/stay_awake
trap 'rm -f /tmp/stay_awake' EXIT
summary=$(MINIPICK_DEVICE=1 ./minipick sync /mnt/SDCARD 2>/tmp/minipick.log)
status=$?
if [ "$status" -ne 0 ]; then
    summary="$summary
Check Wi-Fi, date and free space."
fi
infoPanel -t MiniPick -m "$summary" --ok
