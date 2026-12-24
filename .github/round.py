import json, time, urllib.request as u
B="http://127.0.0.1:3691"; H={"X-Eggy":"1","Origin":B,"Content-Type":"application/json"}
def post(w,d):
    try: return u.urlopen(u.Request(B+"/api/"+w,json.dumps(d).encode(),H),timeout=900).read().decode()
    except Exception as e: return getattr(e,"read",lambda:str(e).encode())().decode()
def show(k,s):
    for l in s.split("\n"): print("OUT",k,l,flush=True)
for n,(who,idea) in enumerate([(["Grog","Trog","Nørden"],"Det sner, og de skal rydde fortovet foran studiet"),(["Trog","Evil Grog"],"De har fået en ny kaffemaskine")]):
    t=time.time(); r=json.loads(post("skaevt",{"who":who,"idea":idea})); show(f"{n}skaev",json.dumps(r,ensure_ascii=False).replace('", "','"\n"')); show("time",f"{time.time()-t:.0f}")
    th=r.get("thoughts") or ["-"]
    ls=[json.loads(x) for x in post("skriv",{"who":who,"idea":idea+"\nSkæv tanke: "+th[0],"lines":12}).splitlines() if x]
    show(f"{n}scene","".join(x.get("text","")+x.get("error","") for x in ls))
