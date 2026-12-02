#!/usr/bin/env python3
"""Puts the fonts for letters the standard PDF fonts lack (Cyrillic, Latin Extended-A) into index.html.

    python3 tools/pdf_fonts.py [FONT_DIR]

A PDF from Reactio Draw (File → Export as → Vector image (.pdf), printing in the Mac app) writes its texts in the
standard fonts every PDF reader has (Helvetica, Times, Courier, Symbol), which are not put in the file and have only
Latin, Greek and symbols. The letters they lack are written in fonts put in the PDF: these, made here from the
Liberation fonts 2.1 (SIL Open Font License 1.1; the same widths as Arial/Helvetica, Times New Roman/Times and
Courier New/Courier), cut to those letters and renamed, as the licence asks of a changed font with a Reserved Font
Name: "Reactio PDF Sans", "Reactio PDF Serif", "Reactio PDF Mono" (LICENSES/OFL-Liberation.txt).

FONT_DIR: the folder with the Liberation fonts (LiberationSans-Regular.ttf…), /usr/share/fonts/truetype/liberation by
default. Needs fontTools (pip install fonttools). Writes the fonts, gzipped, with their metrics between the lines
/* RD_PDF_FONTS begin */ and /* RD_PDF_FONTS end */ of index.html."""
import base64
import gzip
import io
import json
import os
import re
import sys

from fontTools import subset
from fontTools.ttLib import TTFont

HERE = os.path.dirname(os.path.abspath(__file__))
PAGE = os.path.join(HERE, '..', 'index.html')
# the letters: Latin Extended-A (ā č ł ő ž…), Cyrillic with Ukrainian ґ, and №
UNICODES = list(range(0x100, 0x180)) + list(range(0x400, 0x460)) + [0x490, 0x491, 0x2116]
FAMILIES = {'Sans': 'LiberationSans', 'Serif': 'LiberationSerif', 'Mono': 'LiberationMono'}
STYLES = ['Regular', 'Bold', 'Italic', 'BoldItalic']


def one(path, fam, style):
    opts = subset.Options()
    opts.hinting = False
    opts.layout_features = []
    opts.name_IDs = ['*']
    opts.notdef_outline = True
    opts.glyph_names = False
    font = TTFont(path)
    sub = subset.Subsetter(options=opts)
    sub.populate(unicodes=UNICODES)
    sub.subset(font)
    # renamed: a changed font may not keep the Reserved Font Names (Liberation, Arimo, Tinos, Cousine)
    family = 'Reactio PDF ' + fam
    ps = 'ReactioPDF' + fam + '-' + style
    sty = {'Regular': 'Regular', 'Bold': 'Bold', 'Italic': 'Italic', 'BoldItalic': 'Bold Italic'}[style]
    names = font['name']
    keep = {0, 7, 8, 9, 11, 12, 13, 14}
    names.names = [n for n in names.names if n.nameID in keep]
    for nid, val in ((1, family), (2, sty), (3, ps + ';2.1.5;Reactio Draw'), (4, family + ' ' + sty), (5, 'Version 2.1.5; cut for Reactio Draw'), (6, ps)):
        names.setName(val, nid, 3, 1, 0x409)
        names.setName(val, nid, 1, 0, 0)
    buf = io.BytesIO()
    font.save(buf)
    data = buf.getvalue()
    font = TTFont(io.BytesIO(data))
    upm = font['head'].unitsPerEm
    k = 1000 / upm
    cmap = font.getBestCmap()
    order = font.getGlyphOrder()
    gid = {g: i for i, g in enumerate(order)}
    hmtx = font['hmtx']
    os2 = font['OS/2']
    head = font['head']
    post = font['post']
    flags = (1 if fam == 'Mono' else 0) | (2 if fam == 'Serif' else 0) | 32 | (64 if 'Italic' in style else 0)
    meta = {
        'name': ps,
        'map': {str(cp): gid[g] for cp, g in sorted(cmap.items())},
        'w': [round(hmtx[g][0] * k) for g in order],
        'bbox': [round(head.xMin * k), round(head.yMin * k), round(head.xMax * k), round(head.yMax * k)],
        'asc': round(os2.sTypoAscender * k),
        'desc': round(os2.sTypoDescender * k),
        'cap': round(getattr(os2, 'sCapHeight', os2.sTypoAscender) * k),
        'ital': post.italicAngle,
        'flags': flags,
        'stemV': 120 if 'Bold' in style else 80,
    }
    return meta, data


def main(a):
    src = a[0] if a else '/usr/share/fonts/truetype/liberation'
    fonts = {}
    for fam, base in FAMILIES.items():
        for style in STYLES:
            meta, data = one(os.path.join(src, base + '-' + style + '.ttf'), fam, style)
            meta['ttf'] = base64.b64encode(gzip.compress(data, 9, mtime=0)).decode()
            fonts[fam + '-' + style] = meta
    js = json.dumps(fonts, separators=(',', ':'))
    page = open(PAGE, encoding='utf-8').read()
    m = re.search(r'/\* RD_PDF_FONTS begin \*/.*?/\* RD_PDF_FONTS end \*/', page, re.S)
    if not m:
        sys.exit('index.html has no /* RD_PDF_FONTS begin */ … /* RD_PDF_FONTS end */')
    block = '/* RD_PDF_FONTS begin */ const RD_PDF_FONTS = ' + js + '; /* RD_PDF_FONTS end */'
    page = page[: m.start()] + block + page[m.end():]
    open(PAGE, 'w', encoding='utf-8').write(page)
    print('written', len(js), 'characters into index.html')


if __name__ == '__main__':
    main(sys.argv[1:])
