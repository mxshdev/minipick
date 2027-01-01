#!/bin/sh
set -eu
mkdir -p dist .scratch/sdk
sdk=.scratch/sdk
if [ ! -f "$sdk/SDL.tar.gz" ]; then
    curl -fsSL https://www.libsdl.org/release/SDL-1.2.15.tar.gz -o "$sdk/SDL.tar.gz"
fi
echo "d6d316a793e5e348155f0dd93b979798933fb98aa1edebcc108829d6474aad00  $sdk/SDL.tar.gz" | shasum -a 256 -c -
tar -xzf "$sdk/SDL.tar.gz" -C "$sdk" SDL-1.2.15/include
base=$(shasum -a 256 .scratch/research/red.zip)
if [ ! -f "$sdk/onion.pak" ] || [ ! -f "$sdk/miyoo/lib/libSDL_ttf.so" ] || [ "$base" != "$(cat "$sdk/base.sha256" 2>/dev/null || true)" ]; then
    unzip -p .scratch/research/red.zip miyoo/app/.tmp_update/onion.pak > "$sdk/onion.pak"
    bsdtar xf "$sdk/onion.pak" -C "$sdk" miyoo/lib miyoo/app/wqy-microhei.ttc miyoo/app/Exo-2-Bold-Italic_Universal.ttf
    printf '%s\n' "$base" > "$sdk/base.sha256"
fi
uv run --no-project --with ziglang==0.14.1 python -m ziglang cc -target arm-linux-gnueabihf.2.23 -mcpu=cortex_a7 -Oz -s -I"$sdk/SDL-1.2.15/include" apps/display/main.c -L"$sdk/miyoo/lib" -lSDL -lSDL_ttf -lSDL_image -o dist/display
