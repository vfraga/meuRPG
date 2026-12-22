"""The medians of a play-cost run. Usage: play-cost-summary.py <folder of result-<variant>-<group>-<repeat> folders>

A timed unit is a parallel subtest, or a top-level test without one. "summed" adds the units' Elapsed (it leaves out
the waiting of t.Parallel and the units that waited for the database template); "package" is the test binary's Elapsed; "step" is the go test command, compile included.
"world" is the time inside the outermost builders; "before" is, per unit, the larger of that and the time from the
first builder's start to the first combat start. Both shares are over the units that built a world.
"""

import collections
import glob
import json
import os
import re
import statistics
import sys

FROZEN = ["TestRollDamageIsFrozen", "TestCastSpellIsFrozen", "TestActionsRestIsFrozen", "TestTakeActionIsFrozen",
          "TestTurnOptionsAreFrozen", "TestRollAttackIsFrozen", "TestCastEndProtoIsFrozen"]
TEMPLATE_WAIT = 30  # seconds: no builder comes near it once the template exists
COST = re.compile(r"PLAYCOST (world|fight) (\S+) (\d+)")


def read(folder):
    paused, elapsed, world, fight = set(), {}, collections.defaultdict(float), {}
    package, failed = None, 0
    for line in open(os.path.join(folder, "test.json")):
        e = json.loads(line)
        action, test = e.get("Action"), e.get("Test")
        if action == "pause" and test and "/" in test:
            paused.add(test)
        if action in ("pass", "fail"):
            if test:
                elapsed[test] = e.get("Elapsed", 0)
                failed += action == "fail"
            elif e.get("Package", "").endswith("internal/play"):
                package = e.get("Elapsed")
        if action == "output":
            found = COST.search(e.get("Output", ""))
            if found:
                kind, name, ms = found.group(1), found.group(2), int(found.group(3)) / 1000
                if kind == "world":
                    world[name] += ms
                else:
                    fight[name] = ms

    def unit(name):
        parts = name.split("/")
        for i in range(len(parts), 1, -1):
            if "/".join(parts[:i]) in paused:
                return "/".join(parts[:i])
        return parts[0]

    split = {p.split("/")[0] for p in paused}
    units = {t: v for t, v in elapsed.items() if t == unit(t) and (t in paused or t not in split)}
    built, fought, orphan = collections.defaultdict(float), {}, 0.0
    for name, s in world.items():
        u = unit(name)
        if u in units:
            built[u] += s
        else:
            orphan += s
    for name, s in fight.items():
        if unit(name) in units:
            fought[unit(name)] = max(s, fought.get(unit(name), 0))

    def shares(names):
        total = sum(units[u] for u in names)
        if not total:
            return None
        return (len(names), total, 100 * sum(built[u] for u in names) / total,
                100 * sum(max(built[u], fought.get(u, 0)) for u in names) / total)

    # The first test binary to need a database migrates the template (about two minutes on CockroachDB) while the first
    # tests wait inside their builder: once per job, not a cost of building a table, so those units are left out.
    waited = [u for u in built if built[u] > TEMPLATE_WAIT]
    template = max((built[u] for u in waited), default=0)
    for u in waited:
        del units[u], built[u]
    by_frozen = {f: shares([u for u in built if u.split("/")[0] == f]) for f in FROZEN}
    step = os.path.join(folder, "step-seconds")
    return {
        "package": package, "summed": sum(units.values()), "step": int(open(step).read()), "failed": failed,
        "units": len(units), "waited": len(waited), "template": template, "orphan": orphan,
        "nproc": open(os.path.join(folder, "nproc")).read().strip(),
        "all": shares(list(built)),
        "fights": shares([u for u in built if u in fought and u.split("/")[0] not in FROZEN]),
        "other": shares([u for u in built if u.split("/")[0] not in FROZEN]),
        "frozen": {f: v for f, v in by_frozen.items() if v},
    }


def spread(values):
    values = [v for v in values if v is not None]
    if not values:
        return "-"
    return f"{statistics.median(values):.1f} [{min(values):.1f}..{max(values):.1f}] n={len(values)}"


runs = collections.defaultdict(list)
for folder in sorted(glob.glob(os.path.join(sys.argv[1], "result-*"))):
    name = re.fullmatch(r"result-(race-cover|race|plain)-(play-\d+)-(\d)", os.path.basename(folder))
    if not name or not os.path.exists(os.path.join(folder, "step-seconds")):
        print(f"no result in {folder}")
        continue
    r = read(folder)
    runs[name.group(1), name.group(2)].append(r)
    print(f"job {os.path.basename(folder)}: package {r['package']} s, summed {r['summed']:.0f} s, step {r['step']} s, "
          f"units {r['units']}, left out {r['waited']} that waited {r['template']:.0f} s for the template, failed {r['failed']}, world outside units {r['orphan']:.1f} s, nproc {r['nproc']}")

print("\n## Times, seconds (median [min..max])")
for key in sorted(runs):
    for what in ("package", "summed", "step"):
        print(f"- {key[0]} {key[1]} {what}: {spread([r[what] for r in runs[key]])}")

print("\n## Shares of summed unit time, percent")
for key in sorted(runs):
    for group in ("all", "other", "fights"):
        got = [r[group] for r in runs[key] if r[group]]
        if got:
            print(f"- {key[0]} {key[1]} {group} ({got[0][0]} units): world {spread([g[2] for g in got])}; "
                  f"before {spread([g[3] for g in got])}")
    for f in FROZEN:
        got = [r["frozen"][f] for r in runs[key] if f in r["frozen"]]
        if got:
            print(f"- {key[0]} {key[1]} {f} ({got[0][0]} scenarios, {statistics.median(g[1] for g in got):.0f} s): "
                  f"world {spread([g[2] for g in got])}; before {spread([g[3] for g in got])}")

print("\n## Both pinned parts together, and the ratios of the medians")
for what in ("package", "summed", "step"):
    totals = {}
    for variant in ("race-cover", "race", "plain"):
        for label, groups in (("frozen", ("play-9", "play-10")), ("hashed", ("play-1",))):
            meds = [statistics.median(r[what] for r in runs[variant, g] if r[what] is not None)
                    for g in groups if any(r[what] is not None for r in runs.get((variant, g), []))]
            if len(meds) == len(groups):
                totals[variant, label] = sum(meds)
    for label in ("frozen", "hashed"):
        v = {x: totals.get((x, label)) for x in ("race-cover", "race", "plain")}
        if all(v.values()):
            print(f"- {label} {what}: race-cover {v['race-cover']:.0f}, race {v['race']:.0f}, plain {v['plain']:.0f}; "
                  f"coverage x{v['race-cover'] / v['race']:.2f}, race x{v['race'] / v['plain']:.2f}")
