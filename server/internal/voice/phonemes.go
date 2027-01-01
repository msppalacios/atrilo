package voice

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"

	"atrilo/internal/child"
)

// espeak finds espeak-ng, which works out pronunciation: the one next to the
// program (app bundles ship it), then the system's.
func espeak() (string, error) {
	if exe, err := os.Executable(); err == nil {
		p := filepath.Join(filepath.Dir(exe), "espeak-ng")
		if _, err := os.Stat(p); err == nil {
			return p, nil
		}
	}
	if p := shipped(); p != "" {
		return p, nil
	}
	for _, p := range []string{"espeak-ng", "/opt/homebrew/bin/espeak-ng", "/usr/local/bin/espeak-ng"} {
		if found, err := exec.LookPath(p); err == nil {
			return found, nil
		}
	}
	if runtime.GOOS == "darwin" {
		return "", errors.New("the built-in voice needs espeak-ng: run brew install espeak-ng")
	}
	return "", errors.New("the built-in voice needs espeak-ng: install the espeak-ng package")
}

// shipped is the espeak-ng that came next to the program, with its data.
func shipped() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	return beside(filepath.Dir(exe))
}

// beside returns dir's espeak-ng if its data is there too. A system one in the
// same folder as Atrilo (/usr/bin) is not ours and keeps its data elsewhere.
func beside(dir string) string {
	p := filepath.Join(dir, "espeak-ng")
	if s, err := os.Stat(p); err != nil || s.IsDir() {
		return ""
	}
	if s, err := os.Stat(filepath.Join(dir, "espeak-ng-data")); err != nil || !s.IsDir() {
		return ""
	}
	return p
}

// runEspeak turns each line (which must hold no punctuation) into one line of
// IPA. It takes milliseconds: one that has not answered in seconds is replaced.
func runEspeak(ctx context.Context, lines []string, lang string) (got []string, err error) {
	for range 2 {
		once, cancel := context.WithTimeout(ctx, 6*time.Second)
		got, err = askEspeak(once, lines, lang)
		late := once.Err() != nil
		cancel()
		if err == nil || !late || ctx.Err() != nil {
			break
		}
	}
	return got, err
}

func askEspeak(ctx context.Context, lines []string, lang string) ([]string, error) {
	bin, err := espeak()
	if err != nil {
		return nil, err
	}
	cmd := child.CommandContext(ctx, bin, "-q", "--ipa", "-v", lang)
	cmd.Stdin = strings.NewReader(strings.Join(lines, "\n") + "\n")
	if bin == shipped() {
		cmd.Env = append(os.Environ(), "ESPEAK_DATA_PATH="+filepath.Dir(bin))
	}
	// A pipe held open by something else does not hold this up.
	cmd.WaitDelay = time.Second
	out, err := cmd.Output()
	if err != nil {
		var exit *child.ExitError
		if errors.As(err, &exit) && len(exit.Stderr) > 0 {
			return nil, fmt.Errorf("espeak-ng: %w: %s", err, strings.TrimSpace(string(exit.Stderr)))
		}
		return nil, fmt.Errorf("espeak-ng: %w", err)
	}
	got := strings.Split(strings.Trim(string(out), "\n"), "\n")
	for i := range got {
		got[i] = strings.TrimSpace(got[i])
	}
	return got, nil
}

var (
	punct    = regexp.MustCompile(`[;:,.!?¡¿—…"«»“”(){}\[\]]+`)
	speakRe  = regexp.MustCompile(`[\p{L}\p{N}]`)
	spaceRun = regexp.MustCompile(`\s+`)
)

// phonemize returns IPA for a sentence, keeping its punctuation so the voice
// pauses and lifts where it should.
func phonemize(ctx context.Context, sentence, lang string) (string, error) {
	sentence = strings.NewReplacer("’", "'", "‘", "'", "\n", " ").Replace(sentence)
	var clauses, marks []string // marks[i] is the punctuation before clauses[i]
	mark, last := "", 0
	add := func(s string) {
		if speakRe.MatchString(s) {
			clauses, marks = append(clauses, strings.TrimSpace(s)), append(marks, mark)
			mark = ""
		}
	}
	for _, m := range punct.FindAllStringIndex(sentence, -1) {
		// Keep "3.5" and "1,000" whole.
		if m[1]-m[0] == 1 && m[0] > 0 && m[1] < len(sentence) && isDigit(sentence[m[0]-1]) && isDigit(sentence[m[1]]) {
			continue
		}
		add(sentence[last:m[0]])
		mark += sentence[m[0]:m[1]]
		last = m[1]
	}
	add(sentence[last:])
	if len(clauses) == 0 {
		return "", nil
	}
	ipa, err := runEspeak(ctx, clauses, lang)
	if err != nil {
		return "", err
	}
	var sb strings.Builder
	for i, p := range ipa {
		if i < len(marks) {
			sb.WriteString(marks[i])
		}
		if sb.Len() > 0 {
			sb.WriteByte(' ')
		}
		sb.WriteString(p)
	}
	sb.WriteString(mark)
	return spaceRun.ReplaceAllString(strings.TrimSpace(sb.String()), " "), nil
}

func isDigit(b byte) bool { return b >= '0' && b <= '9' }

// strip marks what differs between a word said alone and in a sentence.
func strip(r rune) bool { return strings.ContainsRune(" ˈˌ.,;:!?—\"…()", r) }

// wordSpans finds, for each word, the [start,end) range of runes in ph that
// speaks it, by aligning the words pronounced one by one against the sentence.
func wordSpans(solo []string, ph []rune) [][2]int {
	var a []rune
	var owner []int
	for i, s := range solo {
		for _, r := range s {
			if !strip(r) {
				a, owner = append(a, r), append(owner, i)
			}
		}
	}
	var b []rune
	var at []int
	for i, r := range ph {
		if !strip(r) {
			b, at = append(b, r), append(at, i)
		}
	}
	spans := make([][2]int, len(solo))
	for i := range spans {
		spans[i] = [2]int{-1, -1}
	}
	if len(a) == 0 || len(b) == 0 {
		return spans
	}
	// Longest common subsequence; unmatched sounds join the word before.
	n, m := len(a), len(b)
	l := make([][]int, n+1)
	for i := range l {
		l[i] = make([]int, m+1)
	}
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			if a[i] == b[j] {
				l[i][j] = l[i+1][j+1] + 1
			} else {
				l[i][j] = max(l[i+1][j], l[i][j+1])
			}
		}
	}
	who := make([]int, m)
	for i := range who {
		who[i] = -1
	}
	for i, j := 0, 0; i < n && j < m; {
		switch {
		case a[i] == b[j]:
			who[j] = owner[i]
			i, j = i+1, j+1
		case l[i+1][j] >= l[i][j+1]:
			i++
		default:
			j++
		}
	}
	prev := owner[0]
	for j := range who {
		if who[j] < 0 {
			who[j] = prev
		}
		prev = who[j]
		s := &spans[who[j]]
		if s[0] < 0 {
			s[0] = at[j]
		}
		s[1] = at[j] + 1
	}
	return spans
}
