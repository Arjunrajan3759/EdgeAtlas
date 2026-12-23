"""Only run through scripts/p5 with disposable Compose resources."""
import base64, concurrent.futures, copy, hmac, http.client, json, os, secrets, ssl, subprocess, time
project = os.environ["COMPOSE_PROJECT_NAME"]
assert project.startswith("eap5") and len(project) == 16
port = int(os.environ["P5_PORT"])
origin = f"https://localhost:{port}"
password, replacement = secrets.token_urlsafe(24), secrets.token_urlsafe(24)
private = [password, replacement]
def run(*cmd, data=None):
    return subprocess.check_output(cmd,input=data,text=True).strip()
def compose(*cmd, data=None):
    return run("docker","compose",*cmd,data=data)
def sql(stmt):
    return compose("exec","-T","postgres","psql","-XAt","-v","ON_ERROR_STOP=1","-U","edge",data=stmt)
def redis(*args,data=None):
    return compose("exec","-T","redis","redis-cli","--raw",*args,data=data)
def mailbox(email, purpose):
    key = sql(f"""SELECT operation_key FROM job JOIN account ON owner_id=account.id JOIN outbox ON job_id=job.id
        WHERE email='{email}' AND payload->>'purpose'='{purpose}' ORDER BY expires DESC LIMIT 1""")
    assert key
    code=base64.urlsafe_b64encode(hmac.digest(os.environ["MAIL_KEY"].encode(),("edge-mail-v1/"+key).encode(),"sha256")).decode().rstrip("=")
    private.append(code)
    return code
class Client:
    def __init__(self):
        self.cookie=self.csrf=""
        self.call("CurrentUser")
    def call(self,method,status=200,site=origin,proof=True,**body):
        c=http.client.HTTPSConnection("localhost",port,timeout=10,context=ssl._create_unverified_context())
        headers={"Content-Type":"application/json","Origin":site,"Cookie":self.cookie,"Connect-Protocol-Version":"1"}
        if proof: headers["X-CSRF"]=self.csrf
        c.request("POST","/rpc/edgeatlas.v1.IdentityService/"+method,json.dumps(body),headers)
        res=c.getresponse()
        raw=res.read()
        assert res.status==status,(method,res.status,status)
        if status==429:assert 0<int(res.getheader("Retry-After"))<=900
        cookie=res.getheader("Set-Cookie")
        if cookie:
            assert all(x in cookie for x in ["__Host-edge=","Path=/","Secure","HttpOnly","SameSite=Lax"]) and "Domain=" not in cookie
            self.cookie=cookie.split(";")[0]
            private.append(self.cookie.split("=")[1])
        value=json.loads(raw)
        if "csrf" in value:self.csrf=value["csrf"]
        c.close()
        return value
    def login(self,email,pw=password,status=200):
        return self.call("SignIn",status,email=email,password=pw).get("user")
    def age(self,start,idle):
        key="session:"+self.cookie.split("=")[1]
        state=json.loads(redis("GET",key))
        state["Start"]-=start
        state["Last"]-=idle
        redis("-x","SET",key,data=json.dumps(state))
a,b,admin,u=[name+"@example.invalid" for name in ["alpha","beta","operator","pending"]]
g=Client()
g.call("Register",403,email=a,password=password,proof=False)
g.call("Register",403,email=a,password=password,site="https://foreign.invalid")
assert sql("select count(*) from account")=="0"
for email in (a,b,admin,u):
    g.call("Register",email=" "+email.upper()+" ",password=password)
    if email!=u:g.call("Verify",token=mailbox(email,"verify"))
g.login(u,status=401)
g.call("UpdateSettings",401,theme="dark")
bootstrap=open("scripts/first-admin.sql").read()
for email in (admin,b):
    compose("exec","-T","postgres","psql","-XAt","-v","ON_ERROR_STOP=1","-v","email="+email,"-U","edge",data=bootstrap)
assert sql("select count(*) from audit where action='bootstrap'")=="1"
A,B,D=Client(),Client(),Client()
old=copy.copy(A)
ua=A.login(a)
assert A.cookie!=old.cookie
old.call("UpdateSettings",401,theme="dark")
other=Client()
other.login(a)
assert A.call("UpdateSettings",theme="dark")["user"]["theme"]=="dark"
A.call("UpdateSettings",currentPassword=password,newPassword=replacement)
for session in (A,other):session.call("UpdateSettings",401,theme="light")
A=Client()
A.login(a,status=401)
A.login(a,replacement)
prior=copy.copy(A)
A.call("SignOut")
A.call("CurrentUser")
prior.call("UpdateSettings",401,theme="light")
ua=A.login(a,replacement)
assert ua["theme"]=="dark"
extra=Client()
extra.login(a,replacement)
A.call("RevokeSessions")
extra.call("UpdateSettings",401,theme="dark")
A=Client()
ua=A.login(a,replacement)
print("T01 verified, unverified denied, settings retained, two sessions revoked, logout and old password denied")
for start,idle in [(1801,1801),(86300,100)]:
    c=Client()
    c.login(b)
    c.age(start,idle)
    if start>80000:
        c.call("UpdateSettings",theme="light")
        c.age(101,0)
    c.call("UpdateSettings",401,theme="dark")
