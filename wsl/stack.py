"""Dedicated loopback-only WSL laboratory. No production configuration or user keys."""
import hashlib
import ctypes as C
import http.client
import http.server
import json
import os
from pathlib import Path
import shutil
import signal
import ssl
import subprocess as sp
import sys
import threading
import time


import fcntl
import uuid
import datetime

ROOT = Path.home()/".local/share/ora-p3-lab"
PROGRAM = ROOT/"gateway"
HERE = Path(__file__).resolve()
ADDR = "127.0.0.1"
os.umask(0o077)
ROOT.mkdir(parents=True, exist_ok=True, mode=0o700)
os.chdir(ROOT)
PG = ROOT/"pg"
SOCK = ROOT/"socket"
SOCK.mkdir(exist_ok=True)
LOG = ROOT/"lab.log"
PGARGS = f"host={SOCK} port=25432 user=p3 dbname=postgres connect_timeout=3"

def pg_bin(tool):
    choices = [ROOT/"pgbin"/tool] + sorted(Path("/usr/lib/postgresql").glob("*/bin/"+tool),reverse=True)
    for choice in choices:
        if choice.is_file():
            return str(choice)
    return shutil.which(tool) or tool

def call(*args):
    with LOG.open("ab") as out:
        sp.run(args,check=True,stdout=out,stderr=out,timeout=25)

def pg(action):
    if action == "start":
        if not (PG/"PG_VERSION").exists():
            call(pg_bin("initdb"),"-D",str(PG),"-U","p3","-A","trust","-E","UTF8","--locale=C")
        call(pg_bin("pg_ctl"),"-D",str(PG),"-l",str(ROOT/"pg.log"),"-o",f"-p 25432 -k '{SOCK}' -h ''","-w","-t","15","start")
    elif (PG/"postmaster.pid").exists():
        call(pg_bin("pg_ctl"),"-D",str(PG),"-w","-m","fast","stop")

def ledger(detail=False):
    # Only five aggregate numbers ever go to the Windows process.
    sql = """SELECT
      COALESCE(SUM(total_tokens) FILTER (WHERE NOT is_probe AND source='gateway' AND provider_bucket='private'),0),
      COALESCE(SUM(total_tokens) FILTER (WHERE NOT is_probe AND source='plugin' AND provider_bucket='private'),0),
      COALESCE(SUM(total_tokens) FILTER (WHERE NOT is_probe AND source='plugin' AND provider_bucket='company'),0),
      COUNT(*) FILTER (WHERE is_probe), COUNT(*) FILTER (WHERE NOT is_probe AND usage_missing)
      FROM token_usage_ledger"""
    if detail:
        sql=sql.replace("FROM token_usage_ledger", """
        , COUNT(*) FILTER (WHERE NOT is_probe AND usage_missing AND source='gateway')
        , COUNT(*) FILTER (WHERE NOT is_probe AND usage_missing AND source='plugin')
        FROM token_usage_ledger""")
    return query_counts(sql,7 if detail else 5)

def query_counts(sql,columns):
    if shutil.which("psql"):
        text=sp.check_output(["psql","-XAt","-F"," ",PGARGS,"-c",sql],timeout=5).decode()
        values=list(map(int,text.split()))
    else:
        lib=C.CDLL(str((ROOT/"libpq.so.5").resolve()) if (ROOT/"libpq.so.5").exists() else "libpq.so.5")
        def fn(name, typ, *args):
            f=getattr(lib,name)
            f.restype=typ
            f.argtypes=list(args)
            return f
        ptr, string, num=C.c_void_p,C.c_char_p,C.c_int
        db=fn("PQconnectdb",ptr,string)(PGARGS.encode())
        if not db or fn("PQstatus",num,ptr)(db)!=0:
            raise RuntimeError("DB_UNAVAILABLE")
        result=fn("PQexec",ptr,ptr,string)(db,sql.encode())
        if not result or fn("PQresultStatus",num,ptr)(result)!=2:
            raise RuntimeError("LEDGER_UNAVAILABLE")
        values=[int(fn("PQgetvalue",string,ptr,num,num)(result,0,i)) for i in range(columns)]
        fn("PQclear",None,ptr)(result)
        fn("PQfinish",None,ptr)(db)
    return values

def record(name):
    with open("requests.log","a") as out:
        print(name, file=out)

# Per-process fingerprints for the single isolated replay. No payloads on disk.
accepted_hashes=set()
delay_lock=threading.Lock()
delayed_turns=set()

