# Development

Bug reports, fixes and new booths are welcome.

## Start it

You need [Go](https://go.dev). The pages have no build step: change a file, and start it again.

```sh
go run .            # http://127.0.0.1:8080, and the rooms are in ./rooms
```

To try it with real phones, use `HOST=0.0.0.0 go run .`, and open it by [your computer's address](STANDALONE.md#with-phones-in-the-same-wi-fi).

## Test it

```sh
test -z "$(gofmt -l .)" && go vet ./... && go test -race ./...

cd browser-test     # needs Node.js
npm ci && npx playwright install chromium
npm test            # plays every game with several guests
npm test -- quiz    # only one of them
npm run phones      # the same on phones, also for the host, and with long names
ENGINE=webkit npm run phones # like Safari on an iPhone, after: npx playwright install webkit
```

After a change in the rules of a game, `CHAOS=3000 go test -run TestChaos ./internal/fair` plays 3000 parties in which everybody taps at random. That takes about two
minutes. Without `CHAOS`, it's only a few.

Both browser tests check on every page that nothing sticks out, overlaps, is cut off or is too small to tap. They leave
their pictures in `browser-test/shots` and `browser-test/shots-phones`. **Look at them** after a change of the pages.

What cost us some time already:

- **`npm test` and `npm run phones` can run at the same time**, best with `JOBS=6` for each. On a busy computer, a test can fail only because it's slow. Run that
  one again on its own before you look for a mistake.
- **Leave room for text.** Linux rounds each letter to whole pixels, so words get up to 12% wider than on a Mac. It matters most on pages that are only 320
  pixels wide.
- **Secret words are random.** A guess that should be wrong in a test must not have one of them in it: "a grumpy cloud" is very close if the word is "cloud".
- **In a Go test, keep the ID of a player, not their number.** When somebody leaves, all others after them move up.
- **The coin of Heads or Tails** switches its sides with `visibility`. `backface-visibility` would be simpler, but the engine of Safari ignored it.

## What is where

| File | What it does |
| --- | --- |
| `main.go` | Starts and stops it, and reads the settings |
| `internal/fair/` | The whole server, see below |
| `web/js/app.js` | The pages around the games |
| `web/js/lib.js`, `web/js/net.js` | What all games share, and the connection |
| `web/js/teams.js` | What the team games share |
| `web/js/guides.js` | How to play each game, for the window behind the **?** and for the pages below `/guide` |
| `web/js/games/*.js` | The page of each game |
| `web/style.css` | The looks. Each booth has colors of its own at the top |
| `deploy/`, `Dockerfile` | For [containers](CONTAINERS.md) |
| `ldh.json` | For [LazyDroidHost](LAZYDROIDHOST.md): what to start, and what to ask |

In `internal/fair/`:

| File | What it does |
| --- | --- |
| `fair.go` | What `main.go` uses: open it, run it, stop it |
| `hub.go` | All rooms: saves them, and deletes the old ones |
| `room.go` | One room: its members, what they may do, and what each of them gets to see |
| `teams.go` | The teams from Group Mixer, and their points, for all team games |
| `drawing.go` | One sheet of paper, for Doodle Guess and Doodle Race. `web/js/paper.js` has the page for it |
| `conn.go` | One open page: its WebSocket, and how far away it is |
| `site.go` | Everything else over HTTP: the files, opening and joining, the QR code, the limits |
| `game_*.go` | The rules of each game. `words.go` has the words for Doodle Guess, Odd One Out and One Hint Each, and `words_teams.go` the questions, cards and words of the team games |
| `dice.go` | Where all chance comes from. Draw with `dice`, never with `rand` itself: a test checks that |

It's **one package on purpose**. A game works on its room, and the room asks its games, so a border between them would only be in the way. `internal` means
that other programs can't use it, so everything in there may change.

The pages use [Preact and htm](https://github.com/developit/htm), in one small file. There is no framework and no bundler.

## How it works

- **The server decides everything.** A page only sends what somebody has tapped. After each change, every page gets the whole state of the room, and draws it.
- **Each member gets a state of their own.** It comes from `view` in the game. What a player must not know yet isn't in there, so nobody can find it in the
  tools of the browser. **If you add something secret, test that it stays out**, as the tests of the other games do.
- **Taps carry the round that they were for.** A late tap, or two taps on **Next**, can't hit the wrong round.
- **Times** are those of the server, minus half of the way there and back, which it measures with pings. At most 0.3 seconds are taken off, so cheating doesn't pay much.
- **A room has one lock**, and a game never has to think about two things at once. A mistake in a game is written to the log, and doesn't end the other rooms.

## Another game

1. In `internal/fair/`, write `game_yours.go` with a struct that fills in `Game` from `room.go`:
   - `act`: somebody does something. Return an `oops` with a text if they should read why it doesn't work.
   - `view`: what this member may see.
   - `left`: somebody has left the room.
   - `next` and `wake`: for games that go on by themselves, such as when the time is over. Otherwise, `next` returns 0.
   - `quick`, only if something changes many times per second, such as a drawing. When `act` returns `quickly`, only that goes to the pages.
2. In `room.go`, add it to `Room`, to `game` and to `started`. Fields that start with a capital letter are saved.
3. Write `web/js/games/yours.js`, and add it to `GAMES` in `web/js/app.js`, with the `kind` of its row in the lobby (see `ROWS`), and `draws: true` if only those play who take part (`inDraws`).
4. Give it colors at the top of `web/style.css`.
5. Write how to play it in `web/js/guides.js`: three or four short steps, each with a picture. Its address comes from the name of the game.
6. Add tests to `booths_test.go`, or to `teams_test.go` for a team game, and a round to `browser-test/play.js`.

**For a team game**, take the teams from `teams.go` instead of drawing some:

- `r.gather()` at the start puts those who came late into a team. `r.here(name)` are those who can play right now.
- `Turns` is for games in which one team after the other plays. `r.pair(names)` is for two teams against each other.
- `r.award(scores)` gives the points of the room to the best team. Do it once, at the end. A whole game is worth 3 points (`teamsGame`).
- Write a `remixed()`: somebody can mix again in the middle of your game.
- The pages have `room.teams` and `room.team(name)`, and `web/js/teams.js` has the parts to build them from. Add the game to `PLAY` in `web/js/games/groups.js`.
- Send lists with `list(…)`, because an empty one would be `null` on the pages.

**Be careful with fields that exist already.** Rooms from before an update are read with the new version.

## Pictures

- **Of the games:** they're from [Fluent Emoji](https://github.com/microsoft/fluentui-emoji). Add the name to a list in `scripts/fetch-images.py`, and run
  `uv run scripts/fetch-images.py`. For a new animal, also add it to `AVATARS` in `web/js/lib.js`.
- **Of these guides:** `npm run pictures` in `browser-test` makes all of them new. Nothing else should run next to it. Keep only
  those that should change, and put the others back with `git checkout`.

## Build it

| For | Command |
| --- | --- |
| Computers | `scripts/build-computers.sh v1.0.0` makes `dist/` |
| LazyDroidHost | `ANDROID_NDK_HOME=/path/to/ndk scripts/build-android.sh v1.0.0`, and then [`ldh`](https://github.com/LazyDroidHost/ldh-cli) with `ldh pack build` |
| Containers | `docker build -t lazy-fair .` |

## Releases (maintainers)

Push a tag: `v1.0.0` for a full release, or `v1.0.0-beta.1` for one that phones and `latest` skip. The [workflow](../.github/workflows/release.yml) tests it, and
publishes the signed web app, the programs for computers with their checksums, and the container image.

**After each full release:** write its version into `deploy/kubernetes.yaml`. Without that, new servers start with an old one.

**Once, before the first one:**

1. Make a key with `ldh new-key`, or take the one that you have. Keep a copy in a safe place: phones refuse updates with another key.
2. Put it into the repository: `gh secret set LDH_SIGNING_KEY < the-key-file`

**Once, after the first one:** look at the package on GitHub, and make it public if it isn't. Otherwise, nobody can download the image.

Don't rename the files of a release: people and scripts download them by name. Don't rename the repository without need either, because signatures are made for its name.
