"""Pack a folder of page JPEGs into a fixed-layout EPUB3, store style: one XHTML per page, the JPEG as is.

usage: pack_fxl.py IMGDIR OUT.epub LANG TITLE AUTHOR [PAGES [WIDTH HEIGHT]]
"""
import os, sys, zipfile, uuid

src, out, lang, title, author = sys.argv[1:6]
limit = int(sys.argv[6]) or None if len(sys.argv) > 6 else None
pages = sorted(f for f in os.listdir(src) if f.endswith(".jpg"))[:limit]
W, H = (int(sys.argv[7]), int(sys.argv[8])) if len(sys.argv) > 8 else (1414, 2000)  # the PDFs' pages by default

def page(i, img):
    return f"""<?xml version="1.0" encoding="UTF-8"?>
<html xmlns="http://www.w3.org/1999/xhtml" xml:lang="{lang}" lang="{lang}">
<head><title>{i + 1}</title><meta name="viewport" content="width={W}, height={H}"/>
<style>html,body{{margin:0;padding:0}} img{{display:block;width:{W}px;height:{H}px}}</style></head>
<body><img src="img/{img}" alt=""/></body></html>
"""

items, spine = [], []
for i, f in enumerate(pages):
    items.append(f'<item id="i{i}" href="img/{f}" media-type="image/jpeg"{" properties=\"cover-image\"" if i == 0 else ""}/>')
    items.append(f'<item id="p{i}" href="p{i:04}.xhtml" media-type="application/xhtml+xml"/>')
    # store-style spreads: the first page alone, then pairs, right page first in a right-to-left book
    side = "center" if i == 0 else ("right" if i % 2 else "left")
    spine.append(f'<itemref idref="p{i}" properties="page-spread-{side}"/>')

opf = f"""<?xml version="1.0" encoding="UTF-8"?>
<package xmlns="http://www.idpf.org/2007/opf" version="3.0" unique-identifier="id" xml:lang="{lang}"
  prefix="rendition: http://www.idpf.org/vocab/rendition/#">
<metadata xmlns:dc="http://purl.org/dc/elements/1.1/">
<dc:identifier id="id">urn:uuid:{uuid.uuid5(uuid.NAMESPACE_URL, title + lang)}</dc:identifier>
<dc:title>{title}</dc:title><dc:creator>{author}</dc:creator><dc:language>{lang}</dc:language>
<meta property="dcterms:modified">2026-12-08T00:00:00Z</meta>
<meta property="rendition:layout">pre-paginated</meta>
<meta property="rendition:spread">landscape</meta>
<meta name="cover" content="i0"/>
</metadata>
<manifest><item id="nav" href="nav.xhtml" media-type="application/xhtml+xml" properties="nav"/>
{chr(10).join(items)}
</manifest>
<spine page-progression-direction="rtl">
{chr(10).join(spine)}
</spine></package>
"""

nav = f"""<?xml version="1.0" encoding="UTF-8"?>
<html xmlns="http://www.w3.org/1999/xhtml" xmlns:epub="http://www.idpf.org/2007/ops" lang="{lang}">
<head><title>{title}</title></head><body><nav epub:type="toc"><ol><li><a href="p0000.xhtml">{title}</a></li></ol></nav></body></html>
"""

with zipfile.ZipFile(out, "w") as z:
    z.writestr(zipfile.ZipInfo("mimetype"), "application/epub+zip")
    z.writestr("META-INF/container.xml", '<?xml version="1.0"?><container version="1.0" '
               'xmlns="urn:oasis:names:tc:opendocument:xmlns:container"><rootfiles><rootfile '
               'full-path="OEBPS/content.opf" media-type="application/oebps-package+xml"/></rootfiles></container>')
    z.writestr("OEBPS/content.opf", opf)
    z.writestr("OEBPS/nav.xhtml", nav)
    for i, f in enumerate(pages):
        z.writestr(f"OEBPS/p{i:04}.xhtml", page(i, f), zipfile.ZIP_DEFLATED)
        z.write(os.path.join(src, f), f"OEBPS/img/{f}")  # JPEGs stored, not recompressed
print(out, len(pages), "pages")
