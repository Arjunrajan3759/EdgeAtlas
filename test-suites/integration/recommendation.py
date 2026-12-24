"""P8 local release and recommendation probes, excluding any external endpoint."""
from seed_fixture import *
from statistics import median
from pathlib import Path
assert project.startswith("eap8")
def evaluate(status=200,**args):
    return guest.call("Evaluate",status,service="Recommendation",version=1,**args)
def group(response,index=0):
    return response["groups"][index].get("items",[])
def totals(response):
    return [x.get("total",0) for x in response["groups"]]
def browser(stage):
    directory=Path(os.getenv("P8_CAPTURE","docs/evidence/P8")).resolve()
    directory.mkdir(parents=True,exist_ok=True)
    print(run("docker","run","--rm","--network",project+"_default",
        "-v",str(directory)+":/captures","-v",os.path.abspath("test-suites/integration/recommendation.cjs")+":/web/recommendation.cjs:ro",
        project+"-browser","node","recommendation.cjs",stage))

initial=evaluate()
assert initial["releaseId"]==release["release"] and sum(totals(initial))==32
assert all("score" not in row for row in group(initial))
payload=json.loads(base64.b64decode(initial["replay"]))
assert payload["Request"]["Weights"]==[30,25,20,15,10] and len(payload["Candidates"])==32
assert payload["Release"]==initial["releaseId"] and payload["Request"]["Version"]==1
assert not any(x in str(payload) for x in (admin,actor["id"],password))
print("P8-T05 seed",totals(initial),"unranked, replay release",initial["releaseId"],"default weights",payload["Request"]["Weights"])
for bad in [-1,101,0,"NaN","Infinity","-Infinity"]:
    evaluate(400,weights={"performance":bad})
evaluate(400,minimumPrice="100",budget="99")
evaluate(400,host="Unspecified")
evaluate(400,page={"size":101})
assert evaluate(400,releaseId="00000000-0000-4000-8000-000000000000")["code"]=="failed_precondition"
print("P8-T05 invalid weights, nonfinite, empty range, incomplete host, page 101 and stale release denied")
browser("seed")
sql(Path("database/fixtures/p7.sql").read_text())
mixed=evaluate()
print("P8-T07 dropped",mixed["criteria"][0])
assert mixed["criteria"][0]["inactiveReason"].startswith("Incompatible")
assert totals(evaluate(maximumWatts="10"))==[0,45,0]
assert totals(evaluate(standalone=True))==[44,0,1]
assert totals(evaluate(host="Pi",connector="M.2",protocol="PCIe"))==[0,45,0]
assert totals(evaluate(minimumBytes="8589934592",interfaces=["CSI","USB"]))==[4,41,0]
assert totals(evaluate(minimumSpeed="40",precision="INT8",scope="board",sparsity="dense"))==[5,40,0]
browser("mixed")
print("P8-T02/03/04 45 variants, 45 unknown strict caps, 1 host exclusion, 4 RAM + port matches, 5 matching INT8 dense readings")
if os.getenv("P8_LOAD")=="1":
    from ranking_load import measure
    measure()
sql(Path("database/fixtures/p8.sql").read_text())
weights=dict(performance=60,affordability=40)
for budget,expected in [("",[("B","60"),("C","60"),("A","40")]),("30000",[("B","60"),("A","40")])]:
    for size in [20,1]:
        actual=[]
        for index in range(1,(len(expected)+size-1)//size+1):
            response=evaluate(weights=weights,budget=budget,page={"number":index,"size":size})
            assert totals(response)==[len(expected),0,3-len(expected)]
            actual.extend((x["model"],x["score"]) for x in group(response))
        assert actual==expected,actual
        print("P8-T01 INR cap",budget or "none","page",size,actual)
trade=group(evaluate(weights=weights))[1]
assert trade["advantage"] and trade["tradeOff"] and trade["contributions"][0]["evidence"][0]["url"].endswith("/C")
print("P8-T07",trade["advantage"],trade["tradeOff"])
assert totals(evaluate(minimumSpeed="61"))==[0,0,3]
assert totals(evaluate(minimumSpeed="60"))==[1,0,2]
browser("golden")
samples=[]
for _ in range(32):
    start=time.perf_counter()
    assert totals(evaluate(weights=weights))==[3,0,0]
    samples.append((time.perf_counter()-start)*1000)
print("HTTPS worksheet 32 fresh serial calls median %.2f ms p95 %.2f ms"%(median(samples),sorted(samples)[30]))
print("Recommendation HTTPS and rendered checks passed")
