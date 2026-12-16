"""Local tests only. No upstream or real credentials required."""
import contextlib
import http.server
import io
import json
import os
import ssl
import threading
import unittest
from unittest.mock import patch
import live

class TestOrigin(unittest.TestCase):
    def test_validate(self):
        for bad in ("http://localhost/v1/chat/completions","https://account@example.invalid/chat/completions",
                    "https://example.invalid/chat/completions?k=val","https://example.invalid/v1"):
            with self.assertRaises(ValueError):
                live.endpoint(bad)

    def test_http_opt_in(self):
        base="http://127.0.0.1:8443/v1"
        self.assertEqual(live.http_endpoint(base).path,"/v1/chat/completions")
        for bad in (base+"?q=1",base+"#x",base+"/other","http://host:123/v1",base.replace("127","user@127"),"http://169.254.1.1:123/v1"):
            with self.assertRaises(ValueError):
                live.http_endpoint(bad)
        lab=live.Lab(False)
        lab.target=live.http_endpoint(base)
        with self.assertRaises(ValueError):
            lab.upstream()

    def test_fields(self):
        self.assertEqual(-1,live.number({"v":True},"v"))
        self.assertEqual(-1,live.number({"v":"5"},"v"))
        self.assertEqual(0,live.number({"v":0},"v"))

    @unittest.skipUnless(os.environ.get("P3_TEST_LOCAL_TLS")=="1","requires a stopped local lab with test certificates")
    def test_loopback(self):
        for tls in (True,False):
            with self.subTest(tls=tls):
                self.loopback(tls)
        self.loopback(False,cache=True)
        self.loopback(False,cache=True,fail=True)

    def loopback(self,tls,cache=False,fail=False):
        calls=[]
        class Handler(http.server.BaseHTTPRequestHandler):
            def log_message(self,*args):
                pass
            def do_POST(self):
                calls.append((self.headers.get("authorization"),json.loads(self.rfile.read(int(self.headers["Content-Length"])))))
                if fail:
                    self.send_response(503)
                    self.end_headers()
                    return
                fake=live.Lab(True)
                fake.cache=cache
                fake.calls=len(calls)
                body=fake.upstream()
                self.send_response(200)
                self.send_header("Content-Type","text/event-stream")
                self.send_header("Content-Length",str(len(body)))
                self.end_headers()
                self.wfile.write(body)
        class Local(live.Lab):
            def run(self):
                server=http.server.ThreadingHTTPServer(("127.0.0.1",0),Handler)
                context=ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER)
                context.load_cert_chain("server.pem","server.key")
                server.socket=context.wrap_socket(server.socket,server_side=True)
                threading.Thread(target=server.serve_forever,daemon=True).start()
                self.target=live.endpoint(f"https://127.0.0.1:{server.server_port}/v1/chat/completions")
                self.rounds=2
                if cache:
                    self.cache=live.CacheProbe("3",local=True)
                    self.rounds=self.cache.limit
                try:
                    with patch.dict(os.environ,SSL_CERT_FILE=str(live.stack.ROOT/"ca.pem")),patch("getpass.getpass",return_value="local-test-only"):
                        return super().run()
                finally:
                    server.shutdown()
                    server.server_close()
        summary=io.StringIO()
        with contextlib.redirect_stdout(summary):
            lab=Local(False)
            if fail:
                with self.assertRaises(RuntimeError):
                    live.stack.serve(lab)
                self.assertEqual(1,len(calls))
                return
            live.stack.serve(lab)
            if cache:
                self.assertEqual("HIT",lab.cache.reason)
                self.assertEqual(2,lab.calls)
                self.assertEqual(calls[0][1],calls[1][1])
        self.assertEqual(2,len(calls))
        self.assertTrue(all(auth=="Bearer local-test-only" and body["model"]=="fixture" and body["stream"] for auth,body in calls))
        self.assertEqual(2,summary.getvalue().count("ledger_minus_total=0"))
        self.assertNotIn("local-test-only",summary.getvalue())

if __name__=="__main__":
    unittest.main()
