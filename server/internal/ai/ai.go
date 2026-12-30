// Package ai talks to the model services a person chooses. Atrilo has no
// accounts of its own: every key is theirs.
package ai

import (
	"bufio"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"syscall"
	"time"
	"unicode/utf8"
)

// Service is one configured provider.
type Service struct {
	Provider string // see Providers
	URL      string
	Key      string
	Model    string
	// Local allows addresses on this computer or network. Only the owner may.
	Local bool
	// Manner is "subtle" or "expressive"; empty reads as the service does by itself.
	Manner string
}

// Expressive reports whether the service can be told how lively to read.
func (s Service) Expressive() bool {
	return s.Provider == "elevenlabs" || s.Provider == "openai" && !strings.HasPrefix(s.Model, "tts-1")
}

// Provider describes a preset for the setup screens.
type Provider struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Chat    bool   `json:"chat"`
	Voice   bool   `json:"voice"`
	URL     string `json:"url"`
	KeyPage string `json:"keyPage,omitempty"`
	Model   string `json:"model,omitempty"`      // suggested chat model
	TTS     string `json:"voiceModel,omitempty"` // suggested voice model
	Note    string `json:"note,omitempty"`
}

// CloudflareModel is the suggested chat model: it runs on the free plan.
const CloudflareModel = "@cf/google/gemma-4-26b-a4b-it"

// Cloudflare's models that need its paid plan, as its pricing page listed them
// at the end of 2026.
var cloudflarePaid = map[string]bool{
	"@cf/moonshotai/kimi-k2.6": true, "@cf/moonshotai/kimi-k2.7-code": true, "@cf/zai-org/glm-5.2": true,
	"@cf/zai-org/glm-5.3": true, "@cf/zai-org/glm-5.3-flash": true, "@cf/deepseek-ai/deepseek-v4-flash-0731": true,
	"@cf/deepseek-ai/deepseek-v4.1-flash-1017": true, "@cf/deepseek-ai/deepseek-v4.1-flash-1214": true,
	"@cf/deepseek-ai/deepseek-v4-pro-0813": true, "@cf/thinkingmachines/inkling-2-small": true,
}

// Model names that are for something other than answering questions.
var notChat = regexp.MustCompile(`(?i)embed|whisper|tts|transcri|moderat|rerank|dall-e|image|guard|speech|audio|realtime|sora`)

// Providers lists the presets. "other" takes any OpenAI-compatible address.
var Providers = []Provider{
	{ID: "google", Name: "Google AI Studio", Chat: true, URL: "https://generativelanguage.googleapis.com/v1beta/openai", KeyPage: "https://aistudio.google.com/apikey", Note: "Has a free tier. Free requests may be used to train Google's models."},
	{ID: "cloudflare", Name: "Cloudflare Workers AI", Chat: true, Voice: true, URL: "https://api.cloudflare.com/client/v4/accounts/ACCOUNT_ID/ai/v1", KeyPage: "https://dash.cloudflare.com/?to=/:account/ai/workers-ai", Model: CloudflareModel, TTS: "@cf/deepgram/aura-2-en", Note: "Has a free daily allowance."},
	{ID: "groq", Name: "Groq", Chat: true, URL: "https://api.groq.com/openai/v1", KeyPage: "https://console.groq.com/keys", Note: "Has a free tier."},
	{ID: "openrouter", Name: "OpenRouter", Chat: true, URL: "https://openrouter.ai/api/v1", KeyPage: "https://openrouter.ai/settings/keys", Note: "Some models are free, and free models may train on what you send."},
	{ID: "openai", Name: "OpenAI", Chat: true, Voice: true, URL: "https://api.openai.com/v1", KeyPage: "https://platform.openai.com/api-keys", TTS: "gpt-4o-mini-tts", Note: "Paid."},
	{ID: "anthropic", Name: "Anthropic", Chat: true, URL: "https://api.anthropic.com/v1", KeyPage: "https://platform.claude.com/settings/keys", Note: "Paid."},
	{ID: "elevenlabs", Name: "ElevenLabs", Voice: true, URL: "https://api.elevenlabs.io", KeyPage: "https://elevenlabs.io/app/settings/api-keys", TTS: "eleven_flash_v2_5", Note: "Has a small free allowance."},
	{ID: "ollama", Name: "Ollama", Chat: true, URL: "http://127.0.0.1:11434/v1", KeyPage: "https://ollama.com/download", Note: "Free and private. Runs on the same computer as your books, and needs a fairly strong one."},
	{ID: "lmstudio", Name: "LM Studio", Chat: true, URL: "http://127.0.0.1:1234/v1", KeyPage: "https://lmstudio.ai", Note: "Free and private. Runs on the same computer as your books. Start its server first."},
	{ID: "other", Name: "Another service", Chat: true, Voice: true, Note: "Any service with an OpenAI-style address."},
}

