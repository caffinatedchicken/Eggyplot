// Eggyplot: throw in a few words, get a scene, make it better, keep it, remember it.
package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"
)

//go:embed index.html
var page []byte

type App struct {
	mu  sync.Mutex
	dir string
	s   State
}

func (a *App) file() string { return filepath.Join(a.dir, "samling.json") }

// save must be called with the lock held.
func (a *App) save() error {
	b, e := json.MarshalIndent(a.s, "", " ")
	if e == nil {
		e = writeFile(a.file(), b)
	}
	if e != nil {
		log.Println("Kunne ikke gemme:", e)
		return errors.New("Det kunne ikke gemmes på disken.")
	}
	return nil
}

type request struct {
	ID     int      `json:"id"`
	Who    []string `json:"who"`
	Idea   string   `json:"idea"`
	Text   string   `json:"text"`
	Change string   `json:"change"`
	Title  string   `json:"title"`
	What   string   `json:"what"`
	File   string   `json:"file"`
	Model  string   `json:"model"`
	Addr   string   `json:"address"`
	Lang   string   `json:"lang"`
	Lines  int      `json:"lines"`
	On     bool     `json:"on"`
	Memory bool     `json:"memory"`
	Plan   Plan     `json:"plan"`
}

func (a *App) cast(lang string, who []string) ([]Figure, []string) {
	var out []Figure
	names := []string{}
	for _, f := range figures(a.dir, lang) {
		if shares([]string{f.Name}, who) > 0 {
			out = append(out, f)
			names = append(names, f.Name)
		}
	}
	return out, names
}

func (a *App) brain(model string) (Brain, string, error) {
	a.mu.Lock()
	addr, old := a.s.Address, a.s.Model
	a.mu.Unlock()
	b, e := findBrain(addr)
	if e != nil {
		return b, "", e
	}
	if model == "" {
		model = old
	}
	if !slices.Contains(b.Models, model) {
		if len(b.Models) == 0 {
			return b, "", errors.New("Hjernen er tændt, men der er ingen model i den.")
		}
		model = b.Models[0]
	}
	return b, model, nil
}

// write makes a new scene, or changes the one on the table.
func (a *App) write(w http.ResponseWriter, r *http.Request, q request) {
	l := pick(q.Lang)
	say := func(kind, text string) {
		if kind == "error" {
			text = l.say(text)
		}
		json.NewEncoder(w).Encode(map[string]string{kind: text})
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
	}
	w.Header().Set("Content-Type", "application/x-ndjson")
	figs, names := a.cast(l.code, q.Who)
	if len(figs) == 0 {
		say("error", "Vælg mindst én, der skal være med.")
		return
	}
	if len(figs) > 5 {
		say("error", "Højst fem ad gangen. Ellers snakker de alle sammen, og ingen siger noget.")
		return
	}
	if len(q.Idea)+len(q.Change) > 4000 || len(q.Text) > 20000 {
		say("error", "Det er for langt.")
		return
	}
	b, model, e := a.brain(q.Model)
	if e != nil {
		say("error", e.Error())
		return
	}
	a.mu.Lock()
	a.s.Model = model
	var mem []Memory
	if q.Memory {
		mem = recall(a.s.Memories, l.code, names, 4)
		for _, m := range mem {
			for i := range a.s.Memories {
				if a.s.Memories[i].ID == m.ID {
					a.s.Memories[i].Used++
				}
			}
		}
	}
	examples := teach(a.s.Scripts, l.code, names, 2)
	a.save()
	a.mu.Unlock()
	if q.Lines < 4 || q.Lines > 40 {
		q.Lines = 14
	}
	if strings.TrimSpace(q.Idea) == "" {
		q.Idea = l.empty
	}
	firms := readBible(bible(a.dir, l.code))
	talk := q.Idea
	for _, m := range mem {
		talk += " " + m.What
	}
	some := companies(firms, talk, 4)
	system, user := buildPrompt(l, figs, mem, some, examples, q.Idea, q.Lines)
	if strings.TrimSpace(q.Change) != "" && strings.TrimSpace(q.Text) != "" {
		user = fmt.Sprintf(l.change, q.Text, q.Change)
	}
	ctx, stop := context.WithCancel(r.Context())
	defer stop()
	sofar, lost := "", false
	raw, e := b.ask(ctx, model, system, user, 0.8, nil, 1800, func(s string) {
		if lost {
			return
		}
		sofar += s
		say("piece", s)
		if strings.Contains(s, "\n") && isStory(l, sofar, names, 5) {
			lost = true
			stop()
		}
	})
	if e != nil && !lost {
		say("error", e.Error())
		return
	}
	text := clean(l, raw, names)
	if lost || isStory(l, raw, names, 1) {
		// It is telling a story, and nobody says the lines. Small brains do
		// that. Asked in a form, they can only answer with who says what.
		say("again", "1")
		// The example scenes are left out this time: a small brain copies them.
		system, _ = buildPrompt(l, figs, mem, some, nil, q.Idea, q.Lines)
		user += fmt.Sprintf(l.live["asForm"], strings.Join(names, ", ")) + fmt.Sprintf(l.live["about"], q.Idea)
		text = ""
		most := 0
		for _, heat := range []float64{0.8, 1.0} {
			if raw, e = b.ask(r.Context(), model, system, user, heat, sceneForm(l, names, q.Lines), 1800, nil); e != nil {
				say("error", e.Error())
				return
			}
			if t, n := readScene(l, raw, names, spoken(examples), signatures(figs)); n > most {
				text, most = t, n
			}
			if most >= max(4, q.Lines/2) {
				break
			}
		}
		if text == "" {
			say("error", "Hjernen fandt på noget, der ikke kunne læses. Prøv igen.")
			return
		}
	}
	say("text", intoWorld(text, firms))
}

