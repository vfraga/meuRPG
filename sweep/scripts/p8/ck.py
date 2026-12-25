"""prints, for ui.js alone, the campaign and the sessions of one table (never kept in a file)"""
from table import *
t = pickle.load(open(f'/root/{sys.argv[1]}.pkl', 'rb'))
print(json.dumps(dict(camp=t.camp, ch=t.ch, M=t.M.cookie, **{k: p.cookie for k, p in t.P.items()})))
