"""Disposable seed rehearsal followed by isolated synthetic edits."""
from https_fixture import *
from collections import Counter
from datetime import datetime, timedelta, timezone
from pathlib import Path
assert project.startswith(("eap6","eap7","eap8"))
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
