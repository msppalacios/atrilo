# Update, back up and remove

Everything is in one folder: books, accounts, notes and the key that protects your service keys. Keep backups private.

**Settings** says when a newer version is out.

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

Update by installing the new package over the old one. Atrilo restarts by itself.

```sh
sudo systemctl stop atrilo       # back up
sudo tar -czf atrilo-backup.tgz -C /var/lib/private --exclude=atrilo/cache --exclude=atrilo/voice atrilo
sudo systemctl start atrilo
```

To restore, stop Atrilo, run `sudo tar -C /var/lib/private -xzf atrilo-backup.tgz` and start it again.

Remove with `sudo apt remove atrilo-server` or `sudo dnf remove atrilo-server`. Your library stays in `/var/lib/private/atrilo`.

## Apps

Update by installing the new version over the old one. Your library is in:

- **Mac:** `~/Library/Application Support/Atrilo`
- **Linux:** `~/.local/share/atrilo`
