---
title: Play together
---
MiniPick reads RedOnion’s Netplay profiles. Select a game, press **Select** and choose Host directly or Open RetroArch to join. Join still requires selecting the room in RetroArch. Each player supplies the same game, core and RetroArch version. The shortcut is experimental.

## Across the internet

1. On the host, press **Select → Host via internet relay**. This announces the room publicly. Choose Singapore, Madrid, São Paulo or New York based on both players’ locations.
2. On the other device, highlight the same game and press **Select → Open RetroArch to join**. Refresh the Netplay lobby and select the host’s room.
3. If the room is missing, check Wi-Fi and core versions, then try another region. The host uses a temporary configuration, leaving the original profile intact.

 Availability depends on the included build, the core and the network. Keep your saves backed up. [Libretro Netplay FAQ](https://docs.libretro.com/guides/netplay-faq/).

## Why there is no worldwide LAN switch

The existing protocol already supports internet sessions. A Cloudflare Worker could arrange private room codes. It would need a separate game transport and would not automatically forward local discovery broadcasts. [Cloudflare Tunnel TCP](https://developers.cloudflare.com/cloudflare-one/networks/connectors/cloudflare-tunnel/routing-to-tunnel/protocols/) requires a compatible client. No tunnel, account, public relay or cloud save service is provisioned. Test a pair of consoles across separate networks before promising compatibility.
