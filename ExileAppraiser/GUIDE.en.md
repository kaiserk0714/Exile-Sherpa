# Exile Appraiser User Guide

[한국어](GUIDE.md) | **English** · [Back to the overview](README.en.md)

Hover an item and press **Ctrl+D** to see what your item could sell for, based on the trade site. If you are new, sections **1 to 3** are all you need.

**This product isn't affiliated with or endorsed by Grinding Gear Games in any way.**

> The Kakao Korean realm is the one in daily use. The global English realm has been checked on a small number of items only. Please report problems (section 8).

## Contents
1. [Install and run](#1-install-and-run)
2. [Checking a price](#2-checking-a-price)
3. [Reading the result](#3-reading-the-result)
4. [Changing options and searching again](#4-changing-options-and-searching-again)
5. [Settings](#5-settings)
6. [Notes by item type](#6-notes-by-item-type)
7. [FAQ](#7-faq)
8. [Troubleshooting](#8-troubleshooting)

## 1. Install and run

1. **[Download Exile Appraiser.exe](https://github.com/kaiserk0714/Exile-Sherpa/raw/main/ExileAppraiser/Download/Exile%20Appraiser.exe)**
2. Put the file in any folder. There is no installer. The program creates a `cache` folder next to itself, so a folder of its own is better than the desktop.
3. Double-click it.
   - If "Windows protected your PC" appears, click **More info → Run anyway**. It appears because the program is not code-signed.
   - Answer **Yes** to the administrator prompt. This lets the hotkey work when the game runs as administrator.
4. Pick the game in the start window and press the start button.
5. The settings window opens. Set **Server** to **Global (English client)** and press **Save**.

Closing the settings window does not quit the program. It stays as an **icon next to the clock** in the taskbar. Use that icon to reopen settings or quit.

When a new version is released, the program asks whether to update when it starts.

## 2. Checking a price

1. In the game, **hover an item** in your inventory or stash.
2. Press **Ctrl+D**.
3. The price panel appears next to the mouse.
4. Press **Space** to close it.

That is all. Both keys can be changed in settings.

![Currency price panel](docs/panel-currency-en.png)

- You can drag the panel.
- Checking the same item again within 10 minutes shows the saved result without asking the trade site again.

## 3. Reading the result

From top to bottom:

![Rare item price panel](docs/panel-rare-en.png)

| Row | Meaning |
|---|---|
| **Item name · slot · rarity** | Your item as the program read it |
| **Estimated selling price** | A suggested listing price. Divine values also show the chaos equivalent |
| **Lowest price for my mods** | The cheapest listing that matches your mods |
| **Basis** | What the estimate rests on (how many mods matched, how many listings) |
| **Rows starting with ※** | Cautions. Please read them |
| **Listings for my mods** | Click to compare the 10 cheapest listings with your item |
| **Check listings unsold for over a day** | Click to find prices of stale listings. Listing above them is unlikely to sell |
| **Search options** | The mods used. ■ is included, □ is left out |
| **Search scope / searches left** | Which listings were searched, and how many more searches are allowed right now |

### When a ※ caution appears
- **Fewer than 3 listings**: too few to trust the number.
- **Prices are widely spread**: open the comparison and look yourself.
- **One listing is far cheaper than the rest**: it may be bait, so the estimate uses the prices above it.
- **Searched with core mods only**: the item is full of mods, so only the good ones (T1–T2, fractured) were used.
- **Timeless Jewel**: the price depends heavily on the seed. Check the trade site yourself.

**The estimate is a guide.** It is based on asking prices of current listings, not on completed sales.

## 4. Changing options and searching again

The first search picks the good mods for you. To choose yourself:

1. Click a mod row under **Search options** to switch between ■ (include) and □ (leave out).
2. Click a **number box** on the right to edit the minimum or maximum. Type and press Enter.
3. Click the **search with ticked options** row. This sends one search to the trade site.

How to read the tags:

| Tag | Meaning |
|---|---|
| `[Prefix T1]`, `[Suffix T3]` | Prefix or suffix and its tier. Lower numbers are better |
| `[Prefix Crafted rank 2]` | A bench-crafted mod |
| `[Prefix Fractured]` | A fractured mod |
| Implicit tag | A mod that belongs to the base |
| `[Foulborn]` | The changed mod on a Foulborn unique |
| Weapon DPS rows | Shown for information only; not part of the search |
| `└ …` | Belongs to the same affix as the row above. They are ticked together |

**0 listings** means the conditions are too strict. Untick a few mods, or click the **core mods only** row.

To buy something, click **open this search on the trade site**. Whispering and buying happen on the official trade site. This program does not trade for you.

## 5. Settings

Open them from the icon next to the clock.

![Settings window](docs/settings-en.png)

| Setting | What it does | Default |
|---|---|---|
| **Colour theme** | 10 themes for the panel and settings window | Dark mode |
| **Server** | Kakao (Korean client) or Global (English client). Must match your game language | Kakao |
| **Search hotkey** | Click the box, then press the key combination | Ctrl+D |
| **Close key** | Closes the panel | Space |
| **Value margin** | Listings with at least this percentage of your values count as similar. Lower finds more listings. Whole numbers under 10 (e.g. +2 gem levels) are searched exactly | 80% |
| **Panel position** | Always next to the mouse, or remember where you dragged it | |
| **Sellers** | Instant buyout only / online sellers only / everyone | Instant buyout only |
| **League** | The league to price in. Change it here for Standard or Hardcore | Current league |
| **Auto-tick tiers** | Which tiers are ticked automatically on the first search | T1–T3 |
| **My account name** | Enter it as `name#1234` to leave your own listings out. Optional | Empty |

Press **Save** to apply.

## 6. Notes by item type

- **Rare gear**: searched by mods. Base type, defence values, item level, influence, sockets and links are not part of the search, so real prices can differ.
- **Uniques**: found by name, comparing the mods that roll. Fixed values are searched at exactly that value.

  ![Unique item price panel](docs/panel-unique-en.png)
- **Foulborn uniques**: compared only with other Foulborn ones. Ordinary uniques exclude Foulborn listings.
- **Corrupted items**: compared with corrupted listings only, and the other way round.
- **Weapons**: DPS is shown but not searched. The search uses mod tiers.
- **Gems, maps, currency, fragments**: priced directly by name, with no mod selection.
- **Timeless Jewels**: a warning is shown. Check the trade site yourself.

## 7. FAQ

**Can I get banned?**
No guarantee can be given. The program does one search per key press, does not touch game memory or files, and does not automate trading, like other price-check tools. Grinding Gear Games has not guaranteed that this is allowed, and you use it at your own risk. Exact behaviour is described in the [overview](README.en.md).

**Does it need my login?**
No. It uses no login, cookie or password. "My account name" is only used to leave your own listings out and is not sent anywhere else.

**It says 0 searches left.**
You reached the trade site's request limit. Wait a little. The limit is shared with trade searches made in a browser on the same connection.

**The price looks wrong.**
The estimate uses asking prices, and some conditions (base, sockets, influence) are not searched. Open the comparison to see real listings. If it keeps happening, report it (section 8).

**Path of Exile 2?** Not supported yet.

**macOS or Linux?** Windows only.

## 8. Troubleshooting

| Symptom | Try this |
|---|---|
| Ctrl+D does nothing | Check the icon next to the clock. Make sure the game window is active and the mouse is over an item. If another program uses the same hotkey, change it in settings |
| "Could not load data" | Check your connection and restart the program |
| "The trade site rejected the search" | The program misread that item. Please report it as below |
| "Could not search" or "Not in the trade site's mod list" | The trade site's mod list has no entry for that mod. The other mods are still searched. Uniques are found by name, so they are unaffected |
| Odd behaviour after an update | Quit, delete `cache.json` in the `cache` folder, and start again. `settings.json` can stay |

### Reporting a bug
Open an issue on [GitHub Issues](https://github.com/kaiserk0714/Exile-Sherpa/issues) with:

1. Which item and what went wrong (a screenshot helps most)
2. **`log.txt`** from the `cache` folder next to the exe

`log.txt` contains the copied text of the items you checked (including prices written in item notes). It holds no account information. Feel free to read it before posting.
