# Install the server packages

**You need:** Ubuntu 24.04, Debian 13, Fedora 40 or later, on x86-64 or ARM. For other distributions, see [Without a package](#without-a-package).

## Install

Download the `atrilo-server` package from [the latest release](https://github.com/msppalacios/atrilo/releases/latest). Replace `<version>`, and use `arm64` on an ARM machine.

```sh
V=<version>
wget https://github.com/msppalacios/atrilo/releases/download/v$V/atrilo-server-$V-linux-amd64.deb
sudo apt install ./atrilo-server-$V-linux-amd64.deb
```

On Fedora, download the `.rpm` and run `sudo dnf install` on it. Atrilo starts once installed.

## Create your account

```sh
sudo cat /var/lib/atrilo/setup-code
```

Open `http://SERVER-IP:8484`, enter the code and create the first account. It is the owner.

## Manage the service

```sh
systemctl status atrilo
sudo systemctl restart atrilo
journalctl -u atrilo -f        # the log
```

Settings go in `/etc/atrilo.env`. See [Configuration](Configuration).

## Without a package

For distributions with glibc and systemd. Alpine is not one of them.

1. Install FFmpeg and espeak-ng with your distribution's package manager.
2. Download the tarball and install the service. Replace `<version>`, and use `arm64` on an ARM machine.

```sh
V=<version>
wget https://github.com/msppalacios/atrilo/releases/download/v$V/atrilo-server-$V-linux-amd64.tar.gz
tar -xzf atrilo-server-$V-linux-amd64.tar.gz
sudo install -m 755 atrilo-$V/atrilo /usr/bin/atrilo
sudo cp atrilo-$V/atrilo.service /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable --now atrilo
```

The setup code, address and service commands are the same as above.

A Mac tarball for Apple silicon is on the same page. Unpack it and run `./atrilo`, with FFmpeg and espeak-ng installed.
