package main

import (
	"encoding/json"
	"regexp"
)

// The program speaks Danish inside. What the user reads in English is put in
// here, at the door, so no message can be forgotten in one place only: a test
// goes through the code and looks for messages missing from en/beskeder.json.
var inEnglish, inEnglishWithName = loadMessages()

type named struct {
	da *regexp.Regexp
	en string
}

func loadMessages() (map[string]string, []named) {
	var v struct {
		Messages map[string]string
		WithName [][2]string
	}
	b, e := defaults.ReadFile("en/beskeder.json")
	if e == nil {
		e = json.Unmarshal(b, &v)
	}
	if e != nil {
		panic("en/beskeder.json: " + e.Error())
	}
	var n []named
	for _, x := range v.WithName {
		n = append(n, named{regexp.MustCompile(x[0]), x[1]})
	}
	return v.Messages, n
}

func (w *Words) say(s string) string {
	if w.code != "en" {
		return s
	}
	if e := inEnglish[s]; e != "" {
		return e
	}
	for _, x := range inEnglishWithName {
		if x.da.MatchString(s) {
			return x.da.ReplaceAllString(s, x.en)
		}
	}
	return s
}
