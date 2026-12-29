# Install the server packages

**You need:** Ubuntu 24.04, Debian 13, Fedora 40 or later, on x86-64 or ARM.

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

The release also has `atrilo-server` tarballs, including one for Apple silicon Macs. Install FFmpeg and espeak-ng, unpack, and run `./atrilo`.
