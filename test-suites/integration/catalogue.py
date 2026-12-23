"""Disposable seed rehearsal followed by isolated synthetic edits."""
from https_fixture import *
from collections import Counter
from datetime import datetime, timedelta, timezone
from pathlib import Path
assert project.startswith("eap6")
assert sql("select count(*) from account")=="0"
guest=Client()
for email in (admin,a):
    guest.call("Register",email=email,password=password)
    guest.call("Verify",token=mailbox(email,"verify"))
compose("exec","-T","postgres","psql","-XAt","-v","ON_ERROR_STOP=1","-v","email="+admin,"-U","edge",data=Path("scripts/first-admin.sql").read_text())
editor,tab,member=Client(),Client(),Client()
actor=editor.login(admin)
tab.login(admin)
person=member.login(a)
def rpc(method,client=editor,status=200,**args):
    return client.call(method,status,service="Administration",**args)
def public(**args):
    return rpc("Released",guest,**args).get("items",[])
def transition(method,edit,client=editor,status=200,**args):
    if method in ("ConfirmImport","Draft"):args.setdefault("key",secrets.token_hex(12))
    return rpc(method,client,status,id=edit["id"],version=edit["version"],reason="fixture "+method,**args).get("edit")
def draft(board,previous=None):
    if previous:return transition("Draft",previous,board=board)
    return rpc("Draft",board=board,key=secrets.token_hex(12),reason="fixture draft")["edit"]
def publish(edit):
    return transition("Publish",transition("Review",edit))
seed=Path("database/seeds/catalogue.csv").read_text()
header,*lines=seed.splitlines()
preview=rpc("PreviewImport",csv=seed)["edit"]
assert preview["state"]=="preview",preview.get("issues")
batch=transition("ConfirmImport",preview,key="reviewed-seed")
assert batch==transition("ConfirmImport",preview,key="reviewed-seed")
assert batch["jobId"] and not public()
release=publish(batch)
items=public()
assert len(items)==len({x["id"] for x in items})==len(lines)>=30
makers=Counter(x["board"]["maker"] for x in items)
classes=Counter(x["board"]["category"] for x in items)
assert len(makers)>=5 and len(classes)==5
for item in items:
    b=item["board"]
    assert all(b[k] for k in ["maker","family","model","category","host","lifecycle","profile","ai","url","retrieved","title","section"])
    assert b["url"].startswith("https://") and ".invalid" not in b["url"]
    assert item["metricState"]=="known" and b["unit"]=="TOPS"
assert sql("""select count(*) from revision r where reviewer is null or reviewed is null or host_required is null
 or exists (select from unnest(array['maker','family','model','category','host','lifecycle','profile','ai','ai.peak']) k
 where not exists (select from fact f where f.revision_id=r.id and f.path=k))""")=="0"
assert sql("""select count(*) from fact f where not exists (select from evidence e join source s on e.source_id=s.id
 where e.fact_id=f.id and e.original<>'' and s.retrieved<=now() and s.title<>'' and s.url like 'https://%')""")=="0"
print("T01",len(items),dict(makers),dict(classes),"dated facts",sql("select count(*) from fact"),"unlinked 0")
print("Seed",release["release"],"history",batch["id"])
assert "duplicate" in str(rpc("PreviewImport",csv=seed)["edit"]["issues"])
# No synthetic row above this point.
b=dict(maker="Fixture",family="Testing",model="Private Sample",part="X1",category="sbc",lifecycle="unknown",profile="Base",ai="Neural inference",value="12",unit="TOPS",scope="chip",url="https://maker.invalid/chip",title="Fixture",section="Table",retrieved="2026-01-01T00:00:00Z")
incomplete=draft(b)
assert "host" in str(incomplete["issues"])
transition("Review",incomplete,status=400)
assert len(public())==len(items)
b["host"]="false"
resolved=draft(b,incomplete)
ready=transition("Review",resolved)
transition("Publish",ready,member,403)
transition("Publish",ready,guest,401)
transition("Publish",ready,editor,403,proof=False)
assert len(public())==len(items)
transition("Publish",ready)
def sample():
    matches=[x for x in public() if x["board"]["maker"]=="Fixture"]
    assert len(matches)==1
    return matches[0]
