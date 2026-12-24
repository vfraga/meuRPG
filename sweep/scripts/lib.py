"""A small client of the public API (Connect over JSON) for the sweep."""
import json, os, re, html, struct, subprocess, sys, urllib.parse, urllib.request, urllib.error, uuid, zlib
BASE = os.environ.get("BASE", "http://localhost:8080")
SVC = {}
def _load():
    root = os.path.join(os.path.dirname(__file__), "../../proto/meurpg")
    for d, _, fs in os.walk(root):
        for f in fs:
            t = open(os.path.join(d, f)).read()
            pkg = re.search(r"^package ([\w.]+);", t, re.M)
            for s in re.finditer(r"^service (\w+) \{(.*?)^\}", t, re.M | re.S):
                for r in re.finditer(r"rpc (\w+)\((stream )?(\w+)", s[2]):
                    SVC[r[1]] = (f"{pkg[1]}.{s[1]}", r[3])
_load()
IDEM = set()
def _idem():
    root = os.path.join(os.path.dirname(__file__), "../../proto/meurpg")
    for d, _, fs in os.walk(root):
        for f in fs:
            t = open(os.path.join(d, f)).read()
            for m in re.finditer(r"^message (\w+) \{(.*?)^\}", t, re.M | re.S):
                if "idempotency_key" in m[2]: IDEM.add(m[1])
_idem()
class Err(Exception):
    def __init__(s, status, body): s.status, s.body = status, body; super().__init__(f"{status} {json.dumps(body, ensure_ascii=False)[:900]}")
class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, *a): return None
_op = urllib.request.build_opener(NoRedirect)
def _raw(url, data=None, headers={}):
    try: r = _op.open(urllib.request.Request(url, data=data, headers=headers), timeout=20)
    except urllib.error.HTTPError as e: r = e
    return r.status if hasattr(r, "status") else r.code, r.headers, r.read()
class Person:
    def __init__(self, n, name):
        self.name = name; self.subject = f"devidp-mesa-{n}"
        _, h, _ = _raw(BASE + "/auth/login?return_to=/")
        login = [c.split(";")[0] for c in h.get_all("Set-Cookie") if "login" in c][0]
        auth = h["Location"]
        _, _, page = _raw(auth); page = page.decode()
        act = html.unescape(re.search(r'<form method="post" action="([^"]*)"', page)[1])
        form = {k: html.unescape(v) for k, v in re.findall(r'<input type="hidden" name="([^"]*)" value="([^"]*)">', page)}
        form["user"] = self.subject
        _, h, _ = _raw(urllib.parse.urljoin(auth, act), urllib.parse.urlencode(form).encode(), {"Content-Type": "application/x-www-form-urlencoded"})
        _, h, _ = _raw(h["Location"], None, {"Cookie": login})
        self.cookie = [c.split(";")[0] for c in h.get_all("Set-Cookie") if "session" in c][0]
    def call(self, m, key=None, **b):
        svc, req = SVC[m]
        if req in IDEM and "idempotencyKey" not in b: b["idempotencyKey"] = key or str(uuid.uuid4())
        st, _, body = _raw(f"{BASE}/{svc}/{m}", json.dumps(b).encode(), {"Content-Type": "application/json", "Connect-Protocol-Version": "1", "Cookie": self.cookie, "Origin": BASE})
        body = json.loads(body or b"{}")
        if st != 200:
            for d in body.get("details", []): d.pop("value", None)
            raise Err(st, body)
        return body
