package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Everything in one file, to take along to another computer.
type Copy struct {
	Eggyplot int                 `json:"eggyplot"` // the version of this form
	Scripts  []Script            `json:"scripts"`
	Memories []Memory            `json:"memories"`
	Figures  map[string][]string `json:"figures"` // by language
	Bibles   map[string]string   `json:"bibles"`
}

func (a *App) pack() Copy {
	c := Copy{Eggyplot: 1, Scripts: []Script{}, Memories: []Memory{}, Figures: map[string][]string{}, Bibles: map[string]string{}}
	for _, l := range []string{"da", "en"} {
		c.Figures[l] = []string{}
		for _, f := range figures(a.dir, l) {
			c.Figures[l] = append(c.Figures[l], f.Text)
		}
		c.Bibles[l] = bible(a.dir, l)
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	c.Scripts = append(c.Scripts, a.s.Scripts...)
	c.Memories = append(c.Memories, a.s.Memories...)
	return c
}

func shipped(name string) string {
	b, _ := defaults.ReadFile(name)
	return strings.ReplaceAll(string(b), "\r\n", "\n")
}

// unpack adds what is not here already. It deletes nothing. A character or a
// bible is only replaced if the one here is still as it came with the program.
func (a *App) unpack(c Copy, w *Words) (any, error) {
	if c.Eggyplot != 1 {
		return nil, errors.New("Det er ikke en kopi fra Eggyplot.")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	scenes, memories, cast := 0, 0, 0
	for _, l := range []string{"da", "en"} {
		dir := filepath.Join(a.dir, l, "figurer")
		for _, t := range c.Figures[l] {
			n, e := figureName(t)
			if e != nil || len(t) > 20000 {
				continue
			}
			file := fileName(n)
			for _, f := range figures(a.dir, l) {
				if strings.EqualFold(f.Name, n) {
					file = ""
					if f.Text != t && f.Text == shipped(l+"/figurer/"+f.File) {
						file = f.File
					}
				}
			}
			if file == "" {
				continue
			}
			if _, e := os.Stat(filepath.Join(dir, file)); e == nil && shipped(l+"/figurer/"+file) == "" {
				continue // another name that ends up as the same file
			}
			if e := writeFile(filepath.Join(dir, file), []byte(t)); e != nil {
				return nil, e
			}
			cast++
		}
		if b, now := c.Bibles[l], bible(a.dir, l); strings.TrimSpace(b) != "" && len(b) <= 200000 && b != now && (now == shipped(l+"/bibel.txt") || strings.TrimSpace(now) == "") {
			if e := writeFile(biblePath(a.dir, l), []byte(b)); e != nil {
				return nil, e
			}
		}
	}
	have := map[string]bool{}
	for _, s := range a.s.Scripts {
		have[pick(s.Lang).code+s.Text] = true
	}
	for _, s := range c.Scripts {
		s.Lang = pick(s.Lang).code
		if k := s.Lang + s.Text; strings.TrimSpace(s.Text) != "" && len(s.Text) <= 100000 && !have[k] {
			have[k] = true
			if s.ID = a.s.id(); s.At.IsZero() {
				s.At = time.Now()
			}
			a.s.Scripts = append(a.s.Scripts, s)
			scenes++
		}
	}
	have = map[string]bool{}
	for _, m := range a.s.Memories {
		have[pick(m.Lang).code+m.What] = true
	}
	for _, m := range c.Memories {
		m.Lang = pick(m.Lang).code
		if k := m.Lang + m.What; strings.TrimSpace(m.What) != "" && len([]rune(m.What)) <= 300 && len(m.Who) > 0 && !have[k] {
			have[k] = true
			if m.ID = a.s.id(); m.At.IsZero() {
				m.At = time.Now()
			}
			a.s.Memories = append(a.s.Memories, m)
			memories++
		}
	}
	return map[string]any{"ok": fmt.Sprintf(w.t("Hentet ind: %d scener, %d minder og %d figurer.", "Brought in: %d scenes, %d memories and %d characters."), scenes, memories, cast)}, a.save()
}
