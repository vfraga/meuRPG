from table import *
"""28 and 27: a table with two artificers (a small class of the table, with half slots, and two spells of its own)"""
TC = 'rules.v1.TableContentService'
def content(t):
    d = t.M(TC, 'GetClassTableDefaults', campaignId=t.camp)
    rows = next(x for x in d['tables'] if x.get('kind') == 'half' and x['preparation'] == 'prepared')['rows']
    cl = dict(namePt='Artífice da Mesa', hitDie=8, savingThrows=['ABILITY_CONSTITUTION', 'ABILITY_INTELLIGENCE'], skillChoose=2, skillFrom=['skill:arcana', 'skill:investigation', 'skill:perception'], proficiencies=['proficiency:light-armor', 'proficiency:simple-weapons'], subclassLevel=3, asiLevels=d['asiLevels'], levels=rows,
              casting=dict(kind='half', ability='ABILITY_INTELLIGENCE', preparation='prepared', startLevel=2, srdSpellKeys=['spell:cure-wounds', 'spell:faerie-fire', 'spell:invisibility', 'spell:heat-metal']))
    r = t.M(TC, 'CreateTableEntry', campaignId=t.camp, tableClass=cl, idempotencyKey=idk()); print(short(r, 400)); ck = next(iter(r.values())).get('key') or r['entry']['key']
    base = dict(level=1, schoolKey='school:evocation', castingTime=dict(unit='CASTING_TIME_UNIT_ACTION', amount=1), range=dict(kind='SPELL_RANGE_KIND_RANGED', distanceFt=60), components=dict(verbal=True), classKeys=[ck])
    f = t.M(TC, 'CreateTableEntry', campaignId=t.camp, idempotencyKey=idk(), tableSpell=dict(base, namePt='Faísca Guiada', duration=dict(kind='SPELL_DURATION_KIND_INSTANTANEOUS'), descPt=['Uma faísca salta até a criatura: 2d6 elétrico, metade se passar em Destreza.'], higherLevelPt=['Mais 1d6 por nível.'], target=dict(kind='TABLE_SPELL_TARGET_KIND_CREATURE'), save=dict(ability='ABILITY_DEXTERITY', onSuccess='SPELL_SAVE_SUCCESS_HALF'), damage=[dict(damageTypeKey='damage-type:lightning', dice='2d6', perSlotLevel='1d6')]))
    g = t.M(TC, 'CreateTableEntry', campaignId=t.camp, idempotencyKey=idk(), tableSpell=dict(base, namePt='Ajuste Fino', concentration=True, duration=dict(kind='SPELL_DURATION_KIND_TIMED', amount=1, unit='SPELL_DURATION_UNIT_MINUTE', upTo=True), descPt=['A arma da criatura acerta melhor: mais 1d4 nos ataques.'], target=dict(kind='TABLE_SPELL_TARGET_KIND_CREATURE'), effect=dict(applies='TABLE_EFFECT_APPLIES_ALL', visibility='TABLE_EFFECT_AUDIENCE_PUBLIC', playerLabelPt='Ajustado', modifiers=[dict(kind='TABLE_EFFECT_MODIFIER_KIND_ROLL_DIE', die=4, sign=1, appliesTo=['TABLE_EFFECT_ROLL_KIND_ATTACK'])])))
    k = lambda r: next(iter(r.values()))['key']
    keys = [k(f), k(g)]; print(keys)
    ch = lambda w: dict(CHARS['W'], name={'A': 'Aço', 'Z': 'Zinco'}[w], cls=ck, sc=None, can='', known='', prep=' '.join(keys + ['cure-wounds']), skills=['skill:arcana', 'skill:perception'])
    return dict(char=ch, spark=keys[0], tune=keys[1])
if __name__ == '__main__':
    t = load('x', who='WAZK', content=content); print(t.ch, t.keys['spark'])
