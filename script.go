package main

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"unicode"
)

func buildPrompt(w *Words, figs []Figure, mem []Memory, firms []Firm, examples []string, idea string, lines int) (system, user string) {
	var b strings.Builder
	b.WriteString(w.rules + w.only)
	for _, f := range figs {
		b.WriteString(strings.TrimSpace(f.Text) + "\n\n")
	}
	if len(firms) > 0 {
		b.WriteString(w.world)
		for _, f := range firms {
			b.WriteString("- " + f.String() + "\n")
		}
		b.WriteString("\n")
	}
	if len(mem) > 0 {
		b.WriteString(w.before)
		for _, m := range mem {
			s := w.done
			if m.Open {
				s = w.open
			}
			fmt.Fprintf(&b, "- %s (%s: %s; %s)\n", m.What, w.there, strings.Join(m.Who, ", "), s)
		}
		b.WriteString("\n")
	}
	if len(examples) > 0 {
		b.WriteString(w.examples)
		for _, x := range examples {
			b.WriteString("---\n" + x + "\n")
		}
		b.WriteString("---\n\n")
	}
	// The example uses the names in this scene. With invented ones, a cook and a
	// waiter kept walking into other people's scenes.
	one, two := "GROG", "BRIAN"
	if len(figs) > 0 {
		one, two = strings.ToUpper(figs[0].Name), strings.ToUpper(figs[len(figs)-1].Name)
	}
	b.WriteString(strings.NewReplacer("{A}", one, "{B}", two).Replace(fmt.Sprintf(w.format, strings.Join(w.moods, ", "))))
	if strings.Contains(idea, w.mark) {
		idea += w.engine
	}
	return b.String(), fmt.Sprintf(w.write, lines, idea)
}

func crookedPrompt(w *Words, figs []Figure, idea string) (string, string) {
	var b strings.Builder
	b.WriteString(w.crooked)
	for _, f := range figs {
		b.WriteString("\n" + strings.TrimSpace(f.Text) + "\n")
	}
	return b.String() + w.end, w.idea + idea
}

func readCrooked(raw string) []string {
	raw = reThink.ReplaceAllString(raw, "")
	out := []string{}
	i, j := strings.Index(raw, "{"), strings.LastIndex(raw, "}")
	if i < 0 || j < i {
		return out
	}
	var v struct {
		T []string `json:"thoughts"`
	}
	if json.Unmarshal([]byte(raw[i:j+1]), &v) != nil {
		return out
	}
	for _, t := range v.T {
		if t = strings.Join(strings.Fields(t), " "); t != "" && len([]rune(t)) <= 400 {
			out = append(out, t)
		}
	}
	return out[:min(len(out), 8)]
}

func memoryPrompt(w *Words, text string, names []string) (string, string) {
	return w.memory + strings.Join(names, ", "), text
}

var (
	reNoise = regexp.MustCompile(`(?im)^\s*\**(?:lyd|lyden|lydeffekt|sound|sfx|sound effect)\**\s*(?:\([^)]*\))?\s*:\s*(.+?)\s*$`)
	reDash  = regexp.MustCompile(`(?m)([\p{L}\d])\s*(?:\.{3}\s*)?[-–—]+[ \t]*$`)
	reThink = regexp.MustCompile(`(?s)<think>.*?(?:</think>|$)`)
	reFence = regexp.MustCompile("(?m)^\\s*```.*$")
	reLine  = regexp.MustCompile(`^\s*\**\s*([\p{L}\d][\p{L}\d .'-]{0,40}?)\s*\**\s*(?:[\(\[]\s*([^\)\]]{1,40}?)\s*[\)\]])?\s*\**\s*:\s*\**\s*(.+?)\s*$`)
	rePause = regexp.MustCompile(`(?i)^\s*[\[\(]\s*pause\s*:?\s*(\d+(?:[.,]\d+)?)?[^\]\)]*[\]\)]\s*$`)
	reAct   = regexp.MustCompile(`(?i)^\s*[\[\(]\s*(gør|sker|does|happens)\s*:\s*(.+?)\s*[\]\)]\s*$`)
	reSound = regexp.MustCompile(`(?i)^\s*[\[\(]\s*(?:(?:lyd|sound|sfx)\b\s*:?\s*)?(.+?)\s*[\]\)]\s*$`)
)

var reBoxed = regexp.MustCompile(`(?i)^\s*\[\s*(?:(?:lyd|sound|sfx)\s*:\s*)?([^\[\]:]{1,41}?)\s*(?:\]\s*:|:)\s*(.+?)\s*\]?\s*$`)

