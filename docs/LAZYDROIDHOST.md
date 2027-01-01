# On an old phone, with LazyDroidHost

[LazyDroidHost](https://github.com/LazyDroidHost/lazy-droid-host) is an Android app that runs websites and web apps on a phone, and puts them online
through a Cloudflare Tunnel. LazyFair is made for it, so this is the easiest way to host it.

**You need** a spare phone with Android 9 or newer, a charger, and about fifteen minutes.

## Install it

1. **Install LazyDroidHost.** Its [setup guide](https://github.com/LazyDroidHost/lazy-droid-host/blob/main/docs/GETTING-STARTED.md) has every step.
2. **Add a website** with the repository `LazyDroidHost/lazy-fair`.
3. LazyDroidHost sees that it's a web app, and asks you to **install a Runner**. That's a small app that keeps it apart from the rest of the phone.
4. It asks for the [settings](#settings). You can leave them as they are.
5. LazyFair starts.

## Put it online

Guests have to reach the phone. Choose one:

| Way | Good for |
| --- | --- |
| **Temporary address**, one tap | Tonight's party. The address changes each time |
| **[Your own domain](https://github.com/LazyDroidHost/lazy-droid-host/blob/main/docs/OWN-DOMAIN.md)** | A fair that is always open, and for Instant Santa, where people come back for weeks |
| **Local network** | A place without internet. Everybody has to be in the same Wi-Fi |

**Open the room at the address that your guests will use.** The QR code leads to the address in your own browser. If you open the room at `192.168.1.50`,
guests on mobile data can't get in.

## Settings

They're in LazyDroidHost, in LazyFair's **Settings** under **Settings of the web app**.

| Setting | What it does |
| --- | --- |
| **Password for hosts** | Only who knows it can open a room. Without one, anybody who finds the website can. **Set one if your fair is always online.** Guests never need it |
| **Most guests in a room** | 100, unless you change it |

When you save, LazyFair starts again. Open rooms come back by themselves after a few seconds.

## Updates

LazyDroidHost installs each new version by itself, and watches it for a minute. If it doesn't work, the old one comes back, with all rooms.

Everybody in a room loses the connection for a few seconds during an update. If you don't want that in the middle of a quiz, set the website to **Ask first**.

## Good to know

- **The rooms are only on the phone.** They aren't in a backup of LazyDroidHost. If you remove the website, they're gone.
- **How many people can play?** Once, 100 pretended guests all buzzed in the same moment, and LazyFair needed less than a tenth of a second of a
  computer's processor. That was on a laptop, though. An old phone is slower, but this leaves a lot of room.
- **Something is wrong?** Look at **Log** > **Printed by the program**. The guide for web apps has
  [more help](https://github.com/LazyDroidHost/lazy-droid-host/blob/main/docs/WEB-APPS.md#if-it-doesnt-work).
