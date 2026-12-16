import contextlib
import io
import unittest
from unittest.mock import patch
from cache_probe import CacheProbe, numeric

class CacheTests(unittest.TestCase):
    def setUp(self):
        output=contextlib.redirect_stdout(io.StringIO())
        output.__enter__()
        self.addCleanup(output.__exit__,None,None,None)

    def sample(self,probe,p=4150,hit=0,extra=None,ledger_hit=None):
        u={"prompt_tokens":p,"completion_tokens":8,"total_tokens":p+8,
           "prompt_tokens_details":{"cached_tokens":hit}}
        u.update(extra or {})
        read=hit if ledger_hit is None else ledger_hit
        return probe.observe(u,[1,p-read,8,read,0,0,p+8,0],True)

    def test_plans(self):
        for plan,count in (("1",2),("2",3),("3",5)):
            probe=CacheProbe(plan)
            prompts=[]
            with patch("cache_probe.time.sleep") as sleep:
                for i in range(count):
                    body=probe.prepare("fixture")
                    self.assertEqual(body["max_tokens"],64)
                    self.assertIsNone(probe.prepare("fixture"))
                    prompts.append(body["messages"][0]["content"])
                    self.sample(probe,4150 if i<3 else 8200)
                self.assertEqual([x.args[0] for x in sleep.call_args_list],([5] if count==2 else [5,30] if count==3 else [5,30,5]))
            self.assertIsNone(probe.prepare("fixture"))
            self.assertEqual(probe.sent,count)
            self.assertEqual(probe.reason,"NO_HIT_REPORTED")
            self.assertEqual(prompts[0],prompts[1])
            if count>=3:
                self.assertEqual(prompts[0][:-2],prompts[2][:-2])
                self.assertNotEqual(prompts[0],prompts[2])
            if count==5:
                self.assertEqual(prompts[3],prompts[4])
                self.assertGreater(len(prompts[3]),len(prompts[0]))

    def test_stop(self):
        for reason,kwargs in (("HIT",{"hit":1024}),("BUDGET",{"p":4900}),
                              ("INCOMPLETE",{"extra":{"total_tokens":None}}),
                              ("CHECK_MAPPING",{"hit":1024,"ledger_hit":0}),
                              ("CHECK_EXTRA_CACHE",{"extra":{"cache_hit_tokens":16}}),
                              ("NO_CACHE_FIELDS",{"extra":{"prompt_tokens_details":{}}})):
            probe=CacheProbe("1",True)
            probe.prepare("fixture")
            self.sample(probe,**kwargs)
            self.assertIsNone(probe.prepare("fixture"))
            self.assertEqual(probe.reason,reason)
            self.assertEqual(probe.sent,1)

    def test_numeric(self):
        row={"prompt_tokens":90,"secret":123,"api_key":42,"info":"private","details":{"cached":4}}
        self.assertEqual(dict(numeric(row)),{"prompt_tokens":90,"details.cached":4})

if __name__=="__main__":
    unittest.main()