// unbox mends "[GROG]: text" and "[sound: GROG: text]".
func unbox(l string, names []string) string {
	if m := reBoxed.FindStringSubmatch(l); m != nil {
		for _, n := range names {
			if strings.EqualFold(m[1], n) {
				return n + ": " + m[2]
			}
		}
	}
	return l
}

// unname takes the name off a line that begins with it once more, as in
// "Grog (proud): We won", and gives the feeling that stood there.
func unname(says, name string) (string, string) {
	feeling := ""
	for i := 0; i < 3; i++ {
		m := reLine.FindStringSubmatch(says)
		if m == nil || !strings.EqualFold(m[1], name) {
			break
		}
		says = m[3]
		if m[2] != "" {
			feeling = m[2]
		}
	}
	return says, feeling
}

// clean makes what a small model wrote into the one form that voices can read.
// It changes the form of a line, never the words that are spoken.
func clean(w *Words, raw string, names []string) string {
	raw = reFence.ReplaceAllString(reThink.ReplaceAllString(raw, ""), "")
	raw = strings.ReplaceAll(raw, "\r\n", "\n")
	raw = reNoise.ReplaceAllString(raw, "["+w.sound+": $1]")
	raw = reDash.ReplaceAllString(raw, "$1-")
	var out []string
	for _, l := range strings.Split(raw, "\n") {
		if strings.TrimSpace(l) == "" {
			continue
		}
		l = unbox(l, names)
		if m := rePause.FindStringSubmatch(l); m != nil {
			n := strings.ReplaceAll(m[1], ",", ".")
			if n == "" {
				n = "2"
			}
			out = append(out, "[pause "+n+"]")
			continue
		}
		if m := reLine.FindStringSubmatch(l); m != nil {
			for _, n := range names {
				if strings.EqualFold(m[1], n) {
					mood := w.moods[0]
					says, inner := unname(strings.Trim(m[3], "*"), n)
					got := strings.ToLower(inner)
					if inner == "" {
						got = strings.ToLower(m[2])
					}
					for _, x := range w.moods {
						if strings.Contains(got, x) {
							mood = x
							break
						}
					}
					l = fmt.Sprintf("%s (%s): %s", strings.ToUpper(n), mood, says)
				}
			}
			out = append(out, strings.TrimSpace(l))
			continue
		}
		if m := reAct.FindStringSubmatch(l); m != nil {
			out = append(out, "["+strings.ToLower(m[1])+": "+m[2]+"]")
			continue
		}
		if m := reSound.FindStringSubmatch(l); m != nil {
			out = append(out, "["+w.sound+": "+m[1]+"]")
			continue
		}
		out = append(out, strings.TrimSpace(l))
	}
	return strings.Join(out, "\n")
}

// check tells what a voice program would stumble over.
func check(w *Words, text string, names []string) (lines int, odd []string) {
	odd = []string{}
	for i, l := range strings.Split(text, "\n") {
		if strings.TrimSpace(l) == "" || rePause.MatchString(l) || reSound.MatchString(l) {
			continue
		}
		m := reLine.FindStringSubmatch(l)
		if m == nil {
			odd = append(odd, fmt.Sprintf(w.t("Linje %d har ingen, der siger den", "Nobody says line %d"), i+1))
			continue
		}
		ok := false
		for _, n := range names {
			ok = ok || strings.EqualFold(m[1], n)
		}
		if !ok {
			odd = append(odd, fmt.Sprintf(w.t("Linje %d: %s er ikke valgt til scenen", "Line %d: %s is not in the scene"), i+1, m[1]))
			continue
		}
		lines++
	}
	return
}

type found struct {
	What string   `json:"what"`
	Who  []string `json:"who"`
	Open bool     `json:"open"`
}

// readMemories takes only what can be trusted: right form, and names that exist.
func readMemories(raw string, names []string) []found {
	raw = reThink.ReplaceAllString(raw, "")
	i, j := strings.Index(raw, "{"), strings.LastIndex(raw, "}")
	out := []found{}
	if i < 0 || j < i {
		return out
	}
	var v struct {
		M []found `json:"memories"`
	}
	if json.Unmarshal([]byte(raw[i:j+1]), &v) != nil {
		return out
	}
	for _, m := range v.M {
		m.What = strings.TrimSpace(m.What)
		who := []string{}
		for _, w := range m.Who {
			for _, n := range names {
				if strings.EqualFold(strings.TrimSpace(w), n) {
					who = append(who, n)
				}
			}
		}
		if m.What == "" || len([]rune(m.What)) > 200 || len(who) == 0 {
			continue
		}
		m.Who = who
		if out = append(out, m); len(out) == 3 {
			break
		}
	}
	return out
}

