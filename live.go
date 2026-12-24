package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"unicode"
)

// The living scene. The brain is asked once per turn and is only told what that
// one character knows, so a secret cannot slip out by way of somebody else.
// Ordinary code, not the brain, watches for repetition and for secrets.

// Note is what one character carries around in this scene.
type Note struct {
	Name  string `json:"name"`
	Today string `json:"today"`
	Wants string `json:"wants"`
	Hides string `json:"hides"`
}

type Plan struct {
	Place  string   `json:"place"`
	Cast   []Note   `json:"cast"`
	Events []string `json:"events"`
}

func (p Plan) public() string { return p.Place + " " + strings.Join(p.Events, " ") }

func (p Plan) all() string {
	s := p.public()
	for _, n := range p.Cast {
		s += " " + n.Today + " " + n.Wants + " " + n.Hides
	}
	return s
}

func object(keys []string, props map[string]any) map[string]any {
	return map[string]any{"type": "object", "properties": props, "required": keys}
}

func text() map[string]any { return map[string]any{"type": "string"} }

func short(s string, limit int) string {
	r := []rune(strings.Join(strings.Fields(s), " "))
	return strings.TrimSpace(string(r[:min(len(r), limit)]))
}

func (a *App) few(lang string, who []string) ([]Figure, []string, error) {
	figs, names := a.cast(lang, who)
	if len(figs) < 2 {
		return nil, nil, errors.New("Der skal være mindst to, ellers er det en dagbog.")
	}
	if len(figs) > 4 {
		return nil, nil, errors.New("Højst fire ad gangen. Hver af dem skal nå at tænke.")
	}
	return figs, names, nil
}

// prepare lets the brain suggest what each of them carries around. The user can change it all.
func (a *App) prepare(r *http.Request, q request, w *Words) (any, error) {
	figs, names, e := a.few(w.code, q.Who)
	if e != nil {
		return nil, e
	}
	if len(q.Idea) > 4000 {
		return nil, errors.New("Det er for langt.")
	}
	if strings.TrimSpace(q.Idea) == "" {
		q.Idea = w.empty
	}
	b, model, e := a.brain(q.Model)
	if e != nil {
		return nil, e
	}
	s := w.live["director"]
	for _, f := range figs {
		s += "\n" + strings.TrimSpace(f.Text) + "\n"
	}
	s += w.firms(talkedAbout(readBible(bible(a.dir, w.code)), q.Idea))
	if q.Memory {
		a.mu.Lock()
		mem := recall(a.s.Memories, w.code, names, 4)
		a.mu.Unlock()
		if len(mem) > 0 {
			s += "\n" + w.before + w.memories(mem)
		}
	}
	form := object([]string{"place", "cast", "events"}, map[string]any{
		"place": text(),
		"cast": map[string]any{"type": "array", "items": object([]string{"name", "today", "wants", "hides"},
			map[string]any{"name": map[string]any{"type": "string", "enum": names}, "today": text(), "wants": text(), "hides": text()})},
		"events": map[string]any{"type": "array", "items": text()},
	})
	raw, e := b.ask(r.Context(), model, s+w.live["directorEnd"], w.idea+q.Idea, 0.9, form, 1200, nil)
	if e != nil {
		return nil, e
	}
	p, ok := readPlan(raw, names)
	if !ok {
		return nil, errors.New("Hjernen fandt på noget, der ikke kunne læses. Prøv igen.")
	}
	return map[string]any{"plan": p}, nil
}

func (w *Words) firms(fs []Firm) string {
	if len(fs) == 0 {
		return ""
	}
	s := "\n" + w.world
	for _, f := range fs[:min(len(fs), 4)] {
		s += "- " + f.String() + "\n"
	}
	return s
}

func (w *Words) memories(ms []Memory) string {
	s := ""
	for _, m := range ms {
		state := w.done
		if m.Open {
			state = w.open
		}
		s += fmt.Sprintf("- %s (%s: %s; %s)\n", m.What, w.there, strings.Join(m.Who, ", "), state)
	}
	return s
}

