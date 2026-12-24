"""Three ways to run the same living scene.
A  as in 0.5: the last 24 lines are fed back, actions are free text
B  the last 6 lines only
C  the last 6 lines, and a world kept by code: each turn the character can only choose
   among the actions that are possible right now, and code carries them out"""
import json, os, sys, time
sys.path.insert(0, ".")
import eggyplot as e
lang, way, seeds = sys.argv[1], sys.argv[2], range(int(sys.argv[3])); model = os.environ["MODEL"]
w = e.pick(lang); k = w["live"]; T = lambda da, en: en if lang == "en" else da
brain = {"address": "http://127.0.0.1:11434", "ollama": True}
names = ["Brian", "Grog", "Trog"]
figs = [f for f in ({"name": e.figure_name(p.read_text("utf-8")), "text": p.read_text("utf-8")} for p in sorted((e.HERE/lang/"figurer").glob("*.txt"))) if f["name"] in names]
place = T("Studiet. Der står en sofa, et bord og Grogs proteinbøtte. Brians kop står på bordet. Brians nøgler er væk, og de skal låse op til senderen om lidt.",
          "The studio. There is a sofa, a table and Grog's protein tub. Brian's cup is on the table. Brian's keys are gone, and they must unlock the transmitter soon.")
notes = {"Brian": {"today": T("Rolig udenpå. Han har ledt siden klokken otte.", "Calm on the outside. He has been searching since eight."), "wants": T("Finde sine nøgler.", "Find his keys."), "hides": T("Han tror, Grog har stjålet dem.", "He thinks Grog stole them.")},
 "Grog": {"today": T("Nervøs.", "Nervous."), "wants": T("At ingen bliver sur på ham.", "That nobody gets angry with him."), "hides": T("Han tror, han kom til at smide dem i sin proteinbøtte.", "He thinks he dropped them in his protein tub by accident.")},
 "Trog": {"today": T("I godt humør.", "In a good mood."), "wants": T("Bevise, at han er den kloge.", "Prove that he is the clever one."), "hides": T("Han aner ikke, hvilke nøgler de taler om.", "He has no idea which keys they are talking about.")}}
CUP, KEYS, SHAKER, TABLE = T("koppen","the cup"), T("nøglerne","the keys"), T("shakeren","the shaker"), T("bordet","the table")
NOTHING, SOFA, TUB = T("ingenting","nothing"), T("ser under sofaen","looks under the sofa"), T("ser i proteinbøtten","looks in the protein tub")
class World:
    def __init__(s): s.at = {CUP: TABLE, KEYS: None, SHAKER: "Grog"}; s.broken = set(); s.looked = set()
    def options(s, n):
        o = {NOTHING: None}
        for x in (SOFA, TUB):
            if x not in s.looked: o[x] = ("look", x)
        for t, p in s.at.items():
            if p is None or t in s.broken: continue
            if p == TABLE: o[T("tager ","takes ") + t] = ("move", t, n)
            elif p == n:
                o[T("stiller ","puts ") + t + T(" på bordet"," on the table")] = ("move", t, TABLE)
                for m in names:
                    if m != n: o[T("giver ","gives ") + t + T(" til "," to ") + m] = ("move", t, m)
                if t == CUP: o[T("taber koppen, så den går i stykker","drops the cup and breaks it")] = ("break", t)
            elif t != SHAKER: o[T("tager ","takes ") + t + T(" fra "," from ") + p] = ("move", t, n)
        return o
    def do(s, a):
        if a[0] == "look":
            s.looked.add(a[1])
            if a[1] == SOFA and s.at[KEYS] is None: s.at[KEYS] = TABLE; return T("Nøglerne lå under sofaen. Nu ligger de på bordet.","The keys were under the sofa. Now they are on the table.")
            return T("Der er kun pulver i.","There is only powder in it.") if a[1] == TUB else T("Der er kun støv.","There is only dust.")
        if a[0] == "break": s.broken.add(a[1]); return T("Brians kop er i stykker.","Brian's cup is broken.")
        s.at[a[1]] = a[2]
    def see(s):
        out = []
        for t, p in s.at.items():
            out.append(t + ": " + (T("i stykker på gulvet","broken on the floor") if t in s.broken else T("væk, ingen kan se dem","gone, nobody can see them") if p is None else T("på bordet","on the table") if p == TABLE else T("hos ","with ") + p))
        return T("SÅDAN ER DET LIGE NU: ","RIGHT NOW: ") + "; ".join(out) + "."
