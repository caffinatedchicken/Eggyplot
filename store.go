package main

import (
	"embed"
	"encoding/json"
	"errors"
	"math/rand/v2"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"
)

//go:embed da en
var defaults embed.FS

// Figure is one character. It lives in an ordinary text file, so it can be
// written by hand and used by other programs.
type Figure struct {
	File string `json:"file"`
	Name string `json:"name"`
	Text string `json:"text"`
}

type Script struct {
	ID     int       `json:"id"`
	Lang   string    `json:"lang,omitempty"` // empty is Danish, from before there were two
	Title  string    `json:"title"`
	Idea   string    `json:"idea"`
	Who    []string  `json:"who"`
	Text   string    `json:"text"`
	Good   bool      `json:"good"`
	School bool      `json:"school,omitempty"` // came with the program
	At     time.Time `json:"at"`
}

// Memory is something that happened. Only those who were there may mention it.
type Memory struct {
	ID   int       `json:"id"`
	Lang string    `json:"lang,omitempty"`
	What string    `json:"what"`
	Who  []string  `json:"who"`
	Open bool      `json:"open"`
	At   time.Time `json:"at"`
	Used int       `json:"used"`
}

type State struct {
	Next     int      `json:"next"`
	Scripts  []Script `json:"scripts"`
	Memories []Memory `json:"memories"`
	Lang     string   `json:"lang"`
	Schooled []string `json:"schooled"`
	Given    []string `json:"given"` // later characters this user has been given
	Address  string   `json:"address"`
	Model    string   `json:"model"`
}

func (s *State) id() int { s.Next++; return s.Next }

func readJSON(path string, v any) error {
	b, e := os.ReadFile(path)
	if os.IsNotExist(e) || e == nil && len(b) == 0 {
		return nil
	}
	if e != nil {
		return e
	}
	return json.Unmarshal(b, v)
}

func writeFile(path string, b []byte) error {
	if e := os.WriteFile(path+".tmp", b, 0600); e != nil {
		return e
	}
	return os.Rename(path+".tmp", path)
}

func dataDir() string {
	if exe, e := os.Executable(); e == nil {
		d := filepath.Join(filepath.Dir(exe), "eggyplot-data")
		if os.MkdirAll(d, 0700) == nil {
			if f, e := os.CreateTemp(d, "x"); e == nil {
				f.Close()
				os.Remove(f.Name())
				return d
			}
		}
	}
	d, e := os.UserConfigDir()
	if e != nil {
		d = "."
	}
	d = filepath.Join(d, "Eggyplot")
	os.MkdirAll(d, 0700)
	return d
}

// putDefaults gives a new user the first cast and the bible, in both languages.
// It never touches what is already there. Before 0.3 all was Danish, and lay one level up.
func putDefaults(dir string) error {
	old, now := filepath.Join(dir, "figurer"), filepath.Join(dir, "da", "figurer")
	if _, e := os.Stat(old); e == nil {
		if _, e = os.Stat(now); os.IsNotExist(e) {
			if e = os.MkdirAll(filepath.Dir(now), 0700); e != nil {
				return e
			}
			if e = os.Rename(old, now); e != nil {
				return e
			}
		}
	}
	for _, l := range []string{"da", "en"} {
		d := filepath.Join(dir, l, "figurer")
		if _, e := os.Stat(d); os.IsNotExist(e) {
			if e := os.MkdirAll(d, 0700); e != nil {
				return e
			}
			es, _ := defaults.ReadDir(l + "/figurer")
			for _, f := range es {
				b, _ := defaults.ReadFile(l + "/figurer/" + f.Name())
				if e := os.WriteFile(filepath.Join(d, f.Name()), b, 0600); e != nil {
					return e
				}
			}
		}
		if p := biblePath(dir, l); true {
			if _, e := os.Stat(p); os.IsNotExist(e) {
				b, _ := defaults.ReadFile(l + "/bibel.txt")
				if e := os.WriteFile(p, b, 0600); e != nil {
					return e
				}
			}
		}
	}
	return nil
}

func biblePath(dir, lang string) string { return filepath.Join(dir, lang, "bibel.txt") }

func bible(dir, lang string) string {
	b, e := os.ReadFile(biblePath(dir, lang))
	if e != nil || len(b) > 200000 {
		return ""
	}
	return strings.ReplaceAll(strings.TrimPrefix(string(b), "\ufeff"), "\r\n", "\n")
}

var (
	errName     = errors.New(`Der mangler en linje, hvor der står "navn: ..."`)
	errNameForm = errors.New("Navnet må højst være 40 tegn og ikke have tegn som : ( ) [ ]")
)

var reName = regexp.MustCompile(`(?im)^\s*(?:navn|name)\s*:\s*(.+?)\s*$`)

func figureName(text string) (string, error) {
	m := reName.FindStringSubmatch(text)
	if m == nil {
		return "", errName
	}
	n := strings.TrimSpace(m[1])
	if len([]rune(n)) > 40 || strings.ContainsAny(n, `:()[]"<>`) {
		return "", errNameForm
	}
	return n, nil
}

func fileName(name string) string {
	r := strings.NewReplacer("æ", "ae", "ø", "oe", "å", "aa", " ", "-")
	s := regexp.MustCompile(`[^a-z0-9-]+`).ReplaceAllString(r.Replace(strings.ToLower(name)), "")
	if s = strings.Trim(s, "-"); s == "" {
		s = "figur"
	}
	return "f-" + s + ".txt" // the prefix keeps clear of names Windows has reserved
}

