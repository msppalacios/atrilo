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
	"strconv"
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
	Plan    string `json:"plan"`                 // "free", "paid", "here" (runs on this machine) or ""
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
	{ID: "google", Name: "Google AI Studio", Chat: true, URL: "https://generativelanguage.googleapis.com/v1beta/openai", KeyPage: "https://aistudio.google.com/apikey", Plan: "free", Note: "Free tier. May train on what you send."},
	{ID: "cloudflare", Name: "Cloudflare Workers AI", Chat: true, Voice: true, URL: "https://api.cloudflare.com/client/v4/accounts/ACCOUNT_ID/ai/v1", KeyPage: "https://dash.cloudflare.com/?to=/:account/ai/workers-ai", Model: CloudflareModel, TTS: "@cf/deepgram/aura-2-en", Plan: "free", Note: "Free every day, for chat and voices."},
	{ID: "groq", Name: "Groq", Chat: true, URL: "https://api.groq.com/openai/v1", KeyPage: "https://console.groq.com/keys", Plan: "free", Note: "Free tier. Fast."},
	{ID: "openrouter", Name: "OpenRouter", Chat: true, URL: "https://openrouter.ai/api/v1", KeyPage: "https://openrouter.ai/settings/keys", Plan: "free", Note: "Some free models. Those may train on what you send."},
	{ID: "openai", Name: "OpenAI", Chat: true, Voice: true, URL: "https://api.openai.com/v1", KeyPage: "https://platform.openai.com/api-keys", TTS: "gpt-4o-mini-tts", Plan: "paid", Note: "Paid."},
	{ID: "anthropic", Name: "Anthropic", Chat: true, URL: "https://api.anthropic.com/v1", KeyPage: "https://platform.claude.com/settings/keys", Plan: "paid", Note: "Paid."},
	{ID: "elevenlabs", Name: "ElevenLabs", Voice: true, URL: "https://api.elevenlabs.io", KeyPage: "https://elevenlabs.io/app/settings/api-keys", TTS: "eleven_flash_v2_5", Plan: "free", Note: "Small free allowance, voices only."},
	{ID: "ollama", Name: "Ollama", Chat: true, URL: "http://127.0.0.1:11434/v1", KeyPage: "https://ollama.com/download", Plan: "here", Note: "Free and private. Needs a strong computer."},
	{ID: "lmstudio", Name: "LM Studio", Chat: true, URL: "http://127.0.0.1:1234/v1", KeyPage: "https://lmstudio.ai", Plan: "here", Note: "Free and private. Needs a strong computer."},
	{ID: "other", Name: "Another service", Chat: true, Voice: true, Plan: "", Note: "Any OpenAI-style address."},
}

// InContainer points the presets for programs on the machine at the machine: in
// a container, 127.0.0.1 is the container itself. compose.yaml gives the name.
func InContainer() {
	for i, p := range Providers {
		Providers[i].URL = strings.Replace(p.URL, "//127.0.0.1:", "//host.docker.internal:", 1)
	}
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
	// Plan is "free" where the provider lets anyone use it without paying,
	// "paid" where it does not, and empty where that is not known.
	Plan string `json:"plan,omitempty"`
	Pick bool   `json:"pick,omitempty"` // the one to start with
}

// What the providers' own pages said at the end of 2026. A model in neither
// list is shown without a mark.
var (
	free = map[string][]string{
		"google": {"gemini-4-hydrogen", "gemini-helium", "gemini-3.8-flash", "gemini-3.6-flash", "gemini-3.5-flash-lite", "gemini-3.1-flash-lite", "gemini-3-flash-preview", "gemini-2.5-flash-lite"},
		"groq":   {"openai/gpt-oss-120b", "qwen/qwen3.8-27b"},
	}
	paid = map[string][]string{
		"google": {"gemini-4-carbon", "gemini-4-neon", "gemini-3.1-pro-preview", "gemini-3.1-pro-preview-customtools"},
	}
	// The one to start with: free where there is one.
	first = map[string]string{"google": "gemini-3.8-flash", "groq": "openai/gpt-oss-120b", "cloudflare": CloudflareModel}
)

func (s Service) plan(id, prompt, completion string) string {
	switch s.Provider {
	case "ollama", "lmstudio":
		return "free"
	case "openai", "anthropic":
		return "paid"
	case "openrouter":
		if prompt == "" {
			return ""
		}
		// Its routers say -1: what they cost depends on where they lead.
		if in, err := strconv.ParseFloat(prompt, 64); err != nil || in != 0 {
			return "paid"
		}
		if out, err := strconv.ParseFloat(completion, 64); err != nil || out != 0 {
			return "paid"
		}
		return "free"
	case "cloudflare":
		if cloudflarePaid[id] {
			return "paid"
		}
		return "free"
	}
	switch {
	case slices.Contains(free[s.Provider], id):
		return "free"
	case slices.Contains(paid[s.Provider], id):
		return "paid"
	}
	return ""
}

// OpenAIVoices ships with Atrilo because OpenAI has no endpoint that lists them.
var OpenAIVoices = []string{"alloy", "ash", "ballad", "coral", "echo", "fable", "onyx", "nova", "sage", "shimmer", "verse", "marin", "cedar"}

// Names of models that speak, where a service lists all of its models together.
var speaks = regexp.MustCompile(`(?i)tts|speech|aura-|kokoro|orpheus`)

// Models lists what the service offers for a job, "chat" or "voice", where it
// can say: free ones first.
func (s Service) Models(ctx context.Context, kind string) ([]Option, error) {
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
		Speaks  *bool  `json:"can_do_text_to_speech"`
		Task    struct {
			Name string `json:"name"`
		} `json:"task"`
		Pricing struct {
			Prompt     string `json:"prompt"`
			Completion string `json:"completion"`
		} `json:"pricing"`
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
		o := Option{ID: m.ID, Name: m.Name}
		if m.ModelID != "" {
			o.ID = m.ModelID
		}
		switch s.Provider {
		case "cloudflare":
			o.ID, o.Name = m.Name, strings.TrimPrefix(m.Name, "@cf/")
			if kind == "chat" && m.Task.Name != "" && m.Task.Name != "Text Generation" {
				continue
			}
		case "google":
			o.ID = strings.TrimPrefix(o.ID, "models/")
		}
		if o.Name == "" {
			o.Name = o.ID
		}
		switch {
		case o.ID == "":
			continue
		case kind == "chat" && notChat.MatchString(o.ID):
			continue
		case kind == "voice" && m.Speaks != nil && !*m.Speaks, kind == "voice" && m.Speaks == nil && !speaks.MatchString(o.ID):
			continue
		}
		if kind == "chat" {
			o.Plan = s.plan(o.ID, m.Pricing.Prompt, m.Pricing.Completion)
			o.Pick = o.ID == first[s.Provider]
		}
		out = append(out, o)
	}
	rank := func(o Option) int {
		switch {
		case o.Pick:
			return 0
		case o.Plan == "free":
			return 1
		case o.Plan == "":
			return 2
		}
		return 3
	}
	slices.SortStableFunc(out, func(a, b Option) int { return rank(a) - rank(b) })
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
			out = append(out, Option{ID: v.ID, Name: v.Name})
		}
		return out, nil
	}
	out := []Option{}
	for _, n := range names {
		out = append(out, Option{ID: n, Name: strings.ToUpper(n[:1]) + n[1:]})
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
