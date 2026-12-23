"""Real TLS requests to a disposable P7 stack. No external browser traffic."""
from seed_fixture import *
from statistics import median
assert project.startswith("eap7")
def search(status=200,**body):
    return guest.call("ListVariants",status,service="Catalogue",**body)
def compare(indices,status=200,**body):
    return guest.call("Compare",status,service="Comparison",selections=[{"id":uid(i)} for i in indices],**body)
def uid(i):
    return "70000000-0000-4000-8000-0000000000%02d"%i
def ids(result):
    return [x["id"] for x in result.get("products",[])]
real=search(page={"size":100})
assert set(ids(real))=={x["id"] for x in items}
assert len(real["makers"])==5 and all(x["sources"] for x in real["products"])
print("Published catalogue",real["total"],"manufacturers",len(real["makers"]))
sql(Path("database/fixtures/p7.sql").read_text())
head=search()["releaseId"]
for q,expected in [("asTER",range(1,45,2)),("optic",range(1,46)),("Lens 01",[1,2]),("   eAGLe  03 ",[3]),("ENS 22",[43,44]),("px-06",[6])]:
    got=ids(search(query=q,page={"size":100}))
    assert got==list(map(uid,expected)),(q,got)
    print("P7-T01",q,"expected=actual suffixes",list(expected))
filters=dict(makers=["ASTER","birch"],minimumBytes="8589934592",interfaces=["USB","CSI"])
assert ids(search(**filters))==list(map(uid,[1,2,3]))
print("P7-T01 AND/OR",ids(search(**filters)))
pages=[ids(search(page={"number":i})) for i in (1,2,3)]
assert list(map(len,pages))==[20,20,5] and sum(pages,[])==list(map(uid,range(1,46)))
prices=ids(search(sort="price",page={"size":100}))
assert prices==list(map(uid,[*range(21,41),*range(1,21),*range(41,46)]))
print("P7-T02 name ties 01..45 /20/20/5 price ties 21..40 01..20 unknown 41..45")
for n in range(1,6):
    result=compare(range(1,n+1),200 if 2<=n<=4 else 400)
    if 2<=n<=4: assert ids(result)==list(map(uid,range(1,n+1)))
compare([1,1],400)
compare([1,99],404)
guest.call("Compare",404,service="Comparison",selections=[{"id":uid(1)},{"id":items[0]["id"]}])
pair=compare([1,2])
guest.call("Compare",400,service="Comparison",selections=[{"id":uid(1),"profileId":pair["profiles"][1]},{"id":uid(2)}])
print("P7-T03 accepted 2/3/4; 400 for 1/5/duplicates/foreign mode; 404 for missing/previous release")
assert pair["efficiencies"]==["4.0000"]*2 and pair["costs"]==["2.5000"]*2
for i in range(3,9):
    bad=compare([1,i])
    assert "efficiencies" not in bad and bad["omission"]
    if i>3: assert "costs" not in bad
print("P7-T04 40 FPS / 10 W = 4 FPS/W; zero W, precision, sparsity, scope, mode and shape excluded")
times=[]
for _ in range(32):
    start=time.perf_counter()
    assert search(query="Lens")["total"]==45
    times.append(1000*(time.perf_counter()-start))
print("Initial search HTTPS ms (32 serial, fresh connections) median %.2f p95 %.2f"%(median(times),sorted(times)[30]))
capture=Path(os.getenv("P7_CAPTURE","docs/evidence/P7")).resolve()
capture.mkdir(parents=True,exist_ok=True)
assert not (capture/"ready").exists()
cmd=["docker","run","--rm","--network",project+"_default","-v",str(capture)+":/captures","-v",os.path.abspath("test-suites/integration/discovery.cjs")+":/web/discovery.cjs:ro",project+"-browser","node","discovery.cjs"]
with subprocess.Popen(cmd,stdout=subprocess.PIPE,text=True) as proc:
    changed=False
    for line in proc.stdout:
        print(line.strip())
        if line.strip()!="publish-now":continue
        old=next(x for x in public() if x["id"]==uid(1))
        board=dict(old["board"],amount="12",observed=datetime.now(timezone.utc).isoformat().replace("+00:00","Z"),ai="Inference",value="12",scope="chip",unit="TOPS")
        new=publish(draft(board,old))
        assert head!=new["release"]
        assert compare([1,2],400,releaseId=head)["code"]=="failed_precondition"
        snapshot=compare([1,2])
        assert snapshot["releaseId"]==new["release"]
        assert snapshot["products"][0]["price"]["amount"]=="12.0000"
        assert snapshot["products"][1]["revisionId"]==pair["products"][1]["revisionId"]
        changed=True
        print("P7-T06 releases",head,new["release"],"stale pin 400 failed_precondition")
        (capture/"ready").touch()
    assert proc.wait()==0 and changed
(capture/"ready").unlink(missing_ok=True)
print("P7 6/6")
