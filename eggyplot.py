#!/usr/bin/env python3
"""Eggyplot, the Python version: for computers where Windows will not start the exe.

It needs Python 3.9 or newer and nothing else. It uses the same page, words,
characters and data folder as the exe, so the two can be swapped at any time.
parity.py runs both side by side and checks that they answer alike.
"""
import argparse
import datetime
import json
import os
import random
import re
import socketserver
import sys
import tempfile
import threading
import time
import unicodedata
import urllib.error
import urllib.parse
import urllib.request
import webbrowser
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path

VERSION = "0.6.0"
HERE = Path(__file__).resolve().parent


class Oops(Exception):
    """A message for the user, in Danish. It is put into English at the door."""


# ---------------------------------------------------------------- the words

def load_words(code):
    w = json.loads((HERE / code / "ord.json").read_text("utf-8"))
    w["code"] = code
    return w


WORDS = {code: load_words(code) for code in ("da", "en")}
MESSAGES = json.loads((HERE / "en" / "beskeder.json").read_text("utf-8"))


def pick(lang):
    return WORDS["en" if lang == "en" else "da"]


def tr(w, da, en):
    return en if w["code"] == "en" else da


def say(w, s):
    if w["code"] != "en":
        return s
    if s in MESSAGES["messages"]:
        return MESSAGES["messages"][s]
    for da, en in MESSAGES["withName"]:
        m = re.search(da, s)
        if m:
            return en.replace("$1", m.group(1))
    return s


# ---------------------------------------------------------------- files

def write_file(path, text):
    tmp = Path(str(path) + ".tmp")
    tmp.write_bytes(text.encode("utf-8"))
    os.replace(tmp, path)


def read_text(path, limit):
    try:
        b = Path(path).read_bytes()
    except OSError:
        return None
    if len(b) > limit:
        return None
    return b.decode("utf-8", "replace").lstrip("\ufeff").replace("\r\n", "\n")


def data_dir():
    d = HERE / "eggyplot-data"
    try:
        d.mkdir(exist_ok=True)
        with tempfile.TemporaryFile(dir=d):
            return d
    except OSError:
        pass
    base = os.environ.get("APPDATA") or os.environ.get("XDG_CONFIG_HOME") or Path.home() / ".config"
    d = Path(base) / "Eggyplot"
    d.mkdir(parents=True, exist_ok=True)
    return d


def put_defaults(dir):
    """The first cast and the bible for a new user. Never touches what is there."""
    old, now = dir / "figurer", dir / "da" / "figurer"
    if old.exists() and not now.exists():  # before 0.3 all was Danish, one level up
        now.parent.mkdir(parents=True, exist_ok=True)
        old.rename(now)
    for lang in ("da", "en"):
        d = dir / lang / "figurer"
        if not d.exists():
            d.mkdir(parents=True)
            for f in sorted((HERE / lang / "figurer").glob("*.txt")):
                (d / f.name).write_bytes(f.read_bytes())
        if not (dir / lang / "bibel.txt").exists():
            (dir / lang / "bibel.txt").write_bytes((HERE / lang / "bibel.txt").read_bytes())


def bible(dir, lang):
    return read_text(dir / lang / "bibel.txt", 200000) or ""


NAME = re.compile(r"^\s*(?:navn|name)\s*:\s*(.+?)\s*$", re.I | re.M)


def figure_name(text):
    m = NAME.search(text)
    if not m:
        raise Oops('Der mangler en linje, hvor der står "navn: ..."')
    n = m.group(1).strip()
    if len(n) > 40 or any(c in ':()[]"<>' for c in n):
        raise Oops("Navnet må højst være 40 tegn og ikke have tegn som : ( ) [ ]")
    return n


def file_name(name):
    s = name.lower()
    for a, b in (("æ", "ae"), ("ø", "oe"), ("å", "aa"), (" ", "-")):
        s = s.replace(a, b)
    s = re.sub(r"[^a-z0-9-]+", "", s).strip("-") or "figur"
    return "f-" + s + ".txt"  # the prefix keeps clear of names Windows has reserved


def same(a, b):
    return a.casefold() == b.casefold()


def figures(dir, lang):
    out = []
    try:
        files = sorted(os.listdir(dir / lang / "figurer"))
    except OSError:
        return out
    for f in files:
        text = read_text(dir / lang / "figurer" / f, 20000) if f.lower().endswith(".txt") else None
        if text is None:
            continue
        try:
            n = figure_name(text)
        except Oops:
            continue
        if not any(same(x["name"], n) for x in out):
            out.append({"file": f, "name": n, "text": text})
    return sorted(out, key=lambda x: x["name"].lower())


# ---------------------------------------------------------------- memory and school

def shares(a, b):
    return sum(any(same(x, y) for y in b or []) for x in a or [])


def in_lang(x, want):
    return (x.get("lang") or "da") == want


def now():
    return datetime.datetime.now().astimezone().isoformat()


def when(s):
    m = re.match(r"(\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d)(?:\.(\d+))?(Z|[+-]\d\d:\d\d)$", s or "")
    if not m:
        return 0.0
    zone = "+00:00" if m[3] == "Z" else m[3]
    t = datetime.datetime.fromisoformat(m[1] + "." + (m[2] or "0")[:6].ljust(6, "0") + zone)
    return (t - datetime.datetime(1970, 1, 1, tzinfo=datetime.timezone.utc)).total_seconds()


def recall(memories, lang, who, limit):
    """Unfinished business first, then those most of them share, then the least worn and the newest."""
    out = [m for m in memories if in_lang(m, lang) and shares(m.get("who"), who)]
    out.sort(key=lambda m: (not m.get("open"), -shares(m["who"], who), m.get("used", 0), -when(m.get("at"))))
    return out[:limit]


def next_id(s):
    s["next"] += 1
    return s["next"]


def scene(w, path):
    head, _, text = path.read_text("utf-8").replace("\r\n", "\n").partition("\n\n")
    x = {"id": 0, "lang": w["code"], "title": "", "idea": "", "who": [], "text": text.strip(), "good": True, "school": True, "at": now()}
    for line in head.split("\n"):
        k, _, v = line.partition(":")
        if k == w["title"]:
            x["title"] = v.strip()
        elif k == w["who"]:
            x["who"] = [n.strip() for n in v.split(",")]
    return x


def newcomers(dir, s):
    """Gives those who already have a cast the characters that came later, once. Someone who is fired stays fired."""
    who = "al-norm"
    if who in s["given"]:
        return
    for code, file in (("da", "9.txt"), ("en", "8.txt")):
        text = (HERE / code / "figurer" / (who + ".txt")).read_text("utf-8")
        if not any(same(f["name"], figure_name(text)) for f in figures(dir, code)):
            write_file(dir / code / "figurer" / (who + ".txt"), text)
        x = scene(WORDS[code], HERE / code / "skole" / file)
        if not any(o["text"] == x["text"] for o in s["scripts"]):
            s["scripts"].append({**x, "id": next_id(s)})
    s["given"].append(who)


