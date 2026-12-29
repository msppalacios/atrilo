# Install with Docker

**You need:** [Docker Engine](https://docs.docker.com/engine/install/) with Compose, on x86-64 or ARM.

## Start Atrilo

```sh
mkdir atrilo && cd atrilo
curl -O https://raw.githubusercontent.com/msppalacios/atrilo/main/compose.yaml
docker compose up -d
```

The first start builds Atrilo, which takes a few minutes.

## Create your account

```sh
docker compose logs
```

Copy the setup code, open `http://SERVER-IP:8484` and create the first account. It is the owner.

## compose.yaml

```yaml
services:
  atrilo:
    build: https://github.com/msppalacios/atrilo.git#main
    image: atrilo
    container_name: atrilo
    ports:
      - "8484:8484" # the first number is the port on your server
    volumes:
      - atrilo:/data
    restart: unless-stopped

volumes:
  atrilo:
```

To change settings, add an `environment` list to the service and run `docker compose up -d` again. See [Configuration](Configuration).

```yaml
    environment:
      ATRILO_BASE_PATH: /atrilo
```

## Next

[HTTPS and reverse proxies](Reverse-proxy) · [Update, back up and remove](Updates-and-backups)
