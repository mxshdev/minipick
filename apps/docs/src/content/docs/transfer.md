---
title: Send games over Wi-Fi
---
1. Connect the Mini Plus and your phone to the same **trusted private Wi-Fi**. Press Menu to reach RedOnion network settings.
2. In MiniPick press Start → Receive games via Wi-Fi. Opening the receiver authorizes uploads for up to ten minutes.
3. Enter the full temporary HTTP address, including the random path, in your phone browser. Keep it private. The connection is unencrypted.
4. Send one personal cartridge dump at a time, up to 64 MiB. Wait for success, then close the receiver to refresh the library.

GB, GBC, GBA, NES, SFC, SMC, MD, GG and SMS map to the installed emulator folders. Enable the system first. Existing names are rejected. Use a card reader for ZIP archives, discs and larger files.

Anyone with the address on that network can upload while the receiver is open. Do not expose it through port forwarding, a tunnel or public Wi-Fi. If the page times out, close and reopen the receiver.

## Move your settings

Press **Start → Transfer settings**. A profile includes preferences, favorites and recent paths. Keep game folders consistent across cards. Use the separate save backup tool for game progress.

- **Export to SD** writes a dated JSON file under `Backups/MiniPick/`. To restore it, copy it to `Backups/MiniPick/import.json` and choose **Import from SD**.
- **Transfer via Wi-Fi** opens a temporary page on your home network. On a computer, enter the full address to download the current profile or send a JSON file up to 1 MiB. Anyone with the address can read the profile during this session. Close the receiver on the console after the upload.
- Check the palette and counts on the device. Choose **Apply** to replace your preferences or **Cancel** to keep them. The previous settings rotate into `App/MiniPick/library.bak`. Copy that file before subsequent changes if you need it.