func figures(dir, lang string) []Figure {
	out := []Figure{}
	d := filepath.Join(dir, lang, "figurer")
	es, _ := os.ReadDir(d)
	for _, f := range es {
		if f.IsDir() || !strings.HasSuffix(strings.ToLower(f.Name()), ".txt") {
			continue
		}
		b, e := os.ReadFile(filepath.Join(d, f.Name()))
		if e != nil || len(b) > 20000 {
			continue
		}
		t := strings.ReplaceAll(strings.TrimPrefix(string(b), "\ufeff"), "\r\n", "\n")
		if n, e := figureName(t); e == nil && !slices.ContainsFunc(out, func(x Figure) bool { return strings.EqualFold(x.Name, n) }) {
			out = append(out, Figure{f.Name(), n, t})
		}
	}
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name) })
	return out
}

func shares(a, b []string) int {
	n := 0
	for _, x := range a {
		if slices.ContainsFunc(b, func(y string) bool { return strings.EqualFold(x, y) }) {
			n++
		}
	}
	return n
}

// recall picks a few memories for these characters: unfinished business first,
// then those most of them share, then the least worn and the newest.
func recall(ms []Memory, lang string, who []string, limit int) []Memory {
	var out []Memory
	for _, m := range ms {
		if inLang(m.Lang, lang) && shares(m.Who, who) > 0 {
			out = append(out, m)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Open != b.Open {
			return a.Open
		}
		if x, y := shares(a.Who, who), shares(b.Who, who); x != y {
			return x > y
		}
		if a.Used != b.Used {
			return a.Used < b.Used
		}
		return a.At.After(b.At)
	})
	if len(out) > limit {
		out = out[:limit]
	}
	return out
}

// school gives a new collection some scenes written by hand, so the brain has
// something to learn from on the first day. The user can delete them.
func scene(w *Words, f string) Script {
	b, _ := defaults.ReadFile(w.code + "/skole/" + f)
	head, text, _ := strings.Cut(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n\n")
	x := Script{Lang: w.code, Good: true, School: true, Text: strings.TrimSpace(text), At: time.Now()}
	for _, l := range strings.Split(head, "\n") {
		k, v, _ := strings.Cut(l, ":")
		if k == w.title {
			x.Title = strings.TrimSpace(v)
		} else if k == w.who {
			for _, n := range strings.Split(v, ",") {
				x.Who = append(x.Who, strings.TrimSpace(n))
			}
		}
	}
	return x
}

// newcomers gives those who already have a cast the characters that came later,
// once. Someone who is fired stays fired.
func newcomers(dir string, s *State) error {
	const who = "al-norm"
	if slices.Contains(s.Given, who) {
		return nil
	}
	for _, x := range []struct {
		w     *Words
		scene string
	}{{&danish, "9.txt"}, {&english, "8.txt"}} {
		b, _ := defaults.ReadFile(x.w.code + "/figurer/" + who + ".txt")
		n, _ := figureName(string(b))
		if !slices.ContainsFunc(figures(dir, x.w.code), func(f Figure) bool { return strings.EqualFold(f.Name, n) }) {
			if e := writeFile(filepath.Join(dir, x.w.code, "figurer", who+".txt"), b); e != nil {
				return e
			}
		}
		c := scene(x.w, x.scene)
		if !slices.ContainsFunc(s.Scripts, func(o Script) bool { return o.Text == c.Text }) {
			c.ID = s.id()
			s.Scripts = append(s.Scripts, c)
		}
	}
	s.Given = append(s.Given, who)
	return nil
}

func school(s *State, w *Words) {
	if slices.Contains(s.Schooled, w.code) || w.code == "da" && slices.ContainsFunc(s.Scripts, func(x Script) bool { return x.School }) {
		return
	}
	s.Schooled = append(s.Schooled, w.code)
	es, _ := defaults.ReadDir(w.code + "/skole")
	for _, f := range es {
		x := scene(w, f.Name())
		x.ID = s.id()
		s.Scripts = append(s.Scripts, x)
	}
	s.Memories = append(s.Memories, Memory{ID: s.id(), Lang: w.code, Open: true, At: time.Now(), Who: []string{"Igor"},
		What: w.t("Igor har ventet på en pakke fra PostNok siden februar. I pakken er der et nyt overvågningskamera til Brian. Igor har ikke sagt det til ham.",
			"Igor has waited for a parcel from PostMaybe since February. Inside is a new security camera for Brian. Igor has not told him.")})
}

func inLang(l, want string) bool { return l == want || l == "" && want == "da" }

// teach picks scenes the user has called good, for the brain to learn the tone
// from. The user's own come before those that came with the program, and those
// with the same characters before others. Among equals it is a throw of dice,
// so that the brain does not learn one scene by heart.
func teach(ss []Script, lang string, who []string, limit int) []string {
	var good []Script
	for _, s := range ss {
		if s.Good && inLang(s.Lang, lang) {
			good = append(good, s)
		}
	}
	rand.Shuffle(len(good), func(i, j int) { good[i], good[j] = good[j], good[i] })
	rank := func(s Script) int {
		n := 2 * shares(s.Who, who)
		if n > 0 && !s.School {
			n += 3
		}
		return n
	}
	sort.SliceStable(good, func(i, j int) bool { return rank(good[i]) > rank(good[j]) })
	out := []string{}
	for _, s := range good {
		t := s.Text
		if r := []rune(t); len(r) > 1200 {
			t = string(r[:1200])
			if i := strings.LastIndex(t, "\n"); i > 0 {
				t = t[:i]
			}
		}
		if out = append(out, t); len(out) == limit {
			break
		}
	}
	return out
}
