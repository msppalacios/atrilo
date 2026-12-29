# A server from scratch

This takes a fresh server to a library you can open from anywhere. You need a Linux server (x86-64 or ARM) running Ubuntu 24.04, Debian 13 or Fedora 40 or later, and a way to sign in to it with SSH.

## 1. Get a server

Any VPS or home server works. Rent one from a host you trust, choose Ubuntu 24.04, add your SSH key, and note its IP address. Then sign in:

```sh
ssh root@SERVER-IP
```

## 2. Update it

```sh
apt update && apt upgrade -y
```

On Fedora: `dnf upgrade -y`.

## 3. Install Atrilo

Follow one of these, then come back to step 4:

- [Docker](Install-with-Docker)
- [Linux server packages](Install-server-packages)

## 4. Open the port

If you use UFW:

```sh
ufw allow OpenSSH
ufw allow 8484/tcp
ufw enable
```

With firewalld: `firewall-cmd --permanent --add-port=8484/tcp && firewall-cmd --reload`. If your host has its own firewall in the control panel, allow TCP 8484 there too.

Docker opens published ports even when UFW is on. See [Docker's note on firewalls](https://docs.docker.com/engine/network/packet-filtering-firewalls/).

## 5. Create the first account

Find the setup code:

```sh
docker compose logs                  # Docker, from the atrilo folder
cat /var/lib/atrilo/setup-code       # packages
```

Open `http://SERVER-IP:8484` in a browser, enter the code, and choose a name and password. The first account is the owner.

> Over plain `http://`, your password and your books travel unencrypted. Add HTTPS before you use Atrilo on the internet.

## 6. Add HTTPS with your own domain

Point a domain, such as `books.example.com`, at the server's IP address with an `A` record. Then follow [HTTPS and reverse proxies](Reverse-proxy), and close port 8484:

```sh
ufw allow 80/tcp
ufw allow 443/tcp
ufw delete allow 8484/tcp
```

No domain? Use [Tailscale](Phones-and-remote-access) instead.

## Next

[First steps](First-steps) · [Update, back up and remove](Updates-and-backups)
