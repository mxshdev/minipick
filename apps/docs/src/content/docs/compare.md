---
title: What changes from RedOnion?
---
MiniPick OS builds on RedOnion 4.6.1. It keeps the existing package catalog, RetroArch and system utilities. Choose the stock menu if you prefer its console carousel and built-in settings.

| Task | MiniPick | RedOnion underneath |
| --- | --- | --- |
| Choose a game | One cross-system shelf, filtered shuffle | System browser and Game Switcher |
| Manage favorites | Local per-path list | Separate system list |
| Get artwork | Exact Libretro names, bounded batches | Multi-provider scraper |
| Send a small game | Temporary browser drop | Existing network services |
| Update | Launcher-only archive | System OTA |
| Change emulators | Menu → Package Manager | Native package manager |

[RedOnion publishes timings and delta sizes](https://amiga500.github.io/RedOnion-site/compare.html) for its own builds. A Pocket ZIP omits the base system. Comparing it with a full OS update would misrepresent the savings. Lite removes 19 optional theme archives. Both fresh builds keep the same cores.

## What got faster inside MiniPick?

On an Apple M4, the median time to prepare one frame of drawing commands fell from **63.05 µs to 9.32 µs**. Allocated bytes fell from 53,795 to 1,328 per frame, with 87 allocations instead of 1,070. These are three-run medians for the old and new MiniPick renderer without cover art. The benchmark excludes SDL, display output and emulation.

```sh
go test ./apps/minipick -run '^$' -bench '^BenchmarkFrame$' -benchmem -count=3
```

## Hardware measurement plan

Use one Mini Plus, card, game set and charge range. Alternate builds for five trials each. Record median boot-to-input, first launch, returning to a game, peak memory and battery after 30 minutes. Repeat with Wi-Fi off and on. No hardware timing or battery advantage is claimed.