def png(cols, rows, walls, px=40):
    raw = bytearray()
    for y in range(rows * px):
        raw.append(0)
        for c in range(cols):
            raw += (b"\x2e\x2a\x26" if (c, y // px) in walls else (b"\xa8\x97\x7a" if (c + y // px) % 2 else b"\xb4\xa4\x88")) * px
    ch = lambda t, d: struct.pack(">I", len(d)) + t + d + struct.pack(">I", zlib.crc32(t + d))
    return b"\x89PNG\r\n\x1a\n" + ch(b"IHDR", struct.pack(">IIBBBBB", cols * px, rows * px, 8, 2, 0, 0, 0)) + ch(b"IDAT", zlib.compress(bytes(raw))) + ch(b"IEND", b"")
def sc(*a): return dict(zip(("strength", "dexterity", "constitution", "intelligence", "wisdom", "charisma"), a))
def sheet(cls, level, sub, scores, race="race:human", subrace="", skills=(), armor="", shield=False, weapons=(), cantrips=(), spells=(), **kw):
    c = {"classKey": cls, "level": level}
    if sub: c["subclassKey"] = sub
    return {"baseScores": scores, "raceKey": race, "subraceKey": subrace, "classes": [c],
            "customBackground": {"name": "Aventureiro", "skillKeys": ["skill:insight", "skill:animal-handling"]},
            "skillProficiencyKeys": list(skills), "hitPoints": {"method": "HIT_POINTS_METHOD_AVERAGE"}, "armorKey": armor, "shield": shield,
            "weaponKeys": list(weapons), "cantripKeys": list(cantrips), "knownSpellKeys": list(spells), "preparedSpellKeys": list(spells), **kw}
def choose(p, camp, sh, prefer=()):
    for _ in range(14):
        gs = p.call("PreviewChoices", campaignId=camp, kind="CHARACTER_KIND_PLAYER", sheet={"full": sh}).get("groups", [])
        n0 = json.dumps(sh); taken = set()
        for g in gs:
            for ch in g.get("choices", []):
                miss = ch.get("missing", 0)
                if ch.get("kind") == "CHOICE_KIND_ABILITY_SCORE_IMPROVEMENT":
                    x = sh.setdefault("extraAbilityBonuses", sc(0, 0, 0, 0, 0, 0))
                    for a in ("strength", "dexterity", "constitution", "intelligence", "wisdom", "charisma") * 2:
                        while miss > 0 and sh["baseScores"][a] > 8 and x[a] < 2: sh["baseScores"][a] -= 1; x[a] += 1; miss -= 1
                    continue
                opts = sorted(ch.get("options", []), key=lambda o: not any(q in o.get("key", "") for q in prefer))
                for o in opts:
                    if miss <= 0: break
                    k, sk = o.get("key"), o.get("storedKey")
                    if k in ch.get("picked", []) or sk in sh.get("featureChoiceKeys", []) or k in taken or o.get("reasonPt") or o.get("needsText"): continue
                    if k.startswith(("language:", "proficiency:")): taken.add(k)
                    sh.setdefault("featureChoiceKeys", []).append(sk); miss -= 1
        if json.dumps(sh) == n0: return sh
    return sh
class Table:
    COLS, ROWS = 24, 16
    def __init__(s, name, npeople=4, first=2, master=1, dice=None):
        s.m = Person(master, "Mestre"); s.p = [Person(first + i, f"J{i+1}") for i in range(npeople)]
        s.camp = s.m.call("CreateCampaign", name=name, xpMode="XP_MODE_ENEMIES")["campaign"]["id"]
        for q in s.p:
            t = s.m.call("CreateInvite", campaignId=s.camp, maxUses=1, expiresIn="3600s")["token"]
            q.call("AcceptInvite", token=t)
        s.ch = {}; s.enc = None; s.map = None
    def c(s, who, m, **b): return who.call(m, campaignId=s.camp, **b)
    def e(s, who, m, **b): return who.call(m, campaignId=s.camp, encounterId=s.enc, **b)
    def char(s, i, name, sh, prefer=()):
        sh = choose(s.p[i], s.camp, sh, prefer)
        r = s.c(s.p[i], "CreateCharacter", kind="CHARACTER_KIND_PLAYER", name=name, sheet={"full": sh})
        s.ch[name] = r["character"]["id"]; return r["character"]
    def mkmap(s, walls=(), fog=False):
        walls = set(walls); b = "x" + uuid.uuid4().hex
        body = (f'--{b}\r\nContent-Disposition: form-data; name="campaign_id"\r\n\r\n{s.camp}\r\n--{b}\r\nContent-Disposition: form-data; name="file"; filename="m.png"\r\nContent-Type: image/png\r\n\r\n').encode() + png(s.COLS, s.ROWS, walls) + f"\r\n--{b}--\r\n".encode()
        st, _, r = _raw(BASE + "/uploads/images", body, {"Content-Type": f"multipart/form-data; boundary={b}", "Cookie": s.m.cookie, "Origin": BASE})
        img = json.loads(r)["id"]
        s.map = s.c(s.m, "CreateMap", name="Masmorra", imageId=img)["map"]["id"]
        s.c(s.m, "SetMapRevealed", mapId=s.map, revealed=True); s.c(s.m, "SetMapGrid", mapId=s.map, columns=s.COLS)
        if walls: s.c(s.m, "PaintMapCells", mapId=s.map, layer="MAP_LAYER_WALL", value=1, squares=[{"col": a, "row": b} for a, b in walls])
        s.c(s.m, "SetMapFog", mapId=s.map, fogEnabled=fog, baseLight="LIGHT_LEVEL_BRIGHT")
    def token(s, cid, col, row):
        mid = lambda i, n: ((2 * i + 1) * 10000 + n) // (2 * n)
        s.c(s.m, "PlaceMapToken", mapId=s.map, characterId=cid, xBp=mid(col, s.COLS), yBp=mid(row, s.ROWS))
    def session(s):
        s.sess = s.c(s.m, "StartGameSession")["gameSession"]["id"]
        if s.map: s.c(s.m, "SetCurrentMap", mapId=s.map)
    def fight(s, monsters=(), chars=None, mode="ENCOUNTER_MODE_GRID", hidden=False, npcs=()):
        r = s.c(s.m, "StartEncounter", name="Luta", participants=[{"characterId": s.ch[n], "count": 1} for n in (chars or s.ch)] + [{"characterId": n, "count": 1} for n in npcs],
                mode=mode, monsters=[{"creatureKey": k, "count": n, "name": nm} for k, n, nm in monsters], monsterHitPoints="MONSTER_HIT_POINTS_AVERAGE", monstersHidden=hidden)
        s.enc = r["encounter"]["id"]; return r["encounter"]
    def en(s, who=None): return (who or s.m).call("GetEncounter", campaignId=s.camp, encounterId=s.enc)["encounter"]
    def cb(s, label, who=None): return next(c for c in s.en(who)["combatants"] if c["label"] == label)
    def id(s, label): return s.cb(label)["id"]
    def init(s, order):
        """order: labels, first acts first."""
        n = 20
        for c in s.en()["combatants"]:
            if c.get("initiative") is None and not c.get("actsOnOwnerBonus"):
                try: s.e(s.m, "SubmitInitiative", combatantId=c["id"], d20Face=max(1, 20 - order.index(c["label"])) if c["label"] in order else 1)
                except Err as x: print("init", c["label"], x)
        es = sorted(s.en()["combatants"], key=lambda c: -c.get("initiative", 0)); return [(c["label"], c.get("initiative")) for c in es]
    def begin(s): return s.e(s.m, "BeginCombat")
    def cur(s): 
        e = s.en(); return next((c for c in e["combatants"] if c["id"] == e.get("currentCombatantId")), None)
    def place(s, label, col, row): return s.e(s.m, "MoveCombatant", combatantId=s.id(label), col=col, row=row, forced=True)
    def end(s, who=None, discard=True):
        c = s.cur(); return s.e(who or s.m, "EndTurn", expectedCombatantId=c["id"], discardPendingDamage=discard, expectedRound=s.en()["round"])
    def to(s, label):
        for _ in range(40):
            c = s.cur()
            if c and (c["label"] == label or s.id(label) in s.en().get("turnGroupIds", [])): return
            s.clear(); s.end()
        raise Exception("never reached " + label)
    def clear(s):
        """passes every open window as the master."""
        e = s.en()
        for w in e.get("reactionWindows", []):
            if w.get("status") == "REACTION_WINDOW_STATUS_OPEN" or w.get("answerNow"):
                for a in ("REACTION_CHOICE_PASS", "REACTION_CHOICE_USE"):
                    try: s.e(s.m, "AnswerReaction", windowId=w["id"], answer=a, rollInApp=True); break
                    except Err as x: last = x
        for r in e.get("hitRiders", []):
            try: s.e(s.m, "UseHitRider", riderId=r["id"], choice="HIT_RIDER_CHOICE_DECLINE")
            except Err as x: print("rider", x)
    def hit(s, who, a, key, t, face=None, **k):
        roll = {"d20Face": face} if face else {"rollInApp": True}
        return s.e(who, "RollAttack", attackerId=s.id(a), attackKey=key, targetId=s.id(t), **roll, **k)
    def log(s, who, since=""): return sorted((x for r in s.e(who, "ListCombatLog").get("rounds", []) for x in r.get("entries", []) if x["at"].replace("Z", "").ljust(29, "0") + "Z" > since), key=lambda x: x["at"])
    def seq(s): return max([x["at"].replace("Z", "").ljust(29, "0") + "Z" for x in s.log(s.m)] + [""])
    def view(s, label, *people):
        """what each reads of one combatant."""
        for w in (s.m, *people):
            try: c = s.cb(label, w)
            except StopIteration: print("  ", w.name, "does not see", label); continue
            print("  ", w.name, {k: c.get(k) for k in ("hitPointsCurrent", "hitPointsTemporary", "state", "conditions", "col", "row", "movementLeftFt", "speedFt", "concentrationSpellNamePt", "defeated") if c.get(k) not in (None, [], "")}, [x.get("labelPt") or x for x in c.get("effectLabels", [])])
def J(x, n=1500): print(json.dumps(x, ensure_ascii=False)[:n])
def T(f, *a, **k):
    """runs, prints a refusal instead of raising."""
    try: return f(*a, **k)
    except Err as x: print("   REFUSED", x); return None
DROP = {"id", "at", "actorId", "targetId", "round", "seq", "kind", "undoable", "key", "diceCount", "criticalRule", "damageTypeKey", "distanceDft", "cover", "status"}
def slim(x):
    if isinstance(x, dict): return {k: slim(v) for k, v in x.items() if k not in DROP and not k.endswith("Id") and v not in (None, "", [], {}, False)}
    if isinstance(x, list): return [slim(v) for v in x]
    return x
def logs(t, since, *who, n=420):
    for w in (t.m, *who):
        for x in t.log(w, since): print(f"   [{w.name:6}] {x['kind'][16:]} {json.dumps(slim(x), ensure_ascii=False)[:n]}")
def full(t, who, a, key, tgt, face=None, dmg=None, apply=True, parts=None, extras=None, **k):
    """an attack to its end: returns (attack answer, damage answer)."""
    r = t.hit(who, a, key, tgt, face, **k); pid = (r.get("pendingDamage") or {}).get("id")
    if not pid: return r, None
    b = {"typedSum": dmg} if dmg is not None else {"rollInApp": True}
    if parts: b = {"typedParts": parts}
    if extras is not None: b["selectedExtras"] = extras; b["extrasChosen"] = True
    d = t.e(who, "RollDamage", pendingDamageId=pid, **b)
    st = (d.get("pendingDamage") or {}).get("status", "")
    if apply and st.endswith("_ROLLED"): d = t.e(t.m, "ApplyPendingDamage", pendingDamageId=pid)
    return r, d

