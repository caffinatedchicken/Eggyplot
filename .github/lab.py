import json, sys, time, urllib.request as u
B="http://127.0.0.1:3691"; H={"X-Eggy":"1","Origin":B}
l,n=sys.argv[1],int(sys.argv[2]); T=lambda d,e: e if l=="en" else d
def post(w,d):
    try: return u.urlopen(u.Request(B+"/api/"+w,json.dumps({"lang":l,**d}).encode(),H),timeout=1800).read().decode()
    except Exception as e: return getattr(e,"read",lambda:str(e).encode())().decode()
def show(k,s):
    for x in s.split("\n"): print("OUT",l,n,k,x,flush=True)
K=T("Nørden","Keith")
who,idea=[(["Grog","Brian"],None),(["Grog","Trog",K],T("Nogen har drukket af Nørdens særlige kop","Someone drank from Keith's special cup")),(["Igor","Brian"],T("Pakken fra PostNord er kommet, men det er den forkerte","The parcel from PostMaybe has come, but it is the wrong one"))][n]
if idea: r=json.loads(post("forbered",{"who":who,"idea":idea,"memory":True})); show("PLAN",json.dumps(r,ensure_ascii=False,indent=1)); p=r.get("plan")
else: p={"place":T("Studiet, en halv time før udsendelsen. Grog plejer at løfte bænken nu. I dag sidder han på den.","The studio, half an hour before the show. Grog usually lifts the bench now. Today he is sitting on it."),"events":[T("Telefonen i studiet ringer to gange og holder op.","The studio phone rings twice and stops."),T("Grogs gamle shaker triller ud fra under bænken. Der står TROG på den.","Grog's old shaker rolls out from under the bench. It says TROG on it.")],"cast":[
 {"name":"Grog","today":T("Træt og stille.","Tired and quiet."),"wants":T("Få Brian til at blive siddende lidt.","Get Brian to stay a while."),"hides":T("Han savner sin bror Trog. De skændtes om en shaker for tre uger siden.","He misses his brother Trog. They argued about a shaker three weeks ago.")},
 {"name":"Brian","today":T("Rolig, men lidt urolig indeni.","Calm, but a little uneasy inside."),"wants":T("Få Grog til selv at ringe til Trog.","Get Grog to phone Trog himself."),"hides":T("Trog ringede til ham i går og spurgte, om Grog har det godt. Brian lovede at tie om opkaldet.","Trog phoned him yesterday and asked if Grog is all right. Brian promised not to tell.")}]}
if p:
    t=time.time(); v=[json.loads(x) for x in post("lev",{"who":who,"idea":idea or "","plan":p,"lines":12,"memory":True}).splitlines() if x]
    for x in v:
        if "piece" in x: show("LIVE",x["piece"].strip()+("   <<"+x["thought"]+">>" if x.get("thought") else ""))
        if "error" in x: show("ERR",x["error"])
    show("TIME",f"{time.time()-t:.0f}s")
