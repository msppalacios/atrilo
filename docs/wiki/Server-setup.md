# Set up a server

A server is a computer that stays on. To use Atrilo on your own Mac or Linux computer instead, install the [Mac app](Install-on-Mac) or the [Linux app](Install-on-Linux).

## 1. Choose where it runs

- [A home server you already have](#2-install-on-a-home-server)
- [A rented server (VPS)](#2-install-on-a-rented-server-vps)

## 2. Install on a home server

Atrilo installs beside your other apps, on the system the server already runs. It uses port **8484**. If another app has that port, [give Atrilo a different one](Configuration#other-apps-on-the-same-server).

Sign in to your server and pick one:

| Your server has | Use |
| --- | --- |
| Docker, on any distribution | [Docker](Install-with-Docker) |
| Debian 13 or Ubuntu 24.04 | [The .deb package](Install-server-packages#install) |
| Fedora 40 or later | [The .rpm package](Install-server-packages#install) |
| Another distribution with glibc and systemd | [The tarball](Install-server-packages#without-a-package) |

Then go to step 3.

## 2. Install on a rented server (VPS)

1. Rent one with **Ubuntu 24.04** and 2 GB of memory or more.
2. Note the **IP address** and password the company gives you.
3. On your own computer, open **Terminal** (Mac or Linux) or **PowerShell** (Windows) and connect:

```sh
ssh root@SERVER-IP
```

Type `yes` if asked, then the password (it does not show as you type).

4. Put the number of the [latest release](https://github.com/msppalacios/atrilo/releases/latest) in the first line, then run the lines one at a time:

```sh
V=0.6.1
ARCH=$(dpkg --print-architecture)
sudo apt update && sudo apt upgrade -y
wget https://github.com/msppalacios/atrilo/releases/download/v$V/atrilo-server-$V-linux-$ARCH.deb
sudo apt install -y ./atrilo-server-$V-linux-$ARCH.deb
```

Atrilo is now running and starts again after a restart. To use [Docker](Install-with-Docker) or [Fedora](Install-server-packages) instead, follow that page.

## 3. Choose how you will reach it

| You want | Follow | Works for |
| --- | --- | --- |
| To use it only at home | [At home only](#at-home-only) | A home server |
| To use it anywhere, the easy way | [Anywhere with Tailscale](#anywhere-with-tailscale) | Both |
| To use it anywhere, at your own web address | [Anywhere with your own domain](#anywhere-with-your-own-domain) | Both |

### At home only

Your address is `http://SERVER-ADDRESS:8484`, such as `http://192.168.1.20:8484`. Use your port if you changed it. It opens on devices on the same network. Offline listening needs one of the other two options.

### Anywhere with Tailscale

[Tailscale](https://tailscale.com) gives your server a secure web address on its free plan, with no domain and no open ports.

1. Create a Tailscale account.
2. On the server, turn Tailscale on and watch the log (with Docker, [follow these steps](Phones-and-remote-access#tailscale)):

```sh
echo ATRILO_TAILSCALE=yes | sudo tee -a /etc/atrilo.env
sudo systemctl restart atrilo
sudo journalctl -u atrilo -f
```

3. Open the sign-in link that appears and sign in.
4. If the log asks for them, turn on [HTTPS certificates](https://tailscale.com/s/https) and [Funnel](https://tailscale.com/s/no-funnel).
5. When the log says `Atrilo is also at https://…`, that is your address. Press `Ctrl+C` to leave the log.

Anyone with the address can see the sign-in screen. Use a strong password.

### Anywhere with your own domain

If your server already has a reverse proxy, [add Atrilo to it](Reverse-proxy) and skip the steps below.

1. Buy a domain. In its settings, add an **A record** that points a name, such as `books.example.com`, to your server's IP address.
2. If your hosting company has a firewall in its control panel, allow TCP ports 80 and 443.
3. Install Caddy, which secures the address: [Caddy's instructions for Ubuntu](https://caddyserver.com/docs/install#debian-ubuntu-raspbian).
4. Point Caddy at Atrilo, using your name in place of `books.example.com`. This replaces Caddy's settings file.

```sh
printf 'books.example.com {\n    reverse_proxy 127.0.0.1:8484\n}\n' | sudo tee /etc/caddy/Caddyfile
sudo systemctl reload caddy
echo ATRILO_LISTEN=127.0.0.1:8484 | sudo tee -a /etc/atrilo.env
sudo systemctl restart atrilo
```

Your address is `https://books.example.com`.

## 4. Create your account

Show the setup code:

```sh
sudo cat /var/lib/atrilo/setup-code
```

With Docker, run `docker compose logs` in the `atrilo` folder instead.

Open your address, enter the code, and choose a name and password. The first account is the owner.

## Next

[First steps](First-steps) · [Add it to your phone](Phones-and-remote-access) · [Update, back up and remove](Updates-and-backups)
