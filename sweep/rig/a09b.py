# a09b.py: more of A09: two effects of the same name, Thunderwave's push, evidence of 23 and 25
from a09 import *
import io, contextlib
def s04b():
    'thunderwave pushes'
    D=json.loads(json.dumps(DRU)); D['sheet']['full']['preparedSpellKeys']=sp('thunderwave','moonbeam')
    t=Table('A09-04b',chars=(WIZ,LOCK,D)); t.start(2,at={'Goblin 1':(6,12),'Goblin 2':(7,13)}); t.to('Musgo'); 
    print(r_(t.tcast('Musgo','thunderwave',1,direction={'dx':1,'dy':0}),900)); wins(t); saves(t); t.logs(4,('Vela',)); rolld(t,t.P['Musgo'],sum=10) ; print([(c['label'],c.get('position')) for c in t.enc()['combatants']]); t.logs(4,('Vela',))
def s24():
    'two blessings of the same name on the druid'
    def before(t):
        with contextlib.redirect_stdout(io.StringIO()): B(t)
        s={'namePt':'Bênção de Teste','level':1,'schoolKey':'school:enchantment','castingTime':{'unit':'CASTING_TIME_UNIT_ACTION','amount':1},'range':{'kind':'SPELL_RANGE_KIND_RANGED','distanceFt':30},'duration':{'kind':'SPELL_DURATION_KIND_TIMED','amount':1,'unit':'SPELL_DURATION_UNIT_MINUTE','upTo':True},'concentration':True,'components':{'verbal':True},'classKeys':[t.k],'descPt':['O alvo soma 1d4 aos ataques e testes de resistência.'],'target':{'kind':'TABLE_SPELL_TARGET_KIND_CREATURE'},'effect':{'applies':'TABLE_EFFECT_APPLIES_ALL','modifiers':[{'kind':'TABLE_EFFECT_MODIFIER_KIND_ROLL_DIE','die':4,'sign':1,'appliesTo':['TABLE_EFFECT_ROLL_KIND_ATTACK','TABLE_EFFECT_ROLL_KIND_SAVE']}],'visibility':'TABLE_EFFECT_AUDIENCE_PUBLIC'}}
        ok,j=t.M.try_('CreateTableEntry',campaignId=t.c,tableSpell=s,idempotencyKey=str(uuid.uuid4())); print('spell',ok,J(j,1200) if not ok else j['entry']['key']); t.b=j['entry']['key'] if ok else sys.exit()
        for c in (I1,I2): c['sheet']['full']['classes'][0]['classKey']=t.k; c['sheet']['full']['preparedSpellKeys']=[t.b]
    B,INV=art(); I1,I2=[json.loads(json.dumps(INV)) for _ in 'ab']; I2['name']='Brasa'
    t=Table('A09-24',chars=(I1,I2,DRU),before=before); t.start(1,at={'Goblin':(6,13)})
    for w in ('Vela','Brasa'):
        t.to(w); b=t.castbody(w,'x',1,['Musgo']); b['spellKey']=t.b; print(w,r_(t.try_(t.P[w],'CastSpell',**b),300))
    look(t,'Musgo'); t.to('Musgo'); r=t.atk('Musgo','equipment:scimitar','Goblin',10,t.P['Musgo'],extraDieFaces=[3]); print(J(r['roll'],900)); [t.try_(t.M,'DiscardPendingDamage',pendingDamageId=d['id']) for d in pds(t)]
    print('Vela drops hers',r_(t.try_(t.P['Vela'],'EndConcentration',combatantId=t.id('Vela')),100)); look(t,'Musgo'); t.logs(5,('Vela',)); t.save('A09-24.json') if 0 else None
def art():
    src=open('arti.py').read().split("t=Table(")[0]; g={}; exec(src,g); return g['before'],g['INV']
def s23b(): s23keep(s23,'A09-23.json')
def s25b(): s23keep(s25,'A09-25.json')
def s17c(): s23keep(s17b,'A09-17-faerie-fire-hidden.json')
def s23keep(f,name):
    import rig
    f(); p=ROOT/'sweep/evidence'/name; p.write_text(json.dumps(rig.TRACE,ensure_ascii=False,indent=1)); print(name)
if __name__=='__main__': run(globals())
