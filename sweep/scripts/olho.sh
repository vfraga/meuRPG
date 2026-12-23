#!/bin/sh
# olho.sh '<js>' : runs it on the open pages (P.M, P.J1 ...; H.tap, H.t, H.b, H.shot).
curl -s --noproxy '*' --data-binary "$1" http://localhost:9555/
echo