visible=sample()
transition("Archive",visible)
assert len(public())==len(items)
old=rpc("Audit",id=ready["id"],version=ready["version"])["history"][0]
assert old["boards"][0]["url"]==b["url"]
assert sql("select count(*) from listing where revision_id='"+visible["revision"]+"'")=="1"
print("T02 missing host -> false, published once, archived, historical URL retained",b["url"],b["retrieved"])
b.update(otherValue="14",otherUrl="https://rival.invalid/chip",otherDate=b["retrieved"])
review=transition("Review",draft(b))
def race(client):
    try:
        transition("Publish",review,client)
        return 200
    except AssertionError as e:
        return e.args[0][1]
with concurrent.futures.ThreadPoolExecutor(2) as pool:
    assert sorted(pool.map(race,[editor,tab]))==[200,409]
disputed=sample()
assert disputed["metricState"]=="disputed" and not disputed["board"].get("value") and "rival" not in str(public())
assert sql("""select count(distinct e.source_id) from evidence e join fact f on f.id=e.fact_id
 join measurement m on m.fact_id=f.id where f.state='disputed' and m.value is null and f.normalized is null""")=="2"
print("T03 two sessions 200/409, disputed ai.peak 12 vs 14 TOPS",b["url"],b["otherUrl"],b["otherDate"])
valid=lines[0].replace("NVIDIA,","Synthetic,").replace("Developer Kit 64GB,,","Development,X2,")
bad=valid.replace("Development","Another").replace("TOPS","LBS")
mixed=rpc("PreviewImport",csv="\n".join([header,valid,bad]))["edit"]
assert "duplicate" in str(mixed) and "unsupported unit" in str(mixed) and not mixed.get("id")
rpc("PreviewImport",status=429,csv=header+"\n"+(valid+"\n")*501)
rpc("PreviewImport",status=429,csv="x"*(2**21+1))
assert len(public())==len(items)+1
print("T04",mixed["issues"],"501 rows and 2097153 bytes rejected; repeated receipt returned same job")
def offer(days,currency,stock,price):
    when=datetime.now(timezone.utc)-timedelta(days=days)
    b.update(seller="Shop",bundle="board",country="IN",currency=currency,stock=stock,amount=price,offerUrl="https://shop.invalid/1",observed=when.isoformat().replace("+00:00","Z"))
    d=draft(b,sample())
    if days<0:
        transition("Review",d,status=400)
        return
    publish(d)
    assert len(public())==len(items)+1
    print("T05",currency,stock,price,b["observed"],"eligible",sample().get("eligibleOffer",False))
offer(-1,"INR","in","1")
offer(1,"USD","in","2")
assert not sample().get("eligibleOffer")
offer(1,"INR","out","3")
assert not sample().get("eligibleOffer")
offer(31,"INR","in","1")
assert sample()["stale"] and not sample().get("eligibleOffer")
offer(2,"INR","in","20")
offer(1,"INR","in","19.0001")
assert sample()["eligibleOffer"] and sample()["board"]["amount"]=="19.0001"
assert sql("select count(*) from variant")==str(len(items)+1)
editor.call("SetAccountStatus",id=person["id"],version=person["version"],role="member",active=False,reason="fixture suspension")
member.call("UpdateSettings",401,theme="dark")
rpc("Audit",guest,401)
events=rpc("Audit")["events"]
for action in ("access","publish","archive","review","confirm"):
    assert any(e["action"]==action and e["actor"]==actor["id"] and e["occurred"] and e["reason"] and e["changes"] for e in events)
draft(dict(b,model="UNPUBLISHED",part="X3"))
assert all(t not in str(public()) for t in ("UNPUBLISHED","rival.invalid",actor["id"],admin))
print("T06 member 403 guest 401 missing proof 403 suspended 401; audited, public redaction verified")

print(run("docker","run","--rm","-i","--network",project+"_default","-v",os.path.abspath("test-suites/integration/catalogue.cjs")+":/web/catalogue.cjs:ro",project+"-browser","node","catalogue.cjs",data=password))