def traffic():
    events=Path("requests.log").read_text().splitlines()
    counts={key:events.count(key) for key in ("tools","plain","closed","delayed","finished","project_key","managed_key","other_key","project_model","plain_project_key","tools_project_key","stale","retry")}
    counts["pending"]=counts["tools"]+counts["plain"]-counts["closed"]-counts["finished"]
    return counts

def delay_request(payload):
    if not Path("delay").exists():
        return False
    last=next((m for m in reversed(payload.get("messages",[])) if m.get("role")=="user"),{})
    text=json.dumps(last.get("content",""))
    turn=next((i for i in range(1,4) if "P3-CANCEL-"+str(i) in text),None)
    if turn is None or "P3-RESUME" in text:
        return False
    with delay_lock:
        if turn in delayed_turns:
            record("retry")
        else:
            delayed_turns.add(turn)
            record("delayed")
    return True

def snapshot():
    pid,before=json.loads(Path("baseline.json").read_text())
    if pid!=os.getpid():
        raise ValueError("stale baseline")
    g,p,c,_,m,_,_=[a-b for a,b in zip(ledger(detail=True),before)]
    events=Path("requests.log").read_text().splitlines()
    codes=[int(k.split()[1]) for k in events if k.startswith("status ")]
    return dict(gateway=g,plugin=p,company=c,missing=m,posts=events.count("usage"),
                http=codes[-1] if codes else 0,success=sum(200<=k<300 for k in codes),
                accepted=sum(int(k.split()[1]) for k in events if k.startswith("accepted ")),
                duplicate=sum(int(k.split()[1]) for k in events if k.startswith("duplicate ")))

class Handler(http.server.BaseHTTPRequestHandler):
    def log_message(self,*args):
        pass
    def answer(self,code,b,kind="application/json"):
        self.send_response(code)
        self.send_header("Content-Type",kind)
        self.send_header("Content-Length",str(len(b)))
        self.end_headers()
        self.wfile.write(b)
    def do_GET(self):
        self.handle_request()
    def do_POST(self):
        self.handle_request()
    def handle_request(self):
        size=int(self.headers.get("Content-Length",0))
        if not 0<=size<=1048576 or self.headers.get("Transfer-Encoding"):
            return self.answer(413,b"{}")
        data=self.rfile.read(size)
        if self.server.server_port==25434:
            if self.path!="/v1/chat/completions":
                return self.answer(404,b"{}")
            experiment=getattr(self.server,"experiment",None)
            if experiment is not None and experiment.handle(self,data):
                return
            entry={"id":"p3","object":"chat.completion.chunk","model":"p3-local","choices":[{"index":0,"delta":{"content":"OK"},"finish_reason":None}]}
            end={**entry,"choices":[{"index":0,"delta":{},"finish_reason":"stop"}],"usage":{"prompt_tokens":12,"completion_tokens":5,"total_tokens":17}}
            payload="".join("data: "+json.dumps(i)+"\n\n" for i in [entry,end])+"data: [DONE]\n\n"
            return self.answer(200,payload.encode(),"text/event-stream")
        if self.command=="POST" and self.path=="/__p3/match":
            return self.answer(200,json.dumps({"matched":data in accepted_hashes}).encode())
        if self.command=="GET" and self.path=="/__p3/traffic":
            return self.answer(200,json.dumps(traffic()).encode())
        if self.command=="GET" and self.path=="/__p3/summary":
            try:
                return self.answer(200,json.dumps(snapshot()).encode())
            except Exception:
                return self.answer(503,b"{}")
        if self.path not in ["/v1/routing-policy","/v1/chat/completions","/v1/telemetry/usage","/v1/telemetry/event","/v1/models"]:
            return self.answer(404,b"{}")
        # Fixed synthetic identity. Do not carry client headers or credentials upstream.
        scenario=Path("scenario").read_text() if Path("scenario").exists() else ""
        inject=scenario in ("fault","no-replay","refuse")
        tracked = self.path == "/v1/chat/completions" and self.command=="POST"
        usage=self.path=="/v1/telemetry/usage" and self.command=="POST"
        if usage:
            record("usage")
        delayed=False
        if tracked:
            request=json.loads(data)
            kind="tools" if request.get("tools") else "plain"
            record(kind)
            auth=self.headers.get("Authorization","")
            key=self.headers.get("X-Api-Key","")
            if auth=="Bearer project-fixture" or key=="project-fixture":
                record("project_key")
                record(kind+"_project_key")
            elif auth=="Bearer fixture-only" or key=="fixture-only":
                record("managed_key")
            else:
                record("other_key")
            if "p3-project" in str(request.get("model","")):
                record("project_model")
            if scenario=="fault-cli" and kind=="tools":
                with delay_lock:
                    if "fault504" not in Path("requests.log").read_text().splitlines():
                        record("fault504")
                        record("finished")
                        return self.answer(504,b'{"error":"synthetic timeout"}')
            if inject:
                record("fault504")
                record("finished")
                return self.answer(504,b'{"error":"synthetic timeout"}')
            delayed=kind=="tools" and delay_request(request)
            if delayed:
                time.sleep(5)
                import select, socket
                try:
                    disconnected=select.select([self.connection],[],[],0)[0] and not self.connection.recv(1,socket.MSG_PEEK)
                except OSError:
                    disconnected=True
                if disconnected:
                    record("closed")
                    return
                record("stale")
        conn=http.client.HTTPSConnection(ADDR,25433,context=self.server.tls,timeout=30)
        try:
            conn.request(self.command,self.path,data,{"Content-Type":"application/json","Authorization":"Bearer fixture","X-Agent-User-Account":"test-a","X-Agent-User-Department":"lab"})
            r=conn.getresponse()
            body=r.read(4<<20)
            if delayed:
                body=body.replace(b'"OK"',b'"P3-STALE"')
            if inject and self.path=="/v1/routing-policy" and r.status==200:
                policy=json.loads(body)
                policy["allowLocalFallback"]=scenario!="refuse"
                body=json.dumps(policy).encode()
            if usage:
                record("status "+str(r.status))
                try:
                    reply=json.loads(body)
                    batch=json.loads(data).get("records",[])
                    if r.status==200 and reply.get("accepted")==1 and len(batch)==1:
                        key=batch[0].get("idempotency_key")
                        if isinstance(key,str) and key:
                            accepted_hashes.add(hashlib.sha256(key.encode()).hexdigest().encode())
                    record("accepted "+str(int(reply.get("accepted",0))))
                    record("duplicate "+str(int(reply.get("duplicated",0))))
                except (AttributeError,ValueError,TypeError):
                    pass
            self.answer(r.status,body,r.getheader("Content-Type","application/json"))
        finally:
            conn.close()
            if tracked:
                record("finished")

