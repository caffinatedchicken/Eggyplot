package main

import "regexp"

// The program speaks Danish inside. What the user reads in English is put in
// here, at the door, so no message can be forgotten in one place only: a test
// goes through the code and looks for messages that are missing below.
var inEnglish = map[string]string{
	"Det kunne ikke gemmes på disken.":                                          "It could not be saved to disk.",
	"Hjernen er tændt, men der er ingen model i den.":                           "The brain is on, but there is no model in it.",
	"Vælg mindst én, der skal være med.":                                        "Pick at least one to be in it.",
	"Højst fem ad gangen. Ellers snakker de alle sammen, og ingen siger noget.": "Five at most. Otherwise they all talk and nobody says anything.",
	"Det er for langt.":                                            "That is too long.",
	"Vælg mindst én, der skal tænke skævt.":                        "Pick at least one to do the crooked thinking.",
	"Hjernen tænkte så skævt, at det ikke kunne læses. Prøv igen.": "The brain thought so crookedly that it could not be read. Try again.",
	"Den er for lang.":                                             "It is too long.",
	"Navnet ligner en, der er der i forvejen. Vælg et andet.":      "That name is too close to one that is already there. Pick another.",
	"Den var allerede væk.":                                        "It was already gone.",
	"Der er ikke noget at gemme.":                                  "There is nothing to save.",
	"Gemt.":                                                        "Saved.",
	"Lagt i samlingen.":                                            "Added to the collection.",
	"Den lærer de af næste gang.":                                  "They will learn from that one.",
	"Skriv kort, hvad der skete.":                                  "Write briefly what happened.",
	"Nogen skal have været der.":                                   "Somebody must have been there.",
	"Det glemmer de ikke.":                                         "They won't forget that.",
	"Væk.":                                                         "Gone.",
	"Det kender jeg ikke.":                                         "I don't know that one.",
	"Forkert format.":                                              "Wrong format.",
	"Der er ingen hjerne tændt. Start Ollama eller LM Studio, og prøv igen.":                 "No brain is on. Start Ollama or LM Studio and try again.",
	"Adressen skal ligne http://127.0.0.1:11434":                                             "The address should look like http://127.0.0.1:11434",
	"Hjernen gik i stå midt i det hele.":                                                     "The brain stopped halfway through.",
	"Hjernen sagde ingenting. Den har måske tænkt sig ihjel. Prøv igen eller vælg en anden.": "The brain said nothing. It may have thought itself to death. Try again or pick another.",
	`Der mangler en linje, hvor der står "navn: ..."`:                                        `There is no line that says "name: ..."`,
	"Navnet må højst være 40 tegn og ikke have tegn som : ( ) [ ]":                           "The name can be 40 characters at most, without signs such as : ( ) [ ]",
	"Uden navn": "Untitled",
}

var inEnglishWithName = []struct {
	da *regexp.Regexp
	en string
}{
	{regexp.MustCompile(`^Der er allerede en, der hedder (.*)\.$`), "There is already someone called $1."},
	{regexp.MustCompile(`^(.*) er på holdet\.$`), "$1 is on the team."},
	{regexp.MustCompile(`^(.*) har pakket sin taske\.$`), "$1 has packed a bag."},
	{regexp.MustCompile(`(?s)^Hjernen svarede med fejl (.*)$`), "The brain answered with error $1"},
	{regexp.MustCompile(`(?s)^Hjernen siger: (.*)$`), "The brain says: $1"},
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
