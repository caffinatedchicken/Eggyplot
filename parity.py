"""Runs the exe and eggyplot.py side by side with a pretend brain, asks both the
same things, and stops at the first answer that differs.

    go build -o out/eggyplot-go . && python parity.py out/eggyplot-go
"""
import difflib
import http.client
import http.server
import json
import pathlib
import re
import shutil
import subprocess
import sys
import tempfile
import threading
import time

HERE = pathlib.Path(__file__).resolve().parent
asked, dialect, answer = [], "ollama", ""


class Brain(http.server.BaseHTTPRequestHandler):
    def log_message(self, *a):
        pass

    def reply(self, code, b):
        self.send_response(code)
        self.send_header("Content-Length", str(len(b)))
        self.end_headers()
        self.wfile.write(b)

    def do_GET(self):
        if self.path == "/api/tags" and dialect == "ollama":
            self.reply(200, b'{"models":[{"name":"nomic-embed"},{"name":"qwen"},{"name":"big"}]}')
        elif self.path == "/v1/models":
            self.reply(200, b'{"data":[{"id":"text-embed"},{"id":"qwen"}]}')
        else:
            self.reply(404, b"{}")

    def do_POST(self):
        b = json.loads(self.rfile.read(int(self.headers["Content-Length"])))
        asked.append((self.path, b))
        if answer == "400" and ("think" in b or "reasoning_effort" in b or "format" in b or "response_format" in b):
            return self.reply(400, b"no switches")
        if answer == "500":
            return self.reply(500, b"  too hot ")
        out = b""
        text = "GROG (sur): x" if answer == "400" else answer
        if isinstance(answer, list):  # one after another, for the living scene
            text = answer[(len(asked) - 1) % len(answer)]
        for i in range(0, len(text), 7):
            s = text[i:i + 7]
            out += (json.dumps({"message": {"content": s}}) + "\n" if dialect == "ollama" else "data: " + json.dumps({"choices": [{"delta": {"content": s}}]}) + "\n\n").encode()
        self.reply(200, out + (b"" if dialect == "ollama" else b"data: [DONE]\n"))


brain = http.server.ThreadingHTTPServer(("127.0.0.1", 0), Brain)
threading.Thread(target=brain.serve_forever, daemon=True).start()
BRAIN = "http://127.0.0.1:%d" % brain.server_port


def call(port, method, path, body=None, headers=None):
    c = http.client.HTTPConnection("127.0.0.1", port, timeout=30)
    h = {"X-Eggy": "1", "Origin": "http://127.0.0.1:%d" % port, "Accept-Language": "da-DK"}
    h.update(headers or {})
    c.request(method, path, body if isinstance(body, bytes) or body is None else json.dumps(body).encode(), h)
    r = c.getresponse()
    return r.status, r.read().decode()


def plain(status, text):
    """What must be equal: everything but the clock and the folder."""
    if status in (403, 404):
        return status
    try:
        v = [json.loads(x) for x in text.strip().split("\n")]
    except ValueError:
        return status, text

    def go(x):
        if isinstance(x, dict):
            return {k: go(y) for k, y in x.items() if k not in ("at", "folder") and y not in (None, "", False, 0, [])}
        return [go(y) for y in x] if isinstance(x, list) else x
    if v and all(set(x) <= {"piece", "text", "error", "again"} for x in v) and "name" not in text:  # pieces may be cut differently
        v = ["".join(x.get("piece", "") for x in v)] + [x for x in v if "piece" not in x]
    return status, go(v)


