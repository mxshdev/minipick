# Contributing

Start with [architecture](docs/architecture.md), [contracts](docs/contracts.md) and the [build guide](apps/docs/src/content/docs/development.md). Install with pnpm install --frozen-lockfile. Lefthook runs pnpm check on commit, Commitlint on the message and race tests on push.

Use Conventional Commits. For example, `feat(library): add a platform filter` or `fix(sync): preserve custom artwork`. Update package.json and CHANGELOG.md together for a release. Follow SemVer and explicitly identify breaking changes. Never publish a launcher incompatible with earlier display protocols through the stable in-place updater.

- pnpm check runs formatting checks, boundary checks, Go vet, ShellCheck, Knip, tests, builds, Astro diagnostics and internal link validation.
- pnpm run pack additionally builds the SDL bridge and all three ZIPs, exercises the installation hook and verifies checksums.
- pnpm gallery regenerates the demo images after a full package build.
- go test -race ./... checks concurrent Go paths. Use a golangci-lint binary built with the same or newer Go toolchain for additional static analysis.

A matching vMAJOR.MINOR.PATCH tag prepares a GitHub release draft containing the compressed ARM launcher. Review hardware evidence, integrity and compatibility before manually publishing. Pages is a separate manual workflow. Do not upload game files, user data or complete third-party distributions.
