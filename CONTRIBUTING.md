# Report a problem, send a change

## Report a problem

Open an [issue](https://github.com/weyfy/games-paper/issues/new/choose). These facts help to find the cause:

- the **Games** version (the name of the zip you installed, or the commit you built),
- the tablet and its **OS version** (Settings, Help, About),
- the versions of **xovi** and **AppLoad**, if you know them,
- which game, what you did, what you expected, what the screen showed (the exact words of an error),
- what the self-check prints on the tablet:

  ```
  /home/root/xovi/exthome/appload/gamespaper/backend/entry --check
  ```

A wrong move of the chess engine or a puzzle without a solution: give the position or the puzzle. The save file
of the game holds it: `/home/root/.local/share/gamespaper/<game>.json`.

## Send a change

Pull requests are welcome. Small ones are looked at soonest: one fix or one game each.

- You need only Docker. `./build.sh test` must pass (gofmt, go vet, every test).
- Try the change on the screen: `./build.sh pc && tools/emulate.sh start` runs the app in AppLoad's emulator,
  with no tablet ([docs/development.md](docs/development.md#the-emulator)).
- A new game: [docs/development.md](docs/development.md#add-a-game) says what its folder holds.
- The tablet's screen is slow and grey. Keep pages still: no animation, no scrolling, buttons large enough for a
  finger.
- A part from another project needs a licence that fits GPL-2.0-or-later. Put its licence text beside it and add
  a line to [THIRD-PARTY.md](THIRD-PARTY.md).

## Licence

Games is GPL-2.0-or-later. A change you send is under the same licence.
