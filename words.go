package main

import (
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

var danish = Words{
	code: "da", name: "navn", who: "hvem", title: "titel", sound: "lyd", mark: "Skæv tanke:",
	moods: []string{"rolig", "sur", "glad", "forvirret", "hvisker", "hån", "håb", "ked", "stolt", "træt", "bange", "råber"},
	rules: `Du skriver korte, sjove scener på dansk til en fjollet radiostation.

SÅDAN BLIVER DET SJOVT
- Ingen ved, at de er sjove. De mener det alvorligt.
- Korte replikker. Helst under ti ord.
- Hver person har én ting, han ikke kan. Lad den ødelægge det for ham.
- Byg på det, der lige blev sagt. Skift ikke emne.
- En pause lige efter noget dumt er sjovere end en forklaring. Forklar aldrig en joke.
- Højst to lyde i hele scenen, og kun almindelige ting, man kan høre.
- Slut med en kort replik, der vender det hele: lidt rørende eller helt gal.
- Skriv almindeligt, rigtigt dansk. Find ikke på ord.

`,
	only:     "Regler: Kun de personer, der står herunder, må tale. Brug deres navne præcis, som de er skrevet. Ingen rigtige, levende mennesker. Skriv dansk.\n\nPERSONER\n",
	before:   "DET ER SKET FØR. Brug højst én eller to af dem, og kun hvis det passer. Den, der ikke var der, ved det ikke:\n",
	there:    "var der",
	open:     "stadig ikke løst",
	done:     "overstået",
	examples: "SCENER, DER VAR GODE. Lær rytmen og tonen af dem. Brug ikke deres emner, ting eller replikker igen:\n",
	world:    "VERDEN. Disse firmaer findes her, og alle synes, de er helt normale. Brug kun dem, der passer til idéen. Peg aldrig på, at de er sjove:\n",
	format: `FORM
Skriv KUN manuskriptet, ingen forklaring og ingen overskrift. Hver linje er én af disse:
NAVN (følelse): replik
[pause 2]
[lyd: noget tungt vælter]

Følelsen er ét af disse ord: %s.
Slut en replik med en bindestreg -, når den næste afbryder.

Sådan ser det ud (det er kun formen, brug ikke indholdet):
KOKKEN (stolt): Suppen er færdig. Den har stået siden-
TJENEREN (forvirret): Siden hvornår?
[pause 2]
KOKKEN (hvisker): ... Tirsdag.
[lyd: en ske falder på gulvet]
`,
	write:  "Skriv en scene på cirka %d linjer. Idéen er:\n%s",
	engine: "\n\nDen skæve tanke er motoren i scenen. Figuren tror på den i ramme alvor. Hver gang nogen siger imod, finder han et nyt bevis, som gør det endnu mere forkert. Han får aldrig at vide, at det er sjovt. Til sidst virker det på en eller anden måde.",
	change: "Her er en scene:\n\n%s\n\nSkriv hele scenen igen med denne rettelse, og lad resten være, som det er:\n%s",
	memory: `Du fører logbog over en radiostation. Læs scenen, og find højst 3 ting, der er værd at huske næste gang, for eksempel noget, der blev lovet, ødelagt, bestilt eller aldrig løst. Skriv kun, hvad der faktisk sker i scenen, på dansk. Svar KUN med JSON på denne form:
{"memories":[{"what":"Grog bestilte hundrede pizzaer","who":["Grog"],"open":true}]}
"open" er true, hvis det ikke er løst endnu. "who" må kun være disse navne: `,
	crooked: `Du finder skæve tanker til figurer i en radiokomedie. En skæv tanke er IKKE en vittighed. Den er lavet sådan:
1. Tag én ting, der er SAND og helt almindelig.
2. Drag en slutning, der lyder logisk, men er helt forkert.
3. Figuren tror på den og begynder at leve efter den.

Gode skæve tanker:
- Trog: Der er protein i hvede. Mel er hvede. Altså er en bolle styrketræning, og bageren er et fitnesscenter.
- Grog: Sneklumper ligner killinger. Killinger er skrøbelige. Altså må ingen skovle fortovet.
- Nørden: Pladen bliver mere værd, når ingen har rørt den. Altså må ingen høre den, heller ikke ham selv.
- Brian: Et stoppet ur viser rigtigt to gange i døgnet. Altså har han købt tolv, så det passer hver time.

Brug kun disse figurer:
`,
	end: `
Skriv 6 nye på rigtigt dansk, hver på højst 35 ord. De skal være konkrete og handle om idéen. Gentag ikke eksemplerne. Svar KUN med JSON:
{"thoughts":["Navn: Sand ting. Altså forkert slutning, og hvad han gør ved det."]}`,
	idea:  "Idéen er: ",
	empty: "Find selv på noget. Noget helt almindeligt går galt.",
}

var english = Words{
	code: "en", name: "name", who: "who", title: "title", sound: "sound", mark: "Crooked thought:",
	moods: []string{"calm", "angry", "happy", "confused", "whispers", "scorn", "hope", "sad", "proud", "tired", "scared", "shouts"},
	rules: `You write short, funny scenes in English for a silly radio station.

WHAT MAKES IT FUNNY
- Nobody knows they are funny. They mean every word.
- Short lines. Under ten words if you can.
- Everyone has one thing they cannot do. Let it ruin things for them.
- Build on what was just said. Do not change the subject.
- A pause right after something stupid is funnier than an explanation. Never explain a joke.
- Two sounds at most in the whole scene, and only ordinary things you can hear.
- End on one short line that turns everything around: a little touching, or completely mad.

`,
	only:     "Rules: Only the characters below may speak. Use their names exactly as written. No real, living people. Write in English.\n\nCHARACTERS\n",
	before:   "THIS HAS HAPPENED. Use one or two at most, and only if it fits. Anyone who was not there does not know:\n",
	there:    "present",
	open:     "still not settled",
	done:     "over",
	examples: "SCENES THAT WORKED. Learn the rhythm and tone. Do not reuse their subjects, things or lines:\n",
	world:    "THE WORLD. These companies exist here, and everyone finds them perfectly normal. Only use one if it fits the idea. Never point out that they are funny:\n",
	format: `FORM
Write ONLY the script, no explanation and no heading. Each line is one of these:
NAME (feeling): line
[pause 2]
[sound: something heavy falls over]

The feeling is one of these words: %s.
End a line with a hyphen - when the next one interrupts.

It looks like this (only the form, do not use the content):
THE COOK (proud): The soup is ready. It has been standing since-
THE WAITER (confused): Since when?
[pause 2]
THE COOK (whispers): ... Tuesday.
[sound: a spoon drops on the floor]
`,
	write:  "Write a scene of about %d lines. The idea is:\n%s",
	engine: "\n\nThe crooked thought is the engine of the scene. The character believes it in deadly earnest. Every time someone objects, he finds new proof that makes it even more wrong. Nobody ever tells him it is funny. In the end it somehow works.",
	change: "Here is a scene:\n\n%s\n\nWrite the whole scene again with this change, and leave the rest as it is:\n%s",
	memory: `You keep the log of a radio station. Read the scene and find at most 3 things worth remembering next time, such as something promised, broken, ordered or never settled. Only write what really happens in the scene, in English. Answer ONLY with JSON in this form:
{"memories":[{"what":"Grog ordered a hundred pizzas","who":["Grog"],"open":true}]}
"open" is true if it is not settled yet. "who" may only be these names: `,
	crooked: `You find crooked thoughts for characters in a radio comedy. A crooked thought is NOT a joke. It is made like this:
1. Take one thing that is TRUE and perfectly ordinary.
2. Draw a conclusion that sounds logical but is completely wrong.
3. The character believes it and starts living by it.

Good crooked thoughts:
- Trog: Wheat has protein. Flour is wheat. So a bun is weight training, and the bakery is a gym.
- Grog: Lumps of snow look like kittens. Kittens are fragile. So nobody may shovel the pavement.
- Keith: A record is worth more if nobody has touched it. So nobody may hear it, not even him.
- Brian: A stopped clock is right twice a day. So he bought twelve, to be right every hour.

Use only these characters:
`,
	end: `
Write 6 new ones, 35 words each at most. Make them concrete and about the idea. Do not repeat the examples. Answer ONLY with JSON:
{"thoughts":["Name: True thing. So wrong conclusion, and what he does about it."]}`,
	idea:  "The idea is: ",
	empty: "Think of something yourself. Something perfectly ordinary goes wrong.",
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

// companies picks the ones that are talked about. Only when there are none does
// it draw two at random: a small brain wants to use everything it is handed.
func companies(all []Firm, talk string, limit int) []Firm {
	var out, rest []Firm
	for _, f := range all {
		if mentions(talk, f.real) || mentions(talk, f.name) {
			out = append(out, f)
		} else if f.slogan != "" {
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