def certificates():
    call("openssl","req","-x509","-newkey","rsa:2048","-nodes","-days","2","-keyout","ca.key","-out","ca.pem","-subj","/CN=OraLocalP3","-addext","basicConstraints=critical,CA:TRUE","-addext","keyUsage=critical,keyCertSign,cRLSign")
    for name,usage in [("server","serverAuth"),("client","clientAuth")]:
        Path("ext").write_text("basicConstraints=critical,CA:FALSE\nkeyUsage=critical,digitalSignature,keyEncipherment\nauthorityKeyIdentifier=keyid,issuer\nsubjectAltName=IP:127.0.0.1\nextendedKeyUsage="+usage+"\n")
        call("openssl","req","-newkey","rsa:2048","-nodes","-subj","/CN="+name,"-keyout",name+".key","-out",name+".req")
        call("openssl","x509","-req","-in",name+".req","-CA","ca.pem","-CAkey","ca.key","-CAcreateserial","-days","2","-extfile","ext","-out",name+".pem")

class LabServer(http.server.ThreadingHTTPServer):
    def handle_error(self, request, client_address):
        # Avoid dumping host paths, raw payloads or network details to a report.
        record("handler_error")

def serve(experiment=None):
    with open("lock","a") as lock:
        fcntl.flock(lock,fcntl.LOCK_EX|fcntl.LOCK_NB)
        return serve_locked(experiment)

