"""Bounded synthetic prefix tests. No endpoint or credential is stored here."""
import json
import re
import secrets
import time

# Prior calibration: 180 repetitions ~1300 prompt tokens. Leave room for wrappers.
PLANS = {
    "1": (2, 9500),
    "2": (3, 14000),
    "3": (5, 32000),
}
MAX_OUTPUT = 64
STEPS = [
    (590, 0, "base4", "A"),
    (590, 5, "repeat4", "A"),
    (590, 30, "suffix4", "B"),
    (1170, 0, "base8", "A"),
    (1170, 5, "repeat8", "A"),
]

def numeric(obj, path="", depth=0):
    if depth>8:
        return
    if isinstance(obj,dict):
        for k,v in obj.items():
            # Do not echo arbitrary provider identifiers or text values.
            if re.fullmatch("[a-z][a-z_]{0,63}", k) and not re.search("secret|password|user|key|account|address|ip_addr", k):
                yield from numeric(v,path+"."+k if path else k,depth+1)
    elif isinstance(obj,list):
        for i,v in enumerate(obj[:16]):
            yield from numeric(v,f"{path}[{i}]",depth+1)
    elif type(obj) in (int,float) and 0<=obj<10**12:
        yield path,obj

def counter(v):
    return v if type(v) is int and 0<=v<10**12 else None

def get_counts(u):
    details=u.get("prompt_tokens_details")
    if not isinstance(details,dict):
        details={}
    return [counter(v) for v in (u.get("cached_read_tokens"),details.get("cached_read_tokens"),details.get("cached_tokens"))]

class CacheProbe:
    def __init__(self,plan,local=False):
        self.limit,self.budget=PLANS[plan]
        self.local=local
        self.nonce=secrets.token_hex(6)
        self.used=0
        self.prompts={}
        self.sent=0
        self.reason="READY"
        self.known=0

    def prepare(self,model):
        if self.sent>=self.limit or self.reason not in ("READY","CONTINUE"):
            return None
        size,delay,case,tail=STEPS[self.sent]
        estimate=max(7*size+100,self.prompts.get(size,0))
        if size==1170 and 590 in self.prompts:
            estimate=max(estimate,self.prompts[590]*2)
        reserve=estimate+MAX_OUTPUT+200
        if self.used+reserve>self.budget:
            self.reason="BUDGET"
            return None
        print(f"STEP {case} wait_s={delay} reserve={reserve} used={self.used} budget={self.budget}",flush=True)
        if delay and not self.local:
            time.sleep(delay)
        tag="short" if size==590 else "long"
        text=f"Synthetic test {self.nonce} {tag}. "+("Context for a cache test only. "*size)+"Reply with only "+tail+"."
        self.sent+=1
        self.reason="SENT"
        return {"model":model,"messages":[{"role":"user","content":text}],"stream":True,
                "stream_options":{"include_usage":True},"max_tokens":MAX_OUTPUT}

    def observe(self,u,delta,done):
        fields=dict(numeric(u))
        print("NUMERIC "+json.dumps(fields,sort_keys=True,separators=(",",":"),allow_nan=False))
        p,c,t=[counter(u.get(k)) for k in ("prompt_tokens","completion_tokens","total_tokens")]
        rows,inp,out,read,write,reason,ledger,missing=delta
        if t is not None:
            self.known+=1
            self.used+=max(t,(p or 0)+(c or 0))
        if not done or rows!=1 or missing or None in (p,c,t) or p==0:
            self.reason="INCOMPLETE"
            return False
        size=STEPS[self.sent-1][0]
        self.prompts[size]=max(p,self.prompts.get(size,0))
        reads=get_counts(u)
        present=[x for x in reads if x is not None]
        hit=max(present,default=0)
        print(f"CACHE observed={hit if present else -1} ledger_read={read} ledger_write={write} net_input={inp} input_parts={inp+read+write}")
        writes=[counter(u.get("cached_write_tokens")),counter((u.get("prompt_tokens_details") or {}).get("cached_write_tokens")) if isinstance(u.get("prompt_tokens_details"),dict) else None]
        wp=[x for x in writes if x is not None]
        if (ledger!=t or t!=p+c or inp+read+write!=p or out+reason!=c or
            hit!=read or write!=max(wp,default=0) or len(set(wp))>1 or len(set(present))>1 or c>MAX_OUTPUT):
            self.reason="CHECK_MAPPING"
        elif hit>0:
            self.reason="HIT"
        elif any(v>0 and ("cache" in k or "hit" in k) and not any(w in k for w in ("write","creation","miss")) for k,v in fields.items()):
            self.reason="CHECK_EXTRA_CACHE"
        elif not present:
            self.reason="NO_CACHE_FIELDS"
        elif self.used>=self.budget:
            self.reason="BUDGET"
        elif self.sent>=self.limit:
            self.reason="NO_HIT_REPORTED"
        else:
            self.reason="CONTINUE"
        return self.reason=="CONTINUE"

    def summary(self,calls):
        print(f"CACHE_END reason={self.reason} calls={calls} limit={self.limit} accounted={self.used} known={self.known} budget={self.budget}")
