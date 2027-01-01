# Models: free and paid

The built-in voice is free and runs on your machine. Chat and "In short" summaries need a model.

In Atrilo, open **Settings > Models**. It lists every model in use and what each one does. A service that answers and reads is listed once.

To add one, choose **Add** beside Chat or **Use a service** beside Built-in voices. Pick a service, follow its button to the key page, paste the key and choose **Check**. The list that appears marks which models are free and which are paid. **Save** works once a check has passed. Cloudflare asks for your **Account ID** and an **API token**.

| Service | For | Cost | Get a key |
| --- | --- | --- | --- |
| Built-in voice | Voice | Free | Nothing to get |
| Ollama on your computer | Chat | Free | [Get Ollama](https://ollama.com/download) |
| Google AI Studio | Chat | Has a free tier | [Get a key](https://aistudio.google.com/apikey) |
| Cloudflare Workers AI | Chat, voice | Free daily allowance | [Get a key](https://dash.cloudflare.com/?to=/:account/ai/workers-ai) |
| Groq | Chat | Has a free tier | [Get a key](https://console.groq.com/keys) |
| OpenRouter | Chat | Some models are free | [Get a key](https://openrouter.ai/settings/keys) |
| ElevenLabs | Voice | Small free allowance | [Get a key](https://elevenlabs.io/app/settings/api-keys) |
| OpenAI | Chat, voice | Paid | [Get a key](https://platform.openai.com/api-keys) |
| Anthropic | Chat | Paid | [Get a key](https://platform.claude.com/settings/keys) |

Other compatible services work too: enter their address.

Free tiers and limits can change. Ollama needs a computer with at least 16 GB of memory; Atrilo tells you how yours would do.

## Ollama or LM Studio beside Atrilo in Docker

Atrilo in Docker looks for them on the machine that runs the container. On Linux, Ollama answers only its own machine until told otherwise:

1. Run `sudo systemctl edit ollama.service` and add:

   ```ini
   [Service]
   Environment="OLLAMA_HOST=172.17.0.1:11434"
   ```

2. Run `sudo systemctl restart ollama`.

`172.17.0.1` is Docker's usual address for the machine, reachable from containers and not from the network. With Docker Desktop, skip these steps. In LM Studio, turn on serving on the local network.

## What you have used

**Settings > Models** shows what was sent this month, day by day, for chat and for voice. Point at a day, or tap it, to see that day. The owner also sees each person's share. For an ElevenLabs key, or an OpenRouter key with a limit, it also shows how much is left.

- **Tell me at 80%** warns you before the limit.
- **Stop at the limit** stops requests once the limit is used up.

## What free services do with your words

- **Google:** outside the EEA, the UK and Switzerland, Google may use what you send to unpaid services to improve its products, and people may review it ([terms](https://ai.google.dev/gemini-api/terms)).
- **Cloudflare:** says it does not train models on what Workers AI processes ([privacy](https://developers.cloudflare.com/workers-ai/platform/privacy/)).
- **OpenRouter:** some providers train on what you send. You can turn that off in your privacy settings ([details](https://openrouter.ai/docs/guides/privacy/provider-logging)).
- **Others:** read their terms before you send anything you care about.
