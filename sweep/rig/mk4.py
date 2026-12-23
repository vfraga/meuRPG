# mk4.py: setup with a tie between Vela and Brasa, not begun
from rig import *
t=Table('Empate'); t.start(1,at={'Goblin':(6,8)},faces={'Vela':14,'Brasa':14,'Musgo':3,'Goblin':20},begin=False); print(t.c)
