# Evening fixes: before and after

`before/` is the fork's main at b809c4735, `after/` is `fix/evening-repairs-2` at 0a4c7297.
Each picture is taken at 390 and at 1280 px, in the light and in the dark theme.

- `part-question`: a joint turn; a fighter with Extra Attack made one of two attacks and presses "Encerrar a minha parte".

The pictures below are of `fix/evening-repairs-2` at 19219ba2, with an invented spell, "Selo do Corvo" (1d6 necrotic on the marked target, 1 hour).
Their `before/` is the web app of b809c4735 on this branch's server, with the same spell without the new choice.

- `hit-editor`: the spell editor's "Efeito no próximo golpe", with "Vale também em ataque de magia" ticked (after).
  The editor is not offered under 768 px; at 390 px it is opened as the accessibility tests open it.
- `beam-damage`: the damage step of one beam of Rajada Mística on the marked goblin.
- `no-cap` (390 px): "No máximo" left empty; "Sem limite" no longer touches "dados".

The pictures below are of the review round, `fix/evening-repairs-2` at 3fb1bf38f; their `before/` is 146fc97ad.

- `monster-card`: a fight without a map; Toren (0 hit points, first of the list) and Brisa both stand beside the goblin. "Alvo" reads Toren before and Brisa after.
- `cast-sum` (390 px, after only): "Farpa de Breu" (2d8 fire) on the goblin marked by "Selo do Corvo" (1d6 necrotic): the sum is called "de dano".
- `effect-only-step` (after only): "Nó de Tinta", a spell attack that only leaves an effect, on the marked goblin: the one die to roll is the mark's.
