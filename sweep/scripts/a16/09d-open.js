const t0 = Date.now(); await openAll(); out('fourteen pages opened at once in', Date.now() - t0, 'ms'); out(await st()); await quiet(); await order();
