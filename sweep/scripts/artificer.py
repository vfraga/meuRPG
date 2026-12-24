"""The table's own class: a small half caster of our own invention, for the sweep."""
SL={1:[2],2:[2],3:[3],4:[3],5:[4,2],6:[4,2],7:[4,3],8:[4,3],9:[4,3,2],10:[4,3,2],11:[4,3,3],12:[4,3,3],13:[4,3,3,1],14:[4,3,3,1],15:[4,3,3,2],16:[4,3,3,2],17:[4,3,3,3,1],18:[4,3,3,3,1],19:[4,3,3,3,2],20:[4,3,3,3,2]}
def opt(k,n,t,inf,**kw): return dict(namePt=n,descPt=[t],infusion=inf,**kw)
def cls():
    lv=[]
    for i in range(1,21):
        s=(SL[i]+[0]*9)[:9]; feats=[]
        if i==1: feats=[dict(namePt='Remendo Arcano',descPt=['Você conserta um objeto pequeno com um toque.'])]
        if i==2: feats=[dict(namePt='Infundir Objetos',descPt=['Você põe magia em objetos.'],
            infusionRule=dict(limitSteps=[dict(classLevel=2,active=2),dict(classLevel=6,active=3)]),
            effects=[dict(type='choice',choice='feature',count=3)],
            options=[opt('defesa','Defesa Reforçada','A peça ganha +1 na CA.',dict(accepts='INFUSION_ACCEPTS_ARMOR_OR_SHIELD',effect='INFUSION_EFFECT_ITEM_BONUS',bonusSteps=[dict(classLevel=2,bonus=1),dict(classLevel=10,bonus=2)])),
              opt('arma','Arma Aguçada','A arma ganha +1.',dict(accepts='INFUSION_ACCEPTS_WEAPON',effect='INFUSION_EFFECT_ITEM_BONUS',bonusSteps=[dict(classLevel=2,bonus=1)])),
              opt('foco','Foco Afinado','O foco dá +1 no ataque de magia.',dict(accepts='INFUSION_ACCEPTS_SPELLCASTING_FOCUS',requiresAttunement=True,effect='INFUSION_EFFECT_SPELL_FOCUS_BONUS',bonusSteps=[dict(classLevel=2,bonus=1)])),
              opt('lanterna','Lanterna Fria','Um objeto brilha sem calor.',dict(accepts='INFUSION_ACCEPTS_ANY_OBJECT',effect='INFUSION_EFFECT_NONE')),
              opt('bumerangue','Arma que Volta','A arma volta à mão.',dict(accepts='INFUSION_ACCEPTS_THROWN_WEAPON',effect='INFUSION_EFFECT_RETURNING'))])]
        if i==3: feats=[dict(namePt='A Ferramenta Certa',descPt=['Você cria ferramentas de artesão num descanso curto.'])]
        if i==5: feats=[dict(namePt='Golpe Duplo',descPt=['Você ataca duas vezes na ação de Ataque.'],effects=[dict(type='extra_attack',count=2)])]
        lv.append(dict(features=feats,cantripsKnown=2 if i<10 else 3,slots=s))
    return dict(namePt='Engenhoqueiro',hitDie=8,savingThrows=['ABILITY_CONSTITUTION','ABILITY_INTELLIGENCE'],skillChoose=2,
      skillFrom=['skill:'+s for s in ('arcana','history','investigation','medicine','nature','perception','sleight-of-hand')],
      proficiencies=['proficiency:light-armor','proficiency:medium-armor','proficiency:shields','proficiency:simple-weapons','proficiency:thieves-tools','proficiency:tinkers-tools'],
      minimums=dict(intelligence=13),subclassLevel=3,
      casting=dict(kind='half',ability='ABILITY_INTELLIGENCE',preparation='prepared',startLevel=1,ritual=True,
        srdSpellKeys=['spell:'+s for s in ('guidance','light','mending','fire-bolt','ray-of-frost','mage-hand','cure-wounds','detect-magic','faerie-fire','grease','identify','false-life','sanctuary','longstrider','expeditious-retreat','aid','invisibility','web','lesser-restoration','heat-metal','blur','enhance-ability')]),
      levels=lv)
def sub(ck): return dict(namePt='Couraceiro',classKey=ck,level=3,descPt=['Você veste a sua obra.'],
   levels=[dict(level=3,features=[dict(namePt='Armadura Viva',descPt=['Sua armadura é parte de você: +1 na CA com armadura.'],effects=[dict(type='modifier',target='ac',mode='add',value='1',when='armor() != "none"')])]),
     dict(level=5,features=[dict(namePt='Passo Firme',descPt=['+5 pés de deslocamento.'],effects=[dict(type='modifier',target='speed.walk',mode='add',value='5')])])],
   alwaysPrepared=[dict(classLevel=3,spellKey='spell:thunderwave'),dict(classLevel=5,spellKey='spell:mirror-image')])