// isStory tells whether most of it is told and not said, or said by strangers.
// Along the way it waits until there are enough lines to judge by.
func isStory(w *Words, raw string, names []string, enough int) bool {
	good, odd := check(w, clean(w, raw, names), names)
	if enough > 1 {
		return good+len(odd) >= enough && good < len(odd)
	}
	return good < 3*len(odd) // done: a quarter without a voice is too much
}

func sceneForm(w *Words, names []string, lines int) map[string]any {
	who := append(append([]string{}, names...), "pause", w.sound)
	return object([]string{"lines"}, map[string]any{"lines": map[string]any{"type": "array", "minItems": max(4, lines*2/3), "maxItems": lines + 4,
		"items": object([]string{"who", "feeling", "says"}, map[string]any{
			"who": map[string]any{"type": "string", "enum": who}, "feeling": map[string]any{"type": "string", "enum": w.moods}, "says": text()})}})
}

var reItem = regexp.MustCompile(`\{[^{}]*\}`)

// readScene turns the form into a script. It goes item by item, so an answer
// that was cut off in the middle can still be used.
// Lines that are only a name, or copied from the scenes it has learned from, are left out.
func readScene(w *Words, raw string, names, taught []string, own map[string][]string) (string, int) {
	var out, said []string
	used := map[string]bool{}
	for _, x := range reItem.FindAllString(reThink.ReplaceAllString(raw, ""), -1) {
		var v struct{ Who, Feeling, Says string }
		if json.Unmarshal([]byte(x), &v) != nil {
			continue
		}
		says := strings.Trim(short(strings.NewReplacer("[", " ", "]", " ").Replace(v.Says), 300), `"“” `)
		if s, f := unname(says, v.Who); f != "" || s != says {
			says = s
			if f != "" {
				v.Feeling = f
			}
		}
		if strings.TrimSpace(v.Feeling) == "" {
			v.Feeling = w.moods[0]
		}
		switch {
		case v.Who == "pause":
			if len(out) > 0 && !strings.HasPrefix(out[len(out)-1], "[pause") {
				out = append(out, "[pause 2]")
			}
		case !speech(says) || stale(says, said) || copied(says, names, taught):
		case v.Who == w.sound:
			out = append(out, "["+w.sound+": "+says+"]")
		default:
			for _, n := range names {
				if strings.EqualFold(n, v.Who) {
					if parrots(says, own[n]) {
						if used[n] {
							break
						}
						used[n] = true
					}
					said = append(said, says)
					out = append(out, clean(w, n+" ("+v.Feeling+"): "+says, names))
				}
			}
		}
	}
	if len(said) < 2 {
		return "", 0
	}
	return strings.Join(out, "\n"), len(said)
}

// signatures are the example lines in the character files. "Where panther?" is
// funny once: each may use one of their own per scene.
func signatures(figs []Figure) map[string][]string {
	m := map[string][]string{}
	for _, f := range figs {
		for _, l := range strings.Split(f.Text, "\n") {
			if x, ok := strings.CutPrefix(strings.TrimSpace(l), "- "); ok {
				m[f.Name] = append(m[f.Name], strings.TrimSpace(x))
			}
		}
	}
	return m
}

var reSentence = regexp.MustCompile(`[.!?…]+`)

func bareWords(s string) (string, int) {
	f := strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
	return " " + strings.Join(f, " ") + " ", len(f)
}

// parrots tells whether a line is, or holds, one of the character's own examples.
func parrots(says string, own []string) bool {
	all, _ := bareWords(says)
	for _, x := range own {
		if stale(says, []string{x}) {
			return true
		}
		for _, part := range reSentence.Split(x, -1) {
			if p, n := bareWords(part); n > 0 && (n > 2 && strings.Contains(all, p) || all == p) {
				return true
			}
		}
	}
	return false
}

func copied(says string, names, taught []string) bool {
	bare := strings.Trim(says, " .,!?:…-")
	for _, n := range names {
		if strings.EqualFold(bare, n) {
			return true
		}
	}
	for _, x := range taught {
		if strings.EqualFold(bare, strings.Trim(x, " .,!?:…-")) {
			return true
		}
	}
	return stale(says, taught)
}

// spoken gives every line that is said in some scenes.
func spoken(scenes []string) []string {
	var out []string
	for _, l := range strings.Split(strings.Join(scenes, "\n"), "\n") {
		if m := reLine.FindStringSubmatch(l); m != nil {
			out = append(out, m[3])
		}
	}
	return out
}
