"""Only run through scripts/p5 or scripts/p6 with disposable Compose resources."""
import base64, concurrent.futures, copy, hmac, http.client, json, os, secrets, ssl, subprocess, time
project = os.environ["COMPOSE_PROJECT_NAME"]
assert project.startswith(("eap5","eap6","eap7","eap8")) and len(project) == 16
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
    def call(self,method,status=200,site=origin,proof=True,service="Identity",**body):
        c=http.client.HTTPSConnection("localhost",port,timeout=10,context=ssl._create_unverified_context())
        headers={"Content-Type":"application/json","Origin":site,"Cookie":self.cookie,"Connect-Protocol-Version":"1"}
        if proof: headers["X-CSRF"]=self.csrf
        c.request("POST","/rpc/edgeatlas.v1."+service+"Service/"+method,json.dumps(body),headers)
        res=c.getresponse()
        raw=res.read()
        assert res.status==status,(method,res.status,status)
        if service=="Identity" and status==429:assert 0<int(res.getheader("Retry-After"))<=900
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
