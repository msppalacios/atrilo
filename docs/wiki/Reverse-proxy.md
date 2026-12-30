# HTTPS and reverse proxies

On the internet, serve Atrilo over HTTPS. Phones also need HTTPS to install it as a web app and to save books for offline listening.

Use the reverse proxy you already run. If you have none, [Caddy](https://caddyserver.com/docs/install) gets and renews certificates for you.

## A subdomain

Caddy, in `/etc/caddy/Caddyfile`:

```
books.example.com {
    reverse_proxy 127.0.0.1:8484
}
```

Then `sudo systemctl reload caddy`.

nginx, with a certificate you already have:

```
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
```

## A proxy that runs in Docker

Put Atrilo on your proxy's network, here called `proxy`, and point the proxy at `atrilo:8484` instead of `127.0.0.1:8484`. Add this to `compose.yaml`, then run `docker compose up -d`:

```yaml
services:
  atrilo:
    networks: [proxy]

networks:
  proxy:
    external: true
```

Merge these lines into the `atrilo` service that is already there.

## A path on a shared domain

Set `ATRILO_BASE_PATH=/atrilo` ([how](Configuration)), and pass the path on to Atrilo. Apps under one domain can act for each other in the browser, so use a path only if you trust all of them.

Caddy:

```
example.com {
    redir /atrilo /atrilo/
    handle /atrilo/* {
        reverse_proxy 127.0.0.1:8484
    }
}
```

nginx: use `location /atrilo/` in place of `location /` above, and keep `proxy_pass` without a path after the port.

## Answer only the proxy

Docker: change the port line in `compose.yaml` to `"127.0.0.1:8484:8484"` and run `docker compose up -d`.

Packages:

```sh
echo ATRILO_LISTEN=127.0.0.1:8484 | sudo tee -a /etc/atrilo.env
sudo systemctl restart atrilo
```
