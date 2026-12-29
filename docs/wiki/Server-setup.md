# Set up a server

A server is a computer that stays on, so your library is there whenever you want it. If you only want Atrilo on a Mac or Linux computer you already use, skip this page and install the [Mac app](Install-on-Mac) or the [Linux app](Install-on-Linux).

There are four steps. You type each command, then press Enter.

## 1. Get the server ready

Follow **one** of these two.

### A rented server (VPS)

A VPS is a computer you rent from a hosting company and control over the internet.

1. Rent one with **Ubuntu 24.04** and 2 GB of memory or more.
2. Note its **IP address** and password, which the company shows you or emails to you.
3. On your own computer, open **Terminal** (Mac or Linux) or **PowerShell** (Windows) and connect, using your server's address:

```sh
ssh root@SERVER-IP
```

Type `yes` if asked whether to continue, then the password. The password stays invisible while you type. What you type from now on runs on the server.

### A computer at home

Use a spare computer that can stay switched on. This erases what is on it.

1. Install **Ubuntu Server 24.04** by following [Ubuntu's guide](https://ubuntu.com/tutorials/install-ubuntu-server). When it offers **Install OpenSSH server**, say yes.
2. Sign in on that computer and find its address on your network:

```sh
hostname -I
```

The first number, such as `192.168.1.20`, is your **server's address**. In your router's settings, reserve that address for this computer so it does not change.

## 2. Install Atrilo

Find the number of the [latest release](https://github.com/msppalacios/atrilo/releases/latest), such as `0.2.0`, and put it in the first line. Then run these lines one at a time:

```sh
V=0.2.0
ARCH=$(dpkg --print-architecture)
sudo apt update && sudo apt upgrade -y
wget https://github.com/msppalacios/atrilo/releases/download/v$V/atrilo-server-$V-linux-$ARCH.deb
sudo apt install -y ./atrilo-server-$V-linux-$ARCH.deb
```

When it finishes, Atrilo is running and starts by itself after a restart. Fedora and Docker: see [server packages](Install-server-packages) or [Docker](Install-with-Docker), then continue with step 3.

## 3. Choose how you will reach it

| You want | Follow | Works for |
| --- | --- | --- |
| To use it only at home | [At home only](#at-home-only) | A computer at home |
| To use it anywhere, the easy way | [Anywhere with Tailscale](#anywhere-with-tailscale) | Both |
| To use it anywhere, at your own web address | [Anywhere with your own domain](#anywhere-with-your-own-domain) | A rented server |

### At home only

Your address is `http://SERVER-ADDRESS:8484`, for example `http://192.168.1.20:8484`. It opens on any phone or computer on the same network. There is nothing to set up.

Saving books for offline listening needs one of the other two ways.

### Anywhere with Tailscale

[Tailscale](https://tailscale.com) is a service with a free plan that gives your server a secure web address. There are no ports to open and you do not need a domain.

1. Create a Tailscale account.
2. On the server, turn it on and watch the log:

```sh
echo ATRILO_TAILSCALE=yes | sudo tee -a /etc/atrilo.env
sudo systemctl restart atrilo
sudo journalctl -u atrilo -f
```

3. Open the sign-in link that appears and sign in.
4. If the log asks for them, turn on [HTTPS certificates](https://tailscale.com/s/https) and [Funnel](https://tailscale.com/s/no-funnel).
5. When the log says `Atrilo is also at https://…`, that is your address. Press `Ctrl+C` to leave the log.

Anyone who has the address can see the sign-in screen, so choose a strong password.

### Anywhere with your own domain

1. Buy a domain. Where you bought it, add an **A record** that points a name, such as `books.example.com`, to your server's IP address.
2. If your hosting company has a firewall in its control panel, allow TCP ports 80 and 443.
3. Install Caddy, which makes the address secure, by following [Caddy's instructions for Ubuntu](https://caddyserver.com/docs/install#debian-ubuntu-raspbian).
4. Point Caddy at Atrilo, with your own name in place of `books.example.com`. This replaces Caddy's settings file, so on a server that already runs websites, [add to it](Reverse-proxy) instead.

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

Open your address from step 3 in a browser, enter the code, and choose a name and password. The first account is the owner.

## Next

[First steps](First-steps) · [Add it to your phone](Phones-and-remote-access) · [Update, back up and remove](Updates-and-backups)
