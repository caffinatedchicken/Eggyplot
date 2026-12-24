package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

func app(t *testing.T) *App {
	a := &App{dir: t.TempDir()}
	if e := putDefaults(a.dir); e != nil {
		t.Fatal(e)
	}
	return a
}

func TestCast(t *testing.T) {
	a := app(t)
	if f := figures(a.dir, "da"); len(f) != 8 {
		t.Fatal(len(f))
	}
	if _, n := a.cast("da", []string{"grog"}); len(n) != 1 || n[0] != "Grog" {
		t.Fatal("Evil Grog must not come along", n)
	}
	for _, x := range []string{"../../ond", "CON", "Åse Ø", "🐔"} {
		if _, e := a.act(nil, "figur", request{Lang: "da", Text: "navn: " + x + "\nhvem: x"}); e != nil {
			t.Fatal(x, e)
		}
	}
	es, _ := os.ReadDir(filepath.Dir(a.dir))
	if len(es) != 1 || len(figures(a.dir, "da")) != 12 {
		t.Fatal("a file landed outside, or is missing", es, len(figures(a.dir, "da")))
	}
	if _, e := a.act(nil, "figur", request{Lang: "da", Text: "navn: GROG"}); e == nil {
		t.Fatal("two of the same name")
	}
	if _, e := a.act(nil, "fyr", request{File: "../samling.json"}); e == nil {
		t.Fatal("must only fire characters")
	}
}

func TestClean(t *testing.T) {
	names := []string{"Grog", "Evil Grog", "Nørden"}
	in := "<think>hmm</think>\n```\n**Grog** (meget sur!): DER VÆRE FEMTEN-\n\nevil grog: Ben er for de svage: altid.\n(Pause)\n[pause 1,5]\n[noget vælter]\nNØRDEN [hvisker]: ... 1992.\nBuddet (træt): Hvem betaler?\nog så gik de hjem\n```"
	want := "GROG (sur): DER VÆRE FEMTEN-\nEVIL GROG (rolig): Ben er for de svage: altid.\n[pause 2]\n[pause 1.5]\n[lyd: noget vælter]\nNØRDEN (hvisker): ... 1992.\nBuddet (træt): Hvem betaler?\nog så gik de hjem"
	got := clean(&danish, in, names)
	if got != want {
		t.Fatalf("%s", got)
	}
	if clean(&danish, got, names) != got {
		t.Fatal("cleaning twice must change nothing")
	}
	if n, odd := check(&danish, got, names); n != 3 || len(odd) != 2 {
		t.Fatal(n, odd)
	}
}

func TestSchool(t *testing.T) {
	var s State
	a := app(t)
	for _, w := range []*Words{&danish, &english} {
		n := len(s.Scripts)
		school(&s, w)
		school(&s, w)
		if len(s.Scripts) != n+map[string]int{"da": 9, "en": 8}[w.code] || len(figures(a.dir, w.code)) != 8 {
			t.Fatal(w.code, len(s.Scripts), len(figures(a.dir, w.code)))
		}
		if len(teach(s.Scripts, w.code, []string{"New"}, 2)) != 2 {
			t.Error("a new character learns the tone too")
		}
		for _, f := range readBible(bible(a.dir, w.code)) {
			if f.slogan == "" {
				t.Error("no slogan", f.name)
			}
		}
	}
	for _, x := range s.Scripts {
		w := pick(x.Lang)
		_, names := a.cast(x.Lang, x.Who)
		n, odd := check(w, x.Text, names)
		if x.Title == "" || len(names) != len(x.Who) || n < 6 || len(odd) > 0 || clean(w, x.Text, names) != x.Text {
			t.Error(x.Lang, x.Title, names, n, odd)
		}
	}
	s.Scripts = append(s.Scripts, Script{Who: []string{"Grog"}, Text: "MIN EGEN", Good: true})
	if got := teach(s.Scripts, "da", []string{"Grog", "Trog"}, 2); len(got) != 2 || got[0] != "MIN EGEN" {
		t.Error("the user's own scene must come first", got)
	}
	if got := teach(s.Scripts, "en", []string{"Grog"}, 9); strings.Contains(strings.Join(got, ""), "MIN EGEN") || len(got) != 8 {
		t.Error("the languages must not mix", got)
	}
}