def serve_locked(experiment):
    done=threading.Event()
    signal.signal(signal.SIGTERM,lambda *_:done.set())
    if not PROGRAM.is_file():
        raise RuntimeError("GATEWAY_BINARY_MISSING")
    spool=ROOT/"spool"
    spool.mkdir(mode=0o700,exist_ok=True)
    if spool.is_symlink() or sp.check_output(["findmnt","-T",str(spool),"-no","FSTYPE"]).strip()!=b"ext4":
        raise RuntimeError("EXT4_REQUIRED")
    marker=spool/".gateway-usage-volume"
    if not marker.exists():
        if any(spool.iterdir()):
            raise RuntimeError("SPOOL_MARKER_MISSING")
        marker.touch(exist_ok=False)
    Path("delay").unlink(missing_ok=True)
    Path("scenario").unlink(missing_ok=True)
    Path("requests.log").write_text("")
    certificates()
    context=ssl.create_default_context(cafile="ca.pem")
    context.load_cert_chain("client.pem","client.key")
    servers=[LabServer((ADDR,p),Handler) for p in (25434,25430)]
    for server in servers:
        server.tls=context
        threading.Thread(target=server.serve_forever,daemon=True).start()
    if experiment is not None:
        servers[0].experiment=experiment
    cfg=dict(USAGE_SPOOL_DIR=str(spool),USAGE_SPOOL_SLOTS="128",LISTEN_ADDR=ADDR+":25433",MANAGEMENT_LISTEN_ADDR=ADDR+":25431",
             UPSTREAM_ORIGIN="http://"+ADDR+":25434",PUBLIC_ORIGIN="http://"+ADDR+":25430",
             PRIVATE_MODEL_ID="p3-local",FALLBACK_MODEL_ID="p3-company",PROBE_API_KEY="probe-fixture",
             DATABASE_URL=PGARGS+" sslmode=disable",TLS_CERT_FILE="server.pem",TLS_KEY_FILE="server.key",INGRESS_CLIENT_CA_FILE="ca.pem")
    pg("start")
    gw=None
    try:
        gw=sp.Popen([str(PROGRAM)],env={"PATH":os.environ["PATH"],**{"GATEWAY_"+k:v for k,v in cfg.items()}})
        Path("pid").write_text(str(os.getpid()))
        for _ in range(50):
            if gw.poll()!=None:
                raise RuntimeError("GATEWAY_EXIT")
            try:
                fetch("/v1/routing-policy")
                break
            except Exception:
                time.sleep(.2)
        else:
            raise RuntimeError("GATEWAY_NOT_READY")
        Path("ready").write_text(str(os.getpid()))
        if experiment is not None:
            try:
                return experiment.run()
            finally:
                for server in servers:
                    server.shutdown()
                    server.server_close()
        while not done.wait(.5) and gw.poll()==None:
            pass
    finally:
        for f in ["ready","pid"]:
            Path(f).unlink(missing_ok=True)
        if gw and gw.poll()==None:
            gw.terminate()
            try:
                gw.wait(8)
            except sp.TimeoutExpired:
                gw.kill()
        pg("stop")

def fetch(path,body=None):
    conn=http.client.HTTPConnection(ADDR,25430,timeout=4)
    conn.request("POST" if body else "GET",path,body,{"Content-Type":"application/json"})
    r=conn.getresponse()
    b=r.read()
    conn.close()
    if r.status!=200:
        raise RuntimeError("LAB_HTTP_"+str(r.status))
    return b

def running():
    if Path("pid").exists():
        pid=int(Path("pid").read_text())
        try:
            proc=Path("/proc")/str(pid)
            if proc.owner()==ROOT.owner() and proc.joinpath("cwd").resolve()==ROOT.resolve() and proc.joinpath("cmdline").read_bytes().split(b"\0")[1:3]==[str(HERE).encode(),b"serve"]:
                return pid
        except OSError:
            pass

def roundtrip():
    if not running():
        raise RuntimeError("NO_TEST_STACK")
    before=ledger()
    req={"model":"p3-local","stream":True,"messages":[{"role":"user","content":"OK"}]}
    if b"[DONE]" not in fetch("/v1/chat/completions",json.dumps(req)):
        raise RuntimeError("STREAM")
    session="p3-"+uuid.uuid4().hex
    records=[]
    for bucket,tokens in [("private",(12,5)),("company",(8,3))]:
        records.append(dict(user_account="fake",department="fake",identity_source="worker_id",
           source="plugin",model_id="config/p3-local" if bucket=="private" else "w3/p3-company",
           session_id=session,turn_id=session+bucket,provider_bucket=bucket,idempotency_key=session+bucket,
           occurred_at=datetime.datetime.now(datetime.timezone.utc).isoformat(),usage_missing=False,
           input_tokens=tokens[0],output_tokens=tokens[1],cached_read_tokens=0,cached_write_tokens=0,reasoning_tokens=0))
    for expected in ("accepted","duplicated"):
        reply=json.loads(fetch("/v1/telemetry/usage",json.dumps({"records":records})))
        if reply.get(expected)!=2:
            raise RuntimeError("BATCH")
    for _ in range(30):
        delta=[a-b for a,b in zip(ledger(),before)]
        if delta[:3]==[17,17,11] and delta[4]==0:
            return delta
        time.sleep(.1)
    raise RuntimeError("LEDGER_DELTA")

