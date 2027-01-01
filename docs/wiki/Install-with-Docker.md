# Install with Docker

**You need:** [Docker Engine](https://docs.docker.com/engine/install/) with Compose and [Git](https://git-scm.com/downloads), on x86-64 or ARM.

## Start Atrilo

Atrilo uses port 8484. If another app has it, change the first number under `ports` in `compose.yaml` before you start.

```sh
git clone https://github.com/msppalacios/atrilo.git
cd atrilo
docker compose up -d
```

The first start takes a few minutes.

## Create your account

```sh
docker compose logs
```

Copy the setup code, open `http://SERVER-IP:8484` and create the first account. It is the owner.

## compose.yaml

```yaml
services:
  atrilo:
    build: .
    image: atrilo
    container_name: atrilo
    ports:
      - "8484:8484" # the first number is the port on your server
    volumes:
      - atrilo:/data
    extra_hosts:
      - "host.docker.internal:host-gateway" # to use Ollama or LM Studio on this machine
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
