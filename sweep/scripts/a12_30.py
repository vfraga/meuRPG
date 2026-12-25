"""A table with a small class of its own ("Consertador", text and numbers mine): healing, two hooks at 0 hit points, an aura on saves, a companion."""
from setup import *
import setup
PKG['R'] = 'rules'
P = people(); gm = P[0]
f3 = os.path.expanduser('~/T3.json')
T = json.load(open(f3)) if os.path.exists(f3) else build('Mesa oficina', [PARTY[0], PARTY[2]]); c = T['c']; json.dump(T, open(f3, 'w'))
D = gm.call('RTableContentService/GetClassTableDefaults', dict(campaignId=c))
half = next((t for t in D['tables'] if t.get('kind') == 'half'), None); print('half table', bool(half), half and {k: half[k] for k in half if k != 'rows'})
ef = lambda **k: k
feats = {
 1: [dict(namePt='Remendo rápido', descPt=['Você ajusta o equipamento de um aliado e ele respira melhor.'], effects=[
       ef(type='resource', resource='remendo', max='3', recharge='long_rest'),
       ef(type='grant_action', economy='bonus_action', resource='remendo', cost='1', textPt='Um aliado a até 9 m recupera pontos de vida.', use=dict(targets=dict(min=1, max=1, who='FEATURE_TARGET_WHO_ALLY', rangeFt=30), applies=dict(heal='1d6+3')))]),
     dict(namePt='Ferramentas afiadas', descPt=['Você domina ferramentas de ladrão.'], effects=[ef(type='proficiency', proficiency='proficiency:thieves-tools', level='expertise')])],
 2: [dict(namePt='Mola de segurança', descPt=['Quando você cairia, a mola o segura.'], effects=[
       ef(type='resource', resource='mola', max='1', recharge='long_rest'), ef(type='on_event', event='drop_to_zero', resource='mola', cost='1', heal='1d4')]),
     dict(namePt='Zumbido protetor', descPt=['Aliados perto resistem melhor.'], effects=[ef(type='aura', aura=dict(applies='TABLE_EFFECT_APPLIES_ALL', modifiers=[dict(kind='TABLE_EFFECT_MODIFIER_KIND_ROLL_BONUS', value=2, appliesTo=['TABLE_EFFECT_ROLL_KIND_SAVE'])], playerLabelPt='Zumbido', visibility='TABLE_EFFECT_AUDIENCE_PUBLIC', aura=dict(radiusFt=30, affects='TABLE_AURA_AFFECTS_ALLIES')))])],
 3: [dict(namePt='Lata, a companheira', descPt=['Uma máquina com jeito de lobo anda ao seu lado.'], effects=[ef(type='resource', resource='lata', max='2', recharge='long_rest')], summon=dict(resourceKey='lata', resourceCost=1, creatureKeys=['monster:wolf'], count='1', turnMode='TABLE_SUMMON_TURN_MODE_OWNER_BONUS_ACTION', role='TABLE_SUMMON_ROLE_COMPANION', maxLive=1, replaces='TABLE_SUMMON_REPLACES_SAME_SUMMON', castingTime=dict(unit='CASTING_TIME_UNIT_ACTION', amount=1), duration=dict(kind='SPELL_DURATION_KIND_UNTIL_DISPELLED')))],
}
rows = half['rows'] if half else [dict(profBonus=b) for b in D['profBonus']]
lv = [dict(r, features=feats.get(i + 1, [])) for i, r in enumerate(rows)]
tc = dict(namePt='Consertador', hitDie=8, savingThrows=['ABILITY_CONSTITUTION', 'ABILITY_INTELLIGENCE'], skillChoose=2, skillFrom=['skill:arcana', 'skill:investigation', 'skill:medicine', 'skill:perception'], proficiencies=['proficiency:light-armor', 'proficiency:simple-weapons'], subclassLevel=3, asiLevels=D['asiLevels'], levels=lv)
if half: tc['casting'] = dict(kind='half', ability='ABILITY_INTELLIGENCE', preparation=half.get('preparation'), listFrom='class:wizard', startLevel=half.get('startLevel', 2))
r = gm.call('RTableContentService/CreateTableEntry', dict(campaignId=c, tableClass=tc, idempotencyKey=key())); err(r) and print(json.dumps((r.get('details') or [{}])[0].get('debug') if 'details' in r else r, ensure_ascii=False)[-900:]); print('class', err(r) or 'ok', json.dumps(r, ensure_ascii=False)[:500] if err(r) else ''); 
if err(r): sys.exit()
e = r.get('entry', r); print({k: (v if not isinstance(v, (dict, list)) else '..') for k, v in e.items()}); T['cls'] = e.get('key')
json.dump(T, open(os.path.expanduser('~/T3.json'), 'w'))
