# Troubleshooting

## Look at the log

```sh
journalctl -u atrilo -e        # packages
docker compose logs            # Docker
```

## The page does not open

- Check that Atrilo is running: `systemctl status atrilo` or `docker compose ps`.
- Open the port in the server's firewall and in your host's control panel.
- From the server itself, `curl -I http://127.0.0.1:8484` should answer.

## Atrilo does not start

If the log says the port is taken, [choose another](Configuration).

## I lost the setup code

```sh
sudo cat /var/lib/atrilo/setup-code     # packages
docker compose logs                     # Docker
```

The code is gone once the first account exists.

## Nothing plays

The built-in voice has to be downloaded once, about 130 MB: open **Settings > Voices** and choose **Download**. If you installed from a tarball, check that FFmpeg and espeak-ng are installed.

## The phone shows a page that does not load

A new Tailscale address takes a few minutes to work everywhere. Atrilo shows the code once the address answers. If your phone tried it earlier, close the page and scan the code again.

## On iPhone, the top is black or blurred, or the bars sit too high or too low

Remove Atrilo from the home screen, open your address in Safari and [add it again](Phones-and-remote-access).

## A service says its limit is used up

Wait for it to reset, or turn off **Stop paid services at the limit** ([Models](Models#what-you-have-used)).

## A file is refused

Atrilo takes EPUB and PDF books without copy protection, up to 200 MB, and MP3, M4B or zipped audiobooks, up to 2 GB.

## There is no "Listen offline"

Open Atrilo at an [HTTPS address](Reverse-proxy). Over plain `http://` it only appears on the computer that runs Atrilo.

## Behind a proxy, chat answers arrive all at once

Turn off buffering. See [HTTPS and reverse proxies](Reverse-proxy).
