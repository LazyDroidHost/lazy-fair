# Settings, proxies and backups

## Settings

LazyFair has no configuration file. It reads environment variables when it starts. On a phone, LazyDroidHost
[asks you for them](LAZYDROIDHOST.md#settings), and takes care of the rest.

| Name | Without it | What it does |
| --- | --- | --- |
| `HOST_PASSWORD` | Anybody can open rooms | Only who knows it can open a room. Guests never need it |
| `MAX_PEOPLE` | `100` | Most guests in a room, from 2 to 500 |
| `HOST` | `127.0.0.1` | Where it listens. `0.0.0.0` lets others in. The container has that already |
| `PORT` | `8080` | The port |
| `DATA_DIR` | The folder it starts in | It keeps the rooms in the folder `rooms` in there. In the container, it's `/data` |
| `TRUST_PROXY` | Nobody | [Who may say](#behind-a-proxy) where visitors come from: `forwarded` or `cloudflare` |

`lazy-fair version` says which version it is.

## Behind a proxy

With a proxy in front, all visitors seem to come from the proxy. So LazyFair would think that one person types all the wrong passwords,
and [lock out everybody](PRIVACY.md#against-strangers) after 30 of them. Tell it whom to believe:

| `TRUST_PROXY` | When |
| --- | --- |
| `forwarded` | Your proxy sends `X-Forwarded-For`, as Caddy, nginx, Traefik and the ingresses of Kubernetes do |
| `cloudflare` | Only a Cloudflare Tunnel leads to it. It sends `CF-Connecting-IP` |
| nothing | Visitors reach it directly |

**Only set it if everybody has to go through the proxy.** Otherwise, visitors could make up an address for each try.

The proxy has to:

- let **WebSockets** through,
- keep the **`Host`** that the visitor has opened, because the QR code is made from it,
- send **`X-Forwarded-Proto`**, so that the QR code starts with `https`,
- and give LazyFair **a hostname of its own**. A folder such as `example.com/fair/` doesn't work.

### Caddy

It does all of that by itself, also the certificate:

```text
fair.example.com {
	reverse_proxy 127.0.0.1:8080
}
```

### nginx

```nginx
map $http_upgrade $connection_upgrade {
    default upgrade;
    ''      close;
}

server {
    listen 443 ssl;
    server_name fair.example.com;
    ssl_certificate     /etc/ssl/fair.pem;
    ssl_certificate_key /etc/ssl/fair.key;

    location / {
        proxy_pass http://127.0.0.1:8080;
        proxy_http_version 1.1;
        proxy_set_header Host $http_host;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection $connection_upgrade;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

## Health

`/healthz` answers `ok` as long as the program runs.

## Backups

Each room is one JSON file in `rooms`, in the data folder. To keep them, copy that folder. To bring them back, stop LazyFair, put the files there, and start
it again. They [aren't encrypted](PRIVACY.md#who-can-see-what), so look after the copy.

Changes are saved within 2 seconds. If the power goes out, at most that much is lost, and the drawing or tug of war that is going on. After a normal stop, nothing is.

## Limits

| What | How much |
| --- | --- |
| Rooms at the same time | 500 |
| Rooms that one address can open | 20 per hour |
| Open pages of one person | 8 |
| How long an unused room stays | 7 days, or 90 with wish lists |
| How many copies of the program can share the rooms | One |