print("T02 HTTPS host-only Secure HttpOnly Lax Path=/, preauth rotated, idle 1801s and absolute 86401s denied")
assert g.call("RequestReset",email=a)==g.call("RequestReset",email="missing@example.invalid")
expired=mailbox(a,"reset")
assert sql("select count(*) from token where (purpose='reset' and expires between now()+interval '14 minutes' and now()+interval '15 minutes') or (purpose='verify' and expires between now()+interval '23 hours' and now()+interval '24 hours')")=="5"
sql("update token set expires=expires-case when purpose='reset' then interval '16 minutes' else interval '25 hours' end")
g.call("CompleteReset",400,token=expired,password=password)
g.call("Verify",400,token=mailbox(u,"verify"))
g.call("RequestReset",email=a)
fresh=mailbox(a,"reset")
def race(c):
    try:
        c.call("CompleteReset",token=fresh,password=password)
        return 200
    except AssertionError as e:return e.args[0][1]
with concurrent.futures.ThreadPoolExecutor(2) as pool:
    assert sorted(pool.map(race,[Client(),Client()]))==[200,400]
A.call("UpdateSettings",401,theme="light")
A=Client()
ua=A.login(a)
ub=B.login(b)
ud=D.login(admin)
print("T03 16m reset and 25h verification rejected, race 1/2 accepted, identical recovery bodies")
def manage(client,user,status,role="member",active=True):
    return client.call("SetAccountStatus",status,id=user["id"],role=role,active=active,version=user["version"],reason="fixture")
for client,expected in [(g,401),(A,403),(B,403)]:
    manage(client,ud,expected,active=False)
    manage(client,ub,expected,"admin")
for client,email in [(A,a),(B,b),(D,admin)]:
    assert client.call("CurrentUser")["user"]["email"]==email
    client.call("UpdateSettings",403,proof=False,theme="dark")
    client.call("UpdateSettings",403,site="https://foreign.invalid",theme="dark")
    client.call("UpdateSettings",id=ua["id"],theme="light" if email==a else "dark")
    if email!=a:assert A.call("CurrentUser")["user"]["theme"]=="light"
manage(D,ud,409)
manage(D,ud,409,"admin",False)
ub["version"]=manage(D,ub,200,active=False)["version"]
B.call("UpdateSettings",401,theme="dark")
manage(D,ub,200)
assert sql("select count(*) from account where active and role='admin'")=="1"
assert sql("select count(*) from audit")=="3"
print("T04 guest/A/B denied management, profile scoped, CSRF/origin rejected, admin disable/restore audited, last admin preserved")
# Start a fresh isolated rate window without discarding sessions.
redis("EVAL","for _,k in ipairs(redis.call('keys','rate:*')) do redis.call('del',k) end return 1","0")
for i in range(6):
    for j in range(5):g.login(f"unknown{i}@example.invalid",status=401)
    if i==0:g.login("unknown0@example.invalid",status=429)
g.login("another@example.invalid",status=429)
compose("stop","redis")
A.call("UpdateSettings",503,theme="light")
compose("start","redis")
time.sleep(3)
A.call("UpdateSettings",theme="light")
assert A.call("CurrentUser")["user"]["email"]==a
print("T05 attempts 6 and 31 throttled, Retry-After <=900, Redis loss 503 then 200 same cookie")
assert sql("select count(*) from outbox")=="6"
redis("EVAL","for _,k in ipairs(redis.call('keys','rate:*')) do redis.call('del',k) end return 1","0")
print(run("docker","run","--rm","-i","--network",project+"_default","-v",os.path.abspath("test-suites/integration/identity.cjs")+":/web/identity.cjs:ro",project+"-browser","node","identity.cjs",data=password))
records=sql("select row_to_json(t) from account t;select row_to_json(t) from token t;select row_to_json(t) from job t;select row_to_json(t) from outbox t;")
logs=compose("logs","api","postgres","redis")
assert not any(x in logs+records for x in private)
print("T06 mailbox 6, synthetic passwords, session identifiers and codes absent from logs and business records")