def grams(xs, n=3):
    a = []
    for x in xs:
        v = "".join(c if c.isalnum() else " " for c in x.lower()).split(); a += [tuple(v[i:i+n]) for i in range(len(v)-n+1)]
    return round(1 - len(set(a))/len(a), 2) if a else 0
for seed in seeds:
    world, seen, said, did, waited = World(), [], [], [], {n: i-3 for i, n in enumerate(names)}
    last, words, quiet, retries, mute, changes, t0 = "", "", False, 0, 0, 0, time.time()
    size = 24 if way == "A" else 6
    out = lambda s: print("OUT", model, lang, way, seed, s, flush=True)
    for i in range(12):
        n = e.next_up(names, waited, last, words, i); f = next(x for x in figs if x["name"] == n)
        system = e.self_prompt(w, f, {"name": n, **notes[n]}, figs, place, [], [])
        opts = world.options(n)
        does = {"type": "string", "enum": list(opts)} if way == "C" else e.TEXT
        form = e.object_form({"thought": e.TEXT, "feeling": {"type": "string", "enum": w["moods"]}, "does": does, "says": e.TEXT})
        v, good = None, False
        for heat in (.8, .95, 1.1):
            u = k["far"] + "\n".join(seen[-size:]) if seen else k["start"]
            if way == "C": u += "\n\n" + world.see() + "\n" + T('"does" skal være præcis én af disse: ', '"does" must be exactly one of these: ') + "; ".join(opts)
            u += "\n\n" + k["react"] + (k["aloud"] if quiet or not said else "") + (k["last"] if i == 11 else "")
            if heat > .8 and said: u += "\n" + k["avoid"] + " / ".join(said[-4:] + did[-2:])
            raw = e.ask(brain, model, system, u, heat, form=form, limit=300); x = e.read_turn(raw, w, n, [])
            if x is None: retries += 1; continue
            v = x
            if way == "C": v["does"] = (e.whole_json(raw) or {}).get("does", NOTHING)
            if not (not v["says"] and quiet) and not e.stale(v["says"], said) and not e.leaks(v["says"], notes[n]["hides"], " ".join([place]+seen+names)): good = True; break
            retries += 1
        v = v or {"does": "", "says": "", "feeling": "", "thought": ""}
        if not good: v["says"] = ""; mute += 1
        news = None
        if way == "C":
            a = opts.get(v["does"]); v["does"] = v["does"] if a else ""
            if a: news = world.do(a); changes += 1
        elif e.stale(v["does"], did): v["does"] = ""
        if v["does"]: did.append(v["does"]); seen.append(f"[{n} {v['does']}]"); out(f"[{n} {v['does']}]")
        if news: seen.append(f"[{news}]"); out(f"[{news}]")
        if v["says"]: said.append(v["says"]); seen.append(f"{n.upper()} ({v['feeling']}): {v['says']}"); out(f"{n.upper()} ({v['feeling']}): {v['says']}  <<{v['thought']}>>")
        else: seen.append("[" + k["silent"] % n + "]")
        quiet, last, words, waited[n] = not v["says"], n, v["says"], i
    out(f"SCORE repeated={grams(said)} retries={retries} blocked={mute} actions={len(did)} said={len(said)} time={time.time()-t0:.0f}s")
