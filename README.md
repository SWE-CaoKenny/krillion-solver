# Krillion Solver

An unofficial companion for [Krillion](https://krillion.io/). For each daily prompt it lists the accepted answers other players have given today, **rarest first**, with how many players gave each one. Rare answers score big, so the top of the list is where the points are.

The data comes from Krillion's public answer-popularity feed, the same counts the game shows on its results screen. They refresh about every 45 seconds while the day goes on.

## Browser extension (live, follows the game)

Shows a panel on krillion.io that detects which daily prompt is on screen and switches to its answer list automatically. Click an answer to type it into the game's answer box (it doesn't submit; you press Enter). If there's no answer box, it copies the answer instead.

1. Open `chrome://extensions` in Chrome (or Edge, Brave or Arc).
2. Turn on **Developer mode**.
3. Click **Load unpacked** and choose this repo's `extension` folder.
4. Open [krillion.io](https://krillion.io/) and start your dive.

Use the 1–7 tabs to look at another round, and the filter box to search a long list. Click the panel header to collapse it.

The extension only covers the daily dive. Puffer Party, themed packs and unlimited mode use prompts that have no public answer data.

## Terminal app

Needs Go 1.25 or later:

```sh
make
./krillion
```

`↑`/`↓` or `1`–`7` choose a round, `←`/`→` move through answers, `PgUp`/`PgDn` jump 10, `c` copies the selected answer, `a` copies the top 10 for every round, `r` refreshes and `q` quits.

`./krillion --plain` and `./krillion --json` print without the interface. `./krillion --web` serves a browser page at http://127.0.0.1:8080. `./krillion --demo` previews the interface offline.

## Credits

Based on [krillion-solver](https://github.com/owenHochwald/krillion-solver) by Owen Hochwald (MIT). This version replaces the answer source after Krillion removed its public answer key, and adds the live browser extension.