func (a *App) act(r *http.Request, what string, q request) (any, error) {
	w := pick(q.Lang)
	switch what {
	case "tjek":
		_, names := a.cast(w.code, q.Who)
		n, odd := check(w, q.Text, names)
		return map[string]any{"lines": n, "odd": odd}, nil
	case "husk": // suggest only; the user decides what is kept
		_, names := a.cast(w.code, q.Who)
		b, model, e := a.brain(q.Model)
		if e != nil {
			return nil, e
		}
		system, user := memoryPrompt(w, q.Text, names)
		raw, e := b.ask(r.Context(), model, system, user, 0.2, nil, 1800, nil)
		if e != nil {
			return nil, e
		}
		return map[string]any{"found": readMemories(raw, names)}, nil
	case "forbered":
		return a.prepare(r, q, w)
	case "skaevt":
		figs, _ := a.cast(w.code, q.Who)
		if len(figs) == 0 {
			return nil, errors.New("Vælg mindst én, der skal tænke skævt.")
		}
		if len(q.Idea) > 4000 {
			return nil, errors.New("Det er for langt.")
		}
		if strings.TrimSpace(q.Idea) == "" {
			q.Idea = w.t("noget helt almindeligt fra hverdagen", "something perfectly ordinary")
		}
		b, model, e := a.brain(q.Model)
		if e != nil {
			return nil, e
		}
		system, user := crookedPrompt(w, figs, q.Idea)
		raw, e := b.ask(r.Context(), model, system, user, 1.0, nil, 1800, nil)
		if e != nil {
			return nil, e
		}
		t := readCrooked(raw)
		if len(t) == 0 {
			return nil, errors.New("Hjernen tænkte så skævt, at det ikke kunne læses. Prøv igen.")
		}
		return map[string]any{"thoughts": t}, nil
	case "figur":
		n, e := figureName(q.Text)
		if e != nil {
			return nil, e
		}
		if len(q.Text) > 20000 {
			return nil, errors.New("Den er for lang.")
		}
		file := ""
		for _, f := range figures(a.dir, w.code) {
			if f.File == q.File {
				file = f.File
			} else if strings.EqualFold(f.Name, n) {
				return nil, errors.New("Der er allerede en, der hedder " + f.Name + ".")
			}
		}
		if file == "" {
			file = fileName(n)
			if _, e := os.Stat(filepath.Join(a.dir, w.code, "figurer", file)); e == nil {
				return nil, errors.New("Navnet ligner en, der er der i forvejen. Vælg et andet.")
			}
		}
		return map[string]string{"ok": n + " er på holdet."}, writeFile(filepath.Join(a.dir, w.code, "figurer", file), []byte(q.Text))
	case "bibel":
		if len(q.Text) > 200000 {
			return nil, errors.New("Den er for lang.")
		}
		return map[string]string{"ok": "Gemt."}, writeFile(biblePath(a.dir, w.code), []byte(q.Text))
	case "fyr":
		for _, f := range figures(a.dir, w.code) {
			if f.File == q.File {
				return map[string]string{"ok": f.Name + " har pakket sin taske."}, os.Remove(filepath.Join(a.dir, w.code, "figurer", f.File))
			}
		}
		return nil, errors.New("Den var allerede væk.")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	msg := map[string]any{"ok": ""}
	switch what {
	case "gem":
		if strings.TrimSpace(q.Text) == "" {
			return nil, errors.New("Der er ikke noget at gemme.")
		}
		if len(q.Text) > 100000 {
			return nil, errors.New("Den er for lang.")
		}
		t := strings.TrimSpace(q.Title)
		if t == "" {
			t = strings.Join(strings.Fields(q.Idea), " ")
		}
		if t == "" {
			t = w.say("Uden navn")
		}
		if x := []rune(t); len(x) > 80 {
			t = string(x[:80])
		}
		for i := range a.s.Scripts {
			if s := &a.s.Scripts[i]; q.ID != 0 && s.ID == q.ID {
				s.Title, s.Idea, s.Who, s.Text, s.School = t, q.Idea, q.Who, q.Text, false
				return map[string]any{"ok": "Gemt.", "id": s.ID}, a.save()
			}
		}
		s := Script{ID: a.s.id(), Lang: w.code, Title: t, Idea: q.Idea, Who: q.Who, Text: q.Text, At: time.Now()}
		a.s.Scripts = append(a.s.Scripts, s)
		return map[string]any{"ok": "Lagt i samlingen.", "id": s.ID}, a.save()
	case "god":
		for i := range a.s.Scripts {
			if a.s.Scripts[i].ID == q.ID {
				a.s.Scripts[i].Good = q.On
			}
		}
		if q.On {
			msg["ok"] = "Den lærer de af næste gang."
		}
	case "minde":
		s := strings.TrimSpace(q.What)
		if s == "" || len([]rune(s)) > 300 {
			return nil, errors.New("Skriv kort, hvad der skete.")
		}
		_, names := a.cast(w.code, q.Who)
		if len(names) == 0 {
			return nil, errors.New("Nogen skal have været der.")
		}
		a.s.Memories = append(a.s.Memories, Memory{ID: a.s.id(), Lang: w.code, What: s, Who: names, Open: q.On, At: time.Now()})
		msg["ok"] = "Det glemmer de ikke."
	case "luk":
		for i := range a.s.Memories {
			if a.s.Memories[i].ID == q.ID {
				a.s.Memories[i].Open = q.On
			}
		}
	case "slet":
		a.s.Scripts = slices.DeleteFunc(a.s.Scripts, func(x Script) bool { return x.ID == q.ID })
		a.s.Memories = slices.DeleteFunc(a.s.Memories, func(x Memory) bool { return x.ID == q.ID })
		msg["ok"] = "Væk."
	case "sprog":
		a.s.Lang = w.code
	case "adresse":
		q.Addr = strings.TrimSpace(q.Addr)
		if q.Addr != "" {
			if e := goodAddress(q.Addr); e != nil {
				return nil, e
			}
		}
		a.s.Address = q.Addr
		msg["ok"] = "Gemt."
	default:
		return nil, errors.New("Det kender jeg ikke.")
	}
	return msg, a.save()
}

func (a *App) handler(host string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(page)
	})
	send := func(w http.ResponseWriter, code int, v any) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		json.NewEncoder(w).Encode(v)
	}
	mux.HandleFunc("GET /api/state", func(w http.ResponseWriter, r *http.Request) {
		a.mu.Lock()
		lang := a.s.Lang
		a.mu.Unlock()
		if lang == "" { // first time: go by the browser
			lang = "en"
			if x := strings.ToLower(r.Header.Get("Accept-Language")); strings.HasPrefix(x, "da") {
				lang = "da"
			}
		}
		l := pick(lang)
		f := figures(a.dir, lang)
		a.mu.Lock()
		b, _ := json.Marshal(map[string]any{"state": a.s, "figures": f, "moods": l.moods, "lang": lang, "bible": bible(a.dir, lang), "version": version, "folder": a.dir})
		a.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		w.Write(b)
	})
	mux.HandleFunc("GET /api/hjerne", func(w http.ResponseWriter, r *http.Request) {
		b, m, e := a.brain("")
		if e != nil {
			send(w, 200, map[string]string{"error": pick(r.URL.Query().Get("lang")).say(e.Error())})
			return
		}
		send(w, 200, map[string]any{"address": b.Address, "models": b.Models, "model": m, "ollama": b.Ollama})
	})
	mux.HandleFunc("GET /api/kopi", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Disposition", `attachment; filename="eggyplot-kopi.json"`)
		send(w, 200, a.pack())
	})
	mux.HandleFunc("POST /api/hentind", func(w http.ResponseWriter, r *http.Request) {
		var q struct {
			Lang string `json:"lang"`
			Copy Copy   `json:"copy"`
		}
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 32<<20)).Decode(&q) != nil {
			send(w, 422, map[string]string{"error": pick(q.Lang).say("Det er ikke en kopi fra Eggyplot.")})
			return
		}
		v, e := a.unpack(q.Copy, pick(q.Lang))
		if e != nil {
			send(w, 422, map[string]string{"error": pick(q.Lang).say(e.Error())})
			return
		}
		send(w, 200, v)
	})
	mux.HandleFunc("POST /api/{what}", func(w http.ResponseWriter, r *http.Request) {
		var q request
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&q) != nil {
			send(w, 400, map[string]string{"error": "Forkert format."})
			return
		}
		if r.PathValue("what") == "skriv" {
			a.write(w, r, q)
			return
		}
		if r.PathValue("what") == "lev" {
			a.live(w, r, q)
			return
		}
		v, e := a.act(r, r.PathValue("what"), q)
		if e != nil {
			send(w, 422, map[string]string{"error": pick(q.Lang).say(e.Error())})
			return
		}
		switch m := v.(type) {
		case map[string]string:
			m["ok"] = pick(q.Lang).say(m["ok"])
		case map[string]any:
			if s, ok := m["ok"].(string); ok {
				m["ok"] = pick(q.Lang).say(s)
			}
		}
		send(w, 200, v)
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Only this computer, only our own page.
		if r.Host != host || r.Method != "GET" && (r.Header.Get("X-Eggy") != "1" || r.Header.Get("Origin") != "http://"+host) {
			http.Error(w, "Nej.", 403)
			return
		}
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; connect-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Cache-Control", "no-store")
		mux.ServeHTTP(w, r)
	})
}

