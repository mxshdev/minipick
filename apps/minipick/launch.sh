#!/bin/sh
cd /mnt/SDCARD/App/MiniPick || exit 1
export PATH="/mnt/SDCARD/.tmp_update/bin:$PATH"
export LD_LIBRARY_PATH="/mnt/SDCARD/miyoo/lib:/mnt/SDCARD/.tmp_update/lib:${LD_LIBRARY_PATH:-}"
export SSL_CERT_FILE="$PWD/ca.pem"
export GOMEMLIMIT=40MiB GOMAXPROCS=1
./minipick menu 2>/tmp/minipick-ui.log || sh ./covers.sh