def school(s, w):
    """Some scenes written by hand, so the brain has something to learn from on the first day."""
    code = w["code"]
    if code in s["schooled"] or code == "da" and any(x.get("school") for x in s["scripts"]):
        return
    s["schooled"].append(code)
    for f in sorted((HERE / code / "skole").glob("*.txt")):
        s["scripts"].append({**scene(w, f), "id": next_id(s)})
    s["memories"].append({"id": next_id(s), "lang": code, "what": tr(
        w, "Igor har ventet på en pakke fra PostNok siden februar. I pakken er der et nyt overvågningskamera til Brian. Igor har ikke sagt det til ham.",
        "Igor has waited for a parcel from PostMaybe since February. Inside is a new security camera for Brian. Igor has not told him."),
        "who": ["Igor"], "open": True, "at": now(), "used": 0})


def teach(scripts, lang, who, limit):
    """Scenes the user called good. Their own first, then the same characters, else a throw of dice."""
    good = [s for s in scripts if s.get("good") and in_lang(s, lang)]
    random.shuffle(good)

    def rank(s):
        n = 2 * shares(s.get("who"), who)
        return n + 3 if n and not s.get("school") else n
    good.sort(key=rank, reverse=True)
    out = []
    for s in good[:limit]:
        t = s["text"]
        if len(t) > 1200:
            t = t[:1200]
            if t.rfind("\n") > 0:
                t = t[:t.rfind("\n")]
        out.append(t)
    return out


# ---------------------------------------------------------------- the Satire Bible

def size(s):
    return len(s.encode("utf-8", "replace"))


def read_bible(text):
    out = []
    for line in text.split("\n"):
        if line.strip().startswith("#") or "=" not in line:
            continue
        real, _, rest = line.partition("=")
        name, slogan, quirk = [x.strip() for x in (rest.split("|") + ["", ""])[:3]]
        real = real.strip()
        if name and size(real) <= 60 and size(name) <= 60 and size(slogan) <= 300 and size(quirk) <= 500:
            out.append({"real": real, "name": name, "slogan": slogan, "quirk": quirk})
            if len(out) == 200:
                break
    return out


def firm_line(f):
    return f["name"] + (', slogan: "' + f["slogan"] + '"' if f["slogan"] else "") + (" " + f["quirk"] if f["quirk"] else "")


def mentions(text, name):
    return bool(name) and re.search(r"(^|[\W_])" + re.escape(name.lower()) + r"(s|'s|’s)?($|[\W_])", text.lower()) is not None


def talked_about(firms, talk):
    return [f for f in firms if mentions(talk, f["real"]) or mentions(talk, f["name"])]


def companies(firms, talk, limit):
    """Those that are talked about. Only when there are none, two at random."""
    out = talked_about(firms, talk)
    if out:
        return out[:limit]
    rest = [f for f in firms if f["slogan"]]
    return random.sample(rest, min(limit, 2, len(rest)))


def into_world(text, firms):
    """Swaps real names for ours, in one pass. Only names written as names: "Skat", not "skat"."""
    names = {}
    for f in firms:
        if f["real"]:
            names.setdefault(f["real"], f["name"])
            names.setdefault(f["real"].upper(), f["name"].upper())
    if not names:
        return text
    alt = "|".join(re.escape(n) for n in sorted(names, key=len, reverse=True))

    def edge(c):
        return not (c.isdecimal() or unicodedata.category(c)[0] == "L") if c else True

    def swap(m):
        if not edge(text[m.start() - 1:m.start()] if m.start() else "") or not edge(text[m.end():m.end() + 1]):
            return m[0]
        return names[m[1]] + m[2]
    return re.sub("(" + alt + ")((?:['’]?[sS])?)", swap, text)


# ---------------------------------------------------------------- the script

THINK = re.compile(r"<think>.*?(?:</think>|\Z)", re.S)
FENCE = re.compile(r"^\s*```.*$", re.M)
NOISE = re.compile(r"^\s*\**(?:lyd|lyden|lydeffekt|sound|sfx|sound effect)\**\s*(?:\([^)]*\))?\s*:\s*(.+?)\s*$", re.I | re.M)
DASH = re.compile(r"([^\W_])\s*(?:\.{3}\s*)?[-–—]+[ \t]*$", re.M)
LINE = re.compile(r"^\s*\**\s*([^\W_](?:[^\W_]|[ .'-]){0,40}?)\s*\**\s*(?:[(\[]\s*([^)\]]{1,40}?)\s*[)\]])?\s*\**\s*:\s*\**\s*(.+?)\s*$")
PAUSE = re.compile(r"^\s*[\[(]\s*pause\s*:?\s*(\d+(?:[.,]\d+)?)?[^\])]*[\])]\s*$", re.I)
ACT = re.compile(r"^\s*[\[(]\s*(gør|sker|does|happens)\s*:\s*(.+?)\s*[\])]\s*$", re.I)
SOUND = re.compile(r"^\s*[\[(]\s*(?:(?:lyd|sound|sfx)\b\s*:?\s*)?(.+?)\s*[\])]\s*$", re.I)


def memory_lines(w, mem):
    return "".join("- %s (%s: %s; %s)\n" % (m["what"], w["there"], ", ".join(m["who"]), w["open"] if m.get("open") else w["done"]) for m in mem)


def build_prompt(w, figs, mem, firms, examples, idea, lines):
    b = w["rules"] + w["only"] + "".join(f["text"].strip() + "\n\n" for f in figs)
    if firms:
        b += w["world"] + "".join("- " + firm_line(f) + "\n" for f in firms) + "\n"
    if mem:
        b += w["before"] + memory_lines(w, mem) + "\n"
    if examples:
        b += w["examples"] + "".join("---\n" + x + "\n" for x in examples) + "---\n\n"
    # The example uses the names in this scene. With invented ones, a cook and a
    # waiter kept walking into other people's scenes.
    one, two = (figs[0]["name"].upper(), figs[-1]["name"].upper()) if figs else ("GROG", "BRIAN")
    b += (w["format"] % ", ".join(w["moods"])).replace("{A}", one).replace("{B}", two)
    if w["mark"] in idea:
        idea += w["engine"]
    return b, w["write"] % (lines, idea)


BOXED = re.compile(r"^\s*\[\s*(?:(?:lyd|sound|sfx)\s*:\s*)?([^\[\]:]{1,41}?)\s*(?:\]\s*:|:)\s*(.+?)\s*\]?\s*$", re.I)


def unbox(line, names):
    """Mends "[GROG]: text" and "[sound: GROG: text]"."""
    m = BOXED.match(line)
    n = next((n for n in names if same(m[1], n)), None) if m else None
    return n + ": " + m[2] if n else line


