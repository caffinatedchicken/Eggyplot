package main

import (
	"encoding/json"
	"math/rand/v2"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Words holds everything that differs between the two languages. The scenes
// are not translated: each language has its own cast, school and world.
type Words struct {
	code, name, who, title string // keys in the files
	sound, mark            string
	moods                  []string
	format, rules, only    string
	before, open, done     string
	there, examples, write string
	engine, change         string
	memory, crooked, end   string
	idea, empty            string
	world                  string
	live                   map[string]string // for the living scene
}

func pick(lang string) *Words {
	if lang == "en" {
		return &english
	}
	return &danish
}

func (w *Words) t(da, en string) string {
	if w.code == "en" {
		return en
	}
	return da
}

// The words themselves lie in da/ord.json and en/ord.json, because the Python
// version reads them too. A missing one stops the program at once, not in the
// middle of a scene.
var danish, english = loadWords("da"), loadWords("en")

func loadWords(code string) Words {
	b, e := defaults.ReadFile(code + "/ord.json")
	var m map[string]any
	if e == nil {
		e = json.Unmarshal(b, &m)
	}
	if e != nil {
		panic(code + "/ord.json: " + e.Error())
	}
	s := func(k string) string {
		v, _ := m[k].(string)
		if v == "" {
			panic(code + "/ord.json: " + k)
		}
		return v
	}
	w := Words{code: code, name: s("name"), who: s("who"), title: s("title"), sound: s("sound"), mark: s("mark"),
		format: s("format"), rules: s("rules"), only: s("only"), before: s("before"), open: s("open"), done: s("done"),
		there: s("there"), examples: s("examples"), write: s("write"), engine: s("engine"), change: s("change"),
		memory: s("memory"), crooked: s("crooked"), end: s("end"), idea: s("idea"), empty: s("empty"), world: s("world")}
	w.live = map[string]string{}
	for k, x := range m["live"].(map[string]any) {
		w.live[k] = x.(string)
	}
	for _, x := range m["moods"].([]any) {
		w.moods = append(w.moods, x.(string))
	}
	return w
}

// Firm is one line of the Satire Bible.
type Firm struct{ real, name, slogan, quirk string }

func (f Firm) String() string {
	s := f.name
	if f.slogan != "" {
		s += `, slogan: "` + f.slogan + `"`
	}
	if f.quirk != "" {
		s += " " + f.quirk
	}
	return s
}

// readBible reads lines such as "Facebook = ForeheadPage | slogan | quirk".
func readBible(text string) []Firm {
	var out []Firm
	for _, l := range strings.Split(text, "\n") {
		if strings.HasPrefix(strings.TrimSpace(l), "#") {
			continue
		}
		a, b, ok := strings.Cut(l, "=")
		p := append(strings.Split(b, "|"), "", "")
		f := Firm{strings.TrimSpace(a), strings.TrimSpace(p[0]), strings.TrimSpace(p[1]), strings.TrimSpace(p[2])}
		if ok && f.name != "" && len(f.real) <= 60 && len(f.name) <= 60 && len(f.slogan) <= 300 && len(f.quirk) <= 500 {
			if out = append(out, f); len(out) == 200 {
				break
			}
		}
	}
	return out
}

func mentions(text, name string) bool {
	if name == "" {
		return false
	}
	t, n := strings.ToLower(text), strings.ToLower(name)
	return regexp.MustCompile(`(^|[^\p{L}\d])` + regexp.QuoteMeta(n) + `(s|'s|’s)?($|[^\p{L}\d])`).MatchString(t)
}

func talkedAbout(all []Firm, talk string) []Firm {
	var out []Firm
	for _, f := range all {
		if mentions(talk, f.real) || mentions(talk, f.name) {
			out = append(out, f)
		}
	}
	return out
}

// companies picks the ones that are talked about. Only when there are none does
// it draw two at random: a small brain wants to use everything it is handed.
func companies(all []Firm, talk string, limit int) []Firm {
	out := talkedAbout(all, talk)
	var rest []Firm
	for _, f := range all {
		if f.slogan != "" {
			rest = append(rest, f)
		}
	}
	if len(out) > 0 {
		return out[:min(limit, len(out))]
	}
	rand.Shuffle(len(rest), func(i, j int) { rest[i], rest[j] = rest[j], rest[i] })
	for _, f := range rest {
		if len(out) >= min(limit, 2) {
			break
		}
		out = append(out, f)
	}
	return out
}

// intoWorld swaps real names for ours, so it does not matter if the brain
// forgets. Only names written as names count: "Skat" is the taxman, "skat" is a
// sweetheart. Everything is found in one pass, so a new name is never swapped again.
func intoWorld(text string, firms []Firm) string {
	names := map[string]string{}
	var alt []string
	for _, f := range firms {
		if f.real == "" {
			continue
		}
		for _, p := range [][2]string{{f.real, f.name}, {strings.ToUpper(f.real), strings.ToUpper(f.name)}} {
			if names[p[0]] == "" {
				names[p[0]] = p[1]
				alt = append(alt, regexp.QuoteMeta(p[0]))
			}
		}
	}
	if len(alt) == 0 {
		return text
	}
	slices.SortFunc(alt, func(a, b string) int { return len(b) - len(a) }) // "Google Maps" before "Google"
	re := regexp.MustCompile(`(` + strings.Join(alt, "|") + `)((?:['’]?[sS])?)`)
	edge := func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }
	var b strings.Builder
	last := 0
	for _, m := range re.FindAllStringSubmatchIndex(text, -1) {
		before, _ := utf8.DecodeLastRuneInString(text[:m[0]])
		after, _ := utf8.DecodeRuneInString(text[m[1]:])
		if m[0] > 0 && !edge(before) || m[1] < len(text) && !edge(after) {
			continue
		}
		b.WriteString(text[last:m[0]] + names[text[m[2]:m[3]]] + text[m[4]:m[5]])
		last = m[1]
	}
	return b.String() + text[last:]
}
