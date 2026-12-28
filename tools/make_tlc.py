"""Make Reactio TLC, TLC plates read from photos: the tab in Reactio Draw and, given its folder, the page's own repository
(https://github.com/Paivel/reactio-tlc).

The recognition (TLCP) and the drawing of a plate (tlcGeo … tlcSVG) are taken from index.html as they are, so there is one
copy of them to change; tools/tlc/page.html holds the page round them. The page made is put into index.html (the block
tlcPage, JSON), which opens it in a tab. Run from the repository root:

    python3 tools/make_tlc.py                    the tab in index.html
    python3 tools/make_tlc.py ../reactio-tlc     and src/ and index.html of the page's repository
"""
import json, pathlib, re, sys

root = pathlib.Path(__file__).resolve().parent.parent
whole = (root / "index.html").read_text(encoding="utf-8")
BLOCK = re.compile(r'<script type="application/json" id="tlcPage">.*?</script>', re.S)
if len(BLOCK.findall(whole)) != 1:
    raise SystemExit("index.html: no block tlcPage")
src = BLOCK.sub("", whole)


def between(a, b):
    if src.count(a) != 1:
        raise SystemExit("index.html: %d places with %r" % (src.count(a), a))
    i = src.index(a)
    return src[i:src.index(b, i)].rstrip() + "\n"


recognise = between("  const TLCP = {};", "  /* its window: the photo with the plate's corners")
draw = between("  const TLC_COL = [", "  /* its window: the comment, the lanes and their spots")
page = (root / "tools/tlc/page.html").read_text(encoding="utf-8")
for mark, text in (("/*@TLCP@*/", recognise), ("/*@DRAW@*/", draw)):
    if page.count(mark) != 1:
        raise SystemExit("page.html: %s" % mark)
    page = page.replace(mark, text)
# in the program: without the lines that only its address needs, every < written as \\u003c so nothing in it is read as HTML
inner = re.sub(r'<(?:meta (?:name="description"|property)|link rel=)[^\n]*\n', "", page)
block = json.dumps(inner, ensure_ascii=False).replace("<", "\\u003c")
new = BLOCK.sub(lambda m: '<script type="application/json" id="tlcPage">' + block + "</script>", whole)
if new != whole:
    (root / "index.html").write_text(new, encoding="utf-8")
print("index.html: the TLC tab (%d KB)" % (len(page.encode()) // 1024))
if len(sys.argv) > 1:
    out = pathlib.Path(sys.argv[1])
    (out / "src").mkdir(parents=True, exist_ok=True)
    for name, text in (("src/page.html", (root / "tools/tlc/page.html").read_text(encoding="utf-8")),
                       ("src/recognition.js", recognise), ("src/drawing.js", draw), ("index.html", page)):
        (out / name).write_text(text, encoding="utf-8")
    print(out / "index.html")
