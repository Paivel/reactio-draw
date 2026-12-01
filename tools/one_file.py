#!/usr/bin/env python3
"""Puts Reactio Draw inside another one-file HTML application, so that it works with no server and no network.

    python3 tools/one_file.py my-app.html "Reactio Draw.html" my-app-with-reactio.html
    python3 tools/one_file.py --starter "Reactio Draw.html" starter.html

The page of Reactio Draw is kept in the application's file as text (in a <script type="text/plain">) and shown in each
<iframe name="reactio:embed..."> of it by srcdoc; the iframe's name gives the parameters a URL would give
(reactio:embed&readonly, reactio:embed&theme=dark). The application talks to it as EMBEDDING.md says, by postMessage.

--starter writes a small page with one editor and the rd() helper, to start from.
Reactio Draw's own file is copied unchanged: it stays under the Mozilla Public License 2.0 (LICENSE), whatever the
licence of the application around it."""
import sys

# The page goes into the application as text: '<' followed by '/' or '!' would let the HTML parser end or change the
# <script> it is in, so a \x01 is put after every '<' and taken out again when the page is shown.
MARK = '\x01'

LOADER = """<script type="text/plain" id="reactio-draw-page">%s</script>
<script>
/* Reactio Draw (MPL-2.0) shown in every <iframe name="reactio:..."> of this page */
(function () {
  var t = document.getElementById('reactio-draw-page').textContent.split('<\\u0001').join('<');
  var fs = document.querySelectorAll('iframe[name^="reactio:"]');
  for (var i = 0; i < fs.length; i++) if (!fs[i].getAttribute('srcdoc')) fs[i].srcdoc = t;
})();
</script>
"""

STARTER = """<!doctype html>
<html><head><meta charset="utf-8"><title>Reactio Draw in one file</title>
<style>body{margin:0;font:14px system-ui,sans-serif}iframe{width:100%;height:80vh;border:0}#bar{padding:8px}</style>
</head><body>
<div id="bar"><button id="get">Get molfile</button> <button id="put">Draw ethanol</button> <span id="out"></span></div>
<iframe id="rd" name="reactio:embed"></iframe>
<script>
var frame = document.getElementById('rd'), next = 0, waiting = {};
window.addEventListener('message', function (e) {
  if (e.source !== frame.contentWindow || !e.data || e.data.reactio !== 1) return;
  var d = e.data;
  if (d.event === 'ready') document.getElementById('out').textContent = 'ready';
  if (d.id && waiting[d.id]) { waiting[d.id](d); delete waiting[d.id]; }
});
/* rd('op', {args}) returns a Promise with the result (the commands: help, or Local API.txt) */
function rd(op, args) {
  return new Promise(function (resolve, reject) {
    var id = ++next;
    waiting[id] = function (d) { d.ok ? resolve(d.result) : reject(new Error(d.error)); };
    frame.contentWindow.postMessage({ reactio: 1, id: id, op: op, args: args || {} }, '*');
  });
}
document.getElementById('get').onclick = function () {
  rd('export', { format: 'mol' }).then(function (r) { document.getElementById('out').textContent = r.mol.split('\\n').length + ' lines'; });
};
document.getElementById('put').onclick = function () { rd('set', { text: 'CCO' }); };
</script>
</body></html>
"""


def inline(app, page):
    if MARK in page:
        sys.exit('the page holds a \\x01 character: cannot be put in safely')
    block = LOADER % page.replace('<', '<' + MARK)
    if 'name="reactio:' not in app and "name='reactio:" not in app:
        sys.exit('the application has no <iframe name="reactio:embed">: add one where the editor goes')
    i = app.lower().rfind('</body>')
    return app[:i] + block + app[i:] if i >= 0 else app + block


def main(a):
    if len(a) == 3 and a[0] == '--starter':
        app, page, out = STARTER, open(a[1], encoding='utf-8').read(), a[2]
    elif len(a) == 3:
        app, page, out = open(a[0], encoding='utf-8').read(), open(a[1], encoding='utf-8').read(), a[2]
    else:
        sys.exit(__doc__)
    open(out, 'w', encoding='utf-8').write(inline(app, page))
    print('written', out)


if __name__ == '__main__':
    main(sys.argv[1:])