func inner(raw string, v any) bool {
	raw = reThink.ReplaceAllString(raw, "")
	i, j := strings.Index(raw, "{"), strings.LastIndex(raw, "}")
	return i >= 0 && j > i && json.Unmarshal([]byte(raw[i:j+1]), v) == nil
}

func readPlan(raw string, names []string) (Plan, bool) {
	var v Plan
	if !inner(raw, &v) {
		return v, false
	}
	return tidyPlan(v, names)
}

// tidyPlan gives everyone in the scene one note, in order, and nobody else.
func tidyPlan(v Plan, names []string) (Plan, bool) {
	p := Plan{Place: short(v.Place, 400), Cast: []Note{}, Events: []string{}}
	any := false
	for _, n := range names {
		note := Note{Name: n}
		for _, x := range v.Cast {
			if strings.EqualFold(strings.TrimSpace(x.Name), n) {
				note = Note{n, short(x.Today, 400), short(x.Wants, 400), short(x.Hides, 400)}
				any = any || note.Today+note.Wants+note.Hides != ""
				break
			}
		}
		p.Cast = append(p.Cast, note)
	}
	for _, x := range v.Events {
		if x = short(strings.Trim(strings.TrimSpace(x), "[]"), 300); x != "" && len(p.Events) < 3 {
			p.Events = append(p.Events, x)
		}
	}
	return p, any
}

type Turn struct {
	Thought string `json:"thought"`
	Feeling string `json:"feeling"`
	Does    string `json:"does"`
	Says    string `json:"says"`
}

func speech(s string) bool {
	return strings.ContainsFunc(s, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) })
}

var reSelf = regexp.MustCompile(`(?i)^(?:i|jeg|he|she|han|hun)\s+`)

// readTurn makes one answer safe to put in a script: one line, no brackets, a known mood.
func readTurn(raw string, w *Words, name string, firms []Firm) (Turn, bool) {
	var v Turn
	if !inner(raw, &v) {
		return v, false
	}
	plain := func(s string, limit int) string {
		s = short(strings.NewReplacer("[", " ", "]", " ", "*", "").Replace(s), limit)
		return intoWorld(strings.TrimSpace(strings.Trim(s, `"“”`)), firms)
	}
	t := Turn{Thought: plain(v.Thought, 300), Does: plain(v.Does, 160), Says: plain(v.Says, 300), Feeling: w.moods[0]}
	if m := reLine.FindStringSubmatch(t.Says); m != nil && strings.EqualFold(m[1], name) {
		t.Says = strings.Trim(m[3], `"“”`)
	}
	for _, x := range w.moods {
		if strings.Contains(strings.ToLower(v.Feeling), x) {
			t.Feeling = x
			break
		}
	}
	if r := []rune(t.Does); len(r) > len([]rune(name)) && strings.EqualFold(string(r[:len([]rune(name))]), name) && r[len([]rune(name))] == ' ' {
		t.Does = strings.TrimSpace(string(r[len([]rune(name)):]))
	}
	t.Does = strings.TrimRight(reSelf.ReplaceAllString(t.Does, ""), ". ")
	if r := []rune(t.Does); len(r) > 1 && unicode.IsUpper(r[0]) && unicode.IsLower(r[1]) {
		t.Does = strings.ToLower(string(r[0])) + string(r[1:])
	}
	if !speech(t.Does) {
		t.Does = ""
	}
	if !speech(t.Says) {
		t.Says = ""
	}
	return t, true
}

func pairs(s string) (map[string]int, int) {
	var r []rune
	for _, c := range strings.ToLower(s) {
		if unicode.IsLetter(c) || unicode.IsDigit(c) {
			r = append(r, c)
		}
	}
	m := map[string]int{}
	for i := 0; i+1 < len(r); i++ {
		m[string(r[i:i+2])]++
	}
	return m, max(len(r)-1, 0)
}

