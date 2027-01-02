<h1 align="center">LazyFair</h1>

<p align="center"><strong>A little funfair in everybody's pocket.</strong></p>

<p align="center">Twenty-three party games for your pub quiz, your team meeting or your family dinner.<br>
Open a room, show the QR code, and play. <strong>No app, no accounts, no ads.</strong></p>

<p align="center"><img src="docs/images/hero.webp" alt="LazyFair on a big screen, with a QR code and a Ferris wheel full of animals, and on two phones: a quiz question, and a big red buzzer." width="860"></p>

<p align="center">
  <a href="docs/LAZYDROIDHOST.md"><strong>Put it on an old phone</strong></a> ·
  <a href="docs/PLAYING.md"><strong>How to play</strong></a> ·
  <a href="https://github.com/LazyDroidHost/lazy-fair/releases/latest"><strong>Download</strong></a>
</p>

## Step right up

### Everybody for themselves

| Booth | What happens |
| --- | --- |
| 🚨 **First to Buzz** | Everybody gets a big red button. You get the ranking of each round, down to the millisecond |
| 🧠 **Quiz Show** | Your questions, 2 to 4 choices, and more points for fast right answers. Everybody for themselves, or team against team |
| 🎨 **Doodle Guess** | One draws, and the lines show up on all screens at once. Everybody else types what it could be |
| 🤥 **Two Truths and a Lie** | Everybody writes three things about themselves. Who finds the lie? |
| 🐑 **Odd One Out** | All know the secret word, except one. One hint each, and then you vote |
| 🎱 **Bingo** | A card on every phone. You draw the numbers, or they come by themselves |
| 🎯 **Closest Guess** | How many candies are in the jar? The closest number wins, and if two are as close, the faster one |
| ✂️ **Rock Paper Scissors** | Two fight, everybody else cheers |
| 🪙 **Heads or Tails** | Pick a side, and the coin flies. Whoever is wrong is out, and the last one standing wins. For 2 people or 100 |

### Team against team

Mix your teams once in **Group Mixer**, and they keep their score all evening.

| Booth | What happens |
| --- | --- |
| 📣 **Three Rounds** | Everybody writes words, and the teams guess them three times: explained, with only one word, and acted out |
| 📋 **Top Answers** | Why are people late for work? Six answers are hidden, and the best one is worth the most |
| 🤫 **Don't Say It** | Explain a banana, but not with *yellow*, *fruit*, *monkey*, *peel* or *bent*. The others press the bell |
| 🥷 **Word Spies** | Two teams look for their words among 24. Only the chiefs know where they are, and one word is a trap |
| 🖌️ **Doodle Race** | One of each team draws, and all of them draw the same word. The first team that finds it gets the point |
| 💪 **Tug of War** | Two teams tap as fast as they can, and the rope moves live. With your teams from Group Mixer, or with new ones |

### All together

| Booth | What happens |
| --- | --- |
| 💡 **One Hint Each** | One of you looks for the secret word, and everybody else writes one hint. The same hint twice? Both are gone. You win or lose together |
| 👀 **Who's Most Likely To…?** | One question, and everybody votes for somebody. Nobody sees who voted for whom |
| ⚖️ **This or That** | Pizza or tacos? Everybody's animal runs to one side |
| 📊 **Quick Poll** | Ask the room, with 2 to 20 choices. Your guests can add their own, if you let them |

### Leave it to chance

| Booth | What happens |
| --- | --- |
| 🎡 **Spin the Wheel** | Picks one person: for the raffle, for who goes first, or for who does the dishes |
| 🌮 **Group Mixer** | Teams by pure chance. You could end up with the Wobbly Tacos. They stay together for all team games, with one scoreboard |
| 🦆 **Who Goes When** | Gets all your ducks in a row, in a random order |
| 🎅 **Instant Santa** | Secret Santa without the hat and the paper slips: wish lists with links, one tap to draw, and nobody knows who got whom. Not even the host |

<p align="center"><img src="docs/images/phones.webp" alt="Five phones: rock, paper, scissors, a right answer in the quiz, the wheel with its winner, two groups with silly names, and Instant Santa with the two wishes of somebody." width="860"></p>

## Why you'll like it

- 📱 **Scan and play.** Guests need a browser and a name. Then they pick an animal, and it gets on the Ferris wheel
- ❓ **Nobody has to explain the rules.** Each game has a short guide with pictures, one tap away
- 🎪 **One room for the whole evening.** Go from the quiz to the raffle to the groups. Nobody has to join again
- ⚡ **Fair buzzers.** LazyFair measures how slow each phone's connection is, and takes that off its time
- 🎲 **Fair draws.** Winners, teams and groups come from the secure random numbers of the operating system, and everybody has the same chance
- 🤫 **No peeking.** Right answers and secret numbers only reach the phones when it's time
- 🔒 **Private rooms.** Put a password on yours, and it's also yours to close
- 🐢 **Tiny.** One program of about 9 MB. No database and no other servers, so it also works in a cabin without internet
- 🙈 **Nobody is watching.** No trackers, no cookies, and unused rooms [delete themselves](docs/PRIVACY.md)

## Your old phone can host it

**LazyFair is made for [LazyDroidHost](https://github.com/LazyDroidHost/lazy-droid-host)**, the app that turns the Android phone in
your drawer into a web server. You don't rent anything, open a port, or touch a command line:

1. **Install LazyDroidHost** on a phone with Android 9 or newer.
2. **Add a website** with the repository `LazyDroidHost/lazy-fair`.
3. **Switch on a public address.** A temporary one takes one tap. Your own domain works too.

From then on, the phone runs the fair and installs new versions by itself. If one doesn't work, it goes back to the one before.
**[Here is how, step by step](docs/LAZYDROIDHOST.md).**

## Or put it anywhere else

It's one program with everything inside, so it feels at home on a laptop, a Raspberry Pi or a cluster.

**Docker:**

```sh
docker run -d --name lazy-fair -p 8080:8080 -v lazy-fair:/data ghcr.io/lazydroidhost/lazy-fair
```

**Without Docker:** [download](https://github.com/LazyDroidHost/lazy-fair/releases/latest) the file for your computer, and start it.

| You have | Your guide |
| --- | --- |
| An old Android phone | [LazyDroidHost](docs/LAZYDROIDHOST.md) |
| A Mac, a Windows or Linux computer, or a Raspberry Pi | [Standalone](docs/STANDALONE.md) |
| Docker, Docker Compose or Kubernetes | [Containers](docs/CONTAINERS.md) |

## Guides

| To play | To host | To build |
| --- | --- | --- |
| [Playing, game by game](docs/PLAYING.md) | [Settings, proxies and backups](docs/SETTINGS.md) | [Development](docs/DEVELOPMENT.md) |
| [Privacy and safety](docs/PRIVACY.md) | [LazyDroidHost](docs/LAZYDROIDHOST.md), [standalone](docs/STANDALONE.md), [containers](docs/CONTAINERS.md) | [Another game](docs/DEVELOPMENT.md#another-game) |

Something broken, or an idea for a nineteenth booth? [Tell us](https://github.com/LazyDroidHost/lazy-fair/issues).

## License

[BSD 3-Clause](LICENSE) © Joseph Baking

The lovely pictures are [Fluent Emoji](https://github.com/microsoft/fluentui-emoji) by Microsoft, under the MIT license. All other credits
are in [credits.txt](web/credits.txt).