def unname(says, name):
    """Takes the name off a line that begins with it once more, and gives the feeling that stood there."""
    feeling = ""
    for _ in range(3):
        m = LINE.match(says)
        if not m or not same(m[1], name):
            break
        says, feeling = m[3], m[2] or feeling
    return says, feeling


def clean(w, raw, names):
    """Changes the form of a line into the one voices can read, never the words that are spoken."""
    raw = FENCE.sub("", THINK.sub("", raw)).replace("\r\n", "\n")
    raw = NOISE.sub(lambda m: "[" + w["sound"] + ": " + m[1] + "]", raw)
    raw = DASH.sub(r"\1-", raw)
    out = []
    for line in raw.split("\n"):
        if not line.strip():
            continue
        line = unbox(line, names)
        m = PAUSE.match(line)
        if m:
            out.append("[pause " + (m[1] or "2").replace(",", ".") + "]")
            continue
        m = LINE.match(line)
        if m:
            for n in names:
                if same(m[1], n):
                    says, inner = unname(m[3].strip("*"), n)
                    got = (inner or m[2] or "").lower()
                    mood = next((x for x in w["moods"] if x in got), w["moods"][0])
                    line = "%s (%s): %s" % (n.upper(), mood, says)
            out.append(line.strip())
            continue
        m = ACT.match(line)
        if m:
            out.append("[" + m[1].lower() + ": " + m[2] + "]")
            continue
        m = SOUND.match(line)
        out.append("[" + w["sound"] + ": " + m[1] + "]" if m else line.strip())
    return "\n".join(out)


def check(w, text, names):
    lines, odd = 0, []
    for i, line in enumerate(text.split("\n"), 1):
        if not line.strip() or PAUSE.match(line) or SOUND.match(line):
            continue
        m = LINE.match(line)
        if not m:
            odd.append(tr(w, "Linje %d har ingen, der siger den", "Nobody says line %d") % i)
        elif not any(same(m[1], n) for n in names):
            odd.append(tr(w, "Linje %d: %s er ikke valgt til scenen", "Line %d: %s is not in the scene") % (i, m[1]))
        else:
            lines += 1
    return lines, odd


def inner_json(raw, key):
    raw = THINK.sub("", raw)
    i, j = raw.find("{"), raw.rfind("}")
    try:
        v = json.loads(raw[i:j + 1]).get(key) if 0 <= i < j else None
    except (ValueError, AttributeError):
        v = None
    return v if isinstance(v, list) else []


def read_crooked(raw):
    v = inner_json(raw, "thoughts")
    if not all(isinstance(t, str) for t in v):
        return []
    v = [" ".join(t.split()) for t in v]
    return [t for t in v if t and len(t) <= 400][:8]


def read_memories(raw, names):
    out = []
    for m in inner_json(raw, "memories"):
        if not isinstance(m, dict) or not isinstance(m.get("what"), str) or not isinstance(m.get("who"), list):
            continue
        what = m["what"].strip()
        who = [n for x in m["who"] if isinstance(x, str) for n in names if same(x.strip(), n)]
        if what and len(what) <= 200 and who:
            out.append({"what": what, "who": who, "open": m.get("open") is True})
    return out[:3]


# ---------------------------------------------------------------- the brain

# Ollama or LM Studio, run by the user. Nothing is sent anywhere else. Straight
# to the address: a proxy set in Windows must not get to read along.
LOOK_IN = ["http://127.0.0.1:11434", "http://127.0.0.1:1234"]
NET = urllib.request.build_opener(urllib.request.ProxyHandler({}))
NO_BRAIN = "Der er ingen hjerne tændt. Start Ollama eller LM Studio, og prøv igen."


def get_json(url):
    try:
        with NET.open(url, timeout=3) as r:
            v = json.loads(r.read(4 << 20))
            return v if isinstance(v, dict) else {}
    except (OSError, ValueError):
        return {}


def find_brain(address):
    for a in [address.rstrip("/")] if address else LOOK_IN:
        for path, group, key, ollama in (("/api/tags", "models", "name", True), ("/v1/models", "data", "id", False)):
            v = get_json(a + path).get(group)
            if isinstance(v, list):
                names = [m[key] for m in v if isinstance(m, dict) and isinstance(m.get(key), str)]
                return {"address": a, "ollama": ollama, "models": [n for n in names if "embed" not in n.lower()]}
    raise Oops(NO_BRAIN)


def ask(brain, model, system, user, heat, out=None, form=None, limit=1800):
    """With a form (a JSON schema) the brain can only answer in that form."""
    body = {"model": model, "stream": True, "messages": [{"role": "system", "content": system}, {"role": "user", "content": user}]}
    if brain["ollama"]:
        path = "/api/chat"
        body.update(think=False, options={"temperature": heat, "num_ctx": 8192, "num_predict": limit, "repeat_penalty": 1.05})
    else:
        path = "/v1/chat/completions"
        body.update(temperature=heat, max_tokens=limit, reasoning_effort="none", chat_template_kwargs={"enable_thinking": False})

    if form and brain["ollama"]:
        body["format"] = form
    elif form:
        body["response_format"] = {"type": "json_schema", "json_schema": {"name": "answer", "strict": True, "schema": form}}

    def send():
        return NET.open(urllib.request.Request(brain["address"] + path, json.dumps(body).encode(), {"Content-Type": "application/json"}), timeout=900)
    try:
        try:
            r = send()
        except urllib.error.HTTPError as e:
            if e.code != 400:
                raise
            for k in ("think", "reasoning_effort", "chat_template_kwargs"):  # some do not know the switches for thinking
                body.pop(k, None)
            try:
                r = send()
            except urllib.error.HTTPError as e:
                if e.code != 400 or not form:
                    raise
                for k in ("format", "response_format"):  # nor forms: then the prompt must do
                    body.pop(k, None)
                r = send()
    except urllib.error.HTTPError as e:
        raise Oops("Hjernen svarede med fejl %d: %s" % (e.code, e.read(400).decode("utf-8", "replace").strip()))
    except (OSError, ValueError):
        raise Oops(NO_BRAIN)
    whole = ""
    with r:
        while len(whole) < 60000:
            try:
                line = r.readline(1 << 22)
            except Exception:  # http.client has many ways of saying that the line went dead
                raise Oops("Hjernen gik i stå midt i det hele.")
            if not line:
                break
            line = line.decode("utf-8", "replace").strip()
            if line.startswith("data:"):
                line = line[5:].strip()
            try:
                v = json.loads(line)
            except ValueError:
                continue
            if not isinstance(v, dict):
                continue
            if v.get("error"):
                e = v["error"]
                raise Oops("Hjernen siger: %s" % (e.get("message", e) if isinstance(e, dict) else e))
            s = (v.get("message") or {}).get("content") or ""
            if v.get("choices"):
                s += (v["choices"][0].get("delta") or {}).get("content") or ""
            if s:
                whole += s
                if out:
                    out(s)
    if not THINK.sub("", whole).strip():
        raise Oops("Hjernen sagde ingenting. Den har måske tænkt sig ihjel. Prøv igen eller vælg en anden.")
    return whole