// stale tells whether something much like it has been said. Short words such as "No." may come again, but not at once.
func stale(s string, old []string) bool {
	for _, o := range old[max(0, len(old)-2):] {
		if s != "" && strings.EqualFold(s, o) {
			return true
		}
	}
	a, n := pairs(s)
	if n < 7 {
		return false
	}
	for _, o := range old {
		b, m := pairs(o)
		common := 0
		for k, x := range a {
			common += min(x, b[k])
		}
		limit := 13
		if n+m < 40 { // "There is no panther" is an answer to "Where panther?", not the same
			limit = 16
		}
		if 40*common > limit*(n+m) {
			return true
		}
	}
	return false
}

// stems are the beginnings of the longer words, so "phoned" and "phone" are the same.
func stems(s string) map[string]bool {
	m := map[string]bool{}
	for _, x := range strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
		if r := []rune(x); len(r) >= 5 {
			m[string(r[:5])] = true
		}
	}
	return m
}

// leaks tells whether a line gives away what the character hides: two of the
// secret's own words that nobody has said yet.
func leaks(says, hides, known string) bool {
	secret, open, said := stems(hides), stems(known), stems(says)
	left, hit := 0, 0
	for k := range secret {
		if !open[k] {
			left++
			if said[k] {
				hit++
			}
		}
	}
	return hit > 0 && hit >= min(2, left)
}

// next picks who speaks: the one just called by name, or the one who has waited the longest.
func next(names []string, waited map[string]int, last, says string, turn int) string {
	long := ""
	for _, n := range names {
		if n != last && (long == "" || waited[n] < waited[long]) {
			long = n
		}
	}
	if turn-waited[long] > 2*len(names) {
		return long
	}
	called := ""
	for _, n := range names {
		if n != last && len(n) > len(called) && mentions(says, n) {
			called = n
		}
	}
	if called != "" {
		return called
	}
	return long
}

var reWho = regexp.MustCompile(`(?im)^\s*(?:hvem|who)\s*:\s*(.+?)\s*$`)

func (w *Words) self(f Figure, n Note, figs []Figure, p Plan, mem []Memory, firms []Firm) string {
	l := w.live
	s := fmt.Sprintf(l["you"], f.Name) + strings.TrimSpace(f.Text) + "\n\n"
	for _, x := range [][2]string{{l["today"], n.Today}, {l["wants"], n.Wants}, {l["hides"], n.Hides}, {l["place"], p.Place}} {
		if x[1] != "" {
			s += x[0] + x[1] + "\n"
		}
	}
	s += "\n" + l["others"]
	for _, o := range figs {
		if o.Name != f.Name {
			s += "- " + o.Name
			if m := reWho.FindStringSubmatch(o.Text); m != nil {
				s += ": " + m[1]
			}
			s += "\n"
		}
	}
	if len(mem) > 0 {
		s += "\n" + l["remember"] + w.memories(mem)
	}
	return s + w.firms(firms) + "\n" + fmt.Sprintf(l["turn"], strings.Join(w.moods, ", "))
}