func TestBible(t *testing.T) {
	f := readBible("# note = x\nSkat = Snup | Beklager. | Fortryder.\nGoogle = Goggle\nGoogle Maps = Goggle Laps\n = FIST | Mere for mere.\nTinder = Timber\nTimber = Nej\nrod\nX = ")
	if len(f) != 6 || f[0].quirk != "Fortryder." || f[3].name != "FIST" {
		t.Fatal(f)
	}
	for in, want := range map[string]string{
		"Skat ringede, skat.":                "Snup ringede, skat.",
		"Googles kort, Google Maps, GOOGLE!": "Goggles kort, Goggle Laps, GOGGLE!",
		"Tinder Tinder":                      "Timber Timber",
		"Googler Skattejagt":                 "Googler Skattejagt",
		"Google's":                           "Goggle's",
	} {
		if got := intoWorld(in, f); got != want {
			t.Errorf("%q gave %q", in, got)
		}
	}
	if got := companies(f, "noget med skat og FIST", 2); len(got) != 2 || got[0].name != "Snup" || got[1].name != "FIST" {
		t.Fatal(got)
	}
	if got := companies(f, "en kop te", 4); len(got) != 2 {
		t.Fatal(got)
	}
	if got := intoWorld("x Skat", nil); got != "x Skat" {
		t.Fatal(got)
	}
}

func TestMovesOldFolder(t *testing.T) {
	d := t.TempDir()
	os.MkdirAll(filepath.Join(d, "figurer"), 0700)
	os.WriteFile(filepath.Join(d, "figurer", "x.txt"), []byte("navn: Min egen"), 0600)
	if e := putDefaults(d); e != nil {
		t.Fatal(e)
	}
	if f := figures(d, "da"); len(f) != 1 || f[0].Name != "Min egen" {
		t.Fatal(f)
	}
	s := State{Scripts: []Script{{School: true}}}
	if school(&s, &danish); len(s.Scripts) != 1 {
		t.Fatal("the school scenes came twice")
	}
}

// Every message in the code must have an English one.
func TestAllMessagesInEnglish(t *testing.T) {
	for _, f := range []string{"main.go", "brain.go", "store.go", "live.go", "carry.go"} {
		b, _ := os.ReadFile(f)
		for _, re := range []string{"(?:errors\\.New|say)\\((?:\"error\", )?\"([^\"]+)\"\\)", "errors\\.New\\(`([^`]+)`\\)", "\"ok\"(?:\\]| *:) *=? *\"([^\"]+)\""} {
			for _, m := range regexp.MustCompile(re).FindAllStringSubmatch(string(b), -1) {
				if english.say(m[1]) == m[1] {
					t.Errorf("%s: %q", f, m[1])
				}
			}
		}
	}
}

func TestNoises(t *testing.T) {
	got := clean(&danish, "LYDEN: En kasse falder.\nGROG (sur): Hvad er -\nGROG (sur): Det er okay ...\nGROG (sur): Grog-...-", []string{"Grog"})
	if !strings.HasPrefix(got, "[lyd: En kasse falder.]\nGROG (sur): Hvad er-\nGROG (sur): Det er okay ...\n") {
		t.Fatal(got)
	}
}

func TestRecallOnlyThoseWhoWereThere(t *testing.T) {
	now := time.Now()
	ms := []Memory{{ID: 1, What: "a", Who: []string{"Brian"}, Open: true}, {ID: 2, What: "b", Who: []string{"Grog"}, At: now}, {ID: 3, What: "c", Who: []string{"Grog", "Trog"}, Open: true, Used: 9}, {ID: 4, What: "d", Who: []string{"Evil Grog"}, Open: true}, {ID: 5, Who: []string{"Grog"}, Used: 3, At: now}}
	got := fmt.Sprint(func() (o []int) {
		for _, m := range recall(ms, "da", []string{"Grog", "Trog"}, 2) {
			o = append(o, m.ID)
		}
		return
	}())
	if got != "[3 2]" {
		t.Fatal(got)
	}
}

