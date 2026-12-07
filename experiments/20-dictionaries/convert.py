"""The free sources as dictionaries, each written twice: a tab file PyGlossary makes StarDict of, and ODict's XML.

Inside eink-dict: python convert.py (out/src from fetch.sh; writes out/tab/NAME.txt and out/odxml/NAME.xml).

  en-en  Open English WordNet 2025 (CC BY 4.0, from Princeton WordNet under the WordNet licence)
  fa-en  the English Wiktionary's Persian entries, as wiktextract extracted them (kaikki.org; CC BY-SA 4.0)
  fa-fa  the Persian Wiktionary's Persian entries, our own extraction from its dump (CC BY-SA 4.0); every entry keeps
         the source it names (Moein, Dehkhoda, Amid, the Academy), so a dictionary without them can be made too:
         fa-fa-open, the entries naming none of the three dictionaries.

Headwords are kept normalised (norm below), as the reader would normalise a word before looking it up; the form as
written, when different, goes in as an alternate (StarDict's .syn, ODict's see=).
"""
import collections, html, json, os, re, sys, zipfile
from xml.sax.saxutils import quoteattr

SRC, OUT = "out/src", "out"

# --- Farsi normalisation: what the reader would do to a word before a lookup -------------------------------------------
HARAKAT = re.compile("[ً-ٰٟـ]")  # short vowels, tanwin, shadda, sukun, superscript alef; tatweel
LETTERS = str.maketrans({"ي": "ی", "ى": "ی", "ك": "ک", "ة": "ه",
                         "‏": None, "‎": None, " ": " "})


def norm(w):
    w = HARAKAT.sub("", w.translate(LETTERS)).strip()
    return re.sub(r"\s+", " ", w)


# --- writing ----------------------------------------------------------------------------------------------------------
class Out:
    def __init__(self, name, title, lang_in, lang_out):
        self.name, self.title, self.lang = name, title, (lang_in, lang_out)
        self.entries = collections.OrderedDict()  # headword -> [(pos, [definitions], source)]
        self.alts = collections.defaultdict(set)  # headword -> forms as written

    def add(self, word, pos, defs, source=""):
        defs = [d for d in (x.strip() for x in defs) if d]
        if not word or not defs:
            return
        key = norm(word) if self.lang[0] == "fa" else word.strip()
        if not key or "\t" in key or "|" in key:
            return
        self.entries.setdefault(key, []).append((pos, defs, source))
        if word.strip() != key:
            self.alts[key].add(word.strip())

    def html(self, senses):
        d = 'rtl' if self.lang[1] == "fa" else 'ltr'
        parts = []
        for pos, defs, source in senses:
            head = html.escape(pos) + (f' <small>({html.escape(source)})</small>' if source else "")
            parts.append(f"<p><i>{head}</i></p><ol>" + "".join(f"<li>{html.escape(x)}</li>" for x in defs) + "</ol>")
        return f'<div dir="{d}">' + "".join(parts) + "</div>"

    def write(self):
        os.makedirs(f"{OUT}/tab", exist_ok=True)
        os.makedirs(f"{OUT}/odxml", exist_ok=True)
        with open(f"{OUT}/tab/{self.name}.txt", "w", encoding="utf-8") as f:
            for key, senses in self.entries.items():
                alts = sorted(a for a in self.alts.get(key, ()) if "|" not in a and "\t" not in a)
                head = "|".join([key] + alts)
                f.write(head + "\t" + self.html(senses).replace("\\", "\\\\").replace("\n", "\\n") + "\n")
        with open(f"{OUT}/odxml/{self.name}.xml", "w", encoding="utf-8") as f:
            f.write(f"<dictionary name={quoteattr(self.title)}>\n")
            for key, senses in self.entries.items():
                f.write(f"<entry term={quoteattr(key)}><ety>")
                for pos, defs, source in senses:
                    f.write("<sense>" + "".join(f"<definition value={quoteattr(x)} />" for x in defs) + "</sense>")
                f.write("</ety></entry>\n")
                for a in sorted(self.alts.get(key, ())):
                    if a not in self.entries:
                        f.write(f"<entry term={quoteattr(a)} see={quoteattr(key)} />\n")
            f.write("</dictionary>\n")
        n = sum(len(v) for v in self.alts.values())
        print(f"{self.name}: {len(self.entries)} headwords, {n} alternates", file=sys.stderr)