# ---------------------------------------------------------------- the living scene

# The brain is asked once per turn and is only told what that one character
# knows, so a secret cannot slip out by way of somebody else. Ordinary code, not
# the brain, watches for repetition and for secrets.

TEXT = {"type": "string"}
NOTE = ("name", "today", "wants", "hides")
WHO = re.compile(r"^\s*(?:hvem|who)\s*:\s*(.+?)\s*$", re.I | re.M)
SELF = re.compile(r"^(?:i|jeg|he|she|han|hun)\s+", re.I)


def object_form(props):
    return {"type": "object", "properties": props, "required": list(props)}


def short(s, limit):
    return " ".join(s.split())[:limit].strip()


def read_plan(v):
    """Raises ValueError unless it has the right form."""
    if v is None:
        v = {}
    if not isinstance(v, dict):
        raise ValueError
    p = {"place": v.get("place") or "", "cast": [], "events": v.get("events") or []}
    cast = v.get("cast") or []
    if not isinstance(p["place"], str) or not isinstance(p["events"], list) or not all(isinstance(x, str) for x in p["events"]) or not isinstance(cast, list):
        raise ValueError
    for x in cast:
        if not isinstance(x, dict) or not all(isinstance(x.get(k) or "", str) for k in NOTE):
            raise ValueError
        p["cast"].append({k: x.get(k) or "" for k in NOTE})
    return p


def public(p):
    return p["place"] + " " + " ".join(p["events"])


def private(n):
    return " ".join(n[k] for k in NOTE[1:])


def tidy_plan(v, names):
    """Everyone in the scene gets one note, in order, and nobody else."""
    p, some = {"place": short(v["place"], 400), "cast": [], "events": []}, False
    for n in names:
        x = next((x for x in v["cast"] if same(x["name"].strip(), n)), None)
        note = {"name": n, **{k: short(x[k], 400) if x else "" for k in NOTE[1:]}}
        some = some or bool(private(note).strip())
        p["cast"].append(note)
    p["events"] = [x for x in (short(x.strip().strip("[]"), 300) for x in v["events"]) if x][:3]
    return p, some


def whole_json(raw):
    raw = THINK.sub("", raw)
    i, j = raw.find("{"), raw.rfind("}")
    try:
        v = json.loads(raw[i:j + 1]) if 0 <= i < j else None
    except ValueError:
        v = None
    return v if isinstance(v, dict) else None


def speech(s):
    return any(c.isalpha() or c.isdigit() for c in s)


def read_turn(raw, w, name, firms):
    """Makes one answer safe to put in a script: one line, no brackets, a known mood."""
    v = whole_json(raw)
    if v is None or not all(isinstance(v.get(k) or "", str) for k in ("thought", "feeling", "does", "says")):
        return None

    def plain(k, limit):
        s = short((v.get(k) or "").replace("[", " ").replace("]", " ").replace("*", ""), limit)
        return into_world(s.strip('"“”').strip(), firms)
    t = {"thought": plain("thought", 300), "does": plain("does", 160), "says": plain("says", 300)}
    m = LINE.match(t["says"])
    if m and same(m[1], name):
        t["says"] = m[3].strip('"“”')
    got = (v.get("feeling") or "").lower()
    t["feeling"] = next((x for x in w["moods"] if x in got), w["moods"][0])
    if same(t["does"][:len(name)], name) and t["does"][len(name):len(name) + 1] == " ":
        t["does"] = t["does"][len(name):].strip()
    t["does"] = SELF.sub("", t["does"]).rstrip(". ")
    if t["does"][:1].isupper() and t["does"][1:2].islower():
        t["does"] = t["does"][0].lower() + t["does"][1:]
    for k in ("does", "says"):
        if not speech(t[k]):
            t[k] = ""
    return t


def pairs(s):
    s = [c for c in s.lower() if c.isalpha() or c.isdigit()]
    m = {}
    for a, b in zip(s, s[1:]):
        m[a + b] = m.get(a + b, 0) + 1
    return m, max(len(s) - 1, 0)


def stale(s, old):
    """Has something much like it been said? Short words such as "No." may come again, but not at once."""
    if s and any(same(s, o) for o in old[-2:]):
        return True
    a, n = pairs(s)
    if n < 7:
        return False
    for o in old:
        b, m = pairs(o)
        limit = 16 if n + m < 40 else 13  # "There is no panther" is an answer to "Where panther?", not the same
        if 40 * sum(min(x, b.get(k, 0)) for k, x in a.items()) > limit * (n + m):
            return True
    return False


def stems(s):
    """The beginnings of the longer words, so "phoned" and "phone" are the same."""
    return {x[:5] for x in re.findall(r"[^\W_]+", s.lower()) if len(x) >= 5}


def leaks(says, hides, known):
    """Two of the secret's own words that nobody has said yet give it away."""
    left = stems(hides) - stems(known)
    hit = len(left & stems(says))
    return hit > 0 and hit >= min(2, len(left))


def next_up(names, waited, last, says, turn):
    """The one just called by name, or the one who has waited the longest."""
    long = min((n for n in names if n != last), key=lambda n: waited[n])
    if turn - waited[long] > 2 * len(names):
        return long
    called = [n for n in names if n != last and mentions(says, n)]
    return max(called, key=size) if called else long


def firm_lines(w, firms):
    return "\n" + w["world"] + "".join("- " + firm_line(f) + "\n" for f in firms[:4]) if firms else ""


def self_prompt(w, f, note, figs, place, mem, firms):
    k = w["live"]
    s = k["you"] % f["name"] + f["text"].strip() + "\n\n"
    for head, x in ((k["today"], note["today"]), (k["wants"], note["wants"]), (k["hides"], note["hides"]), (k["place"], place)):
        if x:
            s += head + x + "\n"
    s += "\n" + k["others"]
    for o in figs:
        if o["name"] != f["name"]:
            m = WHO.search(o["text"])
            s += "- " + o["name"] + (": " + m[1] if m else "") + "\n"
    if mem:
        s += "\n" + k["remember"] + memory_lines(w, mem)
    return s + firm_lines(w, firms) + "\n" + k["turn"] % ", ".join(w["moods"])


class Lost(Exception):
    """The brain has begun to tell a story."""


def is_story(w, raw, names, enough):
    """Is most of it told and not said, or said by strangers? Along the way it waits for enough lines to judge by."""
    good, odd = check(w, clean(w, raw, names), names)
    if enough > 1:
        return good + len(odd) >= enough and good < len(odd)
    return good < 3 * len(odd)  # done: a quarter without a voice is too much


