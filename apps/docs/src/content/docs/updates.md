---
title: Updates and trust
---
With private Wi-Fi connected, MiniPick checks the latest stable GitHub release in the background at startup, at most once a day after a successful check. An available version prompts on input. Tools → Updates checks immediately. **Later** skips installation.

A compatible update replaces only the launcher. The download must match the release asset size and GitHub SHA-256 digest and pass a version check. The previous launcher stays in App/MiniPick/minipick.previous. Reopen the menu to use the new version. Keep power connected during installation.

The trust boundary is the GitHub repository and HTTPS. There is no independent release signing yet. A digest protects transfer integrity. It does not protect against a compromised publisher. There are no published MiniPick updates yet.

RedOnion OTA can overwrite the custom startup integration. Back up before applying any system update. New display or system versions require a matching package.
