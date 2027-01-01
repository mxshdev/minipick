---
title: Choose your build
---
**First Mini Plus? Choose Lite.** You get the full emulator catalog with one system theme. Full and Lite are fresh installers for an empty card. No internal firmware image is included.

| ZIP | Best for | First launch |
| --- | --- | --- |
| MiniPick-pocket | Existing RedOnion 4.6.1 | Apps → MiniPick |
| MiniPick-lite | A spare card and one theme | MiniPick after setup |
| MiniPick | A spare card and all theme packs | MiniPick after setup |

Build the archives with the [developer guide](../development/). The ZIPs are local builds. A public binary release has not been published.

## Pocket

Back up the card. Extract the ZIP at its root. Check that App/MiniPick/launch.sh exists. If the folder already exists, back up its library.json before changing anything. Eject and open Apps → MiniPick. Pocket leaves the system launcher unchanged.

## Fresh setup

1. Keep your working card. Use a **second empty FAT32 card, MBR**. Back up Roms, BIOS, Saves, Emu/NDS, Screenshots and Themes.
   On macOS check Disk Utility for MS-DOS (FAT) and Master Boot Record. On Windows check the volume properties for FAT32. If only exFAT is available, stop and use the [card preparation guide](https://github.com/Amiga500/Onion#installation). Formatting erases the selected disk.
2. Extract one full or lite archive to the root, including the hidden .tmp_update directory. On macOS press Command + Shift + Period to show hidden files. Confirm that MiniPick and miyoo sit beside .tmp_update at the top level. Never combine installers. The upstream installer clears system folders.
3. Safely eject, insert into a charged Mini Plus and power on. Let RedOnion finish. If a firmware warning appears, stop and check the [manufacturer guide](https://lomiyoo.com/pages/firmware).
4. Enable the systems you play in Package Manager. Add your own games and any required BIOS. Try [Wi-Fi transfer](../transfer/) or use a card reader.
5. Test an in-game save, exit and reopen before migrating the rest. Keep your previous card for [recovery](../recovery/).

## Your first game

Enable a system in Package Manager and confirm the changes. With the device powered off, put your own game in the matching folder. Use `Roms/FC` for NES, `Roms/GBA` for Game Boy Advance, `Roms/MD` for Mega Drive or `Roms/SFC` for Super Nintendo. Put required firmware files in `BIOS`. Keep file names and subfolders intact when moving saves.

After startup press **Y** to search, **A** to play and **X** in the library to favorite the game. An empty shelf usually means the system package is disabled or the file is in the wrong folder. Press **Menu** for RedOnion and check Package Manager. Avoid copying old App or Emu folders onto the new installation.
