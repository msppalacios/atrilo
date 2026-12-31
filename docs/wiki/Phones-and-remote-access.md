# Read on your phone

Open your library's address in your phone's browser, sign in, and add it to the home screen.

- **iPhone:** open the address in Safari, tap Share, then **Add to Home Screen**.
  If you added it before version 0.6.0, remove the icon and add it again. That is how the new full-screen layout reaches your phone.
- **Android:** open it in Chrome, open the menu, then **Add to Home screen**.

## Which address

- **Server:** the address you chose when you [set it up](Server-setup#3-choose-how-you-will-reach-it).
- **Mac or Linux app:** turn on phone access, below.

## Tailscale

Tailscale gives Atrilo a secure address, with no app needed on your phone. The address is public ([Tailscale Funnel](https://tailscale.com/kb/1223/funnel)): anyone who has it sees the sign-in screen, so use a strong password.

**Mac or Linux app:** open **Settings > Phone**, choose **Set up my phone** and sign in to Tailscale in the page that opens. Come back to Atrilo when the page says you are connected. The first time, opening the address can take up to 10 minutes. Atrilo shows each step as it happens: making it secure, telling the internet your address, and checking that a phone gets through. Then the code appears: scan it with your phone's camera and sign in.

**Server:** add this to `/etc/atrilo.env`, restart, and open the sign-in link from the log:

```sh
echo ATRILO_TAILSCALE=yes | sudo tee -a /etc/atrilo.env
sudo systemctl restart atrilo
sudo journalctl -u atrilo -f
```

**Docker:** add `ATRILO_TAILSCALE: "yes"` under `environment` in `compose.yaml`, run `docker compose up -d`, and open the sign-in link from `docker compose logs -f`.

Tailscale may ask you to turn on [HTTPS certificates](https://tailscale.com/s/https) and [Funnel](https://tailscale.com/s/no-funnel) for your network. Atrilo prints the address when it is ready. The machine name appears in a public certificate log; change it with `ATRILO_TAILSCALE_NAME`.