// client refuses local addresses unless the service is allowed them, checked at
// connect time so a name cannot be switched to a local address afterwards.
func (s Service) client() *http.Client {
	d := &net.Dialer{Timeout: 15 * time.Second}
	if !s.Local {
		d.Control = func(_, address string, _ syscall.RawConn) error {
			ap, err := netip.ParseAddrPort(address)
			if err != nil {
				return err
			}
			if !public(ap.Addr()) {
				return errors.New("only the owner can use addresses on this computer or network")
			}
			return nil
		}
	}
	return &http.Client{
		Timeout:   5 * time.Minute,
		Transport: &http.Transport{DialContext: d.DialContext, DisableKeepAlives: true},
		// A redirect could carry the key somewhere else.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

func public(a netip.Addr) bool {
	a = a.Unmap()
	shared := netip.MustParsePrefix("100.64.0.0/10")
	return a.IsGlobalUnicast() && !a.IsPrivate() && !a.IsLoopback() && !shared.Contains(a)
}

// Check validates the address a person typed.
func (s Service) Check() error {
	u, err := url.Parse(s.URL)
	if err != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") || u.User != nil {
		return errors.New("that address does not look right")
	}
	if u.Scheme == "http" && !s.Local {
		return errors.New("the address must start with https://")
	}
	if strings.Contains(s.URL, "ACCOUNT_ID") {
		return errors.New("add your Cloudflare account ID")
	}
	return nil
}

func (s Service) do(ctx context.Context, method, address string, body any) (*http.Response, error) {
	if err := s.Check(); err != nil {
		return nil, err
	}
	var r io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		r = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, address, r)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if s.Key != "" {
		if s.Provider == "elevenlabs" {
			req.Header.Set("xi-api-key", s.Key)
		} else {
			req.Header.Set("Authorization", "Bearer "+s.Key)
		}
	}
	res, err := s.client().Do(req)
	if err != nil {
		var ue *url.Error
		if errors.As(err, &ue) {
			err = ue.Err
		}
		log.Printf("%s: %v", s.Provider, err)
		if errors.Is(err, context.Canceled) {
			return nil, err
		}
		return nil, errors.New("could not reach the service; check the address and the internet connection")
	}
	if res.StatusCode/100 != 2 {
		msg, _ := io.ReadAll(io.LimitReader(res.Body, 2000))
		res.Body.Close()
		why := strings.ToLower(string(msg))
		switch {
		case strings.Contains(why, "5035"):
			return nil, errors.New("this model needs Cloudflare's paid plan; choose another")
		case res.StatusCode == 403, res.StatusCode == 401 && (strings.Contains(why, "permission") || strings.Contains(why, "scope")):
			return nil, errors.New("this key is not allowed to do this; check its permissions on the provider's key page")
		case res.StatusCode == 401:
			return nil, errors.New("the service refused the key")
		case res.StatusCode == 429:
			return nil, errors.New("the service says you have reached its limit for now")
		}
		return nil, fmt.Errorf("the service answered %s: %s", res.Status, short(string(msg), 300))
	}
	return res, nil
}

func short(s string, n int) string {
	s = strings.Join(strings.Fields(s), " ")
	if utf8.RuneCountInString(s) > n {
		return string([]rune(s)[:n]) + "…"
	}
	return s
}

func (s Service) base() string { return strings.TrimRight(s.URL, "/") }

