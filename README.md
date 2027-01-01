# MiniPick

An experimental Miyoo Mini Plus SD distribution based on [RedOnion 4.6.1](https://github.com/Amiga500/Onion/releases/tag/RedOnion-v4.6.1-20261223-1d70a6f8). Build it locally. The project adds a native library scanner and cover downloader, a desktop companion and a smaller theme profile. MiniPick has not been boot-tested on hardware.

[Установка на русском](docs/install-ru.md) · [Package catalog](docs/catalog.md) · [Firmware survey](docs/firmware.md) · [Requests](docs/requests.md) · [Architecture](docs/architecture.md)

## Build

Use macOS or Linux with Go 1.25+, Node 24, pnpm 10, curl and unzip. No npm or Go dependencies to install.

```sh
pnpm image
PROFILE=lite pnpm image
```

The build verifies the SHA-256 of the upstream archive and Mozilla CA bundle before use. Full includes all 20 theme entries. Lite keeps Silky and skips 19 optional theme archives. Both include the same stock RedOnion packages. The installer never needs an internal firmware image.

## First boot

1. Keep the original card intact. Back up games, BIOS, saves, states, screenshots and themes. DraStic data can live under Emu/NDS.
2. Use a **different empty FAT32 card with MBR**. Confirm its mount point. The helper checks for existing files. Check the format yourself.
3. From the project root run `sh platform/tool-build/install.sh dist/MiniPick.zip /Volumes/MIYOO` with your actual card path. Alternatively extract the ZIP directly to the root, including hidden .tmp_update. Never merge this installer into another OS.
4. Eject safely. Boot with a charged battery and allow setup to finish. If the firmware check fails, stop and check [upstream instructions](https://github.com/Amiga500/Onion#installation). Select only the systems you play, Search, Backup, ThemeSwitcher and SD Card Doctor in Package Manager.
5. Shut down and transfer your own games and required BIOS. Use the [folder list](docs/catalog.md). Refresh ROMs from the console. Verify saves in one game before migrating the rest.
6. For rollback power off and insert the original card. Upstream OTA may change compatibility. Keep a backup before updates.

## Covers

Open **Apps → MiniPick** for an offline scan. Confirm to send game basenames and platform names to [Libretro](https://thumbnails.libretro.com/) over HTTPS. Check the clock and Wi-Fi first. The app offers a stop after each 25 attempts. No daemon or account. For large libraries use a computer.

```sh
dist/minipick scan /Volumes/MIYOO
dist/minipick sync /Volumes/MIYOO
```

Exact Libretro filenames work best. Missing matches are retried on the next sync. Existing PNG paths are skipped, including damaged files. Inspect conflicts manually. No ROMs, saves or BIOS are uploaded. The app writes under Roms/SYSTEM/Imgs and logs diagnostics to /tmp/minipick.log on the console. A power interruption can leave a .part file. Inspect it before retrying. Run one sync at a time.

## Source and rights

MiniPick code is GPL-3.0-only. The system mapping uses [RedOnion configuration and scraper aliases](https://github.com/Amiga500/Onion/tree/1d70a6f87dacabe70372b075144a5eebdadff02b/static), derived from [Onion](https://github.com/OnionUI/Onion). Credit to their maintainers, core and theme authors, Libretro, and [curl's Mozilla CA bundle](https://curl.se/docs/caextract.html). Third-party components, fonts, artwork and vendor files retain their own terms. Only the source and build recipe are published here. Review redistribution rights and corresponding source obligations before sharing a built card. Supply your own games and required BIOS.
