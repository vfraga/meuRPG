# writes the outcome under each situation of sweep/A16.md
import re,sys
F=lambda *n:"finding "+", ".join(f"p9-A16-{i}" for i in n)
O={
1:"`right`. M reads five people once each; P the same campaign on laptop and phone; O each other's names. Phone, invite to campaign: 2 taps, 6 s.",
2:"`right (API only)`. P's sheet has the class's hit points, saves and slots; O refused. Decided, and it hurts: Tila's shield does not count while a crossbow is equipped (AC 15, not 17).",
3:"`right`. Slots, DC and attack as computed by hand, the same on both of P's devices and for M.",
4:F(1)+". The rest held: P and O saw the revealed room and no more, M all.",
5:F(2,3)+". The fall and prone were on both of P's devices, once. P: 3 taps on the phone.",
6:F(4,5)+".",
7:F(7,8)+". The whisper stayed between P and M (3 taps); Persuasion 2 taps.",
8:"`right`. All read five tokens on one floor, hit points as they were left.",
9:F(6,10)+". The hidden goblin was in no player's order. M starts the fight: 8 taps, 22 s; a double tap on initiative gave one roll.",
10:F(9,11,12,13,14,15,16,17,19)+". Each result landed once. Turns: Bento phone 9 taps, 18 s; Tila 13, 31,5 s; Caio laptop 6, 25,5 s; Iara phone 12, 51 s; Lena 11, 30,5 s; M for a goblin 4, 30,6 s.",
11:F(18)+". The save was asked once and counted once: 2 taps, 1,9 s.",
12:"`right`. Server away 12 s. P, M and O came back alone, signed in, same round, turn, hit points and area.",
13:F(20)+". 30 XP each (150 divided by five, not the 50 written above) reached five sheets once. M: 2 taps, and 1 for the XP.",
14:F(21,22)+". Hit dice went down once. M: 2 taps.",
15:F(23,24)+". Laying the treasure: 8 taps, 39 s; drinking the potion 4 taps, 35 s. Two people taking the potion at once cannot happen: a found chest is only read, there is nothing to take; the potion is written on a sheet by hand.",
16:F(25,26,27,30)+". Ogres squeezed, the late player joined in the order, the Moonbeam burnt who came in.",
17:F(31,32,33,34)+". Prone, 0 hit points, the death save (double tap, one success), Healing Word 3 + 2 = 5 and still prone: right on both devices.",
18:"`right`. The phone read \"Reconectando…\" while away for two turns and the present round 14 s after the network was back; the laptop went on; O noticed nothing.",
19:F(28,29)+". The correction kept the two later actions; P reads \"O mestre ajustou: 20 de 20\".",
20:"`right`. One attack and one damage for a double tap; the move out of turn refused with its reason; M and O read one attack.",
21:F(35)+". P refused, M allowed 5 ft more, the log marks it as the master's, O see the token there.",
22:F(36)+". All came back once with a double tap. M: 3 taps, 8 s.",
23:F(37,38,39,42)+". Phone 11 taps, 66 s, through a reload; laptop 29 s; a die rolled in the app stayed the same after a reload. Three of five by API.",
24:F(40,41)+". Played by API; only Tila changed (48 HP, slots 4 and 2). There was no warlock of level 5: the second beam not seen.",
25:"`right`. M: 3 taps. Ten session pages read the end within 0,1 s, one 6,9 s; the summary is the same for all, 24 gp each.",
26:F(43,44,45)+". Places, torch, treasure, level and hit points were as left. The players' campaign pages read \"Ao vivo\" after 22 s.",
27:F(46,48)+". One damage of 52 for four people, half where saved. Decided, and it hurts: the app rolled the four saves and asked no player; M applied four damages one by one (about 60 s); no line of a hidden combatant is in the log, so Lena reads 26, then 0, and no reason (rules.md:608).",
28:F(47)+". The helper was called with 4 taps, commanded with typed dice with 7 taps in 9 s; Tila kept her action.",
29:F(18)+", again. The save and the opportunity question outlived a restart of 6 s and a reload; two devices answered at once and one roll counted.",
30:F(49)+", and 53, first seen here.",
31:"`right`. P typed the die and stood in the order; round and turn unchanged for M and O. M: 4 taps, 8,3 s.",
32:F(50)+". O read \"Ileso\" again at once. M: 3 taps for each of the two undos; the undo is under Registro, below the panel.",
33:F(51)+". The page asks first when the player has not acted, and when a damage waits.",
34:F(52)+". The page warns of the instant death; one undo gave back 27 HP, standing. The concentration was not tested: the druid's spell had not been cast.",
35:F(53,54)+".",
36:F(55)+". The rest is right. The wrong monster: shown with 2 taps, hidden with 2; no page, answer or log line of a player names it after. The wrong floor: 41.",
37:F(56,57)+". The question warns of a second long rest in the session.",
38:"`right` for the XP: 4 taps, 9 s, from the campaign page; the history keeps it as \"Desfeito\" (rules.md:348). The level given twice: not played, there is no such call.",
39:F(58,59)+". What was written cannot happen: nobody can be removed. In a running fight a player's character cannot be taken out either; a death by hand is asked first (\"A morte não se desfaz\").",
40:F(60,61)+". Character made on the phone in 42 taps, right by hand (36 HP, AC 18); initiative typed 3 taps, the whole turn 14 taps (move, attack 15 + 6, damage 5 + 6, end). Nothing scrolls sideways.",
}
p='sweep/A16.md'; L=[l for l in open(p).read().split('\n') if not l.startswith('    **Outcome:**')]
out=[];cur=None
for l in L:
    m=re.match(r'(\d+)\. ',l)
    out.append(l)
    if m: cur=int(m[1])
    if re.match(r' {3,4}Then:',l) and cur in O: out.append('    **Outcome:** '+O[cur])
open(p,'w').write('\n'.join(out)); print(sum('**Outcome:**' in x for x in out))
