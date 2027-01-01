# Standalone, on a computer

LazyFair is one program with everything inside. It runs on a Mac, on Windows, on Linux and on a Raspberry Pi, and needs nothing else.

## Start it

Download the file for your computer from the [newest release](https://github.com/LazyDroidHost/lazy-fair/releases/latest):

| Computer | File |
| --- | --- |
| Mac with an Apple chip | `lazy-fair-macos-arm64` |
| Mac with an Intel chip | `lazy-fair-macos-amd64` |
| Windows | `lazy-fair-windows-amd64.exe` |
| Linux | `lazy-fair-linux-amd64` |
| Raspberry Pi | `lazy-fair-linux-arm64`, or `lazy-fair-linux-armv7` with a 32-bit system |

**Check the download:** get `SHA256SUMS.txt` from the same page too. Then run `sha256sum --ignore-missing -c SHA256SUMS.txt`, or on a Mac
`shasum -a 256 --ignore-missing -c SHA256SUMS.txt`. It has to say `OK`.

On macOS and Linux:

```sh
chmod +x lazy-fair-*
./lazy-fair-macos-arm64
```

Open <http://127.0.0.1:8080>. Only your own computer can reach it so far.

If macOS says that it can't check the program, and the checksum was right, run `xattr -d com.apple.quarantine lazy-fair-macos-arm64` once.

## With phones in the same Wi-Fi

Let others in with `HOST=0.0.0.0`:

```sh
HOST=0.0.0.0 ./lazy-fair-macos-arm64
```

On Windows, in PowerShell:

```powershell
$env:HOST = "0.0.0.0"; .\lazy-fair-windows-amd64.exe
```

Then find the address of your computer in the network settings, for example `192.168.1.20`, and **open `http://192.168.1.20:8080` on the computer
too**. The QR code leads to the address that the host has opened, so with `127.0.0.1` it would lead nowhere.

- If your computer asks whether the program may accept connections, say yes.
- The Wi-Fi of hotels and cafés often keeps devices apart. Use the hotspot of a phone instead.
- Without HTTPS, browsers don't let a page keep the screen on, share, or copy. Everything else works.

## With a temporary address on the internet

[`cloudflared`](https://developers.cloudflare.com/cloudflare-one/networks/connectors/cloudflare-tunnel/downloads/) gives your computer a public address with HTTPS, without an account:

```sh
TRUST_PROXY=cloudflare HOST_PASSWORD="something good" ./lazy-fair-linux-amd64 &
cloudflared tunnel --url http://127.0.0.1:8080
```

It prints an address that ends with `trycloudflare.com`. Open your room there. It works until you stop it.

## Always on, on a Linux server

Put the program at `/usr/local/bin/lazy-fair`, and save this as `/etc/systemd/system/lazy-fair.service`:

```ini
[Unit]
Description=LazyFair
After=network.target

[Service]
ExecStart=/usr/local/bin/lazy-fair
Environment=DATA_DIR=/var/lib/lazy-fair
Environment=PORT=8080
Environment=TRUST_PROXY=forwarded
# HOST_PASSWORD=... goes into this file, which only root may read:
EnvironmentFile=-/etc/lazy-fair.env
DynamicUser=yes
StateDirectory=lazy-fair
ProtectSystem=strict
ProtectHome=yes
NoNewPrivileges=yes
Restart=on-failure

[Install]
WantedBy=multi-user.target
```

```sh
sudo systemctl enable --now lazy-fair
journalctl -u lazy-fair
```

Then put a web server with HTTPS [in front of it](SETTINGS.md#behind-a-proxy).

**To update,** replace the program, and run `sudo systemctl restart lazy-fair`. The rooms stay.