# --- en-en: Open English WordNet ------------------------------------------------------------------------------------------
def oewn():
    o = Out("en-en", "Open English WordNet 2025", "en", "en")
    z = zipfile.ZipFile(f"{SRC}/oewn-2025-json.zip")
    synsets, entries = {}, {}
    for n in z.namelist():
        d = json.loads(z.read(n))
        (entries if n.startswith("entries") else synsets).update(d)
    POS = {"n": "noun", "v": "verb", "a": "adjective", "s": "adjective", "r": "adverb"}
    for lemma in sorted(entries, key=str.lower):
        for p, e in entries[lemma].items():
            defs = []
            for s in e.get("sense", []):
                ss = synsets.get(s["synset"], {})
                d = "; ".join(ss.get("definition", []))
                syn = [m for m in ss.get("members", []) if m != lemma][:4]
                if syn:
                    d += " (" + ", ".join(syn) + ")"
                if ss.get("example"):
                    ex = ss["example"][0]
                    d += ': "' + (ex.get("text", "") if isinstance(ex, dict) else ex) + '"'
                defs.append(d)
            o.add(lemma, POS.get(p, p), defs)
    o.write()


# --- fa-en: the English Wiktionary's Persian entries (wiktextract) ------------------------------------------------------
def kaikki():
    o = Out("fa-en", "Wiktionary (English): Persian", "fa", "en")
    for line in open(f"{SRC}/kaikki-Persian.jsonl", encoding="utf-8"):
        e = json.loads(line)
        word = e.get("word", "")
        if not re.search("[؀-ۿ]", word):  # Persian script only (not Judeo-Persian, not romanised)
            continue
        defs = ["; ".join(s.get("glosses", [])) for s in e.get("senses", []) if "form_of" not in s or s.get("glosses")]
        o.add(word, e.get("pos", ""), defs)
    o.write()


# --- fa-fa: the Persian Wiktionary --------------------------------------------------------------------------------------
def unwiki(s):
    s = re.sub(r"<ref[^>]*/>|<ref[^>]*>.*?</ref>", "", s, flags=re.S)
    s = re.sub(r"<!--.*?-->", "", s, flags=re.S)
    for _ in range(3):
        s = re.sub(r"\{\{[^{}]*\}\}", "", s)
    s = re.sub(r"\[\[(?:[^\]|]*\|)?([^\]]*)\]\]", r"\1", s)
    s = re.sub(r"'{2,}", "", s)
    s = re.sub(r"<[^>]+>", "", s)
    return html.unescape(re.sub(r"\s+", " ", s)).strip(" .:؛،")


def sources(t):
    named = [n for k, n in (("معین", "Moein"), ("دهخدا", "Dehkhoda"), ("عمید", "Amid"), ("فرهنگستان", "Academy"))
             if k in t]
    return named


def fawiktionary():
    full = Out("fa-fa", "Wiktionary (Persian)", "fa", "fa")
    openo = Out("fa-fa-open", "Wiktionary (Persian), entries naming no other dictionary", "fa", "fa")
    x = open(f"{SRC}/fawiktionary.xml", encoding="utf-8").read()
    for p in re.finditer(r"<page>(.*?)</page>", x, re.S):
        p = p.group(1)
        if "<ns>0</ns>" not in p:
            continue
        title = html.unescape(re.search(r"<title>(.*?)</title>", p).group(1))
        m = re.search(r"<text[^>]*>(.*?)</text>", p, re.S)
        if not m:
            continue
        t = html.unescape(m.group(1))
        sec = re.search(r"^==\s*فارسی\s*==\s*$(.*?)(?=^==[^=]|\Z)", t, re.M | re.S)
        if not sec:
            continue
        body = sec.group(1)
        src = sources(body)
        pos, defs, senses = "", [], []
        for line in body.splitlines():
            h = re.match(r"^===+\s*(.*?)\s*===+\s*$", line)
            if h:
                if defs:
                    senses.append((pos, defs))
                pos, defs = unwiki(h.group(1)), []
                continue
            if re.match(r"^#(?![:*#])", line):
                d = unwiki(line.lstrip("# "))
                if d and pos not in ("منابع", "منبع", "ریشه‌شناسی"):
                    defs.append(d)
        if defs:
            senses.append((pos, defs))
        label = " · ".join(n for n in src if n != "Academy") or ("فرهنگستان" if "Academy" in src else "")
        for pos, d in senses:
            full.add(title, pos, d, label)
            if not set(src) & {"Moein", "Dehkhoda", "Amid"}:
                openo.add(title, pos, d, label)
    full.write()
    openo.write()


if __name__ == "__main__":
    which = sys.argv[1:] or ["en-en", "fa-en", "fa-fa"]
    if "en-en" in which: oewn()
    if "fa-en" in which: kaikki()
    if "fa-fa" in which: fawiktionary()
