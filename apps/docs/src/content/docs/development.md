---
title: Build and contribute
---
Use macOS or Linux with Go 1.25+, Node 24, pnpm 12.31.0, uv, patch, curl, bsdtar, gzip, unzip, shasum and ShellCheck. The first build downloads the pinned base, SDL headers, CA bundle and Zig compiler.

```sh
git clone -b feature/pocket-ui https://github.com/mxshdev/minipick.git
cd minipick
pnpm install --frozen-lockfile
pnpm check
pnpm run pack
```

Check dist for the three archives and SHA256SUMS. The [system patch](https://github.com/mxshdev/minipick/tree/feature/pocket-ui/apps/os) modifies the upstream installer and runtime in a local build directory. The [launcher](https://github.com/mxshdev/minipick/tree/feature/pocket-ui) owns the display, navigation and packaging.

Use Conventional Commits and SemVer. Changes to the application use feat or fix. Mark incompatible contracts with a breaking change. Run pnpm gallery after building the images to regenerate the demo frames. The Pages workflow is manual.
