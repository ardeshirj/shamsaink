"""How many of a book's Farsi words each Farsi dictionary finds, by how much the word is taken apart first.

Inside eink-dict, the books at /books (read only): python coverage.py /books/NAME.epub ...
Reads the headwords from out/tab (the same as the StarDict and ODict files). Prints numbers only; the words not found,
most frequent first, go to out/missing.html (local, never committed: they are the book's text).

Levels, each adding to the one before:
  exact     the word normalised as the dictionaries' headwords are (convert.norm)
  zwnj      also with its zero-width non-joiner dropped, or as two words looked up as one
  affixes   also without Farsi's attached endings and verb prefixes (a few rules, below), verbs to their infinitive
"""
import collections, html, re, sys, zipfile
sys.path.insert(0, ".")
from convert import norm

DICTS = ["fa-fa", "fa-fa-open", "fa-en"]
ZWNJ = "‌"


def heads(name):
    h = set()
    for line in open(f"out/tab/{name}.txt", encoding="utf-8"):
        for w in line.split("\t", 1)[0].split("|"):
            h.add(norm(w))
    return h


def words(epub):
    z = zipfile.ZipFile(epub)
    for n in z.namelist():
        if not re.search(r"\.x?html?$", n):
            continue
        t = z.read(n).decode("utf-8", "replace")
        t = re.sub(r"<head.*?</head>", " ", t, flags=re.S)
        t = html.unescape(re.sub(r"<[^>]+>", " ", t))
        for w in re.findall("[ء-غف-يً-ٰٟپچژکگی‌]+", t):
            w = norm(w).strip(ZWNJ)
            if len(w) > 1 or w in ("و",):
                yield w


SUFFIXES = sorted(["ها", "های", "هایی", "هایم", "هایت", "هایش", "هایمان", "هایتان", "هایشان", "ان", "گان", "یان",
                   "ی", "ای", "یی", "ام", "ات", "اش", "مان", "تان", "شان", "م", "ت", "ش", "تر", "ترین", "یم", "ید",
                   "ند", "د", "ست", "است", "ستی", "یش", "یت", "یم"], key=len, reverse=True)
PREFIXES = ["نمی", "می", "ن", "ب", "بی"]
ENDINGS = ["م", "ی", "د", "یم", "ید", "ند", ""]  # a verb's person


def candidates(w):
    """The forms to look a word up by, at each level."""
    yield "exact", w
    if ZWNJ in w:
        yield "zwnj", w.replace(ZWNJ, "")
        yield "zwnj", w.split(ZWNJ)[0]
    w2 = w.replace(ZWNJ, "")
    for base in {w, w2}:
        for s in SUFFIXES:
            if base.endswith(s) and len(base) - len(s) >= 2:
                stem = base[:-len(s)].rstrip(ZWNJ)
                yield "affixes", stem
                if stem.endswith("گ"):  # بندگان → بنده
                    yield "affixes", stem[:-1] + "ه"
        for p in PREFIXES:
            if base.startswith(p) and len(base) - len(p) >= 2:
                v = base[len(p):].lstrip(ZWNJ)
                for e in ENDINGS:
                    if e and not v.endswith(e):
                        continue
                    st = v[:-len(e)] if e else v
                    if len(st) >= 2:
                        yield "affixes", st + "ن"      # past stem + ن: the infinitive (رفت → رفتن)
                        yield "affixes", st + "دن"     # present stem guesses (خور → خوردن)
                        yield "affixes", st + "یدن"    # (رس → رسیدن)
                        yield "affixes", st
        for e in ["م", "ی", "یم", "ید", "ند"]:  # a past verb without a prefix: رفتم → رفتن
            if base.endswith(e) and len(base) - len(e) >= 2 and base[:-len(e)][-1] in "تد":
                yield "affixes", base[:-len(e)] + "ن"
        if base[-1:] in "تد" and len(base) >= 3:
            yield "affixes", base + "ن"


LEVELS = ["exact", "zwnj", "affixes"]


def main(books):
    hs = {d: heads(d) for d in DICTS}
    print(f"headwords: " + ", ".join(f"{d} {len(h)}" for d, h in hs.items()))
    missing = {}
    for b in books:
        name = b.rsplit("/", 1)[-1].removesuffix(".epub")
        count = collections.Counter(words(b))
        tokens, distinct = sum(count.values()), len(count)
        print(f"\n{name}: {tokens} words, {distinct} distinct")
        print(f"  {'dictionary':<12}" + "".join(f"{l:>20}" for l in LEVELS) + "   (words found, distinct found)")
        for d, h in hs.items():
            found = {}  # word -> first level it is found at
            for w in count:
                for lvl, c in candidates(w):
                    if c in h:
                        found[w] = lvl
                        break
            row = []
            for i, lvl in enumerate(LEVELS):
                ok = [w for w in count if w in found and LEVELS.index(found[w]) <= i]
                t = sum(count[w] for w in ok)
                row.append(f"{100 * t / tokens:5.1f}%  {100 * len(ok) / distinct:5.1f}%")
            print(f"  {d:<12}" + "".join(f"{r:>20}" for r in row))
            if d == "fa-fa":
                missing[name] = [(w, n) for w, n in count.most_common() if w not in found][:300]
    with open("out/missing.html", "w", encoding="utf-8") as f:
        f.write('<!DOCTYPE html><meta charset="utf-8"><title>Not found in fa-fa</title><body dir="rtl" '
                'style="font:18px Vazirmatn,Tahoma,sans-serif;columns:4">')
        for name, ws in missing.items():
            f.write(f"<h2 dir=ltr>{name}: the 300 most frequent words fa-fa does not find</h2><ol>")
            f.write("".join(f"<li>{html.escape(w)} <small>({n})</small></li>" for w, n in ws) + "</ol>")


if __name__ == "__main__":
    main(sys.argv[1:])