def main(exe):
    global answer, dialect
    root = pathlib.Path(tempfile.mkdtemp())
    run = {}
    for name, port in (("go", 3701), ("py", 3702)):
        d = root / name
        d.mkdir()
        if name == "go":
            cmd = [str(d / pathlib.Path(exe).name)]
            shutil.copy2(exe, d)
        else:
            for f in ("eggyplot.py", "index.html"):
                shutil.copy2(HERE / f, d)
            for f in ("da", "en"):
                shutil.copytree(HERE / f, d / f)
            cmd = [sys.executable, str(d / "eggyplot.py")]
        run[name] = [port, cmd + ["-port", str(port), "-stille"], None]

    def up(name):
        port, cmd, _ = run[name]
        run[name][2] = subprocess.Popen(cmd, stdout=subprocess.DEVNULL)
        for _ in range(60):
            try:
                return call(port, "GET", "/api/state")
            except OSError:
                time.sleep(.25)
        raise SystemExit(name + " did not start")

    def down():
        for r in run.values():
            r[2].kill()
            r[2].wait()

    n = 0

    def both(method, path, body=None, headers=None):
        nonlocal n
        got = []
        for name in ("go", "py"):
            asked.clear()
            a = plain(*call(run[name][0], method, path, body, headers))
            for _, b in asked:  # two equally good scenes may come in any order
                b["messages"][0]["content"] = sorted(b["messages"][0]["content"].split("---\n"))
            got.append((a, list(asked)))
        n += 1
        if got[0] != got[1]:
            x = [json.dumps(g, ensure_ascii=False, indent=1, sort_keys=True).split("\n") for g in got]
            print("DIFFERENT:", method, path, body, *difflib.unified_diff(*x, "go", "py", "", "", 1), sep="\n")
            raise SystemExit(1)
        return got[0]

    def post(what, /, **q):
        return both("POST", "/api/" + what, q)

    try:
        for name in run:
            up(name)
        page = [call(r[0], "GET", "/") for r in run.values()]
        assert page[0] == page[1] and page[0][0] == 200
        s = both("GET", "/api/state")[0][1][0]
        assert len(s["state"]["scripts"]) == 17 and s["lang"] == "da"
        both("GET", "/api/state", headers={"Accept-Language": "fr"})
        both("GET", "/api/hjerne?lang=en")
        for h in ({"Host": "evil.example"}, {"Origin": "https://evil.example"}, {"X-Eggy": ""}):
            assert both("POST", "/api/slet", {}, h)[0] == 403
        both("GET", "/api/state", headers={"Host": "evil.example"})
        both("GET", "/eggyplot.py")
        for b in (b"", b"x", b"[]", b'{"id":"x"}', b'{"who":[1]}', b'{"id":1.5}', b'{"id":null}'):
            both("POST", "/api/tjek", b)
        post("ukendt", lang="en")
        for a in ("ftp://x", "x", "http://", BRAIN + "/"):
            post("adresse", address=a, lang="en")
        both("GET", "/api/hjerne")

        for lang in ("da", "en"):
            key = {"da": "navn", "en": "name"}[lang]
            for t in ("Åse Ø", "../../ond", "CON", "🐔", "ase", "GROG", "a:b", "x" * 41, "Bo", "bo"):
                post("figur", lang=lang, text=key + ": " + t + "\nhvem: x")
            post("figur", lang=lang, text="nobody")
            post("figur", lang=lang, file="f-bo.txt", text=key + ": Bodil\nnoget\r\nmere")
            post("fyr", lang=lang, file="../samling.json")
            post("fyr", lang=lang, file="f-con.txt")
            post("minde", lang=lang, what=" Sofa af pizza ", who=["trog", "grog"], on=True)
            post("minde", lang=lang, what="Hemmelighed", who=["Brian"])
            post("minde", lang=lang, what="", who=["Brian"])
            post("minde", lang=lang, what="x", who=["Ingen"])
        both("GET", "/api/state")

        # Only two good scenes are left, so there are no dice in what the brain is told.
        for i in [x["id"] for x in s["state"]["scripts"]]:
            post("god", id=i)
        for lang in ("da", "en"):
            post("gem", lang=lang, text="GROG (sur): MIN\nBUD: x", idea="en  idé", who=["Grog"])
            post("gem", lang=lang, text="", who=[])
            last = post("gem", lang=lang, text="TROG (glad): LANG\n" * 90, title="æ" * 90, who=["Trog", "Grog"])[0][1][0]["id"]
            for i in (last, last - 1):
                post("god", id=i, on=True, lang=lang)
            post("gem", id=last - 1, lang=lang, text="GROG (sur): RETTET", who=["Grog"])
        both("GET", "/api/state")

        scenes = ["<think>hm</think>\n```\n**Grog** (meget sur!): FEMTEN -\n\nTROG: Facebooks og Google, GOOGLE. Googler.\n(Pause)\n[pause 1,5]\n[noget vælter]\nBud (træt): Skat, skat?\nLYDEN: En kasse.\nog så gik de\n```",
                  "Sound: a chair\ngrog (whispering): PostNord Uber Eats\nTROG [ANGRY]: Yes -\n(sfx: bell)\r\nÅSE Ø (glad): Grog's  ... —", "<think>only", "400", "500"]
        for dialect in ("ollama", "lm"):
            both("GET", "/api/hjerne")
            for lang in ("da", "en"):
                for answer in scenes:
                    r = post("skriv", lang=lang, who=["Grog", "trog"], idea="Facebook og google", lines=8, memory=True)
                post("skriv", lang=lang, who=["Grog"], idea="Skæv tanke: Crooked thought: FIST", lines=99, model="big")
                answer = "GROG (sur): Nej"
                post("skriv", lang=lang, who=["Grog"], idea="FIST", text="GROG (sur): Ja", change="gør ham sur")
                post("skriv", lang=lang, who=[])
                post("skriv", lang=lang, who=["Grog"], idea="ø" * 2001)
                post("skriv", lang=lang, who=["Grog", "Trog", "Brian", "Igor", "Evil Grog", "Bodil"])
                for answer in ('ok {"memories":[{"what":"Grog bestilte","who":["grog","Brian"],"open":true},{"what":"x","who":["Ingen"]},{"what":"","who":["Grog"]}]} slut', "nej", "}{"):
                    post("husk", lang=lang, who=["Grog", "Trog"], text="GROG: x")
                for answer in ('x {"thoughts":["Grog: a.  Altså b.","","' + "x" * 500 + '"]} y', "nej"):
                    post("skaevt", lang=lang, who=["Grog"], idea="te")
                    post("skaevt", lang=lang, who=["Grog"])
                for t in scenes[:2]:
                    post("tjek", lang=lang, who=["Grog"], text=t)
        assert "MIN" not in json.dumps(r) and any("RETTET" in json.dumps(x[1]) for x in r[1])

        plan = {"place": "Studiet", "events": ["[Telefonen ringer.]", " ", "Facebook er nede"], "cast": [
            {"name": "brian", "today": "rolig", "wants": "få Grog til at ringe", "hides": "Trog ringede i går og spurgte til Grog"}, {"name": "Ingen", "today": "x"}, {"name": "Grog", "hides": "savner Trog"}]}
        turns = [json.dumps(x, ensure_ascii=False) for x in (
            {"thought": "Google?", "feeling": "calm", "does": "Brian kigger på uret.", "says": "Klokken er tre, Grog."},
            {"thought": "x", "feeling": "SUR!", "does": "Grog løfter [bænken]", "says": "GROG (sur): Bænk god i dag.\nFacebook dum."},
            {"thought": "x", "feeling": "rolig", "does": "jeg kigger på uret", "says": "Trog ringede og spurgte til dig i går."},
            {"thought": "x", "feeling": "sad", "does": "", "says": "..."},
            {"thought": "x", "feeling": "", "does": "...", "says": "Klokken er tre, Grog!"},
            {"thought": "x", "feeling": "glad", "does": "I Put the cup down", "says": "\"Nej\""},
            {"thought": "x", "feeling": "sur", "says": "Hvor panter? Where panther?"}, {"thought": "x", "says": "Kop så lille. Cup so small."}, {"thought": "x", "says": "Serveren er oppe. The server is up."},
            {"thought": "", "feeling": "glad", "says": "Hvad siger Trog og Evil Grog til det med koppen?"})] + ["nej", '{"says":1}', "<think>x</think>{}"]
        for dialect in ("ollama", "lm"):
            for lang in ("da", "en"):
                for answer in (turns, turns[::-1], turns[2:], "400"):
                    for who in (["Grog", "Brian"], ["Evil Grog", "Grog", "Trog", "Brian"], ["Brian", "Trog", "Grog"]):
                        r = post("lev", lang=lang, who=who, idea="FIST", lines=12, plan=plan, memory=who[0] == "Brian")
                        assert "text" in json.dumps(r[0]), r[0]
                    post("lev", lang=lang, who=["Grog", "Brian"], idea="Uber Eats PostNord")
                for answer in ("500", "<think>only", "nej"):
                    post("lev", lang=lang, who=["Grog", "Brian"], plan=plan, lines=4)
                    post("forbered", lang=lang, who=["Grog", "Brian"])
                for answer in (json.dumps(plan), "x " + json.dumps(plan) + " y", '{"place":"x","cast":[{"name":"Grog"}]}', '{"cast":"x"}', '{"cast":[{"name":"Grog","today":1}]}', "{}", "400"):
                    post("forbered", lang=lang, who=["Grog", "Brian"], idea="Facebook", memory=True)
                story = "Grog så på koppen.\nDer var stille.\nHvor er panter?\nHan gik.\nIngen sagde noget.\nSå kom Google.\nSlut."
                scene = json.dumps({"lines": [{"who": "pause"}, {"who": "Grog", "feeling": "sur", "says": "Google [dum] i dag."}, {"who": "pause", "says": ""}, {"who": "pause"},
                    {"who": "sound", "says": "a bell"}, {"who": "lyd", "says": "en klokke"}, {"who": "grog", "feeling": "x", "says": "Google dum i dag!"}, {"who": "Ingen", "says": "x"}, {"who": 1}, {"who": "Trog", "says": "\"Nej.\""}]})
                twice = json.dumps({"lines": [{"who": "Grog", "says": x} for x in ("Hvor panter?", "Kop så lille.", "Where panther?", "Cup so small.", "Grog sidde ned nu.")]})
                for answer in ([story, twice], [story, scene], [story, scene[:-60]], [story, "nej"], [story, story], ["Hej", scene], ["GROG (sur): a\nog så\nGROG (sur): b", scene], [story, scene[:120]], [story, scene.replace("Nej.", "RETTET"), scene], [story, scene.replace("Nej.", "Grog!")], [story, scene.replace("Nej.", "TROG (sur): Nej [du].")],
                               ["GROG (sad): Grog (sur): a b\n[TROG]: c\n[lyd: GROG: d]\n[sound: bell: x]\n[Trog (glad)]: e\nTROG: TROG: TROG: f"]):
                    post("skriv", lang=lang, who=["Grog", "Trog"], idea="FIST", lines=8)
                for who in ([], ["Grog"], ["Grog", "Trog", "Brian", "Igor", "Evil Grog"]):
                    post("lev", lang=lang, who=who)
                    post("forbered", lang=lang, who=who)
                post("lev", lang=lang, who=["Grog", "Brian"], plan={"place": "ø" * 6001})
                for t in ("[gør: Grog går]\n(Happens: x)\n[does something]", ):
                    post("tjek", lang=lang, who=["Grog"], text=t)
                    answer = t
                    post("skriv", lang=lang, who=["Grog"], idea="FIST")
        for b in ({"plan": []}, {"plan": {"cast": [1]}}, {"plan": {"events": [1]}}, {"plan": {"place": 1}}, {"plan": None}):
            both("POST", "/api/tjek", b)

        post("bibel", lang="en", text="Google Maps = Goggle Laps\r\nGoogle = Goggle | x\n# no = x\n = FIST | More.\nrod")
        answer = "GROG (sur): Google Maps, Googles, FIST"
        post("skriv", lang="en", who=["Grog"], idea="google maps")
        post("sprog", lang="en")
        post("luk", id=16)
        post("slet", id=3)
        before = both("GET", "/api/state")
        assert before[0][1][0]["lang"] == "en"

        # Pack it up, and bring a copy in.
        kopi = both("GET", "/api/kopi")[0][1][0]
        assert len(kopi["scripts"]) > 10 and "Grog" in str(kopi["figures"])
        extra = {**kopi, "scripts": kopi["scripts"] + [{"text": "GROG (sur): NY", "who": ["Grog"], "lang": "en", "good": True}, {"text": " "}, {"text": "x" * 100001}],
                 "memories": [{"what": "Ny ting", "who": ["Grog"], "open": True}, {"what": "uden nogen"}, {"what": "y" * 301, "who": ["Grog"]}],
                 "figures": {"da": ["navn: Ny\nhvem: x", "navn: Brian\nhvem: rettet", "ingen", "navn: ../x"], "en": None, "fr": ["name: No"]}, "bibles": {"da": "A = B", "en": "C = D"}}
        for c in (extra, extra, kopi, None, [], {}, {"eggyplot": 2}, {"eggyplot": 1}, {"eggyplot": "1"}, {"eggyplot": 1, "scripts": [1]}, {"eggyplot": 1, "scripts": [{"who": [1]}]}, {"eggyplot": 1, "bibles": {"da": 1}}, {"eggyplot": 1, "memories": {}}):
            post("hentind", lang="en", copy=c)
        for b in (b"[]", b"nej"):
            both("POST", "/api/hentind", b)
        both("GET", "/api/kopi")
        before = both("GET", "/api/state")

        # Swap the folders: each must be able to go on where the other left off.
        down()
        (root / "go/eggyplot-data").rename(root / "x")
        (root / "py/eggyplot-data").rename(root / "go/eggyplot-data")
        (root / "x").rename(root / "py/eggyplot-data")
        for name in run:
            up(name)
        assert both("GET", "/api/state") == before
        down()

        # A damaged collection must be left alone.
        f = root / "py/eggyplot-data/samling.json"
        f.write_bytes(b"{broken")
        p = subprocess.Popen(run["py"][1], stdout=subprocess.DEVNULL)
        time.sleep(3)
        p.kill()
        assert f.read_bytes() == b"{broken"
        v = [re.search(r'(?:const version|VERSION) = "([\d.]+)"', (HERE / x).read_text("utf-8"))[1] for x in ("version.go", "eggyplot.py")]
        assert v[0] == v[1], v
        print("Alike in", n, "questions")
    finally:
        for r in run.values():
            if r[2]:
                r[2].kill()


main(sys.argv[1])
