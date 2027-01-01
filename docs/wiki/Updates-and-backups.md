# Update, back up and remove

Everything is in one folder: books, accounts, notes and the key that protects your service keys. Keep backups private.

**Settings > Updates** shows your version and any newer one. Choose **Check now** to look right away.

## Back up from Atrilo

The owner chooses **Settings > Backup and moving > Back up now**. The page shows when you last did and what is new since. The file holds every account, book and key, so keep it private.

To restore on a Mac or Linux computer, install Atrilo, choose **On this computer**, then **Or restore a backup**. On a server, set up a new one and, on the account screen, enter the setup code and choose **Or restore a backup**. Behind nginx, `client_max_body_size` must be larger than the backup.

## Move to a server

1. [Install Atrilo on the server](Server-setup) and do not create an account there.
2. On the Atrilo you have, choose **Settings > Backup and moving**.
3. Enter the server's address and setup code, then choose **Move my library**.

The page shows how much has arrived. You can keep reading meanwhile.

The old copy stays until you remove it. A server on the internet needs [HTTPS](Reverse-proxy).

## Docker

Run these from the `atrilo` folder.

```sh
git pull
docker compose up -d --build     # update
```

```sh
docker compose stop              # back up
docker compose cp atrilo:/data ./atrilo-backup
docker compose start
```

`docker compose down` removes Atrilo and keeps your library. `docker compose down -v` deletes the library too.

## Server packages

The package adds Atrilo's package source, so your system updates it:

```sh
sudo apt update && sudo apt upgrade   # Debian, Ubuntu
sudo dnf upgrade                      # Fedora
```

```sh
sudo systemctl stop atrilo       # back up
sudo tar -czf atrilo-backup.tgz -C /var/lib/private --exclude=atrilo/cache --exclude=atrilo/voice atrilo
sudo systemctl start atrilo
```

To restore, stop Atrilo, run `sudo tar -C /var/lib/private -xzf atrilo-backup.tgz` and start it again.

Remove with `sudo apt remove atrilo-server` or `sudo dnf remove atrilo-server`. Your library stays in `/var/lib/private/atrilo`.

## Tarball

To update, install the newer tarball the [same way](Install-server-packages#without-a-package), then run `sudo systemctl restart atrilo`. Back up and restore as with the packages.

To remove:

```sh
sudo systemctl disable --now atrilo
sudo rm /usr/bin/atrilo /etc/systemd/system/atrilo.service
```

Your library stays in `/var/lib/private/atrilo`.

## Apps

When a new version is out, **Settings > Updates** shows **Update**. On a Mac, Atrilo also offers it by itself. On Linux, enter your password when asked.

Your library stays where it is:

- **Mac:** `~/Library/Application Support/Atrilo`
- **Linux:** `~/.local/share/atrilo`
