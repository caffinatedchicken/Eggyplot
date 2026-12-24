import json, sys, time, urllib.request as u
B="http://127.0.0.1:3691"; H={"X-Eggy":"1","Origin":B}
def post(w,d): return u.urlopen(u.Request(B+"/api/"+w,json.dumps(d).encode(),H),timeout=1800).read().decode()
l=sys.argv[1]; K={"da":"Nørden","en":"Keith"}[l]; idea={"da":"Spiller matador","en":"Playing Monopoly"}[l]
for i in range(4):
    t=time.time(); v=[json.loads(x) for x in post("skriv",{"lang":l,"who":["Evil Grog","Grog",K,"Trog"],"idea":idea,"lines":14,"memory":True}).splitlines() if x]
    print("OUT",l,sys.argv[2]+str(i),"==",any("again" in x for x in v),f"{time.time()-t:.0f}s",[x["error"] for x in v if "error" in x],flush=True)
    for x in "".join(x.get("text","") for x in v).split("\n"): print("OUT",l,sys.argv[2]+str(i),x,flush=True)
