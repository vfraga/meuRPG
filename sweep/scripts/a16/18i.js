await see('J4 phone now', J4F, 900); out(JSON.stringify((await boxes(J4F)).slice(0, 8)), J4F.url().slice(-20)); await U.shot(J4F, 'a16-nivel-bruxa-celular');
S.cm = (await U.open('M', `/campaigns/${S.t.cid}`, { browser: S.browser })).p; await see('master campaign page', cm, 900);
