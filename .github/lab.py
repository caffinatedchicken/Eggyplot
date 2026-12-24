import json, os, sys, time, urllib.request as u
B="http://127.0.0.1:3691"; H={"X-Eggy":"1","Origin":B}
def post(w,d):
    try: return u.urlopen(u.Request(B+"/api/"+w,json.dumps(d).encode(),H),timeout=1800).read().decode()
    except Exception as e: return getattr(e,"read",lambda:str(e).encode())().decode()
l=sys.argv[1]; big="9b" in os.environ["MODEL"]; T=lambda d,e: e if l=="en" else d
def show(k,s):
    for x in s.split("\n"): print("OUT",os.environ["MODEL"],l,k,x,flush=True)
ideas=[(["Al Norm","Grog","Trog"],T("Al Norm vil vide, hvem der har købt en kano","Al Norm wants to know who bought a canoe")),(["Al Norm","Brian","Grog"],T("Kuglepennen er væk, og klokken er næsten fire","The pen is gone and it is almost four o'clock"))]
for i,(who,idea) in enumerate(ideas*(1 if big else 2)):
    if big:
        p=json.loads(post("forbered",{"lang":l,"who":who,"idea":idea,"memory":True})); show(i,json.dumps(p,ensure_ascii=False)[:900]); r=post("lev",{"lang":l,"who":who,"idea":idea,"plan":p.get("plan"),"lines":10,"memory":True})
    else: r=post("skriv",{"lang":l,"who":who,"idea":idea,"lines":10,"memory":True})
    v=[json.loads(x) for x in r.splitlines() if x]; show(i,"".join(x.get("text","")+x.get("error","") for x in v)); show(i,"---")
