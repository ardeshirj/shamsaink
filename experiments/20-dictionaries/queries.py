"""500 headwords and 500 words not in it, per dictionary, shuffled: out/queries/NAME.txt (no book text on the device)."""
import os, random
os.makedirs("out/queries", exist_ok=True)
for n in ["en-en", "fa-en", "fa-fa", "fa-fa-open"]:
    heads = [l.split("\t", 1)[0].split("|")[0] for l in open(f"out/tab/{n}.txt", encoding="utf-8")]
    r = random.Random(20)
    hit = r.sample(heads, 500)
    miss = [w + ("qx" if n.startswith("en") else "ژژ") for w in r.sample(heads, 500)]
    q = hit + miss
    r.shuffle(q)
    open(f"out/queries/{n}.txt", "w", encoding="utf-8").write("\n".join(q) + "\n")