// Message is one turn of a conversation.
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// Chat streams an answer, calling emit for each piece, and returns all of it.
// The model is given no tools.
func (s Service) Chat(ctx context.Context, msgs []Message, emit func(string)) (string, error) {
	body := map[string]any{"model": s.Model, "messages": msgs, "stream": true}
	if s.Provider == "cloudflare" {
		// Some models think at length before the first word, which reads as a hang.
		body["chat_template_kwargs"] = map[string]any{"enable_thinking": false}
	}
	res, err := s.do(ctx, "POST", s.base()+"/chat/completions", body)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	var all strings.Builder
	sc := bufio.NewScanner(res.Body)
	sc.Buffer(make([]byte, 64<<10), 1<<20)
	for sc.Scan() {
		data, ok := strings.CutPrefix(sc.Text(), "data:")
		if data = strings.TrimSpace(data); !ok || data == "[DONE]" {
			continue
		}
		var chunk struct {
			Choices []struct {
				Delta struct {
					Content string `json:"content"`
				} `json:"delta"`
			} `json:"choices"`
		}
		if json.Unmarshal([]byte(data), &chunk) != nil || len(chunk.Choices) == 0 {
			continue
		}
		piece := chunk.Choices[0].Delta.Content
		if piece == "" {
			continue
		}
		all.WriteString(piece)
		if all.Len() > 200_000 {
			break
		}
		if emit != nil {
			emit(piece)
		}
	}
	if err := sc.Err(); err != nil {
		return all.String(), fmt.Errorf("the answer was cut off: %w", err)
	}
	if all.Len() == 0 {
		return "", errors.New("the service sent no answer; check the model name")
	}
	return all.String(), nil
}

// Option is something to pick: a model or a voice.
type Option struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// OpenAIVoices ships with Atrilo because OpenAI has no endpoint that lists them.
var OpenAIVoices = []string{"alloy", "ash", "ballad", "coral", "echo", "fable", "onyx", "nova", "sage", "shimmer", "verse", "marin", "cedar"}

// Models lists what the service offers, where it can say.
func (s Service) Models(ctx context.Context) ([]Option, error) {
	var path string
	switch s.Provider {
	case "elevenlabs":
		path = s.base() + "/v1/models"
	case "cloudflare":
		path = strings.TrimSuffix(s.base(), "/v1") + "/models/search?per_page=200"
	default:
		path = s.base() + "/models"
	}
	res, err := s.do(ctx, "GET", path, nil)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(res.Body, 4<<20))
	if err != nil {
		return nil, err
	}
	type item struct {
		ID      string `json:"id"`
		Name    string `json:"name"`
		ModelID string `json:"model_id"`
		Task    struct {
			Name string `json:"name"`
		} `json:"task"`
	}
	var wrapped struct {
		Data   []item `json:"data"`
		Result []item `json:"result"`
	}
	var list []item
	if json.Unmarshal(raw, &wrapped) == nil {
		list = append(wrapped.Data, wrapped.Result...)
	} else if err := json.Unmarshal(raw, &list); err != nil {
		return nil, errors.New("the service sent a list Atrilo cannot read")
	}
	out := []Option{}
	for _, m := range list {
		o := Option{m.ID, m.Name}
		if m.ModelID != "" {
			o.ID = m.ModelID
		}
		if s.Provider == "cloudflare" {
			o.ID = m.Name
			if m.Task.Name != "" && m.Task.Name != "Text Generation" {
				continue
			}
		}
		if o.Name == "" {
			o.Name = o.ID
		}
		if o.ID == "" || notChat.MatchString(o.ID) {
			continue
		}
		if s.Provider == "cloudflare" {
			o.Name = strings.TrimPrefix(o.ID, "@cf/")
			switch {
			case o.ID == CloudflareModel:
				o.Name += " (suggested, free plan)"
			case cloudflarePaid[o.ID]:
				o.Name += " (paid plan)"
			}
		}
		out = append(out, o)
	}
	// The suggested one first.
	slices.SortStableFunc(out, func(a, b Option) int {
		switch {
		case a.ID == CloudflareModel:
			return -1
		case b.ID == CloudflareModel:
			return 1
		}
		return 0
	})
	return out, nil
}

// Voices lists the voices to choose from. Empty means "type a name".
func (s Service) Voices(ctx context.Context) ([]Option, error) {
	var names []string
	switch s.Provider {
	case "openai":
		names = OpenAIVoices
	case "cloudflare":
		names = []string{"luna", "athena", "asteria", "orion", "arcas", "orpheus", "helios", "zeus"}
	case "elevenlabs":
		res, err := s.do(ctx, "GET", s.base()+"/v2/voices?page_size=100", nil)
		if err != nil {
			return nil, err
		}
		defer res.Body.Close()
		var list struct {
			Voices []struct {
				ID   string `json:"voice_id"`
				Name string `json:"name"`
			} `json:"voices"`
		}
		if err := json.NewDecoder(io.LimitReader(res.Body, 4<<20)).Decode(&list); err != nil {
			return nil, err
		}
		out := []Option{}
		for _, v := range list.Voices {
			out = append(out, Option{v.ID, v.Name})
		}
		return out, nil
	}
	out := []Option{}
	for _, n := range names {
		out = append(out, Option{n, strings.ToUpper(n[:1]) + n[1:]})
	}
	return out, nil
}

