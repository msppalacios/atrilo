# Set up a server

A server is a computer that stays on. To use Atrilo on your own Mac or Linux computer instead, install the [Mac app](Install-on-Mac) or the [Linux app](Install-on-Linux).

## 1. Get the server ready

### A rented server (VPS)

1. Rent one with **Ubuntu 24.04** and 2 GB of memory or more.
2. Note the **IP address** and password the company gives you.
3. On your own computer, open **Terminal** (Mac or Linux) or **PowerShell** (Windows) and connect:

```sh
ssh root@SERVER-IP
```

Type `yes` if asked, then the password (it does not show as you type). Run the rest of the commands here.

### A computer at home

Use a spare computer that can stay on. Installing Ubuntu erases it.

1. Install **Ubuntu Server 24.04** by following [Ubuntu's guide](https://ubuntu.com/tutorials/install-ubuntu-server). When it offers **Install OpenSSH server**, say yes.
2. Sign in on that computer and find its address on your network:

```sh
hostname -I
```

The first number, such as `192.168.1.20`, is your **server's address**. Reserve it for this computer in your router's settings.

## 2. Install Atrilo

Put the number of the [latest release](https://github.com/msppalacios/atrilo/releases/latest) in the first line, then run the lines one at a time:

```sh
V=0.2.3
ARCH=$(dpkg --print-architecture)
sudo apt update && sudo apt upgrade -y
wget https://github.com/msppalacios/atrilo/releases/download/v$V/atrilo-server-$V-linux-$ARCH.deb
sudo apt install -y ./atrilo-server-$V-linux-$ARCH.deb
```

Atrilo is now running and starts again after a restart. For Fedora or Docker, see [server packages](Install-server-packages) or [Docker](Install-with-Docker), then go to step 3.

## 3. Choose how you will reach it

| You want | Follow | Works for |
| --- | --- | --- |
| To use it only at home | [At home only](#at-home-only) | A computer at home |
| To use it anywhere, the easy way | [Anywhere with Tailscale](#anywhere-with-tailscale) | Both |
| To use it anywhere, at your own web address | [Anywhere with your own domain](#anywhere-with-your-own-domain) | A rented server |

### At home only

Your address is `http://SERVER-ADDRESS:8484`, such as `http://192.168.1.20:8484`. It opens on devices on the same network. Offline listening needs one of the other two options.

### Anywhere with Tailscale

[Tailscale](https://tailscale.com) gives your server a secure web address on its free plan, with no domain and no open ports.

1. Create a Tailscale account.
2. On the server, turn Tailscale on and watch the log:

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

1. Buy a domain. In its settings, add an **A record** that points a name, such as `books.example.com`, to your server's IP address.
2. If your hosting company has a firewall in its control panel, allow TCP ports 80 and 443.
3. Install Caddy, which secures the address: [Caddy's instructions for Ubuntu](https://caddyserver.com/docs/install#debian-ubuntu-raspbian).
4. Point Caddy at Atrilo, using your name in place of `books.example.com`. This replaces Caddy's settings file. If the server already runs websites, [add to the file](Reverse-proxy) instead.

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
