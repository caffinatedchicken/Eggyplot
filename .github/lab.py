import json, sys, time, urllib.request as u
B="http://127.0.0.1:3691"; H={"X-Eggy":"1","Origin":B}
n=int(sys.argv[2])
def post(w,d):
    try: return u.urlopen(u.Request(B+"/api/"+w,json.dumps(d).encode(),H),timeout=1800).read().decode()
    except Exception as e: return getattr(e,"read",lambda:str(e).encode())().decode()
def show(k,s):
    for x in s.split("\n"): print("OUT",sys.argv[1],n,k,x,flush=True)
for i in range(3):
    for l,who,idea in (("da",["Pothovedet","Evil Grog","Grog"],"Nogen har spist brownien"),("en",["Stoner Dave","Evil Grog","Grog"],"Someone ate the brownie")):
        t=time.time(); v=[json.loads(x) for x in post("skriv",{"lang":l,"who":who,"idea":idea,"lines":14,"memory":True}).splitlines() if x]
        a=any("again" in x for x in v); k=f"{l}{i}"
        show(k,f"== again={a} {time.time()-t:.0f}s "+str([x["error"] for x in v if "error" in x])); 
        x="".join(x.get("text","") for x in v); show(k,x)
        show(k,"CHECK "+post("tjek",{"lang":l,"who":who,"text":x}))
if n==1:
    r=json.loads(post("forbered",{"lang":"da","who":["Grog","Brian"],"idea":"Grog har fået en lyserød tutu"})); show("LIVE",json.dumps(r,ensure_ascii=False)); 
    if "plan" in r:
        for x in post("lev",{"lang":"da","who":["Grog","Brian"],"idea":"","plan":r["plan"],"lines":8}).splitlines():
            x=json.loads(x); show("LIVE",(x.get("piece") or x.get("error") or "").strip()+"  <<"+x.get("thought","")+">>")
