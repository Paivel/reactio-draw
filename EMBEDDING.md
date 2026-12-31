# Embedding Reactio Draw in a web page

Any site — an electronic lab notebook, a course page, a database search form — can show Reactio Draw
in an `<iframe>` and talk to it from its own JavaScript. The page sends commands and gets the answers back
by `postMessage`. These are the same commands as the desktop apps' local API (`Local API.txt`).

## 1. Put the editor on the page

```html
<iframe id="rd" src="https://paivel.github.io/reactio-draw/web/index.html?embed"
        style="width:100%;height:640px;border:0"></iframe>
```

`?embed` gives the editor without its title bar and document tabs. It always starts with a blank sheet,
and the embedding site never sees the drawings the visitor saved while using Reactio Draw directly.
The same holds for the visitor's own labels and skeleton templates: embedded, the editor starts with none, and
what `saveTemplate` keeps there lasts only until the page is closed.

To make sure only your site can send commands, name it:
`index.html?embed&origin=https://my-eln.example.org`. Several sites are separated by commas.
Without `origin`, the editor answers whichever page embeds it, and nothing else.

To only show a structure, add `readonly`: `index.html?embed&readonly`. The toolbars and panels are hidden;
the visitor can move and zoom the drawing and copy it, but not change it. The `readOnly` command switches this on and off.

You can also host the editor yourself: copy the `web/` folder (the page and its NMR tables file) to your server and point the `src` at that copy. NMR prediction asks the visitor once before it downloads the tables.

### In a one-file application (no server, no network)

An application that is one HTML file (opened from the disk, sent by e-mail, kept on a USB stick) can carry Reactio Draw
inside it. The editor's page is put into the application's file as text and shown in the iframe by `srcdoc`; as such a
frame has no address to put `?embed` in, its **name** gives the parameters: `<iframe name="reactio:embed">`
(`reactio:embed&readonly`, `reactio:embed&theme=dark` and so on, as after the `?` of an address).

```
python3 tools/one_file.py my-app.html "Reactio Draw.html" my-app-with-reactio.html
python3 tools/one_file.py --starter "Reactio Draw.html" starter.html
```