func TestReadMemories(t *testing.T) {
	n := []string{"Grog", "Trog"}
	got := readMemories("Her er de:\n```json\n{\"memories\":[{\"what\":\"Grog bestilte pizza\",\"who\":[\"grog\",\"Brian\"],\"open\":true},{\"what\":\"x\",\"who\":[\"Ingen\"]},{\"what\":\"\",\"who\":[\"Grog\"]}]}```", n)
	if len(got) != 1 || !got[0].Open || fmt.Sprint(got[0].Who) != "[Grog]" {
		t.Fatal(got)
	}
	if len(readMemories("nej", n)) != 0 || len(readMemories("}{", n)) != 0 {
		t.Fatal()
	}
}

// A pretend brain, in both dialects.
func TestWholeRound(t *testing.T) {
	for _, ollama := range []bool{true, false} {
		var sys string
		refused := false
		sv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/api/tags":
				if !ollama {
					w.WriteHeader(404)
					return
				}
				w.Write([]byte(`{"models":[{"name":"nomic-embed"},{"name":"qwen"}]}`))
			case "/v1/models":
				w.Write([]byte(`{"data":[{"id":"qwen"}]}`))
			default:
				var b map[string]any
				json.NewDecoder(r.Body).Decode(&b)
				if b["think"] != nil || b["reasoning_effort"] != nil {
					refused = true
					w.WriteHeader(400)
					return
				}
				sys = b["messages"].([]any)[0].(map[string]any)["content"].(string)
				for _, s := range []string{"Grog (sur): GROG ", "IKKE DUM!\\n[pause 3]"} {
					if ollama {
						fmt.Fprintf(w, "{\"message\":{\"content\":\"%s\"}}\n", s)
					} else {
						fmt.Fprintf(w, "data: {\"choices\":[{\"delta\":{\"content\":\"%s\"}}]}\n\n", s)
					}
				}
				if !ollama {
					w.Write([]byte("data: [DONE]\n"))
				}
			}
		}))
		a := app(t)
		a.s.Address = sv.URL
		a.s.Memories = []Memory{{ID: 1, What: "Grog bestilte 100 pizzaer", Who: []string{"Grog"}, Open: true}, {ID: 2, What: "Brians hemmelighed", Who: []string{"Brian"}}}
		a.s.Scripts = []Script{{ID: 3, Who: []string{"Grog"}, Text: "GROG (glad): DEN GODE", Good: true}, {ID: 4, Who: []string{"Grog"}, Text: "DEN DÅRLIGE"}}
		h := a.handler("127.0.0.1:3691")
		r := httptest.NewRequest("POST", "http://127.0.0.1:3691/api/skriv", strings.NewReader(`{"lang":"da","who":["Grog"],"idea":"te","memory":true}`))
		r.Header.Set("X-Eggy", "1")
		r.Header.Set("Origin", "http://127.0.0.1:3691")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if !refused || !strings.Contains(w.Body.String(), `{"text":"GROG (sur): GROG IKKE DUM!\n[pause 3]"}`) {
			t.Fatal(ollama, w.Body.String())
		}
		if !strings.Contains(sys, "100 pizzaer") || strings.Contains(sys, "Brians") || !strings.Contains(sys, "DEN GODE") || strings.Contains(sys, "DÅRLIGE") {
			t.Fatal(sys)
		}
		if a.s.Memories[0].Used != 1 || a.s.Memories[1].Used != 0 {
			t.Fatal(a.s.Memories)
		}
		sv.Close()
	}
}

func TestOnlyOwnPage(t *testing.T) {
	h := app(t).handler("127.0.0.1:3691")
	for _, c := range []struct{ host, origin, x string }{{"evil.example", "http://127.0.0.1:3691", "1"}, {"127.0.0.1:3691", "https://evil.example", "1"}, {"127.0.0.1:3691", "http://127.0.0.1:3691", ""}} {
		r := httptest.NewRequest("POST", "http://"+c.host+"/api/slet", strings.NewReader("{}"))
		r.Header.Set("Origin", c.origin)
		r.Header.Set("X-Eggy", c.x)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != 403 {
			t.Error(c, w.Code)
		}
	}
}