if __name__=="__main__":
    op=sys.argv[1]
    if op=="serve":
        serve()
    elif op in ("start","fresh"):
        if op=="fresh" and (running() or (PG/"postmaster.pid").exists()):
            raise SystemExit("STOP_LAB_FIRST")
        if os.getuid()==0:
            raise SystemExit("Run as a normal WSL user")
        if running():
            if op=="fresh":
                raise SystemExit("STOP_LAB_FIRST")
            fetch("/v1/routing-policy")
            sys.exit(0)
        with LOG.open("ab") as f:
            p=sp.Popen([sys.executable,str(HERE),"serve"],stdin=sp.DEVNULL,stdout=f,stderr=f,start_new_session=True)
        for _ in range(150):
            if p.poll()!=None:
                raise SystemExit("Check lab.log")
            if Path("ready").exists() and Path("ready").read_text()==str(p.pid):
                sys.exit(0)
            time.sleep(.2)
        p.terminate()
        raise SystemExit("Start timeout")
    elif op=="stop":
        pid=running()
        if pid:
            os.kill(pid,signal.SIGTERM)
            for _ in range(100):
                if not running() and not (PG/"postmaster.pid").exists():
                    break
                time.sleep(.2)
            else:
                raise SystemExit("Stop timeout")
    elif op=="policy":
        if not running():
            raise SystemExit("WSL_POLICY FAIL NOT_RUNNING")
        try:
            p=json.loads(fetch("/v1/routing-policy"))
            expected={"target":"private","privateUpstreamUrl":"http://127.0.0.1:25430","privateModelId":"p3-local","fallbackModelId":"p3-company","allowLocalFallback":False}
            bad=[k for k,v in expected.items() if type(p.get(k)) is not type(v) or p[k]!=v]
            print("WSL_POLICY CHECK "+",".join(bad) if bad else "WSL_POLICY PASS")
        except Exception:
            print("WSL_POLICY FAIL FETCH")
    elif op=="baseline":
        if not running():
            raise SystemExit("START FAIL")
        Path("baseline.json").write_text(json.dumps([running(),ledger(detail=True)]))
        if sys.argv[2:] in (["fault-cli"],["fault"],["no-replay"],["refuse"],["trace"]):
            Path("scenario").write_text(sys.argv[2])
        if sys.argv[2:] in (["cancel"],["cancel3"],["trace"]):
            Path("delay").touch()
    elif op=="desktop":
        pid,before=json.loads(Path("baseline.json").read_text())
        if not pid or running()!=pid:
            raise SystemExit("SESSION FAIL")
        time.sleep(2)
        g,p,c,_,m,gm,pm=[a-b for a,b in zip(ledger(detail=True),before)]
        t=traffic()
        events=Path("requests.log").read_text().splitlines()
        print(f"DESKTOP_HTTP tools={t['tools']} plain={t['plain']} managed_key={t['managed_key']} other_key={t['other_key']} project_key={t['project_key']} pending={t['pending']}")
        print(f"DESKTOP_LEDGER gateway={g} private={p} company={c} gateway_missing={gm} plugin_missing={pm} posts={events.count('usage')}")
        if not t["tools"] or not g or not p or c or t["managed_key"]!=t["tools"]+t["plain"]:
            raise SystemExit("DESKTOP CHECK ROUTE_OR_USAGE")
        if m or t["pending"] or g!=17*(t["tools"]+t["plain"]) or p!=17*t["tools"]:
            print("DESKTOP CHECK COMPARE_REQUESTS")
        else:
            print("DESKTOP PASS MOCK_ROUTE")
    elif op=="mockcheck":
        pid,before=json.loads(Path("baseline.json").read_text())
        if not pid or running()!=pid or Path("scenario").read_text()!=sys.argv[2]:
            raise SystemExit("SESSION FAIL")
        events=Path("requests.log").read_text().splitlines()
        g,p,c,_,m,gm,pm=[a-b for a,b in zip(ledger(detail=True),before)]
        print(f"MOCK_LEDGER gateway={g} private={p} company={c} missing={m} fault504={events.count('fault504')}")
        if sys.argv[2]=="trace":
            if events.count("delayed")!=2:
                raise SystemExit("TRACE FAIL INJECTION")
        elif events.count("fault504")!=1 or events.count("managed_key")!=1 or g!=0 or c!=(11 if sys.argv[2]=="fault" else 0):
            raise SystemExit("FAULT FAIL RECONCILE")
    elif op=="inspect":
        pid,before=json.loads(Path("baseline.json").read_text())
        if not pid or running()!=pid:
            raise SystemExit("SESSION FAIL")
        mode=sys.argv[2]
        expected={"fault-cli":17,"strict":51,"replay":17,"real-one":17,"usage":17,"route":34,"real":51,"project-model":17,"project-url":17,"project-key":17,"project-all":17,"cancel":17,"cancel3":17}[mode]
        cancels={"cancel":1,"cancel3":3}.get(mode,0)
        for _ in range(20):
            g,p,c,_,m,gm,pm=[a-b for a,b in zip(ledger(detail=True),before)]
            if g>=expected and p>=expected:
                break
            time.sleep(.2)
        events=Path("requests.log").read_text().splitlines()
        tools,plain,delayed,closed,finished=[events.count(k) for k in ("tools","plain","delayed","closed","finished")]
        print(f"HTTP tools={tools} plain={plain} delayed={delayed} closed={closed} pending={tools+plain-closed-finished}")
        print(f"DELTA gateway_private={g} plugin_private={p} plugin_company={c} missing={m} gateway_missing={gm} plugin_missing={pm} gap={g-p}")
        if mode=="fault-cli":
            print(f"FAULT_INGRESS injected={events.count('fault504')} main_candidates={tools}")
            if events.count("fault504")!=1 or tools<2 or p!=17:
                raise SystemExit("FAULT_CLI FAIL RECOVERY")
            if tools>2:
                print("FAULT_CLI CHECK EXTRA_REQUESTS")
        if mode.startswith("project-"):
            t=traffic()
            print("INGRESS "+" ".join(f"{k}={t[k]}" for k in ("managed_key","project_key","other_key","project_model","plain_project_key","tools_project_key")))
            if t["project_key"] or t["project_model"]:
                raise SystemExit("PROJECT FAIL OVERRIDE_AT_INGRESS")
            if t["other_key"]:
                print("PROJECT CHECK KEY_UNCONFIRMED")
            if not plain:
                print("PROJECT_AUX CHECK NOT_OBSERVED")
        if cancels:
            t=traffic()
            print(f"CANCEL_HTTP retry={t['retry']} open_at_5s={t['stale']}")
            print(f"CANCEL_LEDGER expected={cancels} plugin_missing={pm} recovery_tokens={p}")
            if pm!=cancels or p!=17:
                print("CANCEL_LEDGER CHECK COMPARE_USAGE")
        if not tools+plain and not (g or p or c or m):
            raise SystemExit("LEDGER CHECK NO_REQUEST")
        if c or gm or (m and not cancels and mode!="fault-cli") or not tools+plain:
            raise SystemExit("LEDGER FAIL")
        if p==0 and not cancels:
            print("TELEMETRY CHECK NO_PLUGIN_TOKENS")
        if sys.argv[3:] and sys.argv[3]!="0":
            print("LEDGER CHECK CLI_INCOMPLETE")
            sys.exit(0)
        if g<expected:
            raise SystemExit("LEDGER FAIL")
        if cancels and delayed!=cancels:
            print("CANCEL CHECK DELAY_NOT_HIT")
        if m or g!=expected or p!=expected or tools+plain!=closed+finished or (cancels and (closed!=cancels or delayed!=cancels or t["stale"] or t["retry"])):
            print("LEDGER CHECK COMPARE_REQUESTS")
        else:
            print("LEDGER PASS selected="+str(g))
    elif op=="reconcile":
        pid,before=json.loads(Path("baseline.json").read_text())
        if not pid or running()!=pid:
            raise SystemExit("SESSION FAIL")
        for _ in range(30):
            g,p,c,_,m=[a-b for a,b in zip(ledger(),before)]
            if g>=17 and p>=17:
                break
            time.sleep(.2)
        print(f"DELTA gateway_private={g} plugin_private={p} plugin_company={c} missing={m}")
        if traffic()["managed_key"]!=1 or [g,p,c,m]!=[17,17,0,0]:
            raise SystemExit("LEDGER FAIL RECONCILE")
        print("LEDGER PASS selected=17")
    elif op=="ledger":
        print(*ledger())
    elif op=="roundtrip":
        roundtrip()
    else:
        raise SystemExit("Unknown command")
