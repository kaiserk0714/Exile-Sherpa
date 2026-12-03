# Exile Appraiser

[한국어](README.md) | **English** · Part of [Exile Sherpa](../README.en.md)

[**User guide**](GUIDE.en.md) · [Download](#download) · [How it works](#what-the-program-does-exactly) · [What it does not do](#what-the-program-does-not-do) · [Thanks](#thanks) · [License](#license)

A price-check overlay for Path of Exile 1. Hover an item, press a hotkey, and the prices of similar listings on the trade site appear next to the game. It is built for deciding what to sell your own item for.

**This product isn't affiliated with or endorsed by Grinding Gear Games in any way.**
It is not affiliated with Kakao Games either. Use it at your own risk.

## Download
- **[Download Exile Appraiser.exe](https://github.com/kaiserk0714/Exile-Sherpa/raw/main/ExileAppraiser/Download/Exile%20Appraiser.exe)** (latest version, no installation)
- The same file is in the [Download](Download) folder. Older versions are under [Releases](https://github.com/kaiserk0714/Exile-Sherpa/releases).
- The program is not code-signed, so Windows may show a warning on first run. If the "Windows protected your PC" window appears, click **More info**, then **Run anyway**.

## What the program does (exactly)

### When you press the hotkey (default Ctrl+D)
1. It sends the item-copy key (Ctrl+C) to the game window **once**. This is the game's own "copy item text" feature.
2. It reads the copied item text from the clipboard **once**.
3. It sends **one search** to the trade site and, if there are listings, **one price fetch** for the 10 cheapest. This is the same unit as pressing the search button once on the official trade site.
4. It shows the result (lowest price for your mods, estimated selling price).

### Every other request happens only when you click
- **"Search with the ticked mods"** after changing ticks or min~max values: one search + one price fetch
- **"Check listings unsold for over a day"**: one search + one price fetch
- Ticking mods, typing numbers, opening the comparison table and paging listings send nothing to the trade site.
- The same item is not searched again for 10 minutes; the stored result is shown instead.

### When the program starts
- It downloads the trade site's mod list, item list and league names (once a day, then uses saved files).
- It downloads currency prices from poe.ninja.
- It checks this repository's latest release and asks whether to update if a newer version exists.

### What goes into the search
- The ticked mods and their values (min–max), item slot, rarity
- **Corrupted or not**: only listings in the same state as your item.
- **Weapon DPS**: computed from the item text (physical damage, elemental damage, attacks per second) and shown above the options list. Display only; it is not a search condition.
- **Small whole numbers**: values under 10 (4 flasks, +2 gem levels, …) are searched at exactly that value, with no margin.
- **Fixed values on uniques**: mods with a fixed value and no roll range (e.g. +2 to Level of Socketed Gems) are searched at exactly that value, with no margin.
- **Full items**: when 6 or more mods would be ticked, only the core mods (T1–T2 and fractured) are searched, because almost nothing matches all of them. You can change the ticks yourself.
- **Timeless Jewels**: the price depends heavily on the seed, so the estimate is unreliable. A warning line is shown; check the trade site yourself.
- Not included: base type and defence values, item level, influence, sockets and links. Real prices can differ because of these.

## What the program does not do
- **No automation loops**: it never searches by itself on a timer or by reading the screen. Every trade request starts from one key press or one click.
- **No trade automation**: it does not whisper, invite, trade, buy or travel to hideouts. If you want to buy, "Open this search on the trade site" opens the official page in your browser.
- **No game memory or game file access**: it only checks the game window's position and process name.
- **No login data**: it does not use your account login, cookies (POESESSID) or password.
- **No mouse control**: it never moves or clicks the mouse for you.

## Things to know
- **How it queries the trade site**: it uses the same addresses as the official trade website (`/api/trade/search`, `/api/trade/fetch`, `/api/trade/exchange`, `/api/trade/data/*`). These are not part of Grinding Gear Games' documented developer API. Other price-check tools work the same way, but GGG does not guarantee that this is allowed.
- **Rate limits**: it reads the limits the trade site returns and stays within them, waiting or not sending when close to the limit. The limit is shared with trade searches from your browser on the same network address.
- **Key capture**: while the price panel is shown, the close key (default Space) is not passed to the game. While typing into a number box, digits, the decimal point, Backspace, Enter and Esc are not passed to the game either. They return to the game when you finish typing or close the panel.
- **Administrator rights**: it runs as administrator so the hotkey and copy key also work when the game runs as administrator.
- **Supported**: Path of Exile 1 on the Kakao Korean realm (poe.kakaogames.com) and the global English realm (pathofexile.com). Path of Exile 2 is not supported yet. The Kakao Korean realm is the one in daily use. The global English realm has been checked on a small number of items only. If something is wrong, please report it with `log.txt` from the `cache` folder.
- **Operating systems**: Windows only. Linux and macOS are not supported. If you want to build it for another operating system, you are free to use the source in this repository ([MIT License](../LICENSE)). Item parsing, trade requests and price logic (`ExileAppraiser/Src`의 `item`, `trade`, `price`) are platform-independent; only the windows and input code (`ui`, `platform`) needs to be written again.

## Files the program creates (in the `cache` folder next to the exe)
On start the program checks for a `cache` folder next to the exe and creates it if missing. Everything it writes goes in that folder.

| File | Contents |
|---|---|
| `cache/settings.json` | Settings (hotkey, theme, server, account name, ...), rate-limit bookkeeping, last installed update |
| `cache/cache.json` | Mod and item lists downloaded from the trade site (`cache-global.json` for the global server) |
| `cache/log.txt` | Activity log. **The copied item text is written here as is** (including any price in the note) |

These files stay on your computer and are not sent anywhere.

## Hosts it connects to
- `poe.kakaogames.com` or `www.pathofexile.com` - trade site queries
- `poe.ninja` - currency and item prices
- `api.github.com`, `github.com` - update check and download

## Source layout
```
ExileAppraiser/Src/
  main.go      program entry point
  app/         settings, version, log
  item/        item text parsing
  trade/       trade site communication (requests, rate limits, search, prices)
  price/       price logic (search flow, estimate, listing comparison)
  ui/          windows (panel, settings, launcher, theme, tray)
  platform/    Windows features (game window, hotkeys, clipboard)
  lang/        Korean to English translation
  update/      self-update
  tests/       test code (not needed to run the program)
  build/       build tools and icon
```
The folders are for readability; every file belongs to one Go package (`package main`). So instead of running `go build` inside a folder, the build tool gathers the files into one place and builds there.

## Building
You need Go 1.21+ and Python 3 with Pillow.

```
python ExileAppraiser/Src/build/build.py
```

`Exile Appraiser.exe` is created in the `ExileAppraiser` folder. On Windows you can also double-click `ExileAppraiser/Src/build/build.bat`.

Changes per version are listed in [CHANGELOG.md](CHANGELOG.md) (Korean).

## Thanks

This program exists thanks to what the people below have built and shared. Thank you.

### Community
- **[Path of Exile Trade](https://www.pathofexile.com/trade)** (Grinding Gear Games) and **[Kakao Games trade site](https://poe.kakaogames.com/trade)**: thank you for a great game and for running trade sites anyone can use.
- **[poe.ninja](https://poe.ninja)**: thank you for publishing currency and item price data for free. Price conversion here would not be possible without it.
- **[Awakened PoE Trade](https://github.com/SnosMe/awakened-poe-trade)** and **[Sidekick](https://github.com/Sidekick-Poe/Sidekick)**: thank you for leading the way on price-check tools and sharing your source. We learned a lot about how many trade requests to send and how. No code was taken from them.

### Technology
- **[Go](https://go.dev)**: thank you to the Go team and contributors for a great language and toolchain, free for everyone. This program is written in it.

None of the companies or projects above are affiliated with this program or endorse it.

## Data sources and rights

- The trade listings and price data this program displays belong to **Grinding Gear Games, Kakao Games and poe.ninja**. Copyright and all other rights in that data remain with each provider. **We hold no rights to it.**
- This program does not redistribute the data. The user's PC fetches it directly from the provider's servers and displays it; only basic reference data (mod and item name lists) is kept on the user's PC for a while, for speed.
- **If a data provider asks, we will stop using that data at any time, immediately.** Related features may then stop working or be removed without notice.
- The same can happen if a provider changes its addresses or policies or blocks access. This program gives no guarantee that the data will remain available.
- If you are a data provider and want this use to stop, please let us know through this repository's [Issues](https://github.com/kaiserk0714/Exile-Sherpa/issues).

## License
[MIT License](../LICENSE).

Licenses of other software included in the executable are listed in [THIRD_PARTY_LICENSES.md](../THIRD_PARTY_LICENSES.md).

## Author
Jimmy's art space

---
**This product isn't affiliated with or endorsed by Grinding Gear Games in any way.**
