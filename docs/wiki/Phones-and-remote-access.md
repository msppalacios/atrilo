# Read on your phone

Atrilo runs in your phone's browser, on iPhone and Android. Open your library's address, sign in, and add it to your home screen.

- **iPhone:** open the address in Safari, tap Share, then **Add to Home Screen**.
- **Android:** open it in Chrome, open the menu, then **Add to Home screen**.

## Which address

- **Server:** the address you chose when you [set it up](Server-setup#3-choose-how-you-will-reach-it).
- **Mac or Linux app:** turn on phone access, below.

## Tailscale

Atrilo can serve itself at an HTTPS address from Tailscale. Your phone needs no extra app. The address is public ([Tailscale Funnel](https://tailscale.com/kb/1223/funnel)): anyone who has it sees the sign-in screen, so use a strong password.

**Mac or Linux app:** turn on phone access in Atrilo and sign in to Tailscale in the page that opens.

**Server:** add this to `/etc/atrilo.env`, restart, and open the sign-in link from the log:

```sh
echo ATRILO_TAILSCALE=yes >> /etc/atrilo.env
systemctl restart atrilo
journalctl -u atrilo -f
```

**Docker:** add `ATRILO_TAILSCALE: "yes"` under `environment` in `compose.yaml`, run `docker compose up -d`, and open the sign-in link from `docker compose logs -f`.

Tailscale may ask you to turn on [HTTPS certificates](https://tailscale.com/s/https) and [Funnel](https://tailscale.com/s/no-funnel) for your network. Atrilo prints the address when it is ready. The machine name appears in a public certificate log; change it with `ATRILO_TAILSCALE_NAME`.