func openBrowser(u string) {
	switch runtime.GOOS {
	case "windows":
		exec.Command("rundll32", "url.dll,FileProtocolHandler", u).Start()
	case "darwin":
		exec.Command("open", u).Start()
	default:
		exec.Command("xdg-open", u).Start()
	}
}

func main() {
	port := flag.Int("port", 3691, "port på denne computer")
	quiet := flag.Bool("stille", false, "åbn ikke browseren")
	flag.Parse()
	host := fmt.Sprintf("127.0.0.1:%d", *port)
	ln, e := net.Listen("tcp", host)
	if e != nil {
		fmt.Println("Den kører nok allerede på / probably running at http://" + host)
		if !*quiet {
			openBrowser("http://" + host)
		}
		time.Sleep(4 * time.Second)
		return
	}
	a := &App{dir: dataDir(), s: State{Scripts: []Script{}, Memories: []Memory{}}}
	if e = putDefaults(a.dir); e == nil {
		e = readJSON(a.file(), &a.s)
	}
	if e == nil {
		school(&a.s, &danish)
		school(&a.s, &english)
		if e = newcomers(a.dir, &a.s); e != nil {
			fmt.Println(e)
		}
		e = a.save()
	}
	if e != nil {
		fmt.Println("Samlingen kunne ikke læses, og den bliver ikke rørt. The collection could not be read and was left alone:", a.file(), "\n", e)
		time.Sleep(20 * time.Second)
		return
	}
	fmt.Printf("Eggyplot %s\nÅbent på / open at: http://%s\nSamlingen ligger i / files are in: %s\nLuk vinduet for at lukke. Close this window to stop.\n", version, host, a.dir)
	if !*quiet {
		openBrowser("http://" + host)
	}
	log.Fatal((&http.Server{Handler: a.handler(host), ReadHeaderTimeout: 5 * time.Second}).Serve(ln))
}
