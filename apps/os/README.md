# MiniPick OS integration

Lite and Full share [one patch](minipick.patch) against [RedOnion 4.6.1](https://github.com/Amiga500/Onion/tree/1d70a6f87dacabe70372b075144a5eebdadff02b). The installer moves MiniPick into App after the reset. The runtime offers MiniPick before Open MainUI and passes game launches to RedOnion. Pocket skips both hooks.

## Tracking upstream

1. With GitHub CLI authenticated, run `sh platform/tool-build/upstream.sh` from the project root. Pass a branch such as `rel/4.6.2` to inspect a candidate. This records the Onion and RedOnion branch heads and checks both hooks in a disposable tree.
2. Inspect changes to first boot, package resets, Kids Mode, fast boot and the launch loop. A reduced-context match requires manual review. Keep the original Onion changes flowing through RedOnion to avoid applying the same change twice.
3. Update the release and verified hashes in [the builder](../../platform/tool-build/main.go). Adapt the patch against clean upstream sources. The production build requires full context and checks both resulting scripts.
4. Run `pnpm run pack`, then test on a spare card using the [hardware checklist](../../docs/architecture.md). Never apply this patch directly to a card.

Upstream OTA can replace these hooks. Launcher updates are independent of base upgrades.
