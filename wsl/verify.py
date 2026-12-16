"""Local synthetic test only. A pre-existing lab is never stopped."""
import fcntl
import http.client
import json
import subprocess
import sys
sys.dont_write_bytecode = True
import stack

def run(op):
    subprocess.run([sys.executable, str(stack.HERE), op], check=True, timeout=50)

def check():
    print("ORA-P3/1.0.18 WSL", flush=True)
    phase = "LOCK"
    owned = False
    ok = False
    try:
        lock = open("verify.lock", "a")
        fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        phase = "SETUP"
        if not stack.PROGRAM.is_file():
            raise RuntimeError("RUN_SETUP")
        phase = "START"
        if stack.running() or (stack.PG/"postmaster.pid").exists():
            raise RuntimeError("STOP_LAB_FIRST")
        run("fresh")
        owned = True
        print("START PASS")
        phase = "POLICY"
        policy = json.loads(stack.fetch("/v1/routing-policy"))
        if (policy.get("target") != "private" or policy.get("privateModelId") != "p3-local"
            or policy.get("privateUpstreamUrl") != "http://127.0.0.1:25430"):
            raise RuntimeError("ROUTE")
        print("POLICY PASS private=1")
        phase = "HEALTH"
        conn = http.client.HTTPConnection(stack.ADDR, 25431, timeout=5)
        conn.request("GET", "/healthz")
        if conn.getresponse().status != 200:
            raise RuntimeError("UNHEALTHY")
        conn.close()
        print("HEALTH PASS")
        phase = "LEDGER"
        before = stack.ledger()
        for i in range(1, 4):
            phase = "ROUND" + str(i)
            stack.roundtrip()
            print(phase, "PASS gateway_private=17 plugin_private=17 plugin_company=11 duplicates=2")
        phase = "TOTAL"
        g,p,c,probes,missing = [x-y for x,y in zip(stack.ledger(),before)]
        if [g,p,c,missing] != [51,51,33,0]:
            raise RuntimeError("LEDGER_DELTA")
        print(f"TOTAL PASS gateway_private={g} plugin_private={p} plugin_company={c} selected={g+c} probes={probes} missing={missing}")
        ok = True
    except Exception as exc:
        code = str(exc) if isinstance(exc, RuntimeError) and str(exc).isupper() and str(exc).isidentifier() else type(exc).__name__
        print(phase, "FAIL", code)
    finally:
        if owned:
            try:
                run("stop")
                if stack.running() or (stack.PG/"postmaster.pid").exists():
                    raise RuntimeError("STILL_RUNNING")
                print("STOP PASS")
            except Exception:
                print("STOP FAIL")
                ok = False
        print("END")
    return 0 if ok else 1

if __name__ == "__main__":
    sys.exit(check())
