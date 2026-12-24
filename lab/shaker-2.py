"""One situation, two ways: one prompt for the whole scene, or each character by itself."""
import json, sys, time, urllib.request
sys.path.insert(0, ".")
import eggyplot as e
lang, seed, model = sys.argv[1], int(sys.argv[2]), "qwen3.5:9b"
w = e.pick(lang); T = lambda da, en: en if lang == "en" else da
def fig(n): return next(p.read_text("utf-8") for p in (e.HERE/lang/"figurer").glob("*.txt") if e.figure_name(p.read_text("utf-8")) == n).strip()
def llm(system, user, fmt=None, n=1200, heat=.8):
    b = {"model": model, "stream": False, "think": False, "messages": [{"role":"system","content":system},{"role":"user","content":user}], "options": {"temperature": heat, "seed": seed*100+len(user), "num_ctx": 6144, "num_predict": n, "repeat_penalty": 1.05}}
    if fmt: b["format"] = fmt
    r = json.loads(urllib.request.urlopen(urllib.request.Request("http://127.0.0.1:11434/api/chat", json.dumps(b).encode()), timeout=1500).read())
    return r["message"]["content"]
def show(tag, s):
    for l in s.split("\n"): print("OUT", lang, seed, tag, l, flush=True)
PLACE = T("Studiet, en halv time før udsendelsen. Grog plejer at løfte bænken på det her tidspunkt. I dag sidder han på den.",
          "The studio, half an hour before the show. Grog usually lifts the bench at this hour. Today he is sitting on it.")
STATE = {"Grog": T("Træt og stille i dag. Han savner sin bror Trog. De skændtes om en shaker for tre uger siden og har ikke talt sammen siden. Han er for stolt til at sige det.",
                   "Tired and quiet today. He misses his brother Trog. They argued about a shaker three weeks ago and have not spoken since. He is too proud to say so."),
         "Brian": T("Rolig, men lidt urolig indeni. Trog ringede til ham i går og spurgte, om Grog har det godt. Brian lovede ikke at fortælle Grog om opkaldet.",
                    "Calm, but a little uneasy inside. Trog phoned him yesterday and asked if Grog is all right. Brian promised not to tell Grog about the call.")}
SEES = {"Grog": T("Brian er en kollega. Grog synes, Brian er hans bedste ven.", "Brian is a colleague. Grog thinks Brian is his best friend."),
        "Brian": T("Grog er en kollega. Brian betragter ham som en arbejdsmiljørisiko, men lægger mærke til alt ved ham.", "Grog is a colleague. Brian regards him as an occupational hazard, but notices everything about him.")}
# B: one at a time
fmt = {"type":"object","properties":{"thought":{"type":"string"},"feeling":{"type":"string","enum":w["moods"]},"does":{"type":"string"},"says":{"type":"string"}},"required":["thought","feeling","does","says"]}
def system(n):
    return T("Du er ", "You are ") + n + T(". Du er ikke en hjælper, og du skriver ikke en historie. Du er kun den her person og svarer kun for dig selv.\n\n", ". You are not an assistant and you are not writing a story. You are only this person and answer only for yourself.\n\n") + fig(n) + "\n\n" + \
      T("LIGE NU (det ved kun du): ", "RIGHT NOW (only you know this): ") + STATE[n] + "\n" + T("DE ANDRE: ", "THE OTHERS: ") + SEES[n] + "\n" + T("STEDET: ", "THE PLACE: ") + PLACE + "\n\n" + \
      T("""Svar med JSON:
"thought": hvad du tænker, helst under 15 ord. Ingen hører det.
"feeling": hvordan det lyder, når du taler.
"does": noget lille, man kan se dig gøre, eller tomt.
"says": hvad du siger højt, helst under 10 ord. Tomt, hvis du tier.
Folk siger sjældent det, de tænker. Sig ikke, hvad du føler. Du må skifte emne, misforstå, lade være med at svare eller tie. Gentag ikke det, der allerede er sagt. Skriv dansk.""",
"""Answer with JSON:
"thought": what you think, under 15 words if you can. Nobody hears it.
"feeling": how you sound when you speak.
"does": something small people can see you do, or empty.
"says": what you say out loud, under 10 words if you can. Empty if you stay silent.
People rarely say what they think. Do not say what you feel. You may change the subject, misunderstand, not answer, or stay silent. Do not repeat what has been said. Write in English.""")
WANT = {"Grog": T("Få Brian til at blive siddende lidt, uden at sige hvorfor.", "Get Brian to stay a while, without saying why."),
        "Brian": T("Få Grog til selv at ringe til Trog, uden at røbe opkaldet.", "Get Grog to phone Trog himself, without giving away the call.")}
EVENT = {3: T("[Telefonen i studiet ringer to gange og holder op.]", "[The studio phone rings twice and stops.]"),
         7: T("[Grogs gamle shaker triller ud fra under bænken. Der står TROG på den.]", "[Grog's old shaker rolls out from under the bench. It says TROG on it.]")}
import difflib
def stale(x, old): return any(difflib.SequenceMatcher(None, x.lower(), o.lower()).ratio() > .6 for o in old)
seen, said, did, again, quiet = [], [], [], 0, False
t = time.time()
for i in range(12):
    n = ["Brian", "Grog"][i % 2]
    if i in EVENT: seen.append(EVENT[i]); show("DIR", EVENT[i])
    for k in range(3):
        u = (T("Det her er sket indtil nu:\n", "This has happened so far:\n") + "\n".join(seen) if seen else T("Der er ikke sket noget endnu. Du begynder.", "Nothing has happened yet. You begin."))
        u += "\n\n" + T("Det vil du gerne: ", "What you want: ") + WANT[n]
        u += "\n" + T("Reager på det sidste, der skete, på din egen måde. Gør noget nyt.", "React to the last thing that happened, in your own way. Do something new.")
        if quiet or not said: u += " " + T("Sig noget højt denne gang.", "Say something out loud this time.")
        if k: u += "\n" + T("Sig og gør IKKE noget i retning af: ", "Do NOT say or do anything like: ") + " / ".join((said + did)[-6:])
        raw = llm(system(n), u, fmt, 220, .8 + .15*k)
        try: a = json.loads(raw)
        except ValueError: again += 1; continue
        a["says"], a["does"] = a["says"].strip(), a["does"].strip()
        if stale(a["says"], said) if a["says"] else quiet: again += 1; continue
        break
    if stale(a["does"], did): a["does"] = ""
    quiet = not a["says"]
    if a["does"]: seen.append(f"[{n}: {a['does']}]"); did.append(a["does"])
    if a["says"]: seen.append(f"{n.upper()} ({a['feeling']}): {a['says']}"); said.append(a["says"])
    show("TURN2", f"{n} ({a['feeling']}): {a['says']}   || {a['does']}   <<{a['thought']}>>")
show("TURN2-time", f"{time.time()-t:.0f}s, retries {again}")
