"""N1 ranking workload. Run only inside the local P8 harness."""
import concurrent.futures
import http.client
import json
import math
import os
import ssl
import threading
import time
from https_fixture import port, project, compose, run

def measure():
    assert project.startswith("eap8") and len(project)==16
    targets=compose("ps","-q","api","postgres","redis").splitlines()+[project+"-tls"]
    assert len(targets)==4
    print("N1 local Linux AMD64 logical CPUs",os.cpu_count(),"clients 10, 45 variants, 15 s warmup, 60 s sample")
    lock=threading.Barrier(11)
    start=0
    def worker():
        c=http.client.HTTPSConnection("localhost",port,timeout=6,context=ssl._create_unverified_context())
        samples=[]
        failures=[]
        bodies=[json.dumps({"version":1,"page":{"number":1,"size":20},"weights":{"performance":30,"efficiency":25,"affordability":cost,"memory":15,"software":10}}) for cost in (5,10,20,40,80)]
        request=0
        lock.wait()
        while True:
            before=time.monotonic()
            elapsed=before-start
            if elapsed>=75:break
            try:
                c.request("POST","/rpc/edgeatlas.v1.RecommendationService/Evaluate",bodies[request%len(bodies)],{"Content-Type":"application/json","Connect-Protocol-Version":"1"})
                request+=1
                response=c.getresponse()
                raw=response.read()
                latency=(time.monotonic()-before)*1000
                if response.status!=200 or json.loads(raw)["groups"][0].get("total")!=45:
                    failures.append((response.status,round(elapsed,2),round(latency,2),response.getheader("x-request-id")))
                elif elapsed>=15:
                    samples.append(latency)
            except Exception as err:
                failures.append(type(err).__name__)
                c.close()
            if len(failures)>5:break
        c.close()
        return samples,failures
    with concurrent.futures.ThreadPoolExecutor(max_workers=10) as pool:
        futures=[pool.submit(worker) for _ in range(10)]
        start=time.monotonic()
        lock.wait()
        for offset in (20,45,65):
            time.sleep(max(0,start+offset-time.monotonic()))
            print("At",offset,"s",run("docker","stats","--no-stream","--format","{{.Name}} {{.CPUPerc}} {{.MemUsage}}",*targets).replace(project,"P8"))
        data=[f.result() for f in futures]
    ms=sorted(x for values,_ in data for x in values)
    errors=[x for _,failures in data for x in failures]
    print("N1 successes",len(ms),"errors",len(errors),errors[:5])
    if errors:
        for line in compose("logs","--no-log-prefix","--no-color","api").splitlines():
            try: row=json.loads(line)
            except ValueError: continue
            if row.get("outcome")=="unavailable":
                print("Unavailable",row["request_id"],row["duration_us"],"us")
    assert len(ms)>=200
    def percentile(p):
        return ms[math.ceil(p*len(ms))-1]
    print("N1 ranking end-to-end HTTPS ms p50 %.3f p95 %.3f p99 %.3f"%(percentile(.5),percentile(.95),percentile(.99)))
    assert not errors and percentile(.95)<500
