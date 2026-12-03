# Exile Sherpa

[한국어](README.md) | **English**

A set of tools that lets people new to Path of Exile get going without a wall of settings, the way a sherpa climbs the mountain with you.

**This product isn't affiliated with or endorsed by Grinding Gear Games in any way.**

## Tools

| Tool | What it does | Status |
|---|---|---|
| **[Exile Appraiser](ExileAppraiser/README.en.md)** | Press a hotkey over an item to see trade prices and an estimated selling price next to the game | Available · [Download](https://github.com/kaiserk0714/Exile-Sherpa/raw/main/ExileAppraiser/Download/Exile%20Appraiser.exe) |
| **[Exile Sifter](ExileSifter/README.md)** | Item filter editor for beginners | In preparation |

## Layout
```
ExileAppraiser/   price-check program (README, changelog, Download, Src)
ExileSifter/      item filter editor (in preparation)
```
Each tool has its own folder, with its source in the `Src` folder inside.

## Operating systems
Windows only. If you want to build these for another operating system, you are free to use the source in this repository.

## Thanks

These tools exist thanks to what the people below have built and shared. Thank you.

### Community
- **[Path of Exile Trade](https://www.pathofexile.com/trade)** (Grinding Gear Games) and **[Kakao Games trade site](https://poe.kakaogames.com/trade)**: thank you for a great game and for running trade sites anyone can use.
- **[poe.ninja](https://poe.ninja)**: thank you for publishing currency and item price data for free. Price conversion here would not be possible without it.
- **[Awakened PoE Trade](https://github.com/SnosMe/awakened-poe-trade)** and **[Sidekick](https://github.com/Sidekick-Poe/Sidekick)**: thank you for leading the way on price-check tools and sharing your source. We learned a lot about how many trade requests to send and how. No code was taken from them.

### Technology
- **[Go](https://go.dev)**: thank you to the Go team and contributors for a great language and toolchain, free for everyone. Exile Appraiser is written in it.

None of the companies or projects above are affiliated with these tools or endorse them.

## Data sources and rights

- The trade listings and price data these tools display belong to **Grinding Gear Games, Kakao Games and poe.ninja**. Copyright and all other rights in that data remain with each provider. **We hold no rights to it.**
- These tools do not redistribute the data. The user's PC fetches it directly from the provider's servers and displays it; only basic reference data (mod and item name lists) is kept on the user's PC for a while, for speed.
- **If a data provider asks, we will stop using that data at any time, immediately.** Related features may then stop working or be removed without notice.
- The same can happen if a provider changes its addresses or policies or blocks access. These tools give no guarantee that the data will remain available.
- If you are a data provider and want this use to stop, please let us know through this repository's [Issues](https://github.com/kaiserk0714/Exile-Sherpa/issues).

## License
[MIT License](LICENSE). Licenses of other included software are in [THIRD_PARTY_LICENSES.md](THIRD_PARTY_LICENSES.md).

## Author
Jimmy's art space
