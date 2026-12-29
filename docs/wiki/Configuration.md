# Configuration

Settings are optional. These environment variables change how the server runs. Most are also command line flags: run `atrilo -help`.

With the Linux packages, put them in `/etc/atrilo.env` and run `sudo systemctl restart atrilo`. With Docker, add them under `environment` in `compose.yaml` and run `docker compose up -d`.

| Variable | Default | What it does |
| --- | --- | --- |
| `ATRILO_PORT` | `8484` | Port. With Docker, change the first number under `ports` instead. |
| `ATRILO_BASE_PATH` | none | Path behind a proxy, such as `/atrilo`. |
| `ATRILO_LISTEN` | every address | Address and port together, such as `127.0.0.1:8484`. |
| `ATRILO_DATA` | `/var/lib/atrilo`, `/data` in Docker | Where your library lives. |
| `ATRILO_CACHE_MB` | a tenth of free space | Most space for saved speech. |
| `ATRILO_UPDATE_CHECK` | on | `off` stops Atrilo asking GitHub whether there is a newer version. |
| `ATRILO_TAILSCALE` | off | `yes` also serves at a Tailscale HTTPS address. |
| `ATRILO_TAILSCALE_NAME` | `atrilo` | Machine name on Tailscale. It appears in a public certificate log. |

## Other apps on the same server

Each app needs its own port. If another app has 8484, give Atrilo a different one:

- **Docker:** change the port line to `"8500:8484"`, then `docker compose up -d`.
- **Packages:** add `ATRILO_PORT=8500` to `/etc/atrilo.env`, then `sudo systemctl restart atrilo`.

Use the new port in your firewall, browser address and proxy. To share a domain between apps, give Atrilo a [subdomain or a path](Reverse-proxy).

## In Atrilo

The owner sets up model services, invites people and manages the account under **Settings**.
