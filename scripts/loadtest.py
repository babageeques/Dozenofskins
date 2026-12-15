#!/usr/bin/env python3
"""Fire 100 player lookups (ASCII, Chinese, unusual characters) at the API and report results.
usage: loadtest.py [base_url] [concurrency]"""
import sys, time, urllib.request, urllib.parse, urllib.error, statistics, concurrent.futures as cf

BASE = (sys.argv[1] if len(sys.argv) > 1 else "http://localhost:8080").rstrip("/")
CONC = int(sys.argv[2]) if len(sys.argv) > 2 else 10

mojang = ["Notch", "jeb_", "Dinnerbone", "Grumm", "Technoblade", "Dream", "GeorgeNotFound", "Sapnap", "TommyInnit",
          "Tubbo_", "Ph1LzA", "WilburSoot", "Philza", "Skeppy", "BadBoyHalo", "Mumbo_Jumbo", "Grian", "xisumavoid",
          "Hermitcraft", "CaptainSparklez", "Dantdm", "Stampylonghead", "Sethbling", "Vikkstar123", "Fruitberries",
          "Hypixel", "Herobrine", "Steve", "Alex", "MegalodonUwU"]
chinese = ["测试", "玩家", "苹果", "小明", "李雷", "韩梅梅", "龙", "我的世界", "皮肤", "猫咪", "星空", "月亮", "阿里",
           "张三", "王小二", "黑暗骑士", "凤凰", "雪花", "小可爱", "大魔王", "樱花", "夜雨", "清风", "梦想", "勇者"]
unusual = ["Привет", "игрок", "ñandú", "Zoë", "Ünïcode", "日本語", "ひらがな", "カタカナ", "한국어", "ελληνικά",
           "עברית", "ไทย", "Player.Name", "a-b-c", "x_x_x", "$pecial", "100%", "caf\u00e9", "Åsa", "Łukasz",
           "Ёж", "ß", "ǅ", "①②③", "(paren)", "[brackets]", "a;b", "a:b", "!bang", "^caret"]
names = (mojang + chinese + unusual)[:100]
# pad with generated names so the run is exactly 100
i = 0
while len(names) < 100:
    names.append(f"zzperf{i}"); i += 1
types = ["avatar", "bust", "isohead", "skin"]
MISSING = "zzqxjvk_nonexistent_99"

def get(path):
    t = time.perf_counter()
    try:
        with urllib.request.urlopen(BASE + path, timeout=30) as r:
            body = r.read()
            return r.status, r.headers.get("Content-Type", ""), r.headers.get("ETag", ""), len(body), time.perf_counter() - t
    except urllib.error.HTTPError as e:
        return e.code, e.headers.get("Content-Type", ""), "", 0, time.perf_counter() - t
    except Exception as e:
        return 0, str(e)[:40], "", 0, time.perf_counter() - t

def req(n):
    kind = types[hash(n) % len(types)] if False else types[names.index(n) % len(types)]
    return n, kind, get(f"/{kind}/{urllib.parse.quote(n)}/128")

fallback = {k: get(f"/{k}/{MISSING}/128")[2] for k in types}
t0 = time.perf_counter()
with cf.ThreadPoolExecutor(CONC) as ex:
    res = list(ex.map(req, names))
wall = time.perf_counter() - t0

ok = [r for r in res if r[2][0] == 200 and r[2][1].startswith("image/png")]
found = [r for r in ok if r[2][2] != fallback[r[1]]]
bad = [r for r in res if r not in ok]
lat = sorted(r[2][4] * 1000 for r in res)
print(f"requests={len(res)} ok_png={len(ok)} real_skin={len(found)} default_skin={len(ok)-len(found)} failed={len(bad)}")
print(f"wall={wall:.2f}s throughput={len(res)/wall:.1f}/s  latency ms: p50={statistics.median(lat):.0f} p95={lat[int(len(lat)*.95)-1]:.0f} max={lat[-1]:.0f}")
for grp, g in (("mojang", mojang), ("chinese", chinese), ("unusual", unusual)):
    rr = [r for r in res if r[0] in g]
    f = sum(1 for r in rr if r in found)
    k = sum(1 for r in rr if r in ok)
    gl = sorted(r[2][4] * 1000 for r in rr)
    print(f"{grp:8} n={len(rr)} ok={k} real_skin={f} mean={statistics.mean(gl):.0f}ms p50={statistics.median(gl):.0f}ms max={gl[-1]:.0f}ms")
for n, kind, r in bad:
    print("FAIL", kind, n, r[0], r[1])
