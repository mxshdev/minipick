# MiniPick

Read README.md and docs/architecture.md first. English first. Follow dotlab zones.
Use Go standard library for the handheld and host. Run pnpm check before committing.
Never commit card data, release archives, keys or games. Keep the stock firmware untouched.

Use Conventional Commits. package.json owns the SemVer release version.
Run pnpm run pack before a release candidate. Keep the display protocol compatible with Pocket.
The SDL bridge is device-specific. Keep library, state and network logic in Go.
