from lib import *
import pickle
def artificer(t):
    """a small artificer of the table's own content."""
    lv = [{"level": n} for n in range(1, 21)]
    r = t.c(t.m, "CreateTableEntry", tableClass={"namePt": "Engenhoqueiro", "hitDie": 8, "savingThrows": ["ABILITY_CONSTITUTION", "ABILITY_INTELLIGENCE"], "skillChoose": 2,
        "skillFrom": ["skill:arcana", "skill:investigation", "skill:perception", "skill:history"], "proficiencies": ["proficiency:light-armor", "proficiency:medium-armor", "proficiency:shields", "proficiency:simple-weapons"],
        "subclassLevel": 3, "asiLevels": [4, 8, 12, 16, 19]})
    return r
def party(name, first=2, who=("Dara", "Vex", "Orin", "Brasa"), fog=False, walls=(), mapped=True):
    t = Table(name, len(who), first)
    S = {
     "Dara": lambda: sheet("class:druid", 4, "subclass:land", sc(10, 14, 14, 10, 15, 8), race="race:elf", subrace="subrace:high-elf", skills=("skill:perception", "skill:nature"), armor="equipment:leather-armor", weapons=("equipment:scimitar", "equipment:quarterstaff"),
        cantrips=("spell:shillelagh", "spell:produce-flame"), spells=("spell:entangle", "spell:cure-wounds", "spell:faerie-fire", "spell:flaming-sphere", "spell:hold-person", "spell:thunderwave")),
     "Vex": lambda: sheet("class:warlock", 5, "subclass:fiend", sc(8, 14, 14, 10, 12, 15), race="race:tiefling", skills=("skill:arcana", "skill:deception"), armor="equipment:leather-armor", weapons=("equipment:dagger", "equipment:crossbow-light"),
        cantrips=("spell:eldritch-blast", "spell:chill-touch", "spell:minor-illusion"), spells=("spell:hellish-rebuke", "spell:hold-person", "spell:misty-step", "spell:charm-person", "spell:invisibility", "spell:fly")),
     "Orin": lambda: sheet("class:wizard", 5, "subclass:evocation", sc(8, 14, 14, 15, 12, 10), skills=("skill:arcana", "skill:history"), weapons=("equipment:dagger", "equipment:quarterstaff"),
        cantrips=("spell:fire-bolt", "spell:shocking-grasp", "spell:ray-of-frost", "spell:light"), spells=("spell:find-familiar", "spell:magic-missile", "spell:shield", "spell:thunderwave", "spell:burning-hands", "spell:misty-step", "spell:fireball")),
     "Brasa": lambda: sheet("class:fighter", 5, "subclass:champion", sc(15, 13, 15, 10, 12, 8), skills=("skill:athletics", "skill:perception"), armor="equipment:chain-mail", weapons=("equipment:shortsword", "equipment:handaxe", "equipment:longsword", "equipment:longbow", "equipment:net", "equipment:glaive")),
    }
    for i, n in enumerate(who):
        try: t.char(i, n, S[n](), prefer=("pact-of-the-chain", "agonizing", "repelling", "two-weapon", "great-weapon", "circle-of-the-land-forest"))
        except Err as x: print(n, x)
    if mapped:
        t.mkmap(walls, fog)
    return t
def save(t, f): pickle.dump(t, open(os.path.expanduser(f"~/p7/{f}.pkl"), "wb"))
def load(f): return pickle.load(open(os.path.expanduser(f"~/p7/{f}.pkl"), "rb"))
