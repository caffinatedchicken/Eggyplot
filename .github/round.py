import json, time, urllib.request as u
B="http://127.0.0.1:3691"; H={"X-Eggy":"1","Origin":B,"Content-Type":"application/json"}
def post(w,d):
    try: return u.urlopen(u.Request(B+"/api/"+w,json.dumps(d).encode(),H),timeout=900).read().decode()
    except Exception as e: return getattr(e,"read",lambda:str(e).encode())().decode()
for n,(l,who,k,idea) in enumerate([
 ("en",["Brian"],8,'Brian reads an advert for PostMaybe with complete seriousness. First: "This programme is sponsored by PostMaybe." Then he explains the service too thoroughly, so it gets worse and worse. Last the slogan: "It\'s out there." Igor has waited for a parcel since February. It is somewhere, and they are working to narrow down the area.'),
 ("da",["Brian"],8,'Brian læser en reklame for PostNok højt med fuldstændig alvor. Først: "Denne udsendelse er sponsoreret af PostNok." Så forklarer han tjenesten for grundigt, så det bliver værre og værre. Til sidst sloganet: "Den kommer nok." Igor har ventet på en pakke siden februar. Den befinder sig et sted, og de arbejder på at indsnævre området.'),
 ("en",["Grog","Trog","Keith"],12,"Grog orders food from Uber Eats and the courier never comes"),
 ("en",["Igor","Brian"],12,"Igor asks PostMaybe about the parcel"),
 ("da",["Igor","Brian"],12,"Igor ringer til PostNord om pakken"),
 ("da",["Grog","Trog"],12,"Trog vil låne penge i Elgiganten til en brødrister")]):
    t=time.time(); ls=[json.loads(x) for x in post("skriv",{"lang":l,"who":who,"idea":idea,"lines":k,"memory":True}).splitlines() if x]
    print("OUT",n,l,"==",idea[:60],f"{time.time()-t:.0f}s")
    for x in "".join(x.get("text","")+x.get("error","") for x in ls if x.get("text") or x.get("error")).split("\n"): print("OUT",n,x,flush=True)
