# FAQ

## Is Atrilo free?

Yes. It is open source under AGPL-3.0. Some model services you can add are paid.

## Do I need an AI model?

No.

## Which files can it read?

EPUB and PDF books, and your own audiobooks in MP3, M4B, or a zip of them.

## Is there a phone app?

Atrilo runs in your phone's browser and can be [added to the home screen](Phones-and-remote-access).

## Can I listen without a connection?

Yes, for chapters you [save for offline](Listening). This needs HTTPS.

## Does it work on Windows?

There is no Windows app or server. You can open your library from a Windows browser.

## What language do the built-in voices speak?

English.

## I forgot my password

In the Mac or Linux app, the owner can choose **Forgot your password?** on the sign-in screen.

For any other account, or a server, make a new one on the computer that holds your books. Put the account name in place of `NAME`.

Linux package:

```sh
sudo systemctl stop atrilo
sudo atrilo reset-password -data /var/lib/atrilo NAME
sudo systemctl start atrilo
```

Docker:

```sh
docker compose stop
docker compose run --rm atrilo reset-password NAME
docker compose up -d
```

Mac app: quit Atrilo, then in Terminal:

```sh
/Applications/Atrilo.app/Contents/Resources/bin/atrilo reset-password -data "$HOME/Library/Application Support/Atrilo" NAME
```

Linux app: quit Atrilo, then run `atrilo reset-password -data ~/.local/share/atrilo NAME`.

Sign in with the new password and change it in Settings.
