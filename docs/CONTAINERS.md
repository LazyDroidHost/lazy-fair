# Docker and Kubernetes

The image is `ghcr.io/lazydroidhost/lazy-fair`. It's about 14 MB, and has only the program in it: no shell and no Linux distribution.
It runs on `amd64`, `arm64` and `arm/v7`, as a user without any rights.

| Tag | What you get |
| --- | --- |
| `latest` | The newest full release |
| `1.0.0` | Exactly this version. Better for a server |

Everything that it keeps is in `/data`. It listens on port 8080. All settings are in [Settings](SETTINGS.md).

## Docker

```sh
docker run -d --name lazy-fair --restart unless-stopped \
  -p 8080:8080 -v lazy-fair:/data \
  -e HOST_PASSWORD="something good" \
  ghcr.io/lazydroidhost/lazy-fair
```

Open it by the address of your computer, such as `http://192.168.1.20:8080`. With `localhost`, the QR code would lead nowhere.

**A folder instead of a volume?** The program runs as user 65532, so the folder has to belong to that one: `sudo chown 65532:65532 rooms`.

## Docker Compose

Copy [compose.yaml](../deploy/compose.yaml) into a folder of its own, and run:

```sh
docker compose up -d
```

To update: `docker compose pull && docker compose up -d`.

## Kubernetes

[kubernetes.yaml](../deploy/kubernetes.yaml) has all of it: a deployment, a volume, a service, an ingress and a secret. Download it, change the
two hostnames and the password, take the [newest version](https://github.com/LazyDroidHost/lazy-fair/releases/latest) of the image, and run:

```sh
kubectl apply -f kubernetes.yaml
```

- **Keep it at one replica.** The rooms are in the memory of the program. A second one wouldn't know them, and half of your guests would stand in front of a closed gate.
- **Updates take a few seconds.** The old one ends before the new one starts, and then all pages come back by themselves.
- **The ingress has to let WebSockets through.** Most do that without a setting.
- **The certificate** goes into the secret `lazy-fair-tls`. If cert-manager makes yours, add its annotation to the ingress.
- **It works with the strictest rules:** no root, no rights, and a file system that it can only read. Only `/data` can be written.

## Build it yourself

```sh
docker build -t lazy-fair .
```
