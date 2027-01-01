#!/bin/sh
set -eu
for image in dist/MiniPick.zip dist/MiniPick-lite.zip; do
    sh platform/tool-build/smoke.sh "$image"
done
unzip -tq dist/MiniPick-pocket.zip
unzip -p dist/MiniPick-pocket.zip App/MiniPick/minipick | cmp - dist/minipick-arm
gzip -dc dist/minipick-arm.gz | cmp - dist/minipick-arm
(cd dist && shasum -a 256 MiniPick*.zip minipick-arm.gz > SHA256SUMS && shasum -a 256 -c SHA256SUMS)