def scene_form(w, names, lines):
    return object_form({"lines": {"type": "array", "minItems": max(4, lines * 2 // 3), "maxItems": lines + 4, "items": object_form({
        "who": {"type": "string", "enum": names + ["pause", w["sound"]]}, "feeling": {"type": "string", "enum": w["moods"]}, "says": TEXT})}})


def spoken(scenes):
    """Every line that is said in some scenes."""
    return [m[3] for m in map(LINE.match, "\n".join(scenes).split("\n")) if m]


def copied(says, names, taught):
    def bare(s):
        return s.strip(" .,!?:…-")
    return any(same(bare(says), bare(x)) for x in names + taught) or stale(says, taught)


def signatures(figs):
    """The example lines in the character files. "Where panther?" is funny once: each may use one of their own per scene."""
    return {f["name"]: [x.strip()[2:].strip() for x in f["text"].split("\n") if x.strip().startswith("- ")] for f in figs}


def bare_words(s):
    return re.findall(r"[^\W_]+", s.lower())


def parrots(says, own):
    """Is a line, or does it hold, one of the character's own examples?"""
    every = " " + " ".join(bare_words(says)) + " "
    for x in own:
        if stale(says, [x]):
            return True
        for part in re.split(r"[.!?…]+", x):
            p = bare_words(part)
            q = " " + " ".join(p) + " "
            if p and (len(p) > 2 and q in every or q == every):
                return True
    return False


def read_scene(w, raw, names, taught, own):
    """Item by item, so an answer that was cut off in the middle can still be used.

    Lines that are only a name, or copied from the scenes it has learned from, are left out."""
    out, said, used = [], [], set()
    for x in re.findall(r"\{[^{}]*\}", THINK.sub("", raw)):
        try:
            v = json.loads(x)
        except ValueError:
            continue
        if not all(isinstance(v.get(k) or "", str) for k in ("who", "feeling", "says")):
            continue
        who = v.get("who") or ""
        says = short((v.get("says") or "").replace("[", " ").replace("]", " "), 300).strip('"“” ')
        says, inner = unname(says, who)
        v["feeling"] = inner or (v.get("feeling") or "").strip() or w["moods"][0]
        if who == "pause":
            if out and not out[-1].startswith("[pause"):
                out.append("[pause 2]")
        elif not speech(says) or stale(says, said) or copied(says, names, taught):
            continue
        elif who == w["sound"]:
            out.append("[" + w["sound"] + ": " + says + "]")
        else:
            for n in names:
                if same(n, who):
                    if parrots(says, own.get(n, [])):
                        if n in used:
                            break
                        used.add(n)
                    said.append(says)
                    out.append(clean(w, n + " (" + (v.get("feeling") or "") + "): " + says, names))
    return ("\n".join(out), len(said)) if len(said) > 1 else ("", 0)


# ---------------------------------------------------------------- the program

FIELDS = {"id": 0, "who": [], "idea": "", "text": "", "change": "", "title": "", "what": "", "file": "", "model": "", "address": "", "lang": "", "lines": 0, "on": False, "memory": False}


def read_request(raw):
    v = json.loads(raw)
    if not isinstance(v, dict):
        raise ValueError
    q = {}
    for k, empty in FIELDS.items():
        x = v.get(k)
        if x is None:
            x = type(empty)()
        if type(x) is not type(empty) or k == "who" and not all(isinstance(n, str) for n in x):
            raise ValueError(k)
        q[k] = x
    q["plan"] = read_plan(v.get("plan"))
    return q


def shipped(*path):
    return read_text(HERE.joinpath(*path), 1 << 20) or ""


def read_copy(c):
    """Raises Oops unless every part has the right form."""
    def like(x, form):
        if x is None:
            return type(form)()
        if type(x) is not type(form):
            raise ValueError
        return x
    try:
        if like(like(c, {}).get("eggyplot"), 1) != 1:
            raise ValueError
        out = {}
        for kind, form in (("scripts", {"lang": "", "title": "", "idea": "", "who": [], "text": "", "good": False, "school": False, "at": ""}),
                           ("memories", {"lang": "", "what": "", "who": [], "open": False, "at": "", "used": 0})):
            out[kind] = [{k: like(like(x, {}).get(k), f) for k, f in form.items()} for x in like(c.get(kind), [])]
            for x in out[kind]:
                [like(n, "") for n in x["who"]]
        out["figures"] = {k: [like(t, "") for t in like(v, [])] for k, v in like(c.get("figures"), {}).items()}
        out["bibles"] = {k: like(v, "") for k, v in like(c.get("bibles"), {}).items()}
        return out
    except ValueError:
        raise Oops("Det er ikke en kopi fra Eggyplot.")


