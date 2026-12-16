"""One-shot WSL gateway usage check. Credentials stay in this foreground process."""
import getpass
import ipaddress
import http.client
import json
import os
import secrets
import ssl
import sys
import threading
import time
import warnings
from urllib.parse import urlsplit

from cache_probe import CacheProbe
import stack

SQL = """SELECT count(*),COALESCE(sum(input_tokens),0),COALESCE(sum(output_tokens),0),
COALESCE(sum(cached_read_tokens),0),COALESCE(sum(cached_write_tokens),0),
COALESCE(sum(reasoning_tokens),0),COALESCE(sum(total_tokens),0),
count(*) FILTER (WHERE usage_missing)
FROM token_usage_ledger WHERE NOT is_probe AND source='gateway' AND provider_bucket='private'"""

def totals():
    return stack.query_counts(SQL,8)

def number(obj, name):
    value=obj.get(name) if isinstance(obj,dict) else None
    return value if type(value) is int and 0<=value<10**12 else -1

def report(u,delta):
    prompt=number(u,"prompt_tokens")
    completion=number(u,"completion_tokens")
    total=number(u,"total_tokens")
    details=u.get("prompt_tokens_details")
    cached=number(details,"cached_tokens")
    alt=number(u,"cached_read_tokens")
    nested=number(details,"cached_read_tokens")
    write=number(u,"cached_write_tokens")
    nested_write=number(details,"cached_write_tokens")
    reason=number(u.get("completion_tokens_details"),"reasoning_tokens")
    rows,inp,out,read,written,reasoning,ledger,missing=delta
    print(f"RAW prompt={prompt} completion={completion} total={total} cached={cached} cached_read={alt} nested_read={nested} write={write} nested_write={nested_write} reasoning={reason}")
    print(f"LEDGER rows={rows} input={inp} output={out} read={read} write={written} reasoning={reasoning} total={ledger} missing={missing}")
    if min(prompt,completion,total)>=0:
        print(f"COMPARE total_minus_prompt_completion={total-prompt-completion} ledger_minus_total={ledger-total}")
    if rows!=1 or missing or min(prompt,completion)<0:
        print("USAGE CHECK MISSING_OR_AMBIGUOUS")
    elif total<0 or ledger!=total or total!=prompt+completion or reason>completion or max(cached,alt,nested)>prompt:
        print("USAGE CHECK VERIFY_SEMANTICS")
    else:
        print("USAGE PASS ARITHMETIC_ONLY")

def endpoint(value):
    u=urlsplit(value)
    if u.scheme!="https" or not u.hostname or u.username is not None or u.password is not None or u.query or u.fragment or not u.path.rstrip("/").endswith("/chat/completions"):
        raise ValueError("endpoint")
    if any(ord(c)<33 or ord(c)>126 for c in value) or "\\" in value:
        raise ValueError("endpoint")
    _=u.port
    return u

def http_endpoint(value):
    # HTTP is opt-in, with a single explicit address, port and fixed API path.
    u=urlsplit(value)
    ip=ipaddress.IPv4Address(u.hostname or "")
    if (not u.port or ip.is_multicast or ip.is_unspecified or ip.is_link_local
        or ip.is_reserved or value not in (
            f"http://{ip}:{u.port}/v1", f"http://{ip}:{u.port}/v1/",
            f"http://{ip}:{u.port}/v1/chat/completions")):
        raise ValueError("HTTP endpoint")
    return u._replace(path="/v1/chat/completions")

