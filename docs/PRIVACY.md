# Privacy and safety

## What it keeps

| What | Where | How long |
| --- | --- | --- |
| The names, animals, answers, votes, drawings, points and wishes in a room | In a file on the server | Until the host closes the room, or 7 days after it was last used. 90 days with wish lists |
| Your place in your rooms, your last name and animal, and your last quiz | Only in your browser | Until you delete the data of the website there |
| The address of visitors | In memory, to [stop people who guess](#against-strangers) | Up to an hour or so, until the count starts again. Never in a file |

- **No accounts, e-mail addresses or cookies.** A name can be anything.
- **No trackers, and nothing from other servers.** Also the fonts and pictures come from LazyFair itself.
- What **the server in front of it** writes down is up to that one. [LazyDroidHost](https://github.com/LazyDroidHost/lazy-droid-host/blob/main/docs/LOGS.md#privacy) doesn't store who visited.

## Who can see what

- **Everybody in a room** sees the names and animals of the others, and how the games go.
- **The host** also sees who has answered, guessed or made a wish list. Not what, before it's time, and never who is whose Santa.
- **Nobody in the room** ever sees who chose what in Quick Poll, or who voted for whom in Who's Most Likely To…?
- **Whoever has your private link** is you.
- **Whoever runs the server can read everything**, also who is whose Santa. The rooms are plain files. If that matters to you, let somebody host who doesn't play.

## What a room is protected by

- **Its code** has five letters, so there are 3.2 million. It's meant for a party, not for secrets: give a room a password if strangers must not get in.
- **The room password** is only kept scrambled (PBKDF2), and so are the keys in the private links (SHA-256). Nobody can read them from the files.
- **HTTPS** comes from LazyDroidHost, Cloudflare or your proxy. With a plain `http://` address, others in the same Wi-Fi could read along.

## Against strangers

If your fair is always on the internet, **set a [password for hosts](SETTINGS.md)**. These limits are always there:

- After 30 wrong codes or passwords from one address, it has to wait for up to 10 minutes.
- After 100 wrong passwords for one room, nobody new can join it for up to 10 minutes. Whoever is in it already doesn't notice.
- One address can open 20 rooms per hour.

## Links in wish lists

Anybody in Instant Santa can add a link, so LazyFair doesn't trust them:

- Only addresses of websites work, with `http` or `https`. Ones with a name or password in them, a trick to look like another website, are refused.
- Before one opens, you see **the whole address** and who added it. The name of the website is marked.
- There is an extra warning if the website isn't encrypted, or has letters in its name that could be there to fool you.
- The other website doesn't learn where you came from.

## Found a security hole?

Please [report it privately](https://github.com/LazyDroidHost/lazy-fair/security/advisories/new), not as a public issue.
