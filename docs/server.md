# Running the server

Open `http://<your server>:8484` and create the owner account with the setup code:
`sudo cat /var/lib/atrilo/setup-code` for the Linux package, `docker compose logs` for Docker.

## Settings

Environment variables. With the Linux package, put them in `/etc/atrilo.env` and run
`sudo systemctl restart atrilo`.

| Variable | Default | What it does |
| --- | --- | --- |
| `ATRILO_PORT` | `8484` | Port. With Docker, change the first number under `ports` instead. |
| `ATRILO_BASE_PATH` | none | Path behind a proxy, such as `/atrilo`. |
| `ATRILO_LISTEN` | every address | Address and port together. `127.0.0.1:8484` when only a proxy on this machine should reach Atrilo. |
| `ATRILO_DATA` | `/var/lib/atrilo`, `/data` in Docker | Where the library lives. Back up this folder. |
| `ATRILO_CACHE_MB` | a tenth of free space | Most space for saved speech. |

## Update

Docker:

    git pull
    docker compose up -d --build

Linux package: install the newer package the same way. The service restarts by itself.

## Back up and restore

The library is one folder. Stop Atrilo before copying it.

Linux package:

    sudo systemctl stop atrilo
    sudo tar -C /var/lib/private -czf atrilo-backup.tar.gz --exclude=atrilo/cache --exclude=atrilo/voice atrilo
    sudo systemctl start atrilo

To restore, stop Atrilo, run `sudo tar -C /var/lib/private -xzf atrilo-backup.tar.gz` and start it.

Docker:

    docker compose stop
    docker compose cp atrilo:/data ./atrilo-backup
    docker compose start

The backup holds the key to your saved service keys. Keep it private.

## Remove

`sudo apt remove atrilo-server` or `sudo dnf remove atrilo-server`. The library stays in
`/var/lib/private/atrilo`. With Docker, `docker compose down` keeps it and
`docker compose down -v` deletes it.

## Other apps on the same server

Each app needs its own port. If 8484 is taken, set `ATRILO_PORT`; the log says so when it is.

To share a domain between apps, give each a subdomain (`books.example.com`) or a path
(`example.com/atrilo`). Apps under one domain can act for each other in the browser, so use a path
only if you trust all of them.

For a path, set `ATRILO_BASE_PATH=/atrilo` and pass the path on to Atrilo. Caddy:

    example.com {
        redir /atrilo /atrilo/
        handle /atrilo/* {
            reverse_proxy 127.0.0.1:8484
        }
    }

nginx: use the configuration below with `location /atrilo/` in place of `location /`, and keep
`proxy_pass` without a path after the port.

## HTTPS

Plain HTTP is not encrypted. On the internet, put a reverse proxy with a certificate in front and
set `ATRILO_LISTEN=127.0.0.1:8484` (with Docker, publish `"127.0.0.1:8484:8484"`). Phones need
HTTPS to install the web app and to save books for offline listening.

Caddy:

    books.example.com {
        reverse_proxy 127.0.0.1:8484
    }

nginx:

    server {
        listen 443 ssl;
        server_name books.example.com;
        ssl_certificate     /etc/letsencrypt/live/books.example.com/fullchain.pem;
        ssl_certificate_key /etc/letsencrypt/live/books.example.com/privkey.pem;

        location / {
            proxy_pass http://127.0.0.1:8484;
            proxy_set_header Host $host;
            proxy_set_header X-Forwarded-Proto $scheme;
            proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
            proxy_http_version 1.1;
            proxy_buffering off;
            proxy_read_timeout 600s;
            client_max_body_size 2g;
        }
    }

## Tailscale

`atrilo -tailscale`, or `ATRILO_TAILSCALE=yes`, also serves at a Tailscale HTTPS address without
opening any port.