class Lab:
    def __init__(self,local):
        self.local=local
        self.cache=None
        self.confirmed_http=None
        self.lock=threading.Lock()
        self.marker=None
        self.status="UNREACHED"
        self.calls=0
        self.key=""
        self.model="fixture"
        self.rounds=1
    def upstream(self):
        if self.local:
            usage={"prompt_tokens":12,"completion_tokens":5,"total_tokens":17,"cached_read_tokens":4,"completion_tokens_details":{"reasoning_tokens":2}}
            if self.cache:
                usage={"prompt_tokens":4150,"completion_tokens":5,"total_tokens":4155,
                       "prompt_tokens_details":{"cached_tokens":4096 if self.calls==2 else 0},
                       "completion_tokens_details":{"reasoning_tokens":2}}
            return ('data: '+json.dumps({"id":"p3","model":"p3-local","object":"chat.completion.chunk","choices":[{"index":0,"delta":{"content":"OK"},"finish_reason":None}]})+'\n\ndata: '+json.dumps({"id":"p3","model":"p3-local","object":"chat.completion.chunk","choices":[{"index":0,"delta":{},"finish_reason":"stop"}],"usage":usage})+'\n\ndata: [DONE]\n\n').encode()
        u=self.target
        if u.scheme=="https":
            conn=http.client.HTTPSConnection(u.hostname,u.port,timeout=45,context=ssl.create_default_context())
        elif u.scheme=="http" and self.confirmed_http==u.geturl() and http_endpoint(u.geturl())==u:
            conn=http.client.HTTPConnection(u.hostname,u.port,timeout=45)
        else:
            raise ValueError("unconfirmed endpoint")
        try:
            body=json.dumps(self.payload).encode()
            conn.request("POST",u.path,body,{"Authorization":"Bearer "+self.key,"Content-Type":"application/json","Accept":"text/event-stream"})
            r=conn.getresponse()
            self.status="HTTP_"+str(r.status)
            if r.status!=200 or "text/event-stream" not in r.getheader("Content-Type","").lower():
                raise ValueError("non-sse")
            data=bytearray()
            for line in r:
                data.extend(line)
                if len(data)>2**20:
                    raise ValueError("size")
                if line.strip().replace(b" ",b"")==b"data:[DONE]":
                    data.extend(b"\n")
                    break
            return bytes(data)
        finally:
            conn.close()
    def handle(self,handler,data):
        # Only a fresh random one-use marker authorizes the fixed request.
        # No prompt, credential, model or address from a loopback caller is forwarded.
        with self.lock:
            if not self.marker or self.marker.encode() not in data:
                return False
            self.marker=None
            self.calls+=1
        try:
            self.status="TLS_OR_CONNECTION" if not self.confirmed_http else "HTTP_CONNECTION"
            raw=self.upstream()
            self.status="SSE"
            self.usage={}
            self.done=False
            for line in raw.splitlines():
                if not line.startswith(b"data:"):
                    continue
                val=line[5:].strip()
                if val==b"[DONE]":
                    self.done=True
                    continue
                if not val:
                    continue
                chunk=json.loads(val)
                if isinstance(chunk,dict) and isinstance(chunk.get("usage"),dict):
                    self.usage=chunk["usage"]
            self.status="OK"
            handler.answer(200,raw,"text/event-stream")
        except Exception:
            handler.answer(502,b"{}")
        return True
    def run(self):
        if not self.local:
            self.key=getpass.getpass("Approved department TEST Bearer key (hidden, without Bearer): ")
            if not self.key or any(ord(c)<33 or ord(c)>126 for c in self.key):
                raise ValueError("key")
        label="LOCAL_FIXTURE" if self.local else "LIVE_USAGE"
        if self.cache:
            label="CACHE_FIXTURE" if self.local else "CACHE_LIVE"
        print("ORA-P3/1.0.19 "+label,flush=True)
        for i in range(1,self.rounds+1):
            if self.cache:
                self.payload=self.cache.prepare(self.model)
                if self.payload is None:
                    break
            else:
                prefix=("Context for a cache test only. "*180 if self.rounds==2 else "")
                self.payload={"model":self.model,"messages":[{"role":"user","content":prefix+"Calculate 137 times 29. Only return the number."}],"stream":True,"stream_options":{"include_usage":True},"max_tokens":128}
            before=totals()
            self.status="UNREACHED"
            self.marker=secrets.token_hex(24)
            req={**self.payload,"model":"p3-local","messages":[{"role":"user","content":self.marker}]}
            conn=http.client.HTTPConnection(stack.ADDR,25430,timeout=55)
            try:
                conn.request("POST","/v1/chat/completions",json.dumps(req),{"Content-Type":"application/json"})
                resp=conn.getresponse()
                resp.read(2**20)
                if resp.status!=200 or self.status!="OK" or self.calls!=i:
                    raise RuntimeError("response")
            finally:
                conn.close()
            for _ in range(50):
                delta=[x-y for x,y in zip(totals(),before)]
                if delta[0]>0:
                    break
                time.sleep(.1)
            print(f"ROUND {i} stream=1 done={int(self.done)}")
            report(self.usage,delta)
            if self.cache and not self.cache.observe(self.usage,delta,self.done):
                break
            if not self.done or not self.usage or delta[0]!=1 or delta[-1]:
                print("CHECK INCOMPLETE_SAMPLE")
                break
        return True