class App:
    def __init__(self, dir):
        self.dir, self.lock = Path(dir), threading.RLock()
        self.file = self.dir / "samling.json"
        put_defaults(self.dir)
        raw = self.file.read_bytes() if self.file.exists() else b""
        got = json.loads(raw) if raw else {}
        self.s = {"next": 0, "scripts": [], "memories": [], "lang": "", "schooled": [], "given": [], "address": "", "model": ""}
        self.s.update({k: v for k, v in got.items() if v is not None})
        for w in WORDS.values():
            school(self.s, w)
        newcomers(self.dir, self.s)
        self.save()

    def save(self):
        with self.lock:
            try:
                write_file(self.file, json.dumps(self.s, ensure_ascii=False, indent=1))
            except OSError as e:
                print("Kunne ikke gemme:", e)
                raise Oops("Det kunne ikke gemmes på disken.")

    def cast(self, lang, who):
        figs = [f for f in figures(self.dir, lang) if shares([f["name"]], who)]
        return figs, [f["name"] for f in figs]

    def brain(self, model):
        b = find_brain(self.s["address"])
        model = model or self.s["model"]
        if model not in b["models"]:
            if not b["models"]:
                raise Oops("Hjernen er tændt, men der er ingen model i den.")
            model = b["models"][0]
        return b, model

    def state(self, accept):
        lang = self.s["lang"] or ("da" if accept.lower().startswith("da") else "en")
        with self.lock:
            return {"state": self.s, "figures": figures(self.dir, lang), "moods": pick(lang)["moods"], "lang": lang,
                    "bible": bible(self.dir, lang), "version": VERSION, "folder": str(self.dir)}

    def write(self, q, out):
        w = pick(q["lang"])
        figs, names = self.cast(w["code"], q["who"])
        if not figs:
            raise Oops("Vælg mindst én, der skal være med.")
        if len(figs) > 5:
            raise Oops("Højst fem ad gangen. Ellers snakker de alle sammen, og ingen siger noget.")
        if size(q["idea"]) + size(q["change"]) > 4000 or size(q["text"]) > 20000:
            raise Oops("Det er for langt.")
        b, model = self.brain(q["model"])
        with self.lock:
            self.s["model"] = model
            mem = recall(self.s["memories"], w["code"], names, 4) if q["memory"] else []
            for m in mem:
                m["used"] = m.get("used", 0) + 1
            examples = teach(self.s["scripts"], w["code"], names, 2)
            self.save()
        lines = q["lines"] if 4 <= q["lines"] <= 40 else 14
        idea = q["idea"] if q["idea"].strip() else w["empty"]
        firms = read_bible(bible(self.dir, w["code"]))
        some = companies(firms, " ".join([idea] + [m["what"] for m in mem]), 4)
        system, user = build_prompt(w, figs, mem, some, examples, idea, lines)
        if q["change"].strip() and q["text"].strip():
            user = w["change"] % (q["text"], q["change"])
        sofar = []

        def piece(s):
            sofar.append(s)
            out("piece", s)
            if "\n" in s and is_story(w, "".join(sofar), names, 5):
                raise Lost
        text = None
        try:
            raw = ask(b, model, system, user, 0.8, piece)
            if not is_story(w, raw, names, 1):
                text = clean(w, raw, names)
        except Lost:
            pass
        if text is None:
            # It is telling a story, and nobody says the lines. Small brains do
            # that. Asked in a form, they can only answer with who says what.
            out("again", "1")
            # The example scenes are left out this time: a small brain copies them.
            system, _ = build_prompt(w, figs, mem, some, [], idea, lines)
            user += w["live"]["asForm"] % ", ".join(names) + w["live"]["about"] % idea
            text, most = "", 0
            for heat in (0.8, 1.0):
                raw = ask(b, model, system, user, heat, form=scene_form(w, names, lines))
                t, n = read_scene(w, raw, names, spoken(examples), signatures(figs))
                if n > most:
                    text, most = t, n
                if most >= max(4, lines // 2):
                    break
            if not text:
                raise Oops("Hjernen fandt på noget, der ikke kunne læses. Prøv igen.")
        out("text", into_world(text, firms))

    def pack(self):
        """Everything in one file, to take along to another computer."""
        with self.lock:
            return {"eggyplot": 1, "scripts": self.s["scripts"], "memories": self.s["memories"],
                    "figures": {c: [f["text"] for f in figures(self.dir, c)] for c in WORDS}, "bibles": {c: bible(self.dir, c) for c in WORDS}}

    def unpack(self, c, w):
        """Adds what is not here already. Deletes nothing. A character or a bible is only
        replaced if the one here is still as it came with the program."""
        c = read_copy(c)
        with self.lock:
            cast = 0
            for lang in WORDS:
                folder = self.dir / lang / "figurer"
                for t in c["figures"].get(lang) or []:
                    try:
                        n = figure_name(t)
                    except Oops:
                        continue
                    if size(t) > 20000:
                        continue
                    file = file_name(n)
                    for f in figures(self.dir, lang):
                        if same(f["name"], n):
                            file = f["file"] if f["text"] != t and f["text"] == shipped(lang, "figurer", f["file"]) else ""
                    if not file or (folder / file).exists() and not shipped(lang, "figurer", file):
                        continue
                    write_file(folder / file, t)
                    cast += 1
                b, here = c["bibles"].get(lang) or "", bible(self.dir, lang)
                if b.strip() and size(b) <= 200000 and b != here and (here == shipped(lang, "bibel.txt") or not here.strip()):
                    write_file(self.dir / lang / "bibel.txt", b)
            count = []
            for kind, key, ok in (("scripts", "text", lambda x: size(x["text"]) <= 100000), ("memories", "what", lambda x: len(x["what"]) <= 300 and x["who"])):
                have, n = {(pick(x.get("lang"))["code"], x[key]) for x in self.s[kind]}, 0
                for x in c[kind]:
                    x["lang"] = pick(x["lang"])["code"]
                    if x[key].strip() and ok(x) and (x["lang"], x[key]) not in have:
                        have.add((x["lang"], x[key]))
                        self.s[kind].append({**x, "id": next_id(self.s), "at": x["at"] if when(x["at"]) else now()})
                        n += 1
                count.append(n)
            self.save()
        return {"ok": tr(w, "Hentet ind: %d scener, %d minder og %d figurer.", "Brought in: %d scenes, %d memories and %d characters.") % (*count, cast)}

    def few(self, lang, who):
        figs, names = self.cast(lang, who)
        if len(figs) < 2:
            raise Oops("Der skal være mindst to, ellers er det en dagbog.")
        if len(figs) > 4:
            raise Oops("Højst fire ad gangen. Hver af dem skal nå at tænke.")
        return figs, names

    def prepare(self, q, w):
        """The brain suggests what each of them carries around. The user can change it all."""
        figs, names = self.few(w["code"], q["who"])
        if size(q["idea"]) > 4000:
            raise Oops("Det er for langt.")
        idea = q["idea"] if q["idea"].strip() else w["empty"]
        b, model = self.brain(q["model"])
        s = w["live"]["director"] + "".join("\n" + f["text"].strip() + "\n" for f in figs)
        s += firm_lines(w, talked_about(read_bible(bible(self.dir, w["code"])), idea))
        mem = recall(self.s["memories"], w["code"], names, 4) if q["memory"] else []
        if mem:
            s += "\n" + w["before"] + memory_lines(w, mem)
        form = object_form({"place": TEXT, "cast": {"type": "array", "items": object_form(
            {"name": {"type": "string", "enum": names}, "today": TEXT, "wants": TEXT, "hides": TEXT})}, "events": {"type": "array", "items": TEXT}})
        raw = ask(b, model, s + w["live"]["directorEnd"], w["idea"] + idea, 0.9, form=form, limit=1200)
        try:
            plan, some = tidy_plan(read_plan(whole_json(raw)), names)
        except ValueError:
            some = False
        if not some:
            raise Oops("Hjernen fandt på noget, der ikke kunne læses. Prøv igen.")
        return {"plan": plan}

    def live(self, q, send):
        w = pick(q["lang"])
        k = w["live"]
        figs, names = self.few(w["code"], q["who"])
        plan = q["plan"]
        if size(q["idea"]) > 4000 or size(public(plan) + "".join(" " + private(n) for n in plan["cast"])) > 12000:
            raise Oops("Det er for langt.")
        b, model = self.brain(q["model"])
        turns = q["lines"] if 4 <= q["lines"] <= 40 else 14
        plan, _ = tidy_plan(plan, names)
        place = plan["place"] = plan["place"] or short(q["idea"], 400)
        notes = {n["name"]: n for n in plan["cast"]}
        firms = read_bible(bible(self.dir, w["code"]))
        with self.lock:
            self.s["model"] = model
            mem = {n: recall(self.s["memories"], w["code"], [n], 3) if q["memory"] else [] for n in names}
            for m in {m["id"]: m for ms in mem.values() for m in ms}.values():
                m["used"] = m.get("used", 0) + 1
            self.save()
        system = {}
        for f in figs:
            n = f["name"]
            talk = " ".join([public(plan), private(notes[n])] + [m["what"] for m in mem[n]])
            system[n] = self_prompt(w, f, notes[n], figs, place, mem[n], talked_about(firms, talk))
        events = [into_world(x, firms) for x in plan["events"]]
        at = {(i + 1) * turns // (len(events) + 1): x for i, x in enumerate(events)}
        form = object_form({"thought": TEXT, "feeling": {"type": "string", "enum": w["moods"]}, "does": TEXT, "says": TEXT})
        script, seen, said, did = [], [], [], []

        def put(line, more={}):
            script.append(line)
            send({"piece": line + "\n", **more})
        own, used = signatures(figs), set()
        waited = {n: i - len(names) for i, n in enumerate(names)}
        last, words, quiet = "", "", False
        for i in range(turns):
            if i in at:
                put("[" + k["happens"] + ": " + at[i] + "]")
                seen.append("[" + at[i] + "]")
            n = next_up(names, waited, last, words, i)
            t, good = {"thought": "", "feeling": w["moods"][0], "does": "", "says": ""}, False
            for heat in (0.8, 0.95, 1.1):
                u = k["far"] + "\n".join(seen[-24:]) if seen else k["start"]
                u += "\n\n" + k["react"] + (k["aloud"] if quiet or not said else "") + (k["last"] if i == turns - 1 else "")
                old = said[-4:] + did[-2:]
                if heat > 0.8 and old:
                    u += "\n" + k["avoid"] + " / ".join(old)
                v = read_turn(ask(b, model, system[n], u, heat, form=form, limit=300), w, n, firms)
                if v is None:
                    continue
                t = v
                known = " ".join([place] + seen + names)
                again = n in used and parrots(t["says"], own[n])
                if not (not t["says"] and quiet) and not stale(t["says"], said) and not leaks(t["says"], notes[n]["hides"], known) and not again:
                    good = True
                    break
            if not good:
                t["says"] = ""  # better silent than the same again, or the secret
            if t["says"] and parrots(t["says"], own[n]):
                used.add(n)
            if stale(t["does"], did):
                t["does"] = ""
            more = {"name": n, "thought": t["thought"]}
            if t["does"]:
                seen.append("[" + n + " " + t["does"] + "]")
                did.append(t["does"])
                put("[" + k["does"] + ": " + n + " " + t["does"] + "]", more)
                more = {}
            if t["says"]:
                line = "%s (%s): %s" % (n.upper(), t["feeling"], t["says"])
                seen.append(line)
                said.append(t["says"])
                put(line, more)
            else:
                seen.append("[" + k["silent"] % n + "]")
                if not t["does"]:
                    put("[pause 2]", more)
            quiet, last, words, waited[n] = not t["says"], n, t["says"], i
        send({"text": "\n".join(script)})

    def act(self, what, q):
        w = pick(q["lang"])
        folder = self.dir / w["code"] / "figurer"
        if what == "tjek":
            n, odd = check(w, q["text"], self.cast(w["code"], q["who"])[1])
            return {"lines": n, "odd": odd}
        if what == "husk":  # suggest only; the user decides what is kept
            names = self.cast(w["code"], q["who"])[1]
            b, model = self.brain(q["model"])
            return {"found": read_memories(ask(b, model, w["memory"] + ", ".join(names), q["text"], 0.2), names)}
        if what == "forbered":
            return self.prepare(q, w)
        if what == "skaevt":
            figs = self.cast(w["code"], q["who"])[0]
            if not figs:
                raise Oops("Vælg mindst én, der skal tænke skævt.")
            if size(q["idea"]) > 4000:
                raise Oops("Det er for langt.")
            idea = q["idea"] if q["idea"].strip() else tr(w, "noget helt almindeligt fra hverdagen", "something perfectly ordinary")
            b, model = self.brain(q["model"])
            system = w["crooked"] + "".join("\n" + f["text"].strip() + "\n" for f in figs) + w["end"]
            t = read_crooked(ask(b, model, system, w["idea"] + idea, 1.0))
            if not t:
                raise Oops("Hjernen tænkte så skævt, at det ikke kunne læses. Prøv igen.")
            return {"thoughts": t}
        with self.lock:
            return self.change(what, q, w, folder)

    def change(self, what, q, w, folder):
        s, ok = self.s, ""
        if what == "figur":
            n = figure_name(q["text"])
            if size(q["text"]) > 20000:
                raise Oops("Den er for lang.")
            file = ""
            for f in figures(self.dir, w["code"]):
                if f["file"] == q["file"]:
                    file = f["file"]
                elif same(f["name"], n):
                    raise Oops("Der er allerede en, der hedder " + f["name"] + ".")
            if not file:
                file = file_name(n)
                if (folder / file).exists():
                    raise Oops("Navnet ligner en, der er der i forvejen. Vælg et andet.")
            write_file(folder / file, q["text"])
            return {"ok": n + " er på holdet."}
        if what == "bibel":
            if size(q["text"]) > 200000:
                raise Oops("Den er for lang.")
            write_file(self.dir / w["code"] / "bibel.txt", q["text"])
            return {"ok": "Gemt."}
        if what == "fyr":
            for f in figures(self.dir, w["code"]):
                if f["file"] == q["file"]:
                    (folder / f["file"]).unlink()
                    return {"ok": f["name"] + " har pakket sin taske."}
            raise Oops("Den var allerede væk.")
        if what == "gem":
            if not q["text"].strip():
                raise Oops("Der er ikke noget at gemme.")
            if size(q["text"]) > 100000:
                raise Oops("Den er for lang.")
            title = (q["title"].strip() or " ".join(q["idea"].split()) or say(w, "Uden navn"))[:80]
            new = {"title": title, "idea": q["idea"], "who": q["who"], "text": q["text"]}
            for x in s["scripts"]:
                if q["id"] and x["id"] == q["id"]:
                    x.update(new)
                    x.pop("school", None)
                    self.save()
                    return {"ok": "Gemt.", "id": x["id"]}
            x = {"id": next_id(s), "lang": w["code"], **new, "good": False, "at": now()}
            s["scripts"].append(x)
            self.save()
            return {"ok": "Lagt i samlingen.", "id": x["id"]}
        if what == "god":
            for x in s["scripts"]:
                if x["id"] == q["id"]:
                    x["good"] = q["on"]
            ok = "Den lærer de af næste gang." if q["on"] else ""
        elif what == "minde":
            t = q["what"].strip()
            if not t or len(t) > 300:
                raise Oops("Skriv kort, hvad der skete.")
            names = self.cast(w["code"], q["who"])[1]
            if not names:
                raise Oops("Nogen skal have været der.")
            s["memories"].append({"id": next_id(s), "lang": w["code"], "what": t, "who": names, "open": q["on"], "at": now(), "used": 0})
            ok = "Det glemmer de ikke."
        elif what == "luk":
            for m in s["memories"]:
                if m["id"] == q["id"]:
                    m["open"] = q["on"]
        elif what == "slet":
            s["scripts"] = [x for x in s["scripts"] if x["id"] != q["id"]]
            s["memories"] = [x for x in s["memories"] if x["id"] != q["id"]]
            ok = "Væk."
        elif what == "sprog":
            s["lang"] = w["code"]
        elif what == "adresse":
            a = q["address"].strip()
            try:
                u = urllib.parse.urlsplit(a)
                good = not a or u.scheme in ("http", "https") and u.hostname
            except ValueError:
                good = False
            if not good:
                raise Oops("Adressen skal ligne http://127.0.0.1:11434")
            s["address"] = a
            ok = "Gemt."
        else:
            raise Oops("Det kender jeg ikke.")
        self.save()
        return {"ok": ok}


class Handler(BaseHTTPRequestHandler):
    timeout = 60  # for a browser that says nothing; the brain may take its time
    app = host = page = None

    def log_message(self, *a):
        pass

    def start(self, code, kind, length=None, more=()):
        self.send_response(code)
        self.send_header("Content-Type", kind)
        self.send_header("Content-Security-Policy", "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; connect-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'")
        self.send_header("X-Content-Type-Options", "nosniff")
        self.send_header("Cache-Control", "no-store")
        for k, v in more:
            self.send_header(k, v)
        if length is not None:
            self.send_header("Content-Length", str(length))
        self.end_headers()

    def send(self, code, v, kind="application/json", more=()):
        b = v if isinstance(v, bytes) else json.dumps(v, ensure_ascii=False).encode("utf-8", "replace")
        self.start(code, kind, len(b), more)
        self.wfile.write(b)

    def allowed(self):
        """Only this computer, only our own page."""
        h = self.headers
        if h.get("Host") == self.host and (self.command == "GET" or h.get("X-Eggy") == "1" and h.get("Origin") == "http://" + self.host):
            return True
        self.send(403, b"Nej.", "text/plain; charset=utf-8")
        return False

    def do_GET(self):
        if not self.allowed():
            return
        path, _, query = self.path.partition("?")
        if path == "/":
            self.send(200, self.page, "text/html; charset=utf-8")
        elif path == "/api/state":
            self.send(200, self.app.state(self.headers.get("Accept-Language") or ""))
        elif path == "/api/kopi":
            self.send(200, self.app.pack(), more=[("Content-Disposition", 'attachment; filename="eggyplot-kopi.json"')])
        elif path == "/api/hjerne":
            try:
                b, m = self.app.brain("")
                self.send(200, {**b, "model": m})
            except Oops as e:
                lang = urllib.parse.parse_qs(query).get("lang", [""])[0]
                self.send(200, {"error": say(pick(lang), str(e))})
        else:
            self.send(404, b"404", "text/plain")

    def bring_in(self, raw):
        w = pick("")
        try:
            v = json.loads(raw)
            w = pick(v.get("lang"))
            self.send(200, self.app.unpack(v.get("copy"), w))
        except (ValueError, AttributeError, RecursionError):
            self.send(422, {"error": say(w, "Det er ikke en kopi fra Eggyplot.")})
        except Oops as e:
            self.send(422, {"error": say(w, str(e))})

    def do_POST(self):
        if not self.allowed():
            return
        try:
            n = int(self.headers.get("Content-Length") or 0)
            bring = self.path == "/api/hentind"
            if not 0 < n <= (32 << 20 if bring else 1 << 20):
                raise ValueError
            raw = self.rfile.read(n)
            if bring:
                return self.bring_in(raw)
            q = read_request(raw)
        except (ValueError, RecursionError):
            return self.send(400, {"error": "Forkert format."})
        w = pick(q["lang"])
        what = self.path[len("/api/"):] if self.path.startswith("/api/") else ""
        if what in ("skriv", "lev"):
            self.start(200, "application/x-ndjson")

            def out(v):
                self.wfile.write((json.dumps(v, ensure_ascii=False) + "\n").encode("utf-8", "replace"))
            try:
                if what == "lev":
                    self.app.live(q, out)
                else:
                    self.app.write(q, lambda kind, text: out({kind: text}))
            except Oops as e:
                out({"error": say(w, str(e))})
            return
        try:
            v = self.app.act(what, q)
            if "ok" in v:
                v["ok"] = say(w, v["ok"])
            self.send(200, v)
        except Oops as e:
            self.send(422, {"error": say(w, str(e))})
        except OSError as e:
            if isinstance(e, ConnectionError):
                raise
            self.send(422, {"error": say(w, "Det kunne ikke gemmes på disken.")})


class Server(ThreadingHTTPServer):
    daemon_threads = True
    allow_reuse_address = os.name != "nt"  # on Windows it would let two run on the same port

    def server_bind(self):
        socketserver.TCPServer.server_bind(self)  # skips a slow look-up of the computer's name
        self.server_name, self.server_port = self.server_address[:2]

    def handle_error(self, request, client):
        if not isinstance(sys.exc_info()[1], (ConnectionError, TimeoutError)):  # someone pressed Stop
            super().handle_error(request, client)


def main():
    p = argparse.ArgumentParser()
    p.add_argument("-port", type=int, default=3691)
    p.add_argument("-stille", action="store_true", help="åbn ikke browseren")
    o = p.parse_args()
    for f in (sys.stdout, sys.stderr):
        if hasattr(f, "reconfigure"):
            f.reconfigure(errors="replace")
    host = "127.0.0.1:%d" % o.port
    try:
        server = Server(("127.0.0.1", o.port), Handler)
    except OSError:
        print("Den kører nok allerede på / probably running at http://" + host)
        if not o.stille:
            webbrowser.open("http://" + host)
        time.sleep(4)
        return
    dir = data_dir()
    try:
        Handler.app = App(dir)
    except (OSError, ValueError, AttributeError, KeyError, TypeError, Oops) as e:
        print("Samlingen kunne ikke læses, og den bliver ikke rørt. The collection could not be read and was left alone:", dir / "samling.json", "\n", e)
        time.sleep(20)
        return
    Handler.host, Handler.page = host, (HERE / "index.html").read_bytes()
    print("Eggyplot %s (Python)\nÅbent på / open at: http://%s\nSamlingen ligger i / files are in: %s\nLuk vinduet for at lukke. Close this window to stop." % (VERSION, host, dir), flush=True)
    if not o.stille:
        webbrowser.open("http://" + host)
    try:
        server.serve_forever()
    except KeyboardInterrupt:
        pass


if __name__ == "__main__":
    main()
