# Running the server

Atrilo listens on port 8484 on every address, as other self-hosted apps do. The first visitor needs
the setup code from the server's log to create the owner account, so a stranger who finds a new
server cannot claim it.

## Settings

Environment variables. With the Linux package, put them in `/etc/atrilo.env` and run
`sudo systemctl restart atrilo`.

| Variable | Default | What it does |
| --- | --- | --- |
| `ATRILO_LISTEN` | `:8484` | Address and port. `127.0.0.1:8484` when only a proxy on this machine should reach it. |
| `ATRILO_DATA` | `/var/lib/atrilo`, `/data` in Docker | Where the library lives. Back up this folder. |
| `ATRILO_CACHE_MB` | a tenth of free space | Most space for saved speech. |

## HTTPS

Plain HTTP works, but anyone between you and the server can read what you send, your password
included. On the internet, put a reverse proxy with a certificate in front, and set
`ATRILO_LISTEN=127.0.0.1:8484` (with Docker, publish `"127.0.0.1:8484:8484"`). Phones only install
a web app, as opposed to a shortcut, from an HTTPS address.

Caddy gets and renews the certificate itself:

    books.example.com {
        reverse_proxy 127.0.0.1:8484
    }

nginx, with a certificate you already have:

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
            proxy_buffering off;          # chat answers arrive as they are written
            proxy_read_timeout 600s;      # the first download of a voice takes a while
            client_max_body_size 200m;    # books
        }
    }

## Tailscale

Optional. `atrilo -tailscale` also serves at a Tailscale HTTPS address, without opening any port.
