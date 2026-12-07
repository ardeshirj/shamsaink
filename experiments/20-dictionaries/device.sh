#!/bin/sh
# On the device: each dictionary in both formats, cold (the page cache dropped) then warm.
# D: the dictionaries' folder (out/stardict, out/odict, out/queries copied in); B: the binaries' folder.
D=${D:-/mnt/onboard/dict-test}; B=${B:-/tmp/dict-test}
for n in en-en fa-fa fa-fa-open fa-en; do
  for run in cold warm; do
    [ $run = cold ] && { sync; echo 3 > /proc/sys/vm/drop_caches; }
    echo "== $n stardict $run"; $B/stardict-armv7 $D/stardict/$n/$n.ifo $D/queries/$n.txt
    [ $run = cold ] && { sync; echo 3 > /proc/sys/vm/drop_caches; }
    echo "== $n odict $run"; $B/odict-armv7 $D/odict/$n.odict $D/queries/$n.txt
  done
done
