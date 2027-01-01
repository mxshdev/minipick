# Architecture

The handheld runs a static Linux ARMv7 Go executable with CGO disabled. A separate SDL 1.2 bridge links against the libraries already shipped by RedOnion. The host uses the same scanner. Go supplies PNG, TLS, ZIP and filesystem support. Zig cross-compiles only the display bridge. The repository follows dotlab's dependency direction and package naming. The transfer server runs only during a user-initiated session.

- apps/minipick composes the command, on-device dialogs and the adapter.
- libs/domain owns the manifest, accepted extensions and cover names.
- libs/app depends on fs.FS and a fetch function. Tests supply an in-memory card and fake provider.
- libs/infra confines writes to os.Root, limits input to 6 MiB and four million pixels, resizes to fit 250 × 360 and renames a completed temporary PNG.
- platform/tool-build assembles the ZIP. It copies upstream entries and applies the [local system patch](../apps/os/) to the pinned release and verifies both resulting scripts by SHA-256. The original download remains untouched. Fresh installation removes App before extracting the system.
- pnpm boundaries checks import direction. pnpm check runs formatting checks, boundaries, vet, tests and both builds.

## Performance and validation

The cover scanner indexes one system at a time, lists Imgs once and avoids opening ROM payloads except M3U playlists. Reads are capped at 1 MiB per playlist. Requests are sequential with at least one second between starts. The device sets GOMAXPROCS=1 and a soft 40 MiB Go memory limit. There are no CPU clock changes or new background services. Lite saves storage. No FPS improvement has been measured.

Run `go test ./libs/app -bench . -benchmem` for the synthetic 10,000-entry benchmark and `sh platform/tool-build/smoke.sh dist/MiniPick.zip` for a disposable directory install. The smoke test checks ZIP integrity, refusal of a used card, shell syntax, the generated move hook, the ARM file and the host scan. It leaves the fixture under .scratch. It does not run the upstream installer or ARM binary.

Before a stable release, compare cold boot, game launch, sleep/resume, clock, battery drain, network failure, save integrity and frame pacing against the pinned release on the same Mini Plus and card. Verify the app after first boot, after a theme change and after OTA. Test on a spare card with a small game set first.


## Startup and network boundaries

[Device contracts](contracts.md) describe the display, game launch, upload and update formats. The system patch keeps the RedOnion runtime in control of Kids Mode and the main loop. MiniPick runs before Open MainUI. A valid game handoff goes to the standard runtime. Returning without a command falls through to Open MainUI. Pocket launches installed emulator scripts directly.

The UI reads enabled emulator configs. The cover tool uses its own narrower provider manifest. Both call app.Files for directory traversal, hidden folders and playlist handling. The menu holds display rows for the whole library. The default view shares the sorted slice. Only the current PNG is decoded for display.

The local HTTP receiver binds a private wlan0 address on demand. The background release check only runs on connected launches. No listener runs during gameplay. The release job creates a draft for a matching version tag. Publication and Pages deployment remain manual.
