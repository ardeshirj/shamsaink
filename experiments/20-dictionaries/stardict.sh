#!/bin/sh
# Inside eink-dict: each out/tab/NAME.txt to StarDict in out/stardict/NAME/ (PyGlossary; dictzip by idzip, .syn for
# the alternates).
set -e
for t in out/tab/*.txt; do
  n=$(basename "$t" .txt); rm -rf "out/stardict/$n"; mkdir -p "out/stardict/$n"
  pyglossary "$t" "out/stardict/$n/$n.ifo" --read-format=Tabfile --write-format=Stardict \
    --write-options="dictzip=True;sametypesequence=h" --no-progress-bar --no-color 2>&1 | grep -viE "^$|running|writing|reading" || true
done