func (a *App) live(rw http.ResponseWriter, r *http.Request, q request) {
	w := pick(q.Lang)
	l := w.live
	rw.Header().Set("Content-Type", "application/x-ndjson")
	send := func(v any) {
		json.NewEncoder(rw).Encode(v)
		if f, ok := rw.(http.Flusher); ok {
			f.Flush()
		}
	}
	fail := func(e error) { send(map[string]string{"error": w.say(e.Error())}) }
	figs, names, e := a.few(w.code, q.Who)
	if e != nil {
		fail(e)
		return
	}
	if len(q.Idea) > 4000 || len(q.Plan.all()) > 12000 {
		fail(errors.New("Det er for langt."))
		return
	}
	b, model, e := a.brain(q.Model)
	if e != nil {
		fail(e)
		return
	}
	turns := q.Lines
	if turns < 4 || turns > 40 {
		turns = 14
	}
	plan, _ := tidyPlan(q.Plan, names)
	if plan.Place == "" {
		plan.Place = short(q.Idea, 400)
	}
	firms := readBible(bible(a.dir, w.code))
	mem := map[string][]Memory{}
	a.mu.Lock()
	a.s.Model = model
	if q.Memory {
		used := map[int]bool{}
		for _, n := range names {
			mem[n] = recall(a.s.Memories, w.code, []string{n}, 3)
			for _, m := range mem[n] {
				used[m.ID] = true
			}
		}
		for i := range a.s.Memories {
			if used[a.s.Memories[i].ID] {
				a.s.Memories[i].Used++
			}
		}
	}
	a.save()
	a.mu.Unlock()
	system := map[string]string{}
	notes := map[string]Note{}
	for i, f := range figs {
		notes[f.Name] = plan.Cast[i]
		talk := plan.public() + " " + plan.Cast[i].Today + " " + plan.Cast[i].Wants + " " + plan.Cast[i].Hides
		for _, m := range mem[f.Name] {
			talk += " " + m.What
		}
		system[f.Name] = w.self(f, plan.Cast[i], figs, plan, mem[f.Name], talkedAbout(firms, talk))
	}
	at := map[int]string{}
	for i, x := range plan.Events {
		at[(i+1)*turns/(len(plan.Events)+1)] = intoWorld(x, firms)
	}
	form := object([]string{"thought", "feeling", "does", "says"}, map[string]any{
		"thought": text(), "feeling": map[string]any{"type": "string", "enum": w.moods}, "does": text(), "says": text()})

	var script, seen, said, did []string
	put := func(line string, more map[string]string) {
		script = append(script, line)
		v := map[string]string{"piece": line + "\n"}
		for k, x := range more {
			v[k] = x
		}
		send(v)
	}
	own, used := signatures(figs), map[string]bool{}
	waited := map[string]int{}
	for i, n := range names {
		waited[n] = i - len(names)
	}
	last, words, quiet := "", "", false
	for i := 0; i < turns; i++ {
		if x := at[i]; x != "" {
			put("["+l["happens"]+": "+x+"]", nil)
			seen = append(seen, "["+x+"]")
		}
		n := next(names, waited, last, words, i)
		var t Turn
		good := false
		for try := 0; try < 3 && !good; try++ {
			u := l["start"]
			if len(seen) > 0 {
				u = l["far"] + strings.Join(seen[max(0, len(seen)-24):], "\n")
			}
			u += "\n\n" + l["react"]
			if quiet || len(said) == 0 {
				u += l["aloud"]
			}
			if i == turns-1 {
				u += l["last"]
			}
			if old := append(slices.Clone(said[max(0, len(said)-4):]), did[max(0, len(did)-2):]...); try > 0 && len(old) > 0 {
				u += "\n" + l["avoid"] + strings.Join(old, " / ")
			}
			raw, e := b.ask(r.Context(), model, system[n], u, []float64{0.8, 0.95, 1.1}[try], form, 300, nil)
			if e != nil {
				fail(e)
				return
			}
			v, ok := readTurn(raw, w, n, firms)
			if !ok {
				continue
			}
			t = v
			known := plan.Place + " " + strings.Join(seen, " ") + " " + strings.Join(names, " ")
			good = !(t.Says == "" && quiet) && !stale(t.Says, said) && !leaks(t.Says, notes[n].Hides, known) && !(used[n] && parrots(t.Says, own[n]))
		}
		if !good {
			t.Says = "" // better silent than the same again, or the secret
		}
		used[n] = used[n] || t.Says != "" && parrots(t.Says, own[n])
		if stale(t.Does, did) {
			t.Does = ""
		}
		more := map[string]string{"name": n, "thought": t.Thought}
		if t.Does != "" {
			line := "[" + l["does"] + ": " + n + " " + t.Does + "]"
			seen, did = append(seen, "["+n+" "+t.Does+"]"), append(did, t.Does)
			put(line, more)
			more = nil
		}
		if t.Says != "" {
			line := fmt.Sprintf("%s (%s): %s", strings.ToUpper(n), t.Feeling, t.Says)
			seen, said = append(seen, line), append(said, t.Says)
			put(line, more)
		} else {
			seen = append(seen, "["+fmt.Sprintf(l["silent"], n)+"]")
			if t.Does == "" {
				put("[pause 2]", more)
			}
		}
		quiet, last, words, waited[n] = t.Says == "", n, t.Says, i
	}
	send(map[string]string{"text": strings.Join(script, "\n")})
}