The first puts the page into your application (it needs an `<iframe name="reactio:embed">` where the editor goes); the
second writes a small page with one editor and the `rd()` helper below, to start from. Use `Reactio Draw.html` from
`ReactioDraw-Web.zip` (or the repository's `index.html`): it holds everything, NMR tables included, so nothing is
downloaded. The file grows by about 13 MB. Talking to the editor is as below; the page that embeds it is opened from the
disk, so leave `origin` out. Reactio Draw's page is copied unchanged and stays under the Mozilla Public License 2.0,
whatever the licence of the application around it.

### In a closed program: leave the NMR tables out

The NMR tables come from nmrshiftdb2 and have their own licence
([nmrshiftdb2 Database License](LICENSES/nmrshiftdb2-Database-License.txt), 4.5): software that relies on them must be
under an open-source licence. A closed program should leave them out:

- the `web/` folder: delete the file `nmr-data.<hash>.json` and the line `<meta name="rd-nmr-pkg" …>` in `index.html`;
- the one-file page: delete the block `<script type="application/json" id="nmrData">…</script>`.

Everything but NMR prediction works as before; the `nmr` command answers with an error. This is a change to Reactio
Draw's page, so the changed page is made available under the MPL-2.0, as any other change to it.

## 2. Send commands

Send `{reactio: 1, id, op, args}` to the iframe; the answer comes back as `{reactio: 1, id, ok, result}`,
or `{reactio: 1, id, ok: false, error}`. The editor also sends events on its own:
`{reactio: 1, event: "ready", ops: [...]}` when it has loaded,
`{reactio: 1, event: "change"}` each time the drawing changes, and
`{reactio: 1, event: "selection"}` each time the selection changes (ask `selection` for what is selected).

```html
<script>
const frame = document.getElementById('rd');
const EDITOR = 'https://paivel.github.io';          // the origin of the iframe's src
let next = 0; const waiting = {};

window.addEventListener('message', e => {
  if (e.source !== frame.contentWindow || !e.data || e.data.reactio !== 1) return;
  const d = e.data;
  if (d.event === 'ready')  console.log('Reactio Draw is ready');
  if (d.event === 'change') console.log('the drawing changed');
  if (d.id && waiting[d.id]) { waiting[d.id](d); delete waiting[d.id]; }
});

/* rd('op', {args}) returns a Promise with the result */
function rd(op, args) {
  return new Promise((resolve, reject) => {
    const id = ++next;
    waiting[id] = d => d.ok ? resolve(d.result) : reject(new Error(d.error));
    frame.contentWindow.postMessage({ reactio: 1, id, op, args }, EDITOR);
  });
}
</script>
```

## 3. Commands

| Command | Arguments | Result |
| --- | --- | --- |
| `set` | `{text, format}` | replaces the whole drawing; `format` (smiles, mol, sdf, rxn, cdxml, json) is found from the text when left out |
| `addSmiles` | `{smiles, x, y}` | draws the structure (R/S from `@`/`@@` become wedges; a CXSMILES part such as `\|&1:1\|` sets stereo groups) |
| `import` | `{format: "smiles"\|"mol"\|"rxn"\|"sdf"\|"cdxml"\|"cif"\|"xyz", text}` | adds the structures from the text (`cif`: crystal structures, a test version; `xyz`: 3D coordinates) |
| `export` | `{format: "smiles"\|"mol"\|"sdf"\|"rxn"\|"cdxml"\|"xyz"\|"svg"\|"json"}` | the drawing in that format; `xyz` gives 3D coordinates for quantum chemistry (below) |
| `image` | `{text, format, output: "svg"\|"png", scale}` | a picture of any structure or reaction, without touching the sheet (PNG as base64) |
| `picture` | `{scale}` | the sheet as a PNG (base64) |
| `readOnly` | `{on: true\|false}` | view only, or editable again |
| `selection` | — | what is selected: structure indices, counts, SMILES |
| `select` | `{index}`, `{indices: [...]}`, `{all: true}` or — | selects structures, everything, or nothing |
| `atoms` | `{index}` | the atoms of a structure, numbered from 1 |
| `highlight` | `{index, atoms: [n...], color}` or `{index, clear: true}` | colours atoms and the bonds between them (whole structure without `atoms`; no `index`: every structure) |
| `check` | — | valence errors, unreadable labels and structure checks (overlapping or stray atoms, wedges not at stereocentres or contradicting, odd bond lengths, straight double bonds), per structure, each with a level `err`, `warn` or `hint`; `ok` ignores hints |
| `saved`, `markSaved` | — | whether there are unsaved changes; mark the drawing as saved |
| `zoom` | `{value}` (1 = 100 %) or `{fit: true}` | zoom, or fit the drawing in the window |
| `list` | — | every structure: canonical SMILES, formula, MW, exact mass, role |
| `properties` | `{index}` | one structure in detail (isotope pattern, elemental analysis) |
| `calc` | `{smiles}` | formula, MW, exact mass, [M+H]+ of a SMILES, without drawing it |
| `scheme` | — | the reaction: reactants, products, reaction SMILES |
| `table` | — | the reagent table (equivalents, masses, volumes, yield) |
| `setAmount` | `{formula\|name\|id, field, value}` | fills a cell of the reagent table |
| `clean` | `{what: "reaction"}`, `{flat: true}` or — | Clean Up Reaction, Clean Up 2D (flat), or Clean Up Structure |
| `setRole`, `setStyle`, `addReaction`, `addText`, `delete`, `undo`, `redo`, `clear` | | editing |
| `nmr` | `{nucleus: "1H"\|"13C"\|"19F"\|"31P", index}` | predicted shifts |
| `inchi` | `{index}` or `{smiles}` | InChI and InChIKey |
| `smilesFromName` | `{name}` | SMILES from a common or systematic name (systematic: desktop apps only) |
| `addName` | `{name, x, y}` | draws the structure for a name |
| `name` | `{index}` or `{smiles}` | IUPAC name, with `checkedByOpsin` (desktop apps only) |
| `enumerate` | `{index}` | draws every compound of a Markush structure; the lists are texts such as `R1 = H, Me, OMe` |
| `decompose` | `{scaffold, compounds}` | R-group decomposition: finds the scaffold (with R1, X…) in the compounds and writes the lists; `compounds` defaults to all other structures |
| `addChart` | `{slices: [{label, value, color, showPercent}], x, y, size, hole, start, counterclockwise, labels, gaps, legend, percentages, decimals, textSize}` | draws a product-ratio chart |
| `addRadar` | `{axes: [{label, value}], x, y, size, min, max, step, shape, zones, color, fill, textSize}` | draws a sensitivity screen |
| `addTlc` | `{lanes: [{name, spots: [{rf, color, tail, showRf, style, size, name}]}], eluent, x, y, width, height, origin, front, textSize}` | draws a TLC plate |
| `prefixStyle` | `{mode: "plain"\|"italic"\|"sup"}` | how t, i, s, n of tBu, iPr… are written |
| `help` | — | the list of commands |
| `version` | — | `{name, version}` of this Reactio Draw |

Every other command of the local API works here too, with the same arguments (`help {op}` gives them; `Local API.txt`
describes each):

- **Basics and documents:** `batch` (several commands as one undo step), `action`, `actions`, `newDocument`, `documents`, `openDocument`, `closeDocument`
- **Reading the sheet:** `objects` (every structure, text, arrow and shape with its id and box), `analyze`
- **Drawing:** `addPeptide`, `addArrow`, `addBracket`, `addShape`, `addOrbital`, `addSymbol`, `addImage`, `addScheme` (a whole scheme in one step)
- **Changing what is drawn:** `move`, `flip`, `rotate`, `moveAtoms`, `flipBond`, `flipPart`, `stretch`, `rotateGroups`, `setAtom`, `setBond`, `setLabel`, `bondAtoms`, `duplicate`, `key`, `keys`, `order`, `scale`, `setText`, `setArrow`, `setShape`, `setOrbital`, `setSymbol`, `setImage`, `setColor`, `mark`, `ring`, `uiTheme`
- **Compound numbers:** `compoundMarks`, `showCompoundNumbers`, `compoundList`, `addCompoundMarks`
- **Copying a figure:** `findStructures`, `recognizeText`, `recognizeStructures` (needs MolScribe: desktop apps only), `calibrateReference`, `placeLike`, `fitToReference`, `compareReference`, `wedgesFromReference`, `history`
- **Templates:** `saveTemplate`, `listTemplates`, `deleteTemplate`

### 3D coordinates for quantum chemistry

`export {format: "xyz"}` turns every structure on the sheet into 3D coordinates: hydrogens are added, conformers
are built from OpenChemLib's torsion library, each is minimised with MMFF94s+, and the lowest one is kept. A
structure that already has a 3D shape on the sheet (opened from a .cif or .xyz file, or turned in 3D) keeps it,
unless `keep3D: false`. The answer is `{xyz, structures}`: `xyz` is a multi-frame XYZ file, one frame per connected
structure (the ions of a salt one by one), with the charge and spin multiplicity in each comment line (`compound 1
C13H18O2 charge=0 mult=1 E(MMFF94s+)=23.790 kcal/mol`). `structures` lists, per structure, `charge`,
`multiplicity`, `energy`, `conformers`, `geometry` (`conformer search` or `sheet`), `stereoKept` (the 3D
stereocentres and double bonds match the drawing) and `notes`, or an `error`. `maxConformers` (20 per structure)
and `maxSeconds` (30, for the whole export, shared out over the structures) limit the search. Elements MMFF94 does
not know (B, metals) still get a 3D shape, written without minimisation and marked `not minimised`: refine those
with xtb or DFT. The conformer search was written by Onelightayear.

SMILES in the answers are canonical: the same structure gives the same SMILES however it was drawn,
and they carry the drawn stereochemistry. Names: the built-in list of about 600 common names and abbreviations (THF, DIPEA, AIBN, aspirin…)
works everywhere, in a web page too. Other systematic names need the desktop apps: `addName` and
`smilesFromName` read them with OPSIN, and `name` (structure → IUPAC name) uses openclatura; in a web
page these two answer with an error for anything outside the list.

## 4. Examples

Show a structure from your database, let the user edit it, and read it back as a molfile:

```js
await rd('set', { text: 'CC(=O)Oc1ccccc1C(=O)O' });   // or a molfile from your database
// ... the user edits ...
const { mol } = await rd('export', { format: 'mol' });
```

A search form that takes whatever the user draws:

```js
document.getElementById('search').onclick = async () => {
  const { smiles } = await rd('export', { format: 'smiles' });
  location.href = '/search?q=' + encodeURIComponent(smiles);
};
```

Keep a hidden form field in step with the drawing:

```js
window.addEventListener('message', async e => {
  if (e.source === frame.contentWindow && e.data && e.data.event === 'change')
    document.getElementById('structure').value = (await rd('export', { format: 'smiles' })).smiles;
});
```

A picture for a list of results, without disturbing what is drawn:

```js
const { svg } = await rd('image', { text: molfileFromDatabase });
```

Show a hit with the matched atoms in colour, read-only:

```js
await rd('set', { text: hitMolfile });
await rd('highlight', { index: 0, atoms: [1, 2, 3, 7], color: '#ffcc00' });
await rd('readOnly', { on: true });
```

Warn before leaving with unsaved work, and after storing it:

```js
if (!(await rd('saved')).saved) { /* ask */ }
await rd('markSaved');
```

A working page with all of this is in `examples/embed.html`.
