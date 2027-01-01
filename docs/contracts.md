# Device interfaces

- The SDL process reads UTF-8 lines. R, T and I take x, y, width, height, RGB hex and a payload. For T, height is the font size. F presents a frame and expects one decimal SDL 1.2 key symbol. Lines are bounded to 4095 bytes.
- Home writes one validated launcher and one ROM argument in RedOnion format to /tmp/cmd_to_run.sh. No command means return to Open MainUI.
- Wi-Fi import serves GET and POST on a random session path for a private WLAN address. POST accepts one multipart file field named game, with a fixed set of cartridge extensions, maximum 64 MiB. Success is 201. Invalid, busy or duplicate uploads fail without replacing existing files. No directory listing, downloads, archives or scripts. Use only on trusted LANs.
- Updates consume GitHub's latest stable release for mxshdev/minipick. The tag is vMAJOR.MINOR.PATCH. The asset minipick-arm.gz must match GitHub's SHA-256 digest, expand to a bounded ARM executable and report the advertised version. Updates require a device confirmation. The display ABI stays at version 1. Breaking changes need a new install.
