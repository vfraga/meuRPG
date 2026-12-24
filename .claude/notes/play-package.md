---
paths:
  - "backend/internal/play/**"
---

# The play package

The package `backend/internal/play` may not grow: CI's `.github/scripts/play-cap.sh` counts the hand-written, non-test Go lines directly in it and fails when they pass the number in `.github/play-cap`.
Logic that needs no store, no transport and no `Service` (a rule, a text builder, a calculation over plain values) goes to a subpackage of play, as `play/advantage`, `play/cutting` and `play/damagesteps` do, and `play` calls it from there.
A new subpackage gets a row in `playSubpackages` of `backend/internal/archtest/boundaries_test.go`, naming the play subpackages it may import; `TestPlaySubpackagesStayBelowPlay` fails until it has one.