// Speech is one synthesized sentence. Data is any audio FFmpeg can read.
type Speech struct {
	Data []byte
	// Words holds start and end seconds per space-separated word, when the
	// service can say.
	Words [][2]float64
}

// Speak turns text into audio.
func (s Service) Speak(ctx context.Context, text, voice string) (Speech, error) {
	switch s.Provider {
	case "elevenlabs":
		return s.speakEleven(ctx, text, voice)
	case "cloudflare":
		model := s.Model
		if model == "" {
			model = "@cf/deepgram/aura-2-en"
		}
		return s.audio(ctx, strings.TrimSuffix(s.base(), "/v1")+"/run/"+model, map[string]any{"text": text, "speaker": voice, "encoding": "mp3"})
	default:
		body := map[string]any{"model": s.Model, "input": text, "voice": voice, "response_format": "mp3"}
		if how := manners[s.Manner]; how != "" && s.Expressive() {
			body["instructions"] = how
		}
		return s.audio(ctx, s.base()+"/audio/speech", body)
	}
}

const maxAudio = 40 << 20

func (s Service) audio(ctx context.Context, address string, body any) (Speech, error) {
	res, err := s.do(ctx, "POST", address, body)
	if err != nil {
		return Speech{}, err
	}
	defer res.Body.Close()
	data, err := io.ReadAll(io.LimitReader(res.Body, maxAudio))
	if err != nil {
		return Speech{}, err
	}
	if strings.HasPrefix(res.Header.Get("Content-Type"), "application/json") {
		return Speech{}, fmt.Errorf("the service sent no audio: %s", short(string(data), 300))
	}
	return Speech{Data: data}, nil
}

func (s Service) speakEleven(ctx context.Context, text, voice string) (Speech, error) {
	res, err := s.do(ctx, "POST", s.base()+"/v1/text-to-speech/"+url.PathEscape(voice)+"/with-timestamps?output_format=mp3_44100_128",
		s.eleven(text))
	if err != nil {
		return Speech{}, err
	}
	defer res.Body.Close()
	var out struct {
		Audio     string `json:"audio_base64"`
		Alignment struct {
			Chars []string  `json:"characters"`
			Start []float64 `json:"character_start_times_seconds"`
			End   []float64 `json:"character_end_times_seconds"`
		} `json:"alignment"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, maxAudio*2)).Decode(&out); err != nil {
		return Speech{}, err
	}
	data, err := base64.StdEncoding.DecodeString(out.Audio)
	if err != nil {
		return Speech{}, err
	}
	return Speech{Data: data, Words: wordTimes(out.Alignment.Chars, out.Alignment.Start, out.Alignment.End)}, nil
}

var manners = map[string]string{
	"subtle":     "Read calmly and evenly, with very little dramatization.",
	"expressive": "Read with feeling, bringing out the mood of the passage, as a good audiobook narrator does.",
}

// eleven is ElevenLabs' request. Lower stability reads with more feeling.
func (s Service) eleven(text string) map[string]any {
	body := map[string]any{"text": text, "model_id": s.Model}
	switch s.Manner {
	case "subtle":
		body["voice_settings"] = map[string]any{"stability": 0.8}
	case "expressive":
		body["voice_settings"] = map[string]any{"stability": 0.3}
	}
	return body
}

// wordTimes turns per-character times into per-word times.
func wordTimes(chars []string, start, end []float64) (out [][2]float64) {
	if len(chars) != len(start) || len(chars) != len(end) {
		return nil
	}
	in := false
	for i, c := range chars {
		if strings.TrimSpace(c) == "" {
			in = false
			continue
		}
		if !in {
			out = append(out, [2]float64{start[i], end[i]})
			in = true
		}
		out[len(out)-1][1] = end[i]
	}
	return out
}
