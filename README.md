<p align="center"><img width="100%" alt="MiniPick · Less scrolling. More playing." src="docs/banner.png"></p>

<h1 align="center">MiniPick for Miyoo Mini Plus</h1>
<p align="center"><strong>One shelf for your games. A way back to RedOnion whenever you want.</strong></p>
<p align="center"><a href="docs/install-ru.md">Установка</a> · <a href="#start-here">Quick start</a> · <a href="docs/catalog.md">Systems and cores</a> · <a href="apps/os/">System source</a> · <a href="apps/docs/src/content/docs">Guides</a></p>

**v0.2.0 · Experimental.** MiniPick OS is a [RedOnion 4.6.1 distribution](apps/os/) with a native 640 × 480 home screen. **Choose Lite for a new card.** It includes the same emulator packages as Full and saves about 60 MiB in the installer. The ARM build and installer have host tests. First boot, game handoff, controls and networking still need a physical Mini Plus. Keep your working card.

## A look around

Host-rendered views from the launcher's drawing commands, using fictional games. Text rasterization may differ on the handheld.

| Library | Saved | Recent |
| --- | --- | --- |
| ![Library in Mint](docs/screens/library.png) | ![Saved in Dusk](docs/screens/saved.png) | ![Recent in Ice](docs/screens/recent.png) |
| **Tools** | **Large type** | **Search** |
| ![Tools](docs/screens/tools.png) | ![Five-row layout](docs/screens/large.png) | ![Filtered results](docs/screens/search.png) |

## Start here

| You have | Build | What happens |
| --- | --- | --- |
| RedOnion 4.6.1 | **Pocket** · ~3.3 MiB | Installs as an app and keeps your home screen |
| A spare card | **Lite** · ~420 MiB | Starts MiniPick after setup with Silky |
| A spare card and a love of themes | **Full** · ~480 MiB | Adds all 19 optional theme archives |

Build locally on macOS or Linux following the [toolchain guide](apps/docs/src/content/docs/development.md). ZIPs contain third-party software and are not published here.

```sh
pnpm install --frozen-lockfile
pnpm run pack
```

- **Pocket** — back up your card. Extract dist/MiniPick-pocket.zip at its root, then open Apps → MiniPick. Home integration needs a fresh build.
- **Lite or Full** — use a new, empty FAT32 card with MBR. Extract one ZIP including .tmp_update. The [installer](platform/tool-build/install.sh) refuses nonempty destinations. Never install over a working card.
- **After setup** — enable your systems in Package Manager, supply your own games and required BIOS, then test one in-game save. Press Menu for Open MainUI. Switch cards with the power off to roll back.

## On the handheld

| Control | What it does |
| --- | --- |
| Left / right · L / R | Switch tabs · jump six rows |
| A · X · Y | Play · favorite by path · find by name or path |
| Start | Shuffle, filter, change colors, manage systems, back up saves |
| Select | Host or open the RetroArch lobby for supported systems |
| B · Menu | Clear filters or go back · return to RedOnion |

**[Send a game](apps/docs/src/content/docs/transfer.md)** from a phone on the same trusted Wi-Fi. Start → Receive games opens a temporary HTTP address. Anyone with the address can send supported cartridge files for up to ten minutes. Close it to refresh your library.

**[Updates](apps/docs/src/content/docs/updates.md)** check GitHub once a day on connected launches and ask before replacing the launcher. No public update is available yet. The [comparison](apps/docs/src/content/docs/compare.md) separates launcher downloads from full OS installs.

**[Online play](apps/docs/src/content/docs/online.md)** uses RedOnion profiles and RetroArch's existing Netplay. Test with matching game and core versions. No new relay infrastructure is required by the launcher.

**[Move your settings](apps/docs/src/content/docs/transfer.md)** with Start → Transfer settings. Export a profile to the card or send it over Wi-Fi. Review favorites and recent counts on the handheld before applying.

## Covers

Open **Start → Sync covers** for an offline scan. Confirm to send game basenames and platform names to [Libretro](https://thumbnails.libretro.com/) over HTTPS. Check the clock and Wi-Fi first. The app offers a stop after each 25 attempts. The scraper needs no account. For large libraries use a computer.

```sh
dist/minipick scan /Volumes/MIYOO
dist/minipick sync /Volumes/MIYOO
```

Exact Libretro filenames work best. Missing matches are retried on the next sync. Existing PNG paths are skipped, including damaged files. Inspect conflicts manually. No ROMs, saves or BIOS are uploaded. The app writes under Roms/SYSTEM/Imgs and logs diagnostics to /tmp/minipick.log on the console. A power interruption can leave a .part file. Inspect it before retrying. Run one sync at a time.

## Source and rights

MiniPick code is GPL-3.0-only. The system mapping uses [RedOnion configuration and scraper aliases](https://github.com/Amiga500/Onion/tree/1d70a6f87dacabe70372b075144a5eebdadff02b/static), derived from [Onion](https://github.com/OnionUI/Onion). Credit to their maintainers, core and theme authors, Libretro, and [curl's Mozilla CA bundle](https://curl.se/docs/caextract.html). Third-party components, fonts, artwork and vendor files retain their own terms. Only the source and build recipe are published here. Review redistribution rights and corresponding source obligations before sharing a built card. Supply your own games and required BIOS.