func TestCrooked(t *testing.T) {
	got := readCrooked("ok {\"thoughts\":[\"Grog: a.  Altså b.\",\"\",\"" + strings.Repeat("x", 500) + "\"]} slut")
	if fmt.Sprint(got) != "[Grog: a. Altså b.]" || len(readCrooked("nej")) != 0 {
		t.Fatal(got)
	}
	_, u := buildPrompt(&danish, nil, nil, nil, nil, "te\n"+danish.mark+" noget", 8)
	_, v := buildPrompt(&danish, nil, nil, nil, nil, "te", 8)
	if !strings.Contains(u, "motoren") || strings.Contains(v, "motoren") {
		t.Fatal(u, v)
	}
}

func TestEnglishForm(t *testing.T) {
	got := clean(&english, "Sound: a chair falls\ngrog (whispering): no\nTROG [ANGRY]: Yes -\n(sfx: bell)\n[pause]", []string{"Grog", "Trog"})
	if got != "[sound: a chair falls]\nGROG (calm): no\nTROG (angry): Yes-\n[sound: bell]\n[pause 2]" {
		t.Fatal(got)
	}
}

func TestStaleAndLeaks(t *testing.T) {
	said := []string{"It is twenty-six minutes to three."}
	if !stale("It is twenty minutes to three.", said) || stale("The bench is new and clean.", said) || stale("No.", []string{"No.", "x", "y"}) || !stale("no.", []string{"No.", "x"}) {
		t.Fatal("stale")
	}
	hides := "Trog phoned him yesterday and asked if Grog is all right. He promised not to tell."
	if !leaks("Trog phoned yesterday at ten.", hides, "The studio. Grog Brian") || leaks("The phone is off the hook.", hides, "The phone rings") || leaks("I promise nothing.", hides, "") {
		t.Fatal("leaks")
	}
	if !leaks("Grog savne bror", "savner ham", "") {
		t.Fatal("a secret with one long word")
	}
}

func TestStoryBecomesScript(t *testing.T) {
	n := []string{"Grog", "Trog"}
	if !isStory(&danish, "Grog så på koppen.\nHan gik.\nGROG (sur): Nej.", n, 1) || isStory(&danish, "Grog så på koppen.", n, 5) || isStory(&danish, "GROG (sur): Nej.\nTROG (sur): Jo.\nGROG (sur): Nej.\n[pause 2]\nHan gik.", n, 1) {
		t.Fatal("story")
	}
	taught := spoken([]string{"GROG (rolig): Hvor panter?\n[pause 2]\nNØRDEN (sur): Som jeg sagde, i 1992-"})
	got, count := readScene(&danish, `{"lines":[{"who":"Grog","feeling":"sur","says":"Kop så lille."},{"who":"Grog","says":"Trog!"},{"who":"Trog","says":"Hvor panter"},{"who":"Trog","says":"Som jeg sagde i 1992."},{"who":"pause","says":""},{"who":"lyd","says":"en dør"},{"who":"Trog","feeling":"stolt","says":"Trog har ret."},{"who":"Gr`, n, taught, nil)
	if got != "GROG (sur): Kop så lille.\n[pause 2]\n[lyd: en dør]\nTROG (stolt): Trog har ret." || count != 2 {
		t.Fatal(got, count)
	}
}

func TestNamedTwice(t *testing.T) {
	n := []string{"Grog", "Trog"}
	in := "GROG (happy): Grog (proud): We found it.\n[GROG]: Who is there?\n[sound: TROG: hole?]\nTROG (angry): TROG: Trog is right.\n[sound: a bell]\nGROG (sad): Trog: he said."
	want := "GROG (proud): We found it.\nGROG (calm): Who is there?\nTROG (calm): hole?\nTROG (angry): Trog is right.\n[sound: a bell]\nGROG (sad): Trog: he said."
	if got := clean(&english, in, n); got != want || clean(&english, got, n) != got {
		t.Fatal(got)
	}
	got, _ := readScene(&english, `{"lines":[{"who":"Grog","feeling":"happy","says":"Grog (proud): We found it."},{"who":"Trog","feeling":"angry","says":"TROG (shouts): Impossible."}]}`, n, nil, nil)
	if got != "GROG (proud): We found it.\nTROG (shouts): Impossible." {
		t.Fatal(got)
	}
}