def main():
    warnings.simplefilter("error",getpass.GetPassWarning)
    lab=Lab(sys.argv[1:] in (["--self"],["--cache-self"]))
    if sys.argv[1:]==["--cache-self"]:
        lab.cache=CacheProbe("3",local=True)
        lab.rounds=lab.cache.limit
    try:
        if os.getuid()==0 or stack.running() or (stack.PG/"postmaster.pid").exists():
            raise RuntimeError("lab unavailable")
        if not lab.local:
            if sys.argv[1:] not in ([],["--http"],["--cache-http"],["--cache"]) or not sys.stdin.isatty():
                print("LIVE FAIL INTERACTIVE_WSL_REQUIRED")
                return 1
            if sys.argv[1:] in (["--http"],["--cache-http"]):
                lab.target=http_endpoint(input("Approved HTTP apiBaseUrl (http://IPv4:port/v1): ").strip())
                print("Target:",lab.target.geturl())
                print("HTTP sends the Bearer key and data in cleartext. No server authentication.")
                if input("Only on an approved network with a temporary test key. Type HTTP to proceed: ").strip()!="HTTP":
                    print("CANCELLED")
                    return 1
                lab.confirmed_http=lab.target.geturl()
            else:
                lab.target=endpoint(input("Approved internal HTTPS chat/completions endpoint: ").strip())
            lab.model=input("Department API model ID: ").strip()
            if not lab.model:
                return 1
            if sys.argv[1:] in (["--cache"],["--cache-http"]):
                print("Potential cost. Stop on reported hit. max_tokens=64 per request.")
                print("1: 2 x ~4K (5s) / budget 9500")
                print("2: plan 1 + changed suffix at 30s / 3 calls / budget 14000")
                print("3: plan 2 + 2 x ~8K / 5 calls / budget 32000")
                print("Estimates only. A request can exceed the budget. No retries.")
                choice=input("Approve plan (1 recommended, Enter cancels): ").strip()
                if choice not in ("1","2","3"):
                    print("CANCELLED")
                    return 1
                lab.cache=CacheProbe(choice)
                lab.rounds=lab.cache.limit
            else:
                print("1 = one short request. 2 = repeat a synthetic long prompt twice. May incur charges.")
                choice=input("Confirm approved destination and count (1/2, Enter to cancel): ").strip()
                if choice not in ("1","2"):
                    print("CANCELLED")
                    return 1
                lab.rounds=int(choice)
        if not stack.serve(lab):
            raise RuntimeError("stopped")
        print("STOP PASS")
        return 0
    except (Exception,KeyboardInterrupt) as e:
        if lab.cache:
            lab.cache.reason="ERROR"
        print("LIVE FAIL",type(e).__name__,lab.status,"calls="+str(lab.calls))
        return 1
    finally:
        lab.key=""
        if lab.cache:
            lab.cache.summary(lab.calls)
        print("END")

if __name__=="__main__":
    sys.exit(main())