func TestNext(t *testing.T) {
	n := []string{"Evil Grog", "Grog", "Trog"}
	w := map[string]int{"Evil Grog": 0, "Grog": 1, "Trog": -1}
	if next(n, w, "Grog", "", 2) != "Trog" || next(n, w, "Trog", "Hvad siger Evil Grog?", 3) != "Evil Grog" || next(n, w, "Grog", "Evil Grog!", 9) != "Trog" {
		t.Fatal("wrong turn")
	}
}

func TestCarry(t *testing.T) {
	a, b := app(t), app(t)
	for _, x := range []*App{a, b} {
		school(&x.s, &danish)
		school(&x.s, &english)
	}
	a.s.Scripts = append(a.s.Scripts, Script{ID: a.s.id(), Lang: "en", Text: "GROG (sad): Cup?", Who: []string{"Grog"}, Good: true})
	a.s.Memories = append(a.s.Memories, Memory{ID: a.s.id(), Lang: "en", What: "The cup broke", Who: []string{"Grog"}})
	a.act(nil, "figur", request{Lang: "en", Text: "name: Bob\nwho: new"})
	a.act(nil, "figur", request{Lang: "en", File: "grog.txt", Text: "name: Grog\nwho: changed"})
	b.act(nil, "figur", request{Lang: "en", File: "trog.txt", Text: "name: Trog\nwho: mine"})
	a.act(nil, "bibel", request{Lang: "da", Text: "A = B"})
	c := a.pack()
	c.Figures["en"] = append(c.Figures["en"], "name: ../../evil", "nobody")
	v, e := b.unpack(c, &english)
	if e != nil || v.(map[string]any)["ok"] != "Brought in: 1 scenes, 1 memories and 3 characters." {
		t.Fatal(v, e)
	}
	got := map[string]string{}
	for _, f := range figures(b.dir, "en") {
		got[f.Name] = f.Text
	}
	if !strings.Contains(got["Grog"], "changed") || !strings.Contains(got["Trog"], "mine") || got["Bob"] == "" || bible(b.dir, "da") != "A = B" {
		t.Fatal(got)
	}
	if v, _ = b.unpack(c, &english); v.(map[string]any)["ok"] != "Brought in: 0 scenes, 0 memories and 0 characters." {
		t.Fatal("twice must change nothing", v)
	}
	if _, e = b.unpack(Copy{}, &english); e == nil {
		t.Fatal("anything goes")
	}
}

func TestOneCatchphraseEach(t *testing.T) {
	a := app(t)
	figs, names := a.cast("en", []string{"Grog", "Brian"})
	own := signatures(figs)
	if !parrots("Where panther", own["Grog"]) || !parrots("Oh. Grog not touch! No.", own["Grog"]) || parrots("Grog lost the cup.", own["Grog"]) || parrots("Where panther?", own["Brian"]) {
		t.Fatal(own)
	}
	got, n := readScene(&english, `{"lines":[{"who":"Grog","says":"Where panther?"},{"who":"Brian","says":"There is no panther."},{"who":"Grog","says":"Cup so small."},{"who":"Grog","says":"Grog sit now."}]}`, names, nil, own)
	if n != 3 || strings.Contains(got, "small") {
		t.Fatal(got)
	}
}

func TestNewcomerComesOnce(t *testing.T) {
	a := app(t)
	os.Remove(filepath.Join(a.dir, "da", "figurer", "al-norm.txt"))
	s := State{Scripts: []Script{{School: true, Text: "old"}}}
	for i := 0; i < 2; i++ {
		if e := newcomers(a.dir, &s); e != nil || len(s.Scripts) != 3 || len(figures(a.dir, "da")) != 8 {
			t.Fatal(e, len(s.Scripts), len(figures(a.dir, "da")))
		}
	}
	os.Remove(filepath.Join(a.dir, "da", "figurer", "al-norm.txt"))
	if newcomers(a.dir, &s); len(figures(a.dir, "da")) != 7 {
		t.Fatal("he was fired")
	}
}
