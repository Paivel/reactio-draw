# Reactio Draw 1.19.10

## Changed

- **A dashed bond is no longer counted as a single bond** where it is not one. A hydrogen bond (O···H, to an H that has its own bond) never takes a valence. A bond you draw dashed between other atoms is a partial bond, as in a transition state: it takes no valence and is left out of SMILES, InChI and names, so a Diels–Alder transition state is C6H10, not benzene. To have it counted, right-click it → Count as a bond. Dashed bonds of drawings made before, and those to a metal, count as they did.
- **The left tools in one column** (a window up to 1060 px wide) take less room: select and lasso, the three cuts, and brackets, shapes, charts, table, TLC plate and frame are one button each, showing the one used last. Its corner, a second click or a right click opens the others. The Pen is in the arrows' menu there.
- **C over a carbon** takes its hydrogens off, as N does on a nitrogen: the first press writes it out (CH3), each next one takes an H off (CH2, CH, C), the last makes it a plain line again with its usual hydrogens. For the carbon of an SN2 transition state, between two partial bonds, press it twice: CH4, then CH3.
- A menu taller than the window (the arrows on a small screen) moves up and scrolls inside itself; it used to run off the bottom.
- The field a text or a label is typed in has the colours of the sheet, not of the interface: white on a white sheet in the dark theme.
- The NMR tables name their licence (the nmrshiftdb2 Database License) in the data itself. README and EMBEDDING.md say what it means for a closed program.

## Fixed

- **H typed on an atom with several bonds** did nothing and did not say why; on an O or N of a ring it even turned the atom into carbon. It is now put there, ringed in red as over its valence, as any other element is.
- **Several spiro rings round one ring** (four cyclopentanes on a cyclopentane) were turned out of each other's way unevenly by Clean Up. A symmetric molecule is now drawn symmetric.
- **Filled shapes in CDXML**: a circle, an oval or a rectangle with a fill colour was saved as an empty outline. It keeps its fill now, with an outline of the same or another colour, in front of the drawing or behind it. (CDXML has no opacity: a see-through fill is saved as the colour it looks on white.)
- **Mark balls and mark dots in CDXML**: they were left out of the file. They are saved as circles, and Reactio Draw reads them back as marks on their atoms, with colour, outline and size. A letter's own size is read back too.
- **The accent colour** chosen in Settings was ignored on a computer in dark mode: the buttons stayed blue.
- The ONLYOFFICE test file has the chapter on `[[#subs …]]` lists too.

# Reactio Draw 1.19.9

## Added

- **Reactio TLC, a tab for reading TLC plates from photos**: the last button of the top row, or the corner of the TLC button in Tools → Plates from photos (also in the File menu and in the window of a TLC plate); or right-click a photo on the sheet → Open this photo in the TLC tab. Open a photo or a folder of them, put the corners on the plate, turn the photo if it lies on its side; the spots, the origin and their Rf are found, and you correct them by hand. Each plate is saved with its photo, a picture with the spots, an Excel table and a drawing; Put on the sheet brings it into the document. It works without a network, and the photos stay on the device.
- The same as a page for a phone, or a computer without Reactio Draw: <https://paivel.github.io/reactio-tlc/>. It has a repository of its own, <https://github.com/Paivel/reactio-tlc>.
- **TLC plate from a photo**: Add a spot puts one where the search missed it. ↺ 90° and 90° ↻ turn a photo of a plate lying on its side. Spots are outlined with ovals, not boxes. What was found and changed by hand is kept with the plate, so opening its photo again shows the same numbers.

## Changed

- **Letters of a `[[#subs …]]` list go only to substituents in braces** ([[amine.{OMe}]]). A mark without braces ([[amine.OMe]]) takes a, b, c… in order, and a compound with no braces in any of its marks is not touched by the lists. In Word, PowerPoint and ONLYOFFICE. In a document that has such a list and also marks without braces, some letters can change when it is numbered again.
- The Word test file has a chapter on these lists.
- A selected structure is marked with one even band, as Highlight's, and a highlight stays visible under the selection.

## Fixed

- **Align and Distribute** go by the drawing as it is seen, letters and charges included, not by the places of the atoms: the OH of a phenol lines up with the top of a ring. The red guides of a drag show the same middle as the buttons, and catch the edges of letters as well as those of rings.
- **Bridgehead nitrogens** (Tröger's base): one wedge or hash at each N instead of two that contradicted each other.
- A chlorinated cage could be drawn from its SMILES with two bonds on top of each other, one of its centres unreadable. Such a cage is now laid out as Clean Up does it.

# Reactio Draw 1.19.8

## Added

- **Large rings are drawn compactly**, with angles of 120° and room for their groups, instead of as a circle: cyclic peptides (cyclosporin A, oxytocin, caspofungin), macrolides (erythromycin) and crown ethers, from a name or a SMILES and after Clean Up. The way a ring is laid round a figure of hexagons is adapted from CoordGen (© 2017 Schrödinger, Inc., BSD 3-Clause), written anew for Reactio Draw.
- **New skeletons**: vinblastine, vincristine, vinorelbine and vindoline; buprenorphine, etorphine and the other bridged morphinans; the gibberellins with and without their lactone. They are drawn with no more bonds crossing than the bridge itself.

## Changed

- Clean Up draws fewer H on the centres of a large ring: the wedge stands on the group outside the ring where it reads clearly (cyclosporin A has one such H, it had eleven).

## Fixed

- **Two large parts of one molecule joined by a bond** could be laid on top of each other when added (the two halves of vinblastine).
- **A group label was turned round onto a ring** (the CO2Me of vindoline, written MeO2C over its bonds) to keep it off another label. It is no longer turned where bonds are in its way, and Clean Up can turn an acetate beside it to the other side.

A ring with an odd number of atoms cannot have all its angles at 120°, so a part of it is a little uneven. Rapamycin, nonactin and actinomycin D are drawn as before.

Checked on 509 large rings of the names dictionary: Clean Up changed no centre and no double bond, and the structure check has something to say of 49 of them when added, where it was 69 in 1.19.7.

# Reactio Draw 1.19.7

## Added

- **CDXML and CDX in the drawing's own style**: a drawing in the style of Angewandte, RSC, Nature and the rest is written at that style's bond length, line widths and letter sizes, as it goes into Word. Until now everything was written at the ACS size. (Suggested by Hweddeling, #23.)
- **The structure behind a label with a generic group** (OR, NHAr, NR2) in a CDXML or CDX file is kept and written back; it goes when the label is changed. (Suggested by Hweddeling, #23.)
- **Dieldrin, aldrin, endrin and isodrin** are drawn in perspective as textbooks draw them, from a name or a SMILES and after Clean Up.
- A sheet that took its look from a file with bold atom letters gives new atoms bold letters too, and the name of a generic group is written into CDX as well as CDXML.

## Changed

- **Clean Up of bridged structures takes three seconds at most**, where the slowest took up to a minute. The wait was for a full 3D shape, needed only to say which of two crossing bonds is in front; a rough shape now answers that at once, and is right more often (dextrorphan, morphine).
- **Clean Up looks harder for a good layout**: atoms half a bond apart count as a fault, not only those on top of each other, and when every layout has more faults than the drawing had, the drawing stays. Clean Up asked for from the API or by an assistant chooses among the layouts as the button does.
- **A structure in 3D is drawn without wedges and hashes**: the shape shows the configuration, and it is read from the 3D places. Laid flat (Clean Up, Clean Up 2D) it has its wedges again; a CDXML or CDX file has them too.
- **TLC from a photo finds the spots better**: touching spots are told apart, by the valley between them or by their colour (a blue one on a grey one under UV); a crack between two plates and a pencil line are not taken for spots; lanes are found from the strongest spots. The photo shows each spot's part of its lane under its Rf.
- The structure check no longer asks for a wedge to leave a ring bond where the two ring bonds are nearly in line (large rings such as erythromycin): on the group outside it could be read both ways.

## Fixed

- **Clean Up keeps the isomer in every structure tried.** Some cages (dieldrin) and one very large ring lost a centre: the new layout drew it so that other programs could not read it. The InChI is now compared before and after, and a structure that would change stays as drawn.
- **A wedge of a structure added from SMILES** stands on the group outside the ring where there is one, not on a ring bond; palytoxin passes the structure check with no atom moved (issue #19, reported by LeeWish999).
- **Ketamine and other rings with two groups on one atom** could come out of a SMILES with the second ring lying on the first.
- The fluorine of 9-fluoro steroids (clobetasol, desoximetasone) landed on the methyl beside it after Clean Up, and a drawn H of other steroids came too close to it.
- **TLC from a photo: at a high sensitivity the strong spots disappeared.** They ran into one another and into the shaded edge, and the whole patch was dropped as too wide for a spot. A higher sensitivity now only adds fainter spots.
- TLC from a photo: Compare the lanes could show one Rf and compare at another.
- **Clean Up of a reaction with its table**: a product moved on from the arrow left the reaction, and its columns in the table went away. It stays in the reaction now.
- **From 3D back to 2D**: a symmetric molecule (dieldrin) could stay in 3D, and a centre drawn with no configuration (C1 of ribose) came back with one.
- **Isodrin** from its name was an isomer that cannot exist.
- The letters of a coloured atom were written black into CDXML and CDX. (Found by Hweddeling, #23.)

Clean Up was checked on 2350 structures of the names dictionary, twice on each: no centre and no double bond changed, and no two atoms landed on each other.

# Reactio Draw 1.19.6

## Added

- **More cages drawn the way textbooks draw them**: prismane and pentaprismane, bicyclobutane, housane, propellanes, cuneane, basketane, quadricyclane, twistane, diamantane and triamantane, bullvalene, barbaralane, dodecahedrane, triptycene and pentiptycene, tropane and granatane, and icosahedral carboranes. Bicyclobutane, housane and [1.1.1]propellane are at the end of the bridged rings' menu too.
- **Pinenes and their relatives** (verbenone, myrtenol, pinanediol) are drawn from above with the wedges on the bridge; strychnine, vancomycin and methylcobalamin have drawings of their own.
- **Into a presentation of mine** (Export as): what stands on the slides of Pages goes onto the slides of a .pptx of yours, each in its place, with the titles and text already there left as they are. Slides the file does not have are added at its end; a 4:3 drawing goes onto a 16:9 slide in proportion, in the middle.
- **A presentation opened on its own slides**: File → Open with a .pptx sets Pages to the size of its slides, one under another and numbered, and puts every drawing on the page of its slide, where it stands there and as large. Into a presentation of mine puts them back onto the same slides.
- **Structures of other chemistry editors in a presentation**: opening a .pptx and Export to CDXML read them as they do in a Word file. They are only read: numbering, styles and plain pictures leave them as they are. When slides opened in Reactio Draw are put back into the presentation, the ones that were read are replaced by Reactio Draw drawings; the others stay. (Found and first solved by Hweddeling, #16.)
- **Charges put on an atom** (Settings → Drawing): as it suits the atom, always in a circle, or always plain.
- **Cobalamins from their names**: methylcobalamin, cyanocobalamin (vitamin B12), hydroxocobalamin and adenosylcobalamin come with cobalt bonded to the four N of the corrin, to the benzimidazole and to the upper ligand, all four in one pose. The configuration of methylcobalamin at the aminopropanol is corrected (R).
- **What a warning means**: right-click a marked atom or bond and the kind of warning is written beside the menu (a wedge not at a stereocentre, a bond too many, a label not understood…), with **Ignore here** for this mark alone and **Ignore on the whole sheet** for the check. **Turn off all warnings on the sheet** is a box of its own in Settings → Warnings.
- **Drawing styles Beilstein and Cell Press**, with the values of their instructions for authors. (Suggested by Hweddeling, #21.)

## Changed

- **Closer letters**: an H over or under its N stands nearer to it, and a bond from above or below ends nearer to the letters (from the side as before). Older drawings are shown so too.
- **The wavy line across an open end** is longer (1.2 bonds) with small even waves.
- **Clean Up and Clean Up 2D share one list of layouts.** The first press gives the one that reads best (Clean Up 2D: the best flat one), and every further press the next, each different drawing once. A chair or a projection stays at the first press and is laid flat at the second.
- **Large structures**: Clean Up compares several layouts and takes the best; long peptides lie in level rows and take seconds; metals in porphyrins, corrins and phthalocyanines stand square in the ring.
- **A structure with a cage stands upright**: cocaine keeps the N of its tropane on top.
- **Word and PowerPoint**: a drawing arrives at the bond length of its own style (17 pt for Angewandte, 12.2 for RSC, 10.8 for Nature), not always 14.4 pt, and keeps it when edited from Word. SVG, EPS, PDF and TIFF files take the style the drawing has too, not the one chosen for the sheet. (Found and first solved by Hweddeling, #20.)
- **Clean Up of bridged structures** (cocaine, atropine) takes a fraction of a second instead of several: which of two crossing bonds is in front is worked out from the cage alone, in the background, and comes out right more often.
- **Triple bonds** have three lines of one length; a double or triple bond between two labels (HN≡C, MeN=NMe) keeps room for its lines; a charged carbon at the end of a triple bond is written C.
- **Ball and stick**: bonds end on the outline of the balls, without round caps, and short bonds between close balls are no longer lost.

## Fixed

- **A CDXML or CDX file of another program keeps its look.** On an empty sheet it comes with its own line widths, bold and hash widths, margins, fonts and bond length, and is written back with them; on a sheet that has something already, the sheet's style stays. What a single bond or label has of its own is kept either way: the side of the second line of a double bond, a bond's own width, a label written OH or NH as it stands, black letters, the full colour of a highlight and of a filled ring, and a connection point with its wavy end (it was left out with its bond).
- Prismane from a SMILES collapsed into crossing lines (issue #19, reported by LeeWish999).
- Rings pressed out of shape, groups drawn inside rings and branches lying on each other in large structures (issue #19).
- Clean Up 2D puts the wedges in order as Clean Up does. A ring CH whose other two bonds came out in a straight line gets its H drawn with the wedge, so that other programs read the centre (artemisinin).
- 3D rotate of an isomer that no 3D shape can be made of turned its hashes into wedges; such a structure now stays as drawn, and a message says so.
- A wedge from a metal to a ligand above the plane (the CH3 on the cobalt of a cobalamin) is no longer marked as a wedge at an atom that is no stereocentre, nor a long bond to a metal as unusually long.
- **E and Z as the SMILES has them.** Double bonds in large rings (rifamycin, geldanamycin, amphotericin, macrolactin) were often drawn as the other isomer (found and solved by Hweddeling, #22); so were some in chains, where a later step of the layout turned them (docosahexaenoic acid, fosbretabulin, okadaic acid). Checked on every stereo structure of the names dictionary. Fused rings keep their shape beside a large ring (rifampicin), and every way of writing a molecule is given the same choice of drawings. One that cannot be drawn right is drawn crossed, with a message, never as the other isomer.
- **SMILES written from a drawing** carried two marks at a double bond with three or four groups (CC/C(\C)=C/C), which other programs read as no E/Z at all or as the other one. Each end now has one mark, and ring closures theirs the right way.
- Centres of a SMILES with hydrogens written as atoms ([C@]3([H])C), a sulfoxide written first ([S@@](=O)…) and some centres of cages came out as the mirror centre. Aromatic [n-] no longer gets a double bond.
- **Wedges of a structure turned in 3D** could read from the flat picture as another isomer where a neighbouring bond points at the viewer: the 3-OH of cholesterol after 3D shape looked like that of its epimer, though the molecule was the right one. The mark now goes to another bond of the same centre, one it reads right with, and back when the structure is turned on.
- **Back from 3D to flat** (Clean Up or Clean Up 2D after 3D shape or 3D rotate): a double bond seen edge-on or a centre of a large ring could come back as the other isomer. The configuration is now read from the 3D shape and kept, and a large ring is laid out afresh instead of from its folded projection. No 3D shape is made that would twist a double bond out of its E or Z.
- Clean Up keeping the orientation, the box or the chains (AI assistants and scripts) could change a centre or a double bond; a structure that would come out as another isomer now stays as drawn, and the answer says so.
- **Plain pictures for PowerPoint** (a copy to send) left the editable drawing inside the file though the slide showed a picture; the object's file is now taken out unless another slide uses it. (Found by Hweddeling, #24.)
- A coloured double or triple bond no longer runs over the bonds of another colour it meets: its lines end at their edge.
- Undo sometimes seemed to do nothing at the first press: the stoichiometry table filling in its rows after something was drawn counted as a step of its own.

# Reactio Draw 1.19.5

## Added

- **The same compound found wherever it is drawn**: Number compounds looks for copies of each compound across the sheet, whichever way they are written (atoms or labels, turned, mirrored, drawn with R or Ar groups that have no SMILES), and shows each pair it found with a picture for a yes or no — with Accept all and Reject all — before they share a number.
- **The whole document numbered in Word and in the ONLYOFFICE plugin**: every compound in every drawing gets a number, and copies are looked for across the whole file, not inside one drawing.
- **The drawings checked against their marks**: a compound carrying two different numbers, and one number on two different compounds, are reported before numbering.
- **Water solubility, melting point and boiling point (estimates)** in the properties panel and from the API, each with the spread of the fit, from the measured sets of OPERA (US EPA data).
- **In front at a crossing** in a bond's right-click menu: the bond is drawn over the one it crosses.
- **API**: compoundList and addCompoundMarks; waterSolubility, meltingPointC and boilingPointC in analyze.

## Changed

- **pKa is fitted to measured values**, each kind of group on its own, with the ring, the groups nearby and the conjugation around the site read as well: the mean error at the measured atom falls from 1.14 to 0.82 on the Novartis set and from 0.76 to 0.47 on a literature set.
- **cLogP is fitted the same way** and comes to 0.44 of mean error on OPERA's test part, against 0.62 for the atom contributions alone. All four estimates are sets of small decision trees added up.
- **The worked-out numbers wait for Calculate** in the properties panel (with an "always" box to keep them on), while the SMILES, InChI, InChIKey and CAS number are filled in by themselves for an ordinary structure.
- **NMR leaves an atom without a shift** where the tables hold nothing close enough to say anything, instead of giving a wrong one; among the shifts shown, ¹⁹F comes to 4.3 ppm of mean error against 7.2 before.
- **Open-chain centres with one wedge or hash** are drawn square (Mosher's acid as chemists draw it).
- **A file opened from outside** takes only an empty untitled tab, never one being worked in.
- **LabSuit cards** keep their structure in proportion, and a large one has its groups written as labels (Ph, OMe, CF₃, CO₂H).

## Fixed

- The selection box takes in everything drawn: the letters of a label (OH), an orbital's lobes, the lone pairs, charge and other symbols at an atom, and the mark the selection itself puts on the atoms, which grows with the symbol size.
- Clearing the typed query in LabSuit no longer wipes out what a structure search found, so In stock only still works on it.
- The SMILES, InChI and CAS number are not worked out while the panel is on another tab.
- A structure the NMR tables have nothing for says so instead of an empty list of shifts.

# Reactio Draw 1.19.4

## Added

- **Long heads** in the arrow menu, full and half (Head at end: long, long half up, long half down).
- **Substituent letters fixed in a document**: a list such as [[#subs NO2=a, MeO=b]] gives each substituent its letter, so [[amine.{MeO}]] is always 1b. Several lists can be kept ([[#subs1 …]], [[#subs2 …]]) and named in the mark: [[amine.{subs1.MeO}]]. A substituent written without braces on a compound that uses a list takes the list's letter when the list names it. In Word, ONLYOFFICE and PowerPoint.
- **Number compounds checks the marks**: it names text in [[ ]] it could not read as a mark ([[amine .OMe]]), substituents not in their list, and a compound written with a list in one mark and without braces in another.
- **Metal complexes**: bulky phosphines (PPh3, PCy3, P(t-Bu)3, P(i-Pr)3) are written as labels when a SMILES is pasted, in Clean Up and from the API; Wilkinson-type complexes are drawn in perspective, a hashed and a wedged ligand, and the branches kept apart.
- **Curved arrows tied to an orbital's lobe**: a curved arrow drawn from a lobe starts at it and follows it.
- **Fishhooks by themselves**: a smart curved arrow from one electron (a radical's dot, or the electron in a lobe) gets a half head; so does a half-headed arrow drawn close to its start.

## Changed

- **Smart curved arrows** from a lobe onto its nearest bond, and from a bond onto its own atom, are drawn in the shapes of hand-drawn mechanism arrows (a bond onto its own atom as a tall loop); the others as before. They start clear of the atom's bonds, leave a ring between its bonds as an S-curve, start from a radical's dot, and go round a lobe rather than through it. On a bond to an atom with letters they take the middle of the bond seen. Shift frees a curved arrow's end.
- **Wedges and hashes at letters** keep the usual gap and are brought nearer only when too short to read; a hashed bond between two labels (N and Me) has at least three strokes.
- **Salts of lone ions** (NaBH4, LiAlH4) are drawn apart, the cation first, spaced by their letters; H after a two-letter element (SiH3, AlH4) by the letters' width.
- **A numbered mark in Word or ONLYOFFICE can be changed in place**: with the marks shown, write another mark over it and Number compounds takes the one written there.

## Fixed

- An orbital's colour and the electron in its lobe are kept through CDXML.
- Protecting groups' short names (DTBS and the like) stay whole when their structure is turned round.
- The gap of a curved arrow off a double bond is counted from its second line.

# Reactio Draw 1.19.3

## Added

- **Curved arrows stay on what they were drawn on**: a mechanism arrow's ends are tied to the atom, the bond's middle or a lone pair they were drawn from or to, and follow them when they move (an atom dragged, a structure turned, a lone pair moving round its atom); copied with the structure, the copy is tied to the copies. An arrow can start (or end) on a lone pair drawn on an atom, just off its dots. A new gap in Settings → Drawing → Ends of curved arrows goes to the arrows already drawn (the selected ones, or all of them).
- **Smart curved arrows** (marked A in the arrow menu: an electron pair, one electron, a long head): the side and bend are chosen to cross no bond, no letters and no other arrow, inside a ring rather than round its corner; with ends close together (a bond's middle to its own atom) the arrow loops out; when every arc runs into something, an S-curve. Chosen again when the atoms move; bent by hand, the arrow keeps its bend. Right-click a curved arrow tied at both ends: Side → smart or as drawn.
- **Bond level** (after the rotations): click a bond and its structure turns until that bond is horizontal; Shift+click: vertical. It stays on for more bonds until Esc.

## Changed

- **The arrow button** works as the bond buttons: a first click takes the arrow tool (the arrow chosen last), a second click, or one on the small triangle in its corner, opens the arrows. The triangle in the corner of the bond and symbol buttons opens their choice at once too.
- Lone pairs (and radicals) drawn on an atom keep off a charge written at the top right of its letters.

# Reactio Draw 1.19.2

## Changed

- **TLC plate from a photo**: while the four corners are put on the plate, a grid is drawn inside them, in the plate's perspective, to line them up with the origin or the front drawn on the plate and with its sides.

## Fixed

- **TLC plates**: a spot dragged up or down no longer has its own Rf written under the Rf shown while it moves. The checkboxes of the plate's window (tail, Rf, origin, front), of the photo's window and of a spot's menu no longer cover their words on the Mac.

# Reactio Draw 1.19.1

## Added

- **An inventory kept in an Excel file stays up to date**: in the apps, the file taken with Import Excel… on the LabSuit tab is watched. Before each search the app looks whether it changed since it was taken — saved again by you or a colleague, or brought by OneDrive, Dropbox or Google Drive into its folder — and takes it again first. A file moved or deleted is said, and the copy taken from it is still used.
- **TLC plates from a photo.** Right-click a photo of a plate on the sheet (or From a photo… in the plate's window): four corners put on the plate's corners straighten it, the origin is found from the spots put on the plate (and can be dragged), the front is dragged into place, and the spots are found by themselves — dark spots, dark under UV (the green channel) or coloured by a stain, the plate's own shading taken away. For each spot: its lane, Rf, area, volume and its part of its lane. A co-spot lane can be named: it is fitted as shares of the two lanes beside it, so spots that ran into one another in it come apart. The lanes can be compared at one Rf against a standard: a known amount in one lane gives the others in proportion, in two or more a straight calibration line with its R². Draw the plate puts a plate drawn from the spots beside the photo (grey by their strength, a stain's in its colour, very faint ones dashed, smears as tails), and it opens the photo again with the same settings; the numbers go to a table on the sheet or are copied for a spreadsheet.

# Reactio Draw 1.19.0

A new minor version: 1.18.6 already brought many changes (the PowerPoint tab, presentations from Pages, repeat units, brackets that follow their structures, ONLYOFFICE drawings with a transparent background), too many for a patch release, so the next one is 1.19.0. It adds TLC plates.

## Added

- **TLC plates** (a button of their own, after the table): lanes with their spots, as a lab journal draws a plate. Each spot has its Rf, colour, size and a tail in its colour, drawn as a comet (0.2 long to begin with, its length set beside it); its Rf can be written on its right (under it, smaller, when a narrow plate has no room there); a spot is filled, only an outline (circled in pencil) or a dashed outline (a very faint spot). A spot's name is written outside the plate at its level, on the right; names too close together go to both sides. Add spots by clicking puts spots where the plate is clicked, one after another, until Esc. Over the plate a comment (the eluent, CH2Cl2/MeOH 20:1 with its formulas' numbers written low by themselves), under it the lanes' names (slanted when too long for their lanes); the origin and the solvent front can be moved or hidden. Its size is set in cm or by dragging its corners; the spots keep their Rf when the plate is made larger or smaller. A spot right-clicked changes its look and colour, its Rf and tail. A spot is dragged up or down with the selection tool, its Rf shown beside it while it moves; while the plate's window is open also the end of a tail, an Rf value, a name and the comment. A plate goes to CDXML as a TLC plate with its lanes and spots and comes back from CDXML files of other programs. The addTlc command draws one from the API and for AI assistants.

# Reactio Draw 1.18.6

## Added

- **An arrow can be broken where a text lies across it**, so the text stays readable: right-click the arrow → Over texts → break the line (off by default, so drawings and older files keep their look). Not under the texts above and below it, nor at a text it starts or ends at.
- **Dot ends of an arrow**: right-click an arrow → Head at end or Head at start → ● dot puts a filled dot on that end, on one end or both (a non-mediated reaction line); Dots → apart leaves a small gap between the line and the dots. In CDXML a dot goes as a filled circle on the end and comes back as the dot, the gap too.
- **Arrow width of its own in a drawing style**: the style editor has Arrow width (arrows, lines, brackets and shapes); left as it is, arrows are as thick as the bonds, as before. A new **Presentation** style for slides: thick bonds, arrows a little thinner, large text. Applying a style to what is drawn now restyles the arrows and brackets too.
- **Lists in texts**: a new List button at the end of the Text tools makes the lines of the selected texts a list: bullets (•, ●, ○, ◆, ◇, ■, □, ►, ➢, ✓, ★, –) or numbers (1., 1), [1], a)); None takes the marks off. The marks can have a colour of their own (the words keep theirs). While typing, Shift+Enter on a list line starts the next item with the next number (on an empty item the list ends); a wrapped item's next lines start under its words.
- **Brackets round a selection**: right-click a structure → Brackets: square brackets, parentheses or braces round the selected structures (or the one right-clicked), both halves alike and centred on them.
- **Repeat units by hand**: select the atoms of a repeating piece (exactly two bonds may lead out of it), right-click → Repeat unit [ ]n: the brackets cross those two bonds and n opens at the lower right to type (tetraethylene glycol as one OCH2CH2 unit with n = 4). Formula, mass, SMILES, InChI, the name and the reagent table count all the units. Each bracket stands in the middle of the drawn part of the bond it crosses (the letters of a label, HO or O, left out), the bond as it lies; a bond drawn too short to cross is made a little longer as it lies; only where the middle would cut the unit's substituents (CH3 written out) is the bond made level and longer: the bracket just clear of the unit, the part outside it as long as outside the other bracket. Clean Up lays the brackets by these rules again. Each bracket and n can be moved by hand afterwards (a bracket dragged alone moves alone): they keep that place on the unit, follow it, and it stays a repeat unit.
- **Repeat units written out and folded**: right-click a structure with a repeat unit (or its brackets) → Write out the units draws all n of them and lays the chain out (up to 50 atoms in the structure); right-click a chain drawn whole → Fold repeats into [ ]n puts a piece repeated two times or more in a row into one unit in brackets with its n. The formula stays the same both ways. Names (Name it, Alternative name) of a repeat unit are those of the chain written out: HO–[CH2CH2O]2–H is named as diethylene glycol, not as ethane-1,2-diol.
- **Brackets go with their structures**: brackets made from the right-click menu follow their structures when these move; Clean Up Reaction (Ctrl+Shift+X) takes brackets drawn round structures, or across the bonds of a chain, along with them instead of leaving them behind. Brackets drawn with the tool across two bonds of a chain: right-click on them → Make repeat unit [ ]n.
- **Enter edits the selected text**: with one text selected, Enter opens it for editing, as a double-click does.
- **Lines that meet**: two lines meeting at a corner or a fork join without a notch; an end of a straight arrow or line drawn or dragged near another one's end or line comes onto it (a ring shows where; Alt: free).
- **Frame**: a new button at the end of the tools (after Table) draws a frame round the selected structures and texts, centred on them both ways. Right-click a frame (or any rectangle, oval or circle) for its shape, style, the margin round what it frames, and Centre again. The frame follows what it frames: when a structure in it grows, shrinks or moves, or a text in it is retyped, it is fitted round them again.
- **ONLYOFFICE: transparent drawings, paste keys of your own** Drawings go into ONLYOFFICE with a transparent background, so they sit on a coloured slide, page or cell (the picture command of the API has transparent for this). Insert → Paste Reactio (its arrow) → Paste keys… chooses the keys that paste a drawing, kept on this computer: Alt+Shift+V (⌃⇧V on a Mac) stays the default, but on Linux Alt+Shift often switches the keyboard layout and never reaches the editor.
- **More fonts… in the font list**: the fonts on this computer in a window of their own, each shown in itself, searched as you type (Enter or a double-click takes one). It takes the place of Custom…, where any name could be typed: a name this computer does not have is not taken now, and a font of a drawing that is not installed here shows in the list as "(not installed)".
- **A Reactio Draw tab in PowerPoint** (Mac and Windows; the installers offer it with the Word and Excel tabs): Number compounds across the slides ([[key]] marks in texts and drawings, hidden slides last), Show marks, a Drawing style for every drawing of the presentation (Presentation: thicker bonds), Edit drawing (Mac; on Windows a double-click), Update, Open in Reactio Draw and a final copy with plain pictures. The command line has the same: reactio pptx-number, pptx-style, pptx-clean.
- **A scale for slides in Pages**: with Slide 4:3 or 16:9 chosen, Scale (a number, 5–500%) makes the slides' outlines on the sheet larger or smaller, so a scheme fits a slide without scaling its structures; Print prints the slides at that scale.
- **Save as a PowerPoint presentation** (File → Export as → PowerPoint presentation): the drawing cut along the slides of Pages, a slide for each one with something on it; a structure, arrow or text goes whole to the slide its middle is on. A preview shows the slides in turn: drag one to change the order, untick one to leave it out. Each slide's drawing is a Reactio Draw picture in its place, editable with the Reactio Draw tab in PowerPoint.
- **LabSuit: Same structure and Substructure search a selected text**: with a text selected instead of a structure (MeCN, K2CO3, or the reagents over an arrow, "K2CO3, MeCN, 80 °C"), each compound it names is read (abbreviations, formulas, names) and looked for in the inventory; a temperature, a time or an amount is left out, a part read as no structure is looked for by name, and what the inventory does not have is said.

## Fixed

- **An H written above or below its atom** (CH₂ in a chain, NH) stands over (under) the atom's letter with its count beside it, as usual, instead of the pair H₂ centred on it.
- **An arrow made longer by its text no longer moves a scheme far off on the same line**: only what follows the arrow closely (its product) moves along; a scheme further along the same level stays where it is. Before, a text put under an arrow on the left could shift a whole scheme on the right.
- **A text put under or over an arrow no longer moves the scheme**: an arrow with a structure under it (an intermediate, "via") or a text there that is not stuck to it keeps its length when a text is added; a text put on that side stays where it was put. Before, the arrow could shrink to the new text and pull everything right of it to the left.
- **Highlight on a text marks it instead of recolouring it**: a selected text gets a see-through band behind it (like a marker), its letters keep their colour; no colour takes the band off. In CDXML it goes as a filled rectangle behind the text and comes back as the highlight.

# Reactio Draw 1.18.5

## Added

- **The charge a label gives itself can be taken off**: − on a label with a + (the − key over it, or the charge tool) makes it neutral, + puts the charge back.

## Fixed

- **A group label drawn on a double bond is read for that bond**: =N2 is the diazo group C=N⁺=N⁻ (no +), =NP(O)Ph2 the N-phosphinyl imine N–P(=O)Ph2, =NOMe the oxime ether, =NNH2 the hydrazone, and so any substituent label written for a double bond (=NPh, =NTs, =CHPh, =CPh2, =C(CN)2, =PPh3, which had no reading at all); =NMe2 is the iminium and keeps its +. Before, such labels were read as if on a single bond and got a + that could not be removed. On a single bond a label is read as before (R–N2⁺).

# Reactio Draw 1.18.4

## Added

- **A size for some characters of a text**: select them while editing and pick a size: only they change (a larger word in a caption), drawn, spaced and measured at that size and kept in CDXML.
- **While a text is edited, the toolbar shows what the characters at the caret have**: their size, font, bold, italic, underline and sub- or superscript.
- **Settings → A double bond given a new group**: a bond drawn on an end of a double bond outside a ring (a methyl on the CH2 of a C=CH2) moves its second line inside the angle the groups make (by default), centres it, or leaves it as it was. Double bonds already drawn, and files, do not change.

## Changed

- **A text is edited with its alignment**: a centred or right-aligned text is centred or right-aligned in the box while you type.
- **Lines of one text aligned each their own way**: while editing, the alignment buttons align the lines of the caret or the selection (all of them after Ctrl+A), e.g. a title centred over lines on the left; the buttons show the caret's line.
- **Curved arrows start just off an atom's letters**: an arrow from an N or O stands off the letters by the same gap as its head keeps from a carbon or a bond (before, nearly a bond's length away), and Settings → Ends of curved arrows sets both ends together; the same for arrows added through the API.
- **Ctrl+C is faster on a large drawing**: it works out only the CDXML it puts on the clipboard (not every export format); the picture for Word is at most 16 million pixels (still 300 dpi and more in print); the Windows app no longer turns that picture into a bitmap it does not use.
- **The Windows and Linux apps' log (ReactioDraw.log) no longer grows for ever**: past 1 MB it is moved to ReactioDraw.old.log when the app starts and a new one begins; each start is written with its date.
- **Reactio Draw.app for Mac keeps a log too**: ~/Library/Logs/Reactio Draw/ReactioDraw.log (Console shows it), with the starts, files opened, copies, updates, saves and how long each Ctrl+C took, kept to about 1 MB the same way.
- **Reactio colors draw lines and letters black** (they were a very dark blue-grey, #15202d): on the sheet, in copies for Word and in exports, as other programs and journals print them. Heteroatoms keep their colours; the interface keeps its own.

## Fixed

- **Check for updates on Windows no longer stops with "reactio-mcp.exe is in use"** when an AI assistant still runs the reactio-mcp.exe an earlier update set aside: the old file now goes aside under another name and is removed on a later start, once the assistant has let it go.
- **A ring put on an NH2 is the ring asked for**: when a corner of the new ring fell on the letters H2 of the label, it was taken for the N itself, which made a ring one atom short and a bond from the N to itself (shown as an odd NH). Ring corners, chain atoms and template atoms now join an atom only where it is, not where its letters are; a drawing with such a bond opens without it.
- **Cmd+V (Ctrl+V in the Windows app) right after a copy** pastes the new copy: it used to read the clipboard before the copy had reached it (pasting the older copy, or nothing). Paste in the Edit menu, and so Cmd+V, is also kept on over the sheet.
- **A group label on too many bonds is a valence error**: Me (or Et, CH3, CO2Me…) on a double bond was silently taken as =CH2; it now gets the red ring, like an atom over its valence.
- **O=PPh3, Ph3P=CH2, O=SMe2, POBr3 drawn with a label (PPh3, SMe2, Br2P…)** stay neutral, P or S at its higher valence: they showed a + (read as the onium Ph3P+) or a red label. PPh3 on one bond is still Ph3P+.

# Reactio Draw 1.18.3

## Added

- **CAS from PubChem** on the LabSuit tab: asks PubChem for the CAS number of the structure selected on the sheet (only its InChIKey is sent) and puts it in Search, so the lab's items with it are found and LabSuit Shop and Labs around me look for it too.
- **Your lab's inventory as a private dictionary**: its copy on this computer (from LabSuit or your Excel file) also gives CAS numbers and structures, after the public dictionary and OPSIN: a name, code or CAS number only your lab knows draws its structure, the Analysis tab's CAS field gives the lab's number for a structure the dictionary of names lacks (and says when the lab gives another), and LabSuit Shop and Labs around me take it for the selected structure. Nothing of it is sent anywhere.

## Changed

- **An arrow made longer for its texts moves only what it must**: the structure right after it moves along, one further on stays where it is while there is room enough, and is pushed only as far as needed to keep the same gap; the same down an upright arrow.

## Fixed

- The LabSuit tab says "1 item has no SMILES", not "1 items have".

# Reactio Draw 1.18.2

## Added

- **LabSuit tab** (right panel, in the Mac, Windows and Linux apps): your lab's inventory in [LabSuit](https://www.labsuit.com/), or in an Excel file of your own with the columns of LabSuit's export. Connect signs in on LabSuit's own page in your browser (no key to copy); Update copies the inventory to this computer: the whole of it the first time, then only what changed since the last update (waiting when LabSuit asks to), and each search first asks LabSuit what changed, so it finds the inventory as it is now; Full update copies it all again and drops what was deleted in LabSuit; Import Excel… takes the copy from the file LabSuit exports instead, all at once and without signing in, and then Update asks only what changed since the file was saved. The copy is searched by name, CAS or serial number, and the structure selected on the sheet is looked for: Same structure by its InChIKey, its SMILES or its CAS number (from the dictionary of names), other stereo listed apart; Substructure, the items that contain it, itself first; an atom drawn with its H (NH2 with both H drawn, CH3 with its three) or written as a label takes nothing more there, a bare atom of the skeleton anything. The items found are asked of LabSuit as they are shown: a tick for each one still there as found (its place, who uses it, its amount as they are now), a note on one with another compound in it now or no longer in LabSuit. For what the lab may not have: LabSuit Shop (what LabSuit's shop sells, each pack with its price) and Labs around me (LabSuit's search of the labs near yours, in the browser), for the name or CAS number in Search or the selected structure's CAS number. Each item shows its place, its picture drawn as Clean Up draws it, who uses it and every field of its card, with a link to the card and Draw. The search by structure needs a SMILES field on the lab's items in LabSuit, filled for the items to be found; items without it are still found by name and CAS number. Disconnect removes the sign-in and the copy from this computer. The app sends LabSuit only what reads (the labs, the inventory, the shop): nothing in Reactio Draw can buy, order or change the inventory with the sign-in.

## Changed

- **Turn round works on an atom shown with its H** (OH, NH2, SH): HO ↔ OH, from the text toolbar's button or the right-click menu on the atom.
- **Check for updates is at the top of the Info tab**, with the version, above the API: no scrolling down to find it.
- **Texts stick to an upright arrow too**: a text typed or dragged just right or left of it is centred along it, and the arrow grows downward as long as the text needs (what is under it moves down), as a level arrow does with the texts above and below it.

## Fixed

- **A copy made by dragging with Ctrl (Cmd on a Mac) keeps the texts over its arrows**: the copied text sits over the copied arrow and the original's stays over the original; before, the copy's text was tied to the original arrow.

# Reactio Draw 1.18.1

## Changed

- **The CH3-and-Me hint** compares each structure on its own: a Me in one molecule and a CH3 in another no longer ring every methyl of the sheet.
- **The font size and line width boxes** show their unit right after the number, in the box itself (10 pt, 0.6 pt): beside the box it could land at the start of the next row when the toolbar wrapped.
- **The Mac installer** says what to do when Apple's Command Line Tools cannot build the app: for the known case of a file left by an older version of them (redefinition of module SwiftBridging) it prints the one command that moves it aside, otherwise how to install them again.
- **Clean Up writes more crowded groups short**: besides iPr, tBu, Ph, CO2Me and CO2Et now NO2, CF3, NMe2, PCy2, PPh2 and PtBu2, where they are in the way or bend a ring's bond out of place; a group written short in one place is written short everywhere in the structure (three iPr, not two and one drawn); a structure that had a fault is tried with all its groups short (not NO2), and kept so when nothing then meets.
- **Clean Up puts rings and chains right after the layout**: a benzene ring pressed out of shape made regular again, the size of the others (one the crystal showed edge on included); a ring on a single bond stood square, its own axis on the bond (a para-phenylene, the aryl of a phosphine, a carbazole on its N); a methyl, OMe or CF3 on a ring set on the line that halves the ring's angle, a methyl the crystal left on top of its atom put out at the usual length; a chain atom drawn straight through bent to 120° and a ketone's C drawn as a T set at 120°, as a zigzag (ArC(O)CH2 with its aryl away from the core).
- **A sulfonyl whose end is a label (SO2Ph)** is drawn as a cross: the end across from the rest, the two O at right angles.
- **Bicyclo[4.1.1] and [5.1.1] rings** are drawn flat: the seven- or eight-membered ring a regular polygon, the other one-atom bridge inside it.
- **A question in its own box** (Save changes…?) takes the keys while it is open: the arrows and Tab go from button to button, Enter presses the one with the focus, and nothing moves on the sheet behind it.
- **Color on some characters of a text**: select them while typing the text and pick a color; the rest keeps the text's own color.
- **The element symbols of a recognized label are colored inside its brackets too**: the P and O of P(O)(OEt)2, the Si of N(SiMe3)2.
- **A CnH2n in a label is a straight chain**: C2H4TMS is CH2CH2SiMe3, C3H6OH is (CH2)3OH.

## Fixed

- **A label written to the left of its bond** is read from its bond end: (MeO)2OPO is the phosphate OP(O)(OMe)2, NaO is ONa.
- **A bracket holding one group** hangs whole on the atom before it: P(OMe)2 and OP(OMe)2 are a phosphonite and a phosphite, no longer read as P(=O)Me(OMe).
- **ONa, CO2K, SO3Na expanded** keep their Na⁺ or K⁺, set beside the O⁻.
- **Clean Up** no longer bends an alkyne to write a group short, and no longer counts the N⁺ and O⁻ of a nitro (or the S and O of an S=O) as letters running into each other.
- **A label with a part that is no element or known group** (a name typed in capitals, Dipp2N) is no longer turned round letter by letter when it stands to the left of its bond: it is written as typed.
- **Clean Up checks the structure it gives back** against the one it was given (atoms, bonds, charges, and R/S and E/Z where they were drawn): a step that would change it is undone, and the drawing keeps what it is.
- **The Windows app** opens without a console window beside it (1.17.1 and 1.18.0 were built as console programs).

# Reactio Draw 1.18.0

## Changed

- **An eyedropper in the color menus** (object color, highlight, ring fill, shape fill and outline): click a point of the drawing, or of a picture pasted into it (a screenshot of a figure, a logo), and its color goes to the selection. Where the browser has one (Chrome, Edge, the Windows app) it takes a color from anywhere on the screen.
- **Your colors**: a color taken with the eyedropper or chosen with Custom is kept in a row of its own in every color menu, in the next documents too; a color very close to one already there takes its place; right-click takes one away.
- **Font size and line width in pt** on the toolbar, with the unit beside them, as they print (10 pt labels and 0.6 pt lines for ACS). They showed the drawing's own units before.
- **Two more color-blind safe palettes** in the palette menu, next to Color-blind safe (Okabe–Ito): Paul Tol's bright and muted.
- **Clean Up checks its layout** against the rules of a clean drawing (IUPAC 2008: no atoms on one another, no bonds crossing, no bond over an atom or its label, bonds of normal length): a layout that breaks them is replaced by the best of its other layouts, and Clean Up again goes on from there.
- **More drawing hints after the IUPAC recommendations (2008)**, each with its own box in Settings → Warnings: letters under 5 pt or lines under 0.5 pt in print, red and green together, circles in two rings sharing a bond, CH3 next to Me, a hashed bond too short for three hashes, a stereocentre with its four bonds on the axes, two substituents inside a small ring.
- **A variable group's number is a superscript**, R¹, R′², Ar¹, X² (IUPAC GR-9), on the sheet and in CDXML; a count in a formula (NR2, PdX2) stays a subscript.
- **Structures stand as IUPAC orients them** (GR-3), after Clean Up and as they come from a SMILES or a name: a chain is a straight horizontal zigzag with its main group (an acid, an ester's acid part) on the right and its C=O pointing up; a six-membered ring has vertical bonds, a ring of 3, 4, 5, 7 or 8 atoms a horizontal bond at the top or bottom; the larger rings of a fused system are on the left; heteroatoms go right (pyridine's N right and a little down); a structure with a mirror line stands with it upright.
- **Large rings are drawn with 120° angles** (GR-3.3.2): a ring of 10 atoms or more as a zigzag outline instead of a round polygon, an odd one (muscone, a 13-membered lactone) as the outline of fused hexagons with a pentagon or heptagon at one end; its substituents on the atoms that point out. A nine-membered ring stays round, and Clean Up again draws it as a 6 + 5 outline.
- **Atoms drawn as IUPAC recommends** (GR-4): four end atoms (neopentane, CCl4, NMe4+) as a cross at 90°; a sulfone's two S=O at 180°; F–Xe–F and Cl–Hg–Cl straight; a large and a small group on one ring atom with the large one on the bisector; a cis double bond in a long chain (oleic acid) with 150° angles, so the chain runs on straight; the Na+ of a salt beside its O−; ethane, ethylene and acetylene from a SMILES written out, H3C–CH3.
- **More IUPAC hints:** an abbreviation that reads as an element (Cp off a metal, Bz), a charge sign inside a label, a circled charge of two, a nitro group with two double bonds, P⁺–O⁻ or S⁺–O⁻, element colors turned round (O yellow, N red, S blue), more than one font in a drawing, a several-symbol label with more than two bonds, methyls on one atom drawn two ways (a line and Me). A hint's ring goes round the whole label (H3C, CO2Me), not only its atom.
- **Clean Up's layout check** also looks for an atom inside another small ring and for aromatic rings that are not regular.
- **An η bond in front of its ring or behind it:** where the metal's bond to a ring's centre crosses the ring's lines (uranocene, a ferrocene drawn flat), right-click the ring → *η bond: behind the ring* draws it under them, as the other ring of a sandwich; *in front of the ring* puts it back on top. The bond selected, Send to back and Bring to front do the same.
- **Clean Up again** draws a tBu as a cross at 90° (and back): by default one methyl runs on from its bond and the other two stand 60° from it.

## Fixed

- **An η ring or an η3 allyl / η4 diene saved as CDXML or CDX** (drawn single with a circle or an arc) is written with delocalized bonds, so other programs open a benzene, a Cp or an allyl, not a cyclohexane or a propyl; opened again here it is drawn as before (delocalized rings from other programs open as they did).
- **A plain H drawn on a stereocentre** (setAtom explicitH) no longer turns the centre round when the place found for it would: it goes where the molecule stays the same.
- **Clean Up writes a group short when it has no room**: an iPr, tBu, Ph, CO2Me or CO2Et that runs into its neighbours or whose ring is pressed out of shape becomes its abbreviation and the structure is laid out again, kept only when that clears the faults. A structure with room keeps every group drawn out.
- **Clean Up stands a structure on the 30° grid** even when it comes a few degrees off as a whole (a crystal structure seen flat), and keeps it there when it turns it to free overlapping labels (now in 30° steps).
- **A CF2 or CMe2 in a chain**: its two end atoms 30° either side of the line opposite the chain bonds, as on a ring, also next to a CF3 written as a label.
- **A large drawing answers the mouse at once**: on a sheet of thousands of atoms (a whole document of schemes) each move of the pointer took a fifth of a second to find what lay under it; now a few milliseconds.
- **Pasted into a document with other sizes**, a copy keeps the look it had: its labels, texts and bonds take the sizes of the document it came from (a copy of 10 pt labels no longer blows up in a document of 20 pt ones).
- **CDXML never carries Element 0**, which other programs refuse: an atom labelled with its mass number (15N) is written as its element with its isotope, and a generic M, X, A or R drawn without a label as a generic label.
- **A large rounded frame** (round a whole scheme) keeps the corners and shadow of a small one: they grew with the frame.
- **A text narrowed with its side handles** breaks a word longer than its width (a link with no space) onto lines that fit, after a / - . _ where it can, as the editor shows it; it stayed on one line.
- **Clean Up: an H drawn to carry a wedge** (at a bridgehead) turns and moves with its structure: it was left where it was drawn, too long and in the way of the groups next to it.
- **Clean Up of a crystal structure** (or any structure with bonds of many lengths) lays it out at the document's bond length, so its letters are in proportion to its bonds; only a structure made larger or smaller as a whole keeps its size.
- **CIF: charges and bond orders** read better: a nitro group as N⁺(=O)O⁻ (it had two O⁻), a pyridinium with its ring whole and the + on N, a halide on its own as the anion (an iodide had taken an H), the H⁺ between two N (a proton sponge) on the nearer one, a BF4⁻ disordered over a mirror as one BF4⁻ (it came as BF or with F–F bonds, and twice).
- **A ferrocene with a cyclopentadienyl radical saved as CDXML** opens again with every H of its ring.
- **Copying a figure: a wedge in the figure** is no longer read as a bold bond.
- **addScheme's flip** turns a structure about the middle of its box, so it stays where it was placed.
- **Print in the Linux app** opens the drawing as a PDF in the system's PDF viewer, to print from there: it answered that the app could not print yet.
- **A label turned round** (written on the left of its bond) keeps a name in brackets as written: Li(THF)2 reads (THF)2Li, not (FHT)2Li. A group in brackets made of elements and known groups still turns: B(OH)2 → (HO)2B, N(SiMe3)2 → (Me3Si)2N.

# Reactio Draw 1.17.0

## Changed

- **The style box reads Custom** when the selection was changed by hand from its style (a font size, a line width, a font): picking the style again takes it back.
- **η bonds from any atom, to any multiple bond:** the bond tool dragged from an atom or a label to the middle of a multiple bond (double, triple, quadruple, delocalized or aromatic) ends there as an η2 bond. *η bond* in the right-click menu also takes the generic M, a label holding a metal (Fe(CO)3), a metal written as a text with the Text tool (it becomes a label atom; a right-click on the text opens the menu too), or any one atom bonded to none of the other selected atoms.
- **η bonds drawn as you would on paper:** a multiple bond pressed in its middle with the bond tool and let go on a metal makes the η2 bond the other way round; a bond dragged from a metal to the centre of an alkene and the carbon next to it is η3.
- **η3 allyl** is drawn as in print, its two bonds single with an arc inside and a gap before the metal's bond; right-click switches it to two dashed (delocalized) bonds and back. Each carbon keeps its H, so the formula stays as drawn.
- **η4 dienes:** a bond dragged from a metal to the centre of a cis diene is η4, drawn with an arc inside its three bonds at one distance from each; the right-click menu shows it as two η2 bonds instead and back.
- **Bridges and agostic bonds:** a halide or an H already bonded once, bonded to a metal (μ-Cl, μ-H, a halocarbon), and a dashed bond from a metal to a C–H (agostic) count as dative, so no charge or valence mark appears.
- **Any text takes a bond:** a bond started or ended on a one-line text (M, a ligand's name) turns it into a label atom.
- **Dative arrows to a metal:** the Dative tool on a metal's bond draws the arrow to the metal, from the donor or from an η ligand's centre.
- **Ligands bound through a lone pair:** a bond from a metal to the N of pyridine, the O of THF, the S of Me2S or the P of a phosphine counts as dative (drawn as a plain line), so the donor keeps its H and gets no charge or valence mark.
- **A text that is an element** (Rh, Fe, Li+) becomes that element's atom when a bond starts on it, as if placed from the periodic table; Pr, Ac, Ts and other abbreviations stay labels.
- **File → Export as → Figure for LaTeX** saves the .pdf, the .tex and the drawing straight into a folder you pick, no unzipping (in the apps and in Chrome and Edge; other browsers still get one .zip).
- **Settings → Hotkeys** lists every command, the new ones too: η bond, allyl style, quadruple and dative bonds, element up, electron pair, equals sign, subscript and superscript, and the template commands.

## Fixed

- **An η2 bond to the middle of a C=C** is no longer marked as an atom lying on a bond it does not belong to.
- **A Cp ring drawn with single bonds and a circle (the J key's ferrocene) saved as CDXML or CDX** keeps its five H: it opened as C5H9 before.
- **A Ctrl-drag copy of an η complex** (an allyl, a Cp, an alkene on its metal) keeps its own η point: the copied metal's bond ran back to the first complex.
- **Bonds to a two-letter element** (Pd, Fe, Cl) keep their gap when they run off to the side: they touched the second letter.
- **Clean Up of a chelate on M** (the letter M for any metal) lays M out as a metal: its bonds may be longer than the others, so the chelate rings are no longer squeezed.
- **M (any metal)** is a placeholder like R: no longer drawn red with a dashed frame as an unrecognized label.
- **Copy for LaTeX in the Linux app** puts the figure on the clipboard (through GTK, so under X11 and Wayland alike): it always answered that the clipboard could not be written.
- **The font size box** shows the size of the selected structure's atom labels when no text is selected: it showed the drawing's default, so it kept its number after a change, and picking that number again did nothing.
- **A font size given to a structure** changes its letters and their charges, not its bonds: the inner lines of its double bonds moved, and going back to the first size did not bring them back.
- **Tabs that do not fit** (the side panel's and the documents') scroll under a thin bar in the Linux and Mac apps too: in the Linux app at 200 % display scale the bar was as tall as the tabs.

# Reactio Draw 1.16.3

## Added

- **η bonds drawn by hand** (issue #11). The bond tool dragged from a metal into the middle of a ring ends on the ring's centre (η5 Cp, η6 arene), and dragged out of a ring's middle it starts there. For an η2 alkene, an η3 allyl or a part of a ring: select the metal and the ligand atoms, right-click → *η bond: the metal to the centre of the others*, or drag a bond from the metal to the centre of the selected atoms. Formula and mass count the ligand as it is; MOL and CDXML keep the bond.
- **File → Export as → Figure for LaTeX:** the Copy for LaTeX figure as files, for Overleaf, VS Code and any other LaTeX editor: one .zip with the PDF, the .tex that places it with the compound numbers, and the drawing.

## Changed

- **Settings → Warnings:** a label that is not understood has two boxes, one for its dashed frame and one for its red text, so either can be turned off alone.
- **Benzene with a circle:** Ctrl/Cmd+click with the benzene tool places the ring with a circle inside instead of its three double bonds (O over a ring still switches between the two). The button now shows the Kekulé ring it places by a plain click.
- **Copy for LaTeX with something selected:** the drawing that goes with the figure to Lattice is that part only, like the figure itself, so editing it there changes only that figure.
- **Clean Up keeps what is drawn in perspective:** a cyclohexane chair, a boat or twist-boat, and Newman, sawhorse, Fischer and Haworth projections stay as drawn, and a note says so; end groups drawn on one another (two OH over each other) are turned apart about their ring atoms. Clean Up 2D still lays them flat.

## Fixed

- **The dashed frame of a one-letter label** that is not understood (M, X) is centred on the letter.
- **A Cp ring with a bond out of its centre** (η5 on a metal) no longer writes its − in the circle, under the bond; the charge still counts.

# Reactio Draw 1.16.2

## Fixed

- **Settings → Warnings → label not understood:** unticked, such a label is no longer drawn in red either, not only without its dashed frame.

# Reactio Draw 1.16.1

## Added

- **Right-click on a structure → Insert:** Properties ▸ molecular formula, exact mass, name or CAS number, written under the structure (formula and mass follow it when it changes; the CAS number from the dictionary of names, PubChem only from its own button); and the predicted spectrum, large, under it. Right-clicked among selected structures, each of them gets it.
- **Typing a label on an atom:** with the pointer on an atom, the first key does what it does (B: boron) and the keys typed right after it open the label editor with what was typed (BPh2), what the keys drew taken back. A key pressed again (jj) or slowly stays a key.
- **The width of a block or retro arrow,** in points, in its editor: the two lines further apart or closer, the head growing with them.
- **The NMR spectrum:** drag across it to zoom to that stretch (marked see-through), the wheel to make the peaks taller or lower, Ctrl+wheel to zoom the ppm scale, Shift+drag or Shift+wheel to move along it, double-click for all of it.
- **A signal pointed at** in its table, its label or its atom shows its own peak in orange, in a see-through box (the peak see-through too when the spectrum is black).

## Fixed

- **A text made longer over a reaction arrow** moved the products of the reactions above and below too: now only its own row moves along. Made shorter again, the arrow comes back to the length it had, not shorter.
- **Resizing with the selection box's handles:** the side or corner across from the handle stays put (it crept a few pixels, the box being drawn round the drawing).
- **H2O, HBr, H2S, H3O+ typed on their own** keep the H in front (they became OH2, or a label), in the editor and in CDXML too, where they are written H first, as such a formula is written.
- **CDXML: a carbene's two dots** are written as a lone pair (a singlet), and a carbon shown as C or CH is written with its letters, so other programs read them as drawn.
- **CDXML and CDX: no empty fragments.** A label written as an ion pair (OLi, OMgX, OAlX2) left an empty piece beside its node, which other programs reported as objects they did not understand.
- **A selected block arrow made wider** is boxed and highlighted whole.

# Reactio Draw 1.16

## Added

- **Turn label round** button, the last of the text toolbar: the selected group labels read the other way (OtBu ↔ tBuO, NDipp2 ↔ Dipp2N), the atom that bonds kept at its bond; a second click turns them back.
- **Right-click on a group label:** Turn round, and the bond at the label's left end, its right end or its middle (Fe(CO)4 under a carbon); a second click on the chosen place lets the drawing choose again. Kept in CDXML.

## Changed

- **Labels turned round from a bond on their right, part by part:** generic groups too (BR2 → R2B, BAlk2 → Alk2B, B(HetAr)2 → (HetAr)2B, CO2R → RO2C, CO2R' → R'O2C), a group in brackets with its count (B(OH)2 → (HO)2B), and labels whose parts are not known groups (NDipp2 → Dipp2N). A label with a space or a sign stays as written. Alk, Het and HetAr are generic groups, as R and Ar are.
- **The 3D shape of a small saturated ring with a substituent** (methylcyclohexane, a substituted THF or piperidine, a cyclobutane in either pucker) is the lowest of several conformers, the substituent equatorial; with boron or a metal, which the force field has no parameters for, the message says the shape is approximate.
- **A quick double click on an atom writes on it with every drawing tool** (chain, rings, elements, charges…), not only the bond tool: what the two clicks drew is taken back first. Two slow clicks stay two clicks; the select tools still pick the whole structure, the text tool still writes on a single click.
- **The drawing style button** has a sliders icon instead of the sun.
- **Copying a big sheet is quicker:** a scheme of many steps (140 arrows) goes on the clipboard in about 2.5 s instead of 10.

## Fixed

- **Saving and copying a text with a mark running over a line break** (an italic "etc" with the new line inside it): "Could not save: Maximum call stack size exceeded", and the copy left the drawing behind.
- **CDX and CDXML files keep their look:**
  - A lone pair stands where it was drawn, under or over its atom, not beside it and tilted; lone pairs are written back the same way.
  - A carbon written out (the C of a carbene, C≡ of an isonitrile, CH) shows its symbol.
  - An element-list label ([Si]) is kept as its label, not left as a bare carbon; one written with its charge ([H] with a minus) is that element, a hydride, not a carbanion.
  - H2O, HBr and H3O+ keep the H in front, and OH keeps its H after the O, as written in the file; the charge of H3O+ stands right after the O.
  - A label keeps its raised and lowered letters (¹Ad).
  - A mark running over a line break (an italic "etc" at the end of a line) is set on its line instead of showing its markup.
  - In a caption in formula style, a charge ending a formula is raised (E⁺, H⁺, H3O⁺).
  - A metal with its ligands written as one label (Fe(CO)4) stays that label.
  - A 1.5 bond with both its lines dashed (a carbene ring) is drawn so and written back so.
- **A primed group's count is a subscript:** R'3Si, SiR'3.

# Reactio Draw 1.15.11

## Fixed

- **Onium labels:** PPh3, NMe3, SMe2 (and the like) on a carbon are read as Ph₃P⁺–, Me₃N⁺–, Me₂S⁺–, with their + shown, instead of an unknown label in red; PPh3 on a metal stays the neutral ligand.
- **Abbreviations of yours that bond out by an atom with its full valence** (the N of a pyridine, [n]1ccccc1, as N-pyridinium) are saved charged, [n+]1ccccc1 (those saved before are set right when the program opens): drawn out, the N keeps its +, with no radical and its ring turned away from the structure; the N-pyridinium drawn is contracted to the label.
- **A charged group written as a label** (an onium) goes out in SMILES and files bonded to its structure, as one molecule, not as an ion pair.

# Reactio Draw 1.15.10

## Fixed

- **The reagent table of a selected reaction** (Covers: the selected reaction) holds what is selected, compounds and reagents standing far from the arrow too; pressed again, the button makes the table anew from the selection. A reaction selected whole, on a sheet with its table already there, got only "the reagent table is on the sheet already" and its far reactant and reagent were left out.

# Reactio Draw 1.15.9

## New

- **Tables: a structure dragged into a cell.** A structure dragged over a table shows the cell under the pointer and goes into it when let go; one already there changes places with it; dragged off the table it leaves its cell.
- **Tables: cells, rows and columns copied.** Ctrl+C, Ctrl+X and Ctrl+V copy the picked cells with their texts, looks and structures; Shift+Space picks the whole row, Ctrl+Space the whole column, and a copied row or column goes in as a new one. The texts go on the clipboard tab-separated, and text copied from Excel or Word goes into the cells. The whole table, with the structures in its cells, is copied with Esc then Ctrl+C, Ctrl+A or Copy the table in its menu.
- **Table footnotes written in place** under the table (double-click there); they go with the table.
- **A text turns with the rotate handle and Rotate**, its letters with it, about its middle; turned with a scheme, a label goes round with its structure.
- **Raised and lowered letters in your own abbreviations** (^{1}Ad, CF_{3}), kept when a group is contracted.
- **The reagent table of a reaction keeps its compounds:** one taken out of the scheme does not take the others with it, as long as they stand where they stood.

## Changed

- **The reagent table button** puts the table of the selected reaction on the sheet; with nothing selected it asks for a reaction (with Covers: the whole sheet, it makes the tables of every step). It no longer takes a table away: select the table and press Delete.
- **A table is not turned or mirrored** with the rest of a selection, and a cell's fill lies under its structure.
- **3D to 2D:** a structure drawn without wedges comes back from 3D without them (and without H drawn on its centres); one drawn with them keeps its configuration.

## Fixed

- **Configurations turned over between 2D and 3D:** cholesterol made 3D a second time turned its 3-OH over, and after a 3D rotation three ring-junction centres; morphine's 3D shape came with four of its five centres turned over. The 3D shape is now checked against the drawing, and Clean Up sets every centre back as drawn.
- **The H on a cage's bridgeheads** (adamantane) point straight out of the cage after Clean Up.
- **An expanded adamantyl group** is drawn without crossings, and Clean Up no longer contracts it again.
- **A table copied with Ctrl+drag** pointed to the structures of the original; a table copied while drawn in part lost its structures.
- **Footnotes and Letter size of a table** did nothing in the web version and some embedded windows: they are asked in the page now.

# Reactio Draw 1.15.8

## New

- **Marks of a reaction's conditions** (the last row of the shape menu): a catalyst's small cycle, three arrows round its name (PC, NHC, [Ir]), either way round, put on the reaction arrow with a click (a second one touching the first; double-click it to write the name); a lamp, turned with the round handle; and an LED of any colour (the Fill menu). Texts over and under the arrow stay clear of them, and they go with the arrow when it is moved or lined up by Clean Up Reaction. The API's addShape draws them (catalyst, lamp, led).

## Fixed

- **Cyrillic and other letters came out as "?"** in a PDF (File → Export as → Vector image (.pdf), printing in the Mac app), a CDX and a CDXML. A PDF now carries fonts for them (cut from the Liberation fonts, SIL Open Font License), and its text can be searched and copied; a CDXML keeps the letters themselves, and a CDX adds the text in UTF-8 (property 0x0709), which current readers of the format take. An EPS still has "?" for them.
- **A carbon written out as C in a chain (an allene's middle) is taken back to a corner:** the eraser takes the letter off first (the allene's dot comes back) and the atom on a second click; a label typed away makes it a plain carbon again.

# Reactio Draw 1.15.7

## New

- **Reactio Draw inside a one-file HTML application**, with no server and no network (an electronic notebook, a form kept as one file): `tools/one_file.py` puts the editor's page into the application's file, shown in an `<iframe name="reactio:embed">`; the frame's name gives the parameters an address would (`reactio:embed&readonly`). The application talks to it by postMessage, as when embedded from a site. EMBEDDING.md says how.

# Reactio Draw 1.15.6

## New

- **Stereo beyond the usual stereocentres is kept:** a centre whose like branches only turn into one another (the C–H in the middle of a phenalene, a spiro centre between two like rings), a spiran with its centres wedged together, the N atoms of Tröger's base, and the E/Z of a butatriene (/ and \ at its ends). A SMILES with them is drawn with its wedges, and the drawing's SMILES writes them back with @/@@.

## Changed

- **Info tab: every command of the API**, by group; Local API.txt and EMBEDDING.md list them all.

## Fixed

- **Wedges marked "not at a stereocentre" that do say something:** at an allene's end, on a ring's cis/trans (1,4-dimethylcyclohexane), at such a centre or spiran as above, or on a group next to a hindered biaryl axis (three or four groups beside it). A wedge counts when turning it over gives another molecule.
- **Clean Up of a cube (cubane)** could break a front edge at one crossing and a back edge at the other, a cube that cannot be. A symmetric cage now takes one 3D view for all its crossings, with the hidden corner the lowest, as cages are drawn.
- **The carbon of N=C=S, O=C=N, O=C=O, a carbodiimide or a ketene** is drawn as C, not as the dot of an allene (C=C=C keeps its dot). Files with such groups now show the C.

# Reactio Draw 1.15.5

## Fixed

- **A ChemDraw file with a stoichiometry grid opened with its reactant grid empty** when the reagents stood well apart from the arrow (as ChemDraw often lays them out): only the product was taken into the reaction. The compounds a grid names now belong to its reaction however far from the arrow they stand, with their equivalents, amounts, molarities and volumes.

# Reactio Draw 1.15.4

## New

- **A text is edited as it stands on the sheet:** double-clicked, it opens at its own size, font and weight, in its own place, as wide as on the sheet. The editor's right edge sets the width by hand (the lines wrap to it, and the text keeps that width on the sheet); its bottom edge sets the height, and the width follows.
- **Properties: Chirality.** A selected structure is told meso (stereocentres, but the same as its mirror image, as cis-1,3-dimethylcyclohexane or meso-tartaric acid), chiral, achiral, or with its configuration not drawn; the Local API's analyze gives it too.

## Changed

- **Reaction table: a compound whose structure is changed** (a group added, an isomer drawn) loses the density it had, and with it a volume worked out from that density; its moles stay, so MW and mass follow the new structure. A molar solution keeps its volume. A known liquid drawn instead fills its own density in.

## Fixed

- **Windows: a full-screen window brought back by a mouse button of Logi Options+** (or another program that restores windows its own way) came back at its normal size; now it comes back full screen. Started again with nothing to open, Reactio Draw brings its window back full screen too, when it was.

# Reactio Draw 1.15.3

## New

- **Local API: `action` runs a command of the editor** as its button or hotkey does: a tool or an atom chosen, Clean Up, Undo, Copy, zoom, Name it, the selection turned by an angle; `actions` lists the ids. For a mouse button, a dial or a keypad (Local API.txt).
- **ONLYOFFICE plugin: right-click a drawing → Marks in this drawing…**: its compound marks ([[aldehyde]], [[amine.OMe]]…); a click copies one, to paste into the text where its number goes. [ReactioDraw-ONLYOFFICE.plugin](https://github.com/Paivel/reactio-draw/raw/main/onlyoffice-plugin/ReactioDraw-ONLYOFFICE.plugin)

## Fixed

- **XYZ with several geometries from CREST** (crest_conformers.xyz, crest_rotamers.xyz): their energies are read again, so the energy curve and Lowest energy are back in the window that picks the geometry.
- **Shift + mouse wheel moves the zoomed sheet sideways on a Mac** too (macOS turns the wheel sideways itself, which was lost).
- **Windows: Word could paste the drawing copied before** (copy A, paste, copy B, paste: A again). Each copy now gives Windows a new object; the log (%LOCALAPPDATA%\ReactioDraw\ReactioDraw.log) says what the clipboard holds after a copy.
- **Windows: started again with nothing to open** (a shortcut, a mouse button, the taskbar), Reactio Draw opened a second window, not full screen; now the open window comes to the front as it was.

# Reactio Draw 1.15.2

## Changed

- **ONLYOFFICE plugin: one plugin, on the Insert tab.** Insert → Reactio Draw draws (its arrow: Number compounds), Insert → Paste Reactio pastes a drawing copied in Reactio Draw as an editable object, without opening the editor; the right-click menu has Paste Reactio drawing, and Edit Reactio drawing on a drawing; Alt+Shift+V (Control+Shift+V on a Mac) pastes too. The plugin now runs in the background (Plugins → Background plugins), so its buttons, menu and keys are there from the start; it needs ONLYOFFICE 8.1 or later. Drawings made with 1.15.1 open as before. [ReactioDraw-ONLYOFFICE.plugin](https://github.com/Paivel/reactio-draw/raw/main/onlyoffice-plugin/ReactioDraw-ONLYOFFICE.plugin)
- **The H of a group label in its atom's colour**, as on an atom drawn with its H: NHPh and NHBoc with a blue NH, CO2H and SO3H with a red OH, CONH2 with a blue NH2; a carbon's H (CH2OH) stays black. Turned round (PhHN, HO2C) the same.

## Fixed

- **Clean Up pressed again** (Layout 2 of …, the next layouts) could offer layouts with bent rings in a crowded structure (the phenyls of a peri-substituted naphthalene); only layouts with rings as true as the best one's are offered now.

# Reactio Draw 1.15.1

## New

- **Reactio Draw in ONLYOFFICE** (issue #9): a plugin ([ReactioDraw-ONLYOFFICE.plugin](https://github.com/Paivel/reactio-draw/raw/main/onlyoffice-plugin/ReactioDraw-ONLYOFFICE.plugin): download it, then in ONLYOFFICE Plugins → Plugin Manager → install from the file) for the Document, Spreadsheet and Presentation editors, desktop and server. Plugins → Reactio Draw draws in a window that keeps its size and follows ONLYOFFICE's theme; OK puts the drawing in as an object that keeps the Reactio Draw document, and a double-click edits it. Reactio Draw ⌄ → Number compounds numbers the [[key]] marks of the text and the drawings as the Word tab does, chapters too, with Show marks, Remove marks and Final copy. It carries Reactio Draw with it and works offline. The guide's chapter 9 tells more; [Reactio Draw - marks test (ONLYOFFICE).docx](https://github.com/Paivel/reactio-draw/raw/main/examples/Reactio%20Draw%20-%20marks%20test%20(ONLYOFFICE).docx) is the marks test for it.
- **Local API: compound numbers of one drawing.** `compoundMarks` answers the drawing's `[[key]]` marks in the order a numbering takes them; `showCompoundNumbers` shows numbers in their place (the texts keep their marks and stay centred) or the marks again, or keeps the numbers as plain text with the marks gone (`strip`). An editor that numbers a whole document uses them for each of its drawings.
- **Gray theme** (Settings → Theme): dark, in neutral greys as office suites draw their dark themes, instead of blue-black; the sheet stays white.
- **Embedded, in the page's theme**: `?embed&theme=dark` (or light, gray, system) gives the editor the look of the page that embeds it, and the Local API's `uiTheme` changes it while it runs; the sheet and the pictures made from it stay as they are. A theme chosen in Settings → Theme of the embedded editor wins and is remembered apart from the app's own ("As the page around it" follows the page again).
- **Number compounds (Word) reads settings kept as content controls** (tag `rdset:#format 2-{n}`, as the ONLYOFFICE plugin keeps a `[[#format …]]` line out of sight): the document's style or a chapter, as the line was; Show marks writes the line out again, Remove marks takes it away.

## Changed

- **Copy for LaTeX numbers the figures' compounds first**, as the Word tab does: each figure gives chemnum its compounds in the drawing's order (reading order, or the order set by hand), so a compound the text names before its figure gets the figure's number, and compounds only in the text come after them. Its marks are also set in that order. (LaTeX from 2020 on; otherwise by first mention, as before.)
- **An isotope typed on an atom** (15N, ¹³C, 18O−, 15NH2) is that element with its mass number, small and raised beside the symbol (¹⁵N), and the symbol stays on its atom; before, "15N" became a text label that started at the atom and pushed the N aside.

## Fixed

- **NMR, the bigger spectrum**: pointing at an atom lit its peak only in the panel's spectrum; it lights it in the bigger one over the page too, and keeps it lit while you zoom or pan.

# Reactio Draw 1.15

## New

- **Haworth projection** (the last button of the Structure group): the ring of the selected sugar (five or six atoms, one of them O) laid flat and seen from a little above, wide and drawn larger than the bonds around it, its front edge bold and the bonds to it widening; the O at the back on the right (a furanose's at the back) and C1 on the right; the groups of each ring atom straight up and down, long enough to be seen past their labels, OH on the left written HO. As journals draw it, without H, CH2OH with its OH at an angle; right-click → Show H writes every ring carbon's H and CH2OH as text, as books draw it (Hide H: back). The configuration is kept: β-D-glucose comes out with OH up at C1, down at C2, up at C3, down at C4 and CH2OH up. A ring of carbons only (inositol, menthol) is turned so its groups stand at the sides and the back. Larger groups (OMe, NHAc, a second sugar) turn away from the ring. Pressed again, or Clean Up 2D, it brings back the drawing it was made from; right-click it for Newman, sawhorse or Fischer, or Back to the drawing. With nothing selected, a click on the sheet puts a blank one there: β-D-glucopyranose, its groups to type over. A disaccharide gets one ring in Haworth projection, the other one drawn as before.

## Changed

- **Licence: Mozilla Public License 2.0** (MPL-2.0) instead of the GNU Affero General Public License v3.0 or later. Reactio Draw can now be used as part of another program, open or closed; changes to its own files are published under the MPL-2.0 by whoever distributes them. The contributor whose code is in it agreed (issue #1). Versions up to 1.14.1 stay under the AGPL.
- **Keys of their own** (Settings → Hotkeys, each can be changed): Clean Up 2D Ctrl+Shift+F; rotate 90° right Ctrl+Shift+. , left Ctrl+Shift+, , 180° Ctrl+Shift+; ; Copy for LaTeX Ctrl+Shift+E; bold, italic, underline of the selected text Ctrl+B, Ctrl+I, Ctrl+U (Cmd on a Mac). The Hotkeys list no longer shows a second, keyless line for a File menu item that is a command of its own (Save, Open, Copy as a picture…).
- **Copy for LaTeX: the figure says what it needs.** The first lines of a figure's `.tex`, after its source line, are comments that list the packages and, with compound numbers, the `\rcmpd` preamble lines it needs (`% editable-figure packages:` / `% editable-figure preamble:`). Lattice and the VS Code extension add what is missing when a figure changes on disk, as when marks are added to a drawing pasted without them and saved; older ones ignore the comments.
- **Highlight colors** has a clearer icon: bonds under a yellow marker.

## Fixed

- **Copy for LaTeX: the compound numbers of a wide figure.** A figure wider than the line was shrunk, but its numbers kept their size and could overlap the structures. Now they shrink with it by default, the whole picture scaled as one; or, chosen by right-clicking the Copy for LaTeX button (or with the two commands Copy for LaTeX, numbers shrink with a wide figure / numbers at the text size, which can have keys of their own), they keep the document's text size, centred where they were. The choice is kept in the drawing, so saving rewrites the figure the same way. A figure that fits the line is as before.
- **Copy for LaTeX in XeLaTeX and LuaLaTeX**: the compound numbers in a figure were set in Latin Modern (Helvetica has no Unicode-font version by that name) and lost their bold in XeLaTeX; they are set in the document's sans, roman or typewriter font, bold kept.
- **An empty .reactio or CDXML file** (a .reactio of 0 bytes, or a CDXML with nothing on its page, as Lattice or the VS Code extension make for a new figure, or another drawing program saves an empty page) could not be opened ("That file could not be read", "Nothing to draw in…"). It opens as an empty drawing in a tab of its own, linked to the file; saving writes the drawing into it. A CDXML that is damaged or truncated is still reported as not read.
- **R/S labels** could be read from the wrong atom when a structure had H atoms drawn with a wedge or hash on them among its first atoms; they are read in the order OpenChemLib numbers the atoms.

# Reactio Draw 1.14.1

## Changed

- **Copy for LaTeX: the numbers in the drawing's font.** The texts with `[[key]]` marks that a figure sets over its PDF were in the document's font (Computer Modern by default) while the atoms and other texts are in the drawing's (Arial in the ACS style); they now take the drawing's font as a LaTeX family: Helvetica for Arial and other sans-serif fonts, Times or Courier, with pdfLaTeX, XeLaTeX and LuaLaTeX and nothing to add to the preamble. A document that wants another font for all figure labels defines `\reactiofigurefont` in its preamble (docs/latex.md).

## Fixed

- **`\rcmpd` wrote a warning for every mark** ("Invalid end-point for range") with current LaTeX (TeX Live 2023 and later); the numbers were right. The block for the preamble is corrected; a document that already has the old one can change one line by hand: `[A-Za-z0-9_-]` becomes `[A-Za-z0-9_\-]` (docs/latex-marks.md).

# Reactio Draw 1.14

## New

- **Energy diagrams of a reaction** (Charts → Energy diagram, the last of the charts; click the sheet where it goes): a table of states and their energies, one row a state (R, TS1, INT1…), one column of energies a path. Type it in its window, paste it from Excel (into the first header cell: the whole table), or open an Excel (.xlsx), CSV or tab-separated file; Copy table gives it back for Excel. A column set to (in brackets) is written with the path before it (ΔH beside ΔG); a column set to (names) gives that path names of its own (TS1′, INT1′), and a new diagram has them for each path; an empty cell: the path does not go through that state. ↑↓ beside a row move a state with all its paths; Alt+↑/↓ in a path's cell moves only that path's value, so the paths can go through different states. ←→ in a column's header swap it with its neighbour; + State and + Column add one. Drawn to scale: levels joined by lines, dashed lines or a smooth curve; the energy over each level and the bracketed value under it (both over a maximum, and over a level with another one close under it); the names, the axis and its title, the key. A value ending in ~ is reached through a break of the scale. The diagram is made of ordinary lines and texts: move, recolour or delete any of them, and put structures beside the levels. A level dragged moves only sideways, as it stands at its energy, and takes its joins and numbers along; the whole diagram selected moves freely. Changing the table draws it again, what was moved keeping its shift and what was deleted staying away; Reset positions puts them back.
- **Copy for LaTeX** (File → Copy to clipboard → Figure for LaTeX, the button after Pages; Edit → Copy for LaTeX in the Mac app): the drawing as a LaTeX figure whose compound numbers match the text. Next to a saved `scheme.reactio` it writes `scheme.pdf` (the drawing without its `[[key]]` compound marks) and `scheme.tex` (a `tikzpicture` that places the PDF and sets each mark over it as `\rcmpd{key}`, numbered by chemnum in the order the compounds are first mentioned), and puts on the clipboard a `figure` that includes it. With something selected, the figure is that part only (and only its marks); saving the drawing later makes it the whole drawing again. Pasted into Lattice, the figure brings its files and the preamble lines it needs; in another LaTeX editor, copy the .pdf and .tex beside the saved drawing into the project's `figures/` folder and add the `\rcmpd` block from docs/latex-marks.md to the preamble. File names are made plain for LaTeX (Схема 1 → Skhema_1). A drawing larger than the page is scaled down to the line width (and at most 80% of the text height), its numbers staying on their places in the size of the text. Saving the drawing updates its figure. A PDF or .tex of another drawing with the same name is never overwritten. Works with pdfLaTeX, LuaLaTeX and XeLaTeX and on Overleaf; see docs/latex.md and docs/latex-marks.md. Ordinary Copy (Ctrl+C) for Word and PowerPoint is not changed.
- **CAS number** in Properties, under InChI: from the dictionary of names, by InChIKey. For a selected compound not in it (one molecule, or a salt), **Search PubChem** asks PubChem; only its InChIKey is sent, and only when the button is pressed; numbers with a wrong check digit are left out.
- **Print preview**: the Print window shows each page to scale, with its part of the drawing and the margins.
- **CML** (Chemical Markup Language): Save as and Export as .cml (molecules, a reaction with its reactants and products, charges, wedges), and Open reads it.
- **XYZ files with several geometries**: the window that picks one shows it in 3D, in the sheet's ball and stick style; rotate it with the mouse (wheel: zoom, double-click: back), and it goes on the sheet rotated as shown.

## Changed

- **A paste comes selected.** A pasted structure, reaction or scheme is selected, ready to be moved, and the sheet no longer jumps or changes its scale to fit the whole drawing; what lands out of sight is brought into view. A reaction SMILES pasted as text (A>>B) is drawn as the reaction.
- **A centred double bond meets the bonds beside it** (a ketone's C=O, C=CH2), with no gap under its lines.
- **The developer tools are off in the apps** (F12 and Inspect in Windows, Inspect Element on the Mac and in Linux): they are for finding faults, and come back when the app is started with `--devtools` or with `REACTIO_DEVTOOLS=1`.
- **SMILES and InChI in Properties are made when asked for**: Show for the selection (or for the whole sheet), or Copy; they are no longer worked out after every change. A shown value stays until the drawing or the selection changes. A structure too large to do here (InChI: more than 1023 atoms; SMILES with stereo: more than 1000; any SMILES: more than 20 000) gets a message instead of holding the page. The CAS number follows the InChI.
- **Drug-likeness numbers** (cLogP, TPSA, H-bond donors and acceptors, rotatable bonds, rule of five, pKa) **only for a selected structure**, of up to 1000 atoms: on a large drawing they held the page after every change.
- **Zoom out down to 1%** (it stopped at about a quarter), to make room for something large before pasting it; the background squares are hidden while too small to see.
- **Resizing with the handles asks about the text**: whether labels and texts take the new size or keep theirs; for an energy diagram, two check boxes, Text size and Line width. "Always do this" remembers it; Settings → Drawing has both choices.
- **NMR prediction**: N-methylpyrrole and other rare alkyl environments, and the far ring carbons of parent compounds (phenol, aniline, benzaldehyde and pyridine para carbons), are predicted from their nearest analogues instead of falling back to benzene's values. Checked on 41 compounds against published spectra: mean error 13C 1.5 → 0.74 ppm, 1H 0.19 → 0.11 ppm.
- **Save replaces the file in one step** in the apps, reactio-mcp and the command line: a write that fails (a full disk) leaves the old file whole.

## Fixed

- **Ctrl+Z after a change sometimes seemed to do nothing the first time**: the reaction table filling in a row for a structure just drawn made a step of its own when it came a moment after the change. It is now part of the change.
- **Closing or quitting with Save left the LaTeX figure out of date**: the drawing was closed before its .pdf and .tex were written (on quitting with several drawings, the figure could even be written from the next one). The save now waits for the figure.
- **Clean Up of a sandwich complex drawn by hand** (ferrocene from two η bonds): it now lays it out, Fe between the two rings above and below; one drawn in perspective (J key) is kept at the first press and laid out at the second, which used to stop with an error.
- **An energy diagram resized whole came apart**: its levels, joins, numbers and axis now stay together and it is drawn again at the new size.
- **A document that could not be read took over the current one** (renamed, linked to the bad file and marked saved, so Save would overwrite that file); it now leaves the current document as it was, and a failed open leaves no empty tab.
- **A save that failed** in the browser's Save dialog, or in the Linux and Mac apps, no longer says Saved or marks the document saved; the reason is shown.
- **With the browser's storage full or blocked**, adding a template, saving a label or palette and importing settings say they are kept only until the window closes, instead of claiming success; Ctrl+Shift+T still brings back a closed document.
- **Copy that the browser refused** says so instead of "copied"; a CDXML file that cannot be read says so instead of "Opened".
- **Clear messages instead of silence or a wait**: a file too large or unreadable opened with the app, a Python or Java helper that crashes (not "not installed"), a missing clipboard tool on Linux, folders and the local API whose files cannot be written, a reply between the page and the app that cannot be read, OpenChemLib or the shape workers failing to start.
- **The 3D conformer search keeps to its time limit** (a large ring or a peptide ran for a minute and more).
- **InChI of structures of about 900 atoms and more** no longer crashes the page.
- **File formats**: Molfile, SDF and RXN keep isotopes, unusual H counts, the file's valence, η-rings and a double bond of unknown geometry (crossed); SDF opens every record, V2000 and V3000 mixed; CDX and CDXML keep crossed double bonds, enhanced stereo, ring fills and highlights, pen and head-less curved arrows, *, Cp*, R/X labels, PF6 and other lone labels, variable attachments, a charged Cp carbon's H and a configuration known only from 3D; CIF puts molecules on symmetry elements together.
- **Drawing**: (E)-cyclooctene and larger E ring double bonds drawn E; Clean Up of morphine, codeine and camphor keeps their stereo; a ring clicked on an aromatic atom hangs from it; ring fills survive copy and paste; a reaction arrow grows again with its text; Escape closes the popups; the selection's handles keep their size when zoomed.
- **Security**: Save never writes through a link left beside the file; a LaTeX figure takes no commands from the file name; the app windows show only the app's own page; AI assistants write plain data files only as new files.
- **Copy for LaTeX**: Unicode charge signs (Fe³⁺) compile with pdfLaTeX.

# Reactio Draw 1.13

## New

- **Newman, sawhorse and Fischer projections** (the last three buttons of the Structure group). Newman: the structure (or the one pointed at) seen along a bond, the one pointed at, the two selected atoms' or its central one; the front carbon's bonds meet in the middle, the back carbon is a circle its bonds start from, the front bonds running well past it; every other bond seen end-on becomes a circle too (a chair seen along two ring bonds: two circles; trans-decalin along its ring junction: three). A C=O or C=C end works too, the carbon of the double bond in front. Sawhorse: the same along the bond seen from the side, the back carbon up and to the left. Fischer: the open chain through the stereocentres upright, C1 (the most oxidised end, CHO, CO2H) at the top, at each centre the H and the other group left and right (D-glucose: OH right, left, right, right). The groups are written as text, as the drawing had them (Me and Et stay Me and Et; else CH3, CH2CH3, CO2H, CHO, CH2OH, OMe…), a Fischer chain from the carbon before the first centre to the one after the last (3-bromo-2-chloropentane: Me at the top, Et at the bottom). Each comes from the drawing's 3D shape or its wedges and keeps the configuration (checked on every one); right-click a projection to turn its back or its front carbon by 30° or 60° (staggered, eclipsed), the other one and the bond between them staying as they are (the menu stays open for the next turn), to turn it into another projection, or to bring the drawing back; the button again (or Clean Up 2D) brings the drawing back as it was, or, changed since, a flat drawing with the same configuration. All bonds are as long as the style's (the back ones too, from the circle on), set on the 30° grid; labels are kept off each other and off the bonds by writing them the other way round (HO beside OH, HO2C); an eclipsed Newman projection has its back groups turned 10° to 25° aside and standing just outside the circle, a sawhorse a slightly longer C–C bond.
- **Blank projections to draw on.** With nothing selected, the Newman, sawhorse or Fischer button gives an empty projection at each click on the sheet, until another tool is taken (or Esc): its bonds as plain sticks, ready for groups to be drawn or typed on their ends, staggered or eclipsed as chosen under the button (one Ctrl+Z takes one away). A blank Newman projection put next to one already drawn closes a ring with it, shown before the click, what is drawn staying where it is: two circles make cyclohexane in its chair, and each one more at a circle another ring fused there (at the end of the row, or a third one on a circle with two): trans (trans-decalin, perhydroanthracene and on) or cis, as pointed at. A bare stick is a methyl, as a line's end is: right-click turns it into another projection or into a drawing with wedges, the configuration kept (a Fischer projection writes the sticks CH3), and a Newman or sawhorse made from it has the sticks again. A Fischer projection's menu adds H–C–OH to the chain below the carbon right-clicked (glyceraldehyde → erythrose → ribose).
- **Cyclohexane boat and twist-boat**, last of the ring templates (after the chairs). A bond drawn from their carbons goes where they have it: on the boat from the raised ends the flagpole straight up, then the bowsprit out; from the front pair straight down, then out and up; from the back pair straight up, then a short one inside; on the twist-boat where its 3D shape has its H, the one nearer upright first; on a turned or mirrored one too. Placed from the template they carry their 3D shape, so 3D shape and 3D rotate keep a boat a boat and a twist-boat a twist-boat (with what was drawn on them from there) instead of making chairs of them.
- **All H of a 3D shape**: right-click a structure in 3D, Show all H: every H written as an atom where its 3D shape has it (on N, O and S too), in lines and in the 3D styles; Hide the H shown takes them away again.
- **Atom numbers moved and styled by hand**, as the R/S labels: drag a number where you want it; right-click it for its colour, size (A− A+), bold, back to its place, or the same look for all the numbers. Numbering again after a change keeps their look. The R/S and E/Z labels get a size too (A− A+ in their menu).

## Changed

- **Atom numbers stand clear of the bonds**: a number is turned round its atom and moved out until it covers no bond (the second line of a double bond too), label, R/S label or other number.

## Fixed

- **Numbering of esters.** Numbering gave no numbers for an ester (methyl benzoate, ethyl propanoate), whose name has two parts, whether its CO2Me was a label or drawn out; now its acid is numbered as the name counts it (the ring of a benzoate 1 to 6 from the first carbon, a propanoate from the C=O), the alkyl on the O left without numbers. A message that the last structure could not be numbered no longer stays after the next one is.

# Reactio Draw 1.12.1

## Changed

- **Reactio objects in Word and PowerPoint on Windows come at once.** Pasting a drawing, opening a document with drawings in it and editing one no longer starts the whole app behind the scenes for every step Word asks for: Reactio Draw answers Word straight away (before, it could take seconds per drawing, and on some computers half a minute per try, ending with a plain picture). The object also keeps its picture inside the document, so Word shows it without asking Reactio Draw.

# Reactio Draw 1.12

## New

- **Jablonski diagrams.** In the Charts menu (click the Charts tool again): energy levels (singlets in one column, triplets in the other, sublevels above each) and the transitions between them, absorption, fluorescence, phosphorescence, internal conversion and intersystem crossing, each drawn as photochemistry draws it. Double-click it to edit: change a level's energy and its arrows follow; names with sub- and superscripts (S_{1}, T^{3}); the window moves by its title.
- **A bond to the middle of a ring.** Drag a bond from a metal to the middle of a drawn ring (a Cp, a benzene) and it ends on the ring's centre, an η bond, as the J key makes one: two such bonds from Fe to two Cp rings give ferrocene, C10H10Fe.
- **Greek letters by name in texts.** Type \delta, \nu, \Delta, \pm… in a text and it becomes δ, ν, Δ, ± at the next space or sign (the LaTeX names; the space after the name is taken, so \nu h gives νh).
- **Peptides from a sequence.** Add a structure → Peptide sequence: one-letter (YGGFL; lower case for D: cyclo(RGDfK)) or three-letter codes (Ac-Ala-D-Phe-Gly-NH2; also Aib, Sar, Nle, Orn, Abu, Nva, Phg, Cha, Hyp), caps (Ac, Boc, Fmoc, Cbz, Bz) and C-terminal ends (OH, NH2, NHMe, OMe, OEt, OtBu, OBn), Cys–Cys bridges (CYIQNCPLG-NH2 S-S 1-6). The backbone is drawn as a straight zigzag with the side chains up and down in turn, bent at each Pro to give its ring room.
- **pKa estimate** in Properties: each ionizable group with its pKa (acids) or pKaH and pKb (bases). The groups are found with Dimorphite-DL's table; the value comes from the textbook relations: Hammett σ of the ring's substituents for benzoic acids, phenols, anilines and pyridines, Taft σ* of nearby groups for aliphatic acids and amines, the kind of ring for aromatic N (acetic acid 4.76, p-nitrophenol 7.16, pyridine 5.25, N-methylimidazole 7.0, diethylamine 11.0). Against 6800 measured aqueous values: half within 0.7 units, four in five within 2.
- **Shift turns a substituent.** Drag a selected group that hangs on the rest by one bond and press Shift: it turns about the atom it hangs on, the bond keeping its length (Ctrl+Shift: 15° steps).
- **Clean Up takes wedges off ring bonds.** Where a centre can be shown on a group outside the ring, or on an H drawn for it, the wedge or hash goes there; the H stand outside the rings, a whole bond long, clear of each other (into the largest ring only for an atom shared by three). The molecule stays the same.
- **Wavy arrow** in the arrow menu, drawn with the wave of the Jablonski diagram's arrows, for hν and emission; it goes to CDXML as a wavy arrow and comes back.
- **The head of an arrow shaped by hand.** A selected straight arrow has points on its head: the back corners (longer or shorter, wider or narrower), the middle of the notch (how deep) and the middle of a side (hollowed or straight). The shape goes to CDXML and comes back. The Long head group of the arrow menu has a long narrow head (10 line widths long and 2.5 half wide, the size CDXML gives a head) in three sizes.
- **Jablonski diagrams arranged by hand.** While the diagram's window is open, drag its parts on the sheet: a level up or down and sideways (an end stretches it), a level's name, an arrow sideways, an arrow's label; the arrows stay on their levels. Reset positions puts everything back.
- **Labels kept off each other.** A group label that would run into the label next to it is written the other way round (OMe as MeO beside a HO), or an H goes to another side clear of the bonds (HO as OH); after Clean Up, a flip or a turn alike. Where that is not enough, Clean Up turns the structure (in 15° steps) to where its labels overlap least. A direction set by hand (Mirror label) stays as set.
- **The second line of a double bond steps round.** The key 2 or the double bond tool on a double bond moves its second line: one side, centred, the other side, and round again (L, R and C over a bond still set it at once). The triple bond tool (or the key 3) makes a triple bond.
- **Pages on the sheet.** The button after Print sets the sheets of paper or slides to draw on: A4, A5, A3, US Letter, Slide 4:3, Slide 16:9, the graphics for a table of contents at their published size (ACS 8.25 × 4.45 cm, RSC 8 × 4 cm) or a custom size in mm; portrait or landscape. Dashed outlines show where they fall, at the drawing's true size (the style's bond length in pt), from the top left corner of the sheet on. With Margins ticked (top, bottom, left and right in mm, 15 at first) the outlines are the part inside the margins, so each is smaller, and printing puts it inside them. The choice is kept with the document.
- **ACS for slides**, a drawing style: ACS twice as large (bond 28.8 pt, letters 20 pt), for structures on a 16:9 or 4:3 slide at their true size.
- **Print** (the button at the end of the top row, Ctrl+P / Cmd+P) asks for the paper first: fitted to one page, or on sheets of any of those kinds, portrait or landscape, a page for each one with something drawn on it (a scheme across three sheets prints on three pages, in one PDF when saved as one). Fitted: the drawing alone, no wider than the page, through the print dialog (where Save as PDF is too), in the browser and in the apps for Windows, Mac and Linux. Where a page may not open a print dialog (shown inside another page, as a preview in a chat), the drawing comes as a PDF to print.
- **Scroll bars** at the right and bottom of the sheet when part of the drawing is out of view: they show where the view is, drag one or click beside it to move.
- **Atom numbers by hand.** Analysis → Name → By hand: click the atoms in turn for 1, 2, 3… (a numbered atom clicked again loses its number). Molfiles, SDF, RXN and XYZ files list the atoms in that order, and CDXML keeps the numbers (AtomNumber) both ways.
- **Compound numbers with line breaks, and the analysis in the same text.** \n in the template or in the text after the number starts a new line (4.{n} with \n(85%)). Paste under the structure on a numbered compound writes its lines into the number's text, under the number, one block that keeps updating.
- **XYZ files with several geometries.** An optimisation, a scan, a trajectory or a set of conformers: the program asks which geometry to open, with a slider, First, Last, Lowest energy (from the energies in the comment lines, drawn as a small chart to click on) and Open all (up to 50). Before, a file with more than ten opened only its last geometry. The Local API import takes frame: a number from 1, "last" or "all".
- **IUPAC numbering on the structure.** Analysis → Name → Numbering writes the locants beside the atoms as the IUPAC name counts them (1-naphthol 1…8a, indole N1…7a; the parent chain or ring of a substituted structure), with the namer of Octet Draw; press again to take them off. They follow the structure: add or remove an atom, change a bond or a label, and the structure is numbered again (a methyl put next to the spiro atom of spiro[5.5]undecane makes that carbon 1). The numbers are atom numbers like any other: they go with the atoms, into pictures, CDXML and the order of the atoms in Molfiles and XYZ.
- **R/S and E/Z labels placed and coloured by hand.** With Show R/S and E/Z on, drag a label with the selection tool: it keeps its new place by its atom or bond and goes with the structure. Right-click a label for its colour (or the same colour for all), Back to its own place, or All labels back to their places.
- **Animation of a scheme.** File → Export as → Animation: each structure of a scheme turns into the next, the atoms paired across the arrow by place, label and bonds (after cdxmorph, Ryan Shenvi, MIT); the bonds that stay keep their length on the way, pieces that leave or join move as pieces, a structure drawn turned turns, and bonds that break or form fade. Between two drawings of one molecule joined by ≡ (three short lines, or the character in a text: the ≡ button at the end of the Symbols tools puts one where you click, and the Symbols table has it for texts) it turns in 3D: by the 3D structure drawn straight above each drawing (a structure from a crystal file, read from CDXML with its depths; it is not a stage itself), or else by a computed 3D shape. There and back plays the film backwards after it. Saved as a GIF, a video (MP4 or WebM, where the browser can) or the frames (PNG, in a zip); size, speed and pauses set in the window. With no arrows, the drawn structures in reading order; with a selection, only those.

## Changed

- **A reaction arrow fits its texts both ways.** It grew for a longer text over or under it and now also gets shorter when the texts get shorter (down to the length of an arrow drawn with a click): a long arrow drawn just now shortens to its Et3N. An arrow of an older drawing keeps its length until its texts change. Right-click the arrow: **Length: fits its texts / as drawn**; as drawn, the texts stay with the arrow and its length stays. Dragging an arrow with texts longer or shorter by hand sets it to as drawn.
- **Substituents on a chair.** A bond added to a carbon of a cyclohexane chair is axial first, straight up from a high carbon and straight down from a low one, then equatorial, parallel to the ring bonds one away; on every carbon of the chair.

## Fixed

- **A 3D shape kept its configuration only on paper.** The configuration of a structure in 3D (a 3D shape, a crystal structure, a 3D file) was read from the wedges of its projection, which could turn a centre over (C3 of cholesterol, the centre of alanine); it is now read from the 3D places everywhere a structure is read (SMILES, InChI, R/S, names, the reagent table, files), and Clean Up back to 2D keeps it.
- **Clean Up takes a wedge off a ring bond where a wedge or hash outside the ring already shows the centre** (the oxetane of paclitaxel beside its OAc), when the molecule reads the same without it.
- **A hash to a label keeps its spacing.** The strokes of a hash to OH, Cl or Br were squeezed closer together to fit the shorter bond; now they stand as far apart as on a hash to a carbon, so there are fewer of them, running from the first stroke's width to the full width of the wide end at the label, as journals draw it. A wedge, as before, is as wide at its wide end wherever it ends.
- **A structure made larger or smaller stays one size.** Atoms, groups and rings added to it with the keys (O, Me, Ph, CO2Me, Boc, tBu, a cyclohexyl, a new bond…), a label typed on it, a group contracted to a label (CO2tBu) and expanded again: all come at its size — bonds as long and as thick as its own, letters as large — where they came at the document's size before. R/S and E/Z labels on it are at its size too.
- **Opening a file at the start no longer leaves an empty Document 1.** When the program has just started, the untouched Document 1 (empty, or the first example) closes as the file opens in its own tab.
- **The handles of a selected arrow keep their size on the screen.** Zoomed in, they grew with the drawing and hid the head; the head's own handles show once the head is big enough on the screen to carry them (zoom in to shape a head).
- Undo after dragging an arrow's end or its bend takes back just that drag (it could take back the step before it as well).
- **3D rotate keeps a 3D shape that is there.** A structure already in 3D was given a new computed shape when it was turned after being moved or resized, or after an atom was dragged; a 3D pose read from CDXML (with xyz) was replaced by a computed one. Now a new shape is computed only for a structure with no 3D places (3D shape still makes one on purpose); a pose keeps its own geometry, and its depths follow the turn, so the animation turns by it.
- A group label (Me, OMe) of a structure with a 3D pose keeps its depth in CDXML, so a saved file animates as before.
- **Catalytic cycles in CDXML.** A cycle went into CDXML and CDX files as nothing (they have no such object), so other editors showed the structures without the arrows. Its arcs and the curves into and out of it are now written as curves with their arrowheads.

# Reactio Draw 1.11

## New

- **Compound numbers in a Word file.** Marks in the text and in Reactio Draw drawings, [[aldehyde]] for 7, [[aldehyde.OMe.letter]] for 7a, [[aldehyde.OMe.num]] for 7.1, get their numbers in the drawings first, in their order in the document, each read line by line (a label with several marks, "Eu ([[eu]], 78%), Sm ([[sm]], 82%)", in its order); the text takes them from there, and compounds only in the text come after. The same key is the same number everywhere. The order on a drawing can be set by hand (a catalytic cycle read round): the button at the end of the Text group (Ctrl+Shift+O), then a click on each mark text in turn; the order shows as a small index after each ([[ald]]₁). On the Word tab: Number compounds and Show marks work in the open document (one Undo step); Style ({n}, S{n}, ({n}) or any text with {n}) and From set how the numbers look, kept in the document ([[#format S{n}]] and [[#start 5]] in the text do the same); Remove marks and Final copy write a copy with the numbers as plain text (Final copy with plain pictures too). In Reactio Draw: File → Word files → Number the compounds; on the command line: reactio word-number paper.docx [--number S{n}] [--start 1] [--marks | --strip].
- **Compound numbers: more kinds of marks.** [[A:catalyst]] numbers a series of its own, A, B, C… ([[a:…]] a, b, c; [[I:…]] I, II, III; [[i:…]] i, ii, iii), apart from 1, 2, 3; [[key.sub.dash]] gives 1-1, 1-2. Chapters in one file: a [[#format 2-{n}]] line at the start of chapter 2 numbers its new compounds 2-1, 2-2…, on their own; after numbering a setting line is hidden text (not printed, no empty line), and Show marks shows it again. On the sheet, long marks that run into each other show as grey numbers, the mark on hover. File → Word files → How to write the [[key]] marks explains them all.
- **Metal complexes written as pieces.** A SMILES that gives a complex piece by piece (Cl[Ru]Cl.Cl[Ru]Cl with two p-cymenes, [Fe+2] with two Cp−, Cl[Ir].Cl[Ir] with two cod) is drawn as one structure: an arene on its metal through the ring centre (η6), a Cp or Cp* (η5), a cod by its two double bonds, seen from the side as a tub; two like metals with their halides joined by two bridging halides as a rhombus, M(μ-Cl)2M, the rings on opposite sides; a metal with one ring as a piano stool, two rings as a sandwich (ferrocene, Cp2ZrCl2, Ni(cod)2). Charges that only came of writing the pieces apart (Fe2+ and two Cp−) are taken off; the formula stays. Pieces that make no complex (Pd(OAc)2 beside toluene) stay apart. In a reaction SMILES such a complex is one compound, and over the arrow it is written by its name ([RuCl2(p-cymene)]2, [Rh(cod)Cl]2, [Cp*RhCl2]2…), however its pieces are written. Paste name draws them too.
- **PDF for LaTeX.** File → Export as → Vector image for LaTeX and journals (.pdf): the same vector drawing as the EPS, as a PDF that pdflatex takes as it is (\includegraphics); its letters stay text, in the standard PDF fonts. On the command line: reactio render scheme.cdxml -o scheme.pdf.
- **3D shape as an SDF.** Besides the .xyz for quantum chemistry, the 3D shape (the lowest MMFF94s+ conformer, or the 3D shape on the sheet) is saved or copied as an SDF with its bonds, charges and configuration, so 3D and modelling programs read it without guessing the bonds (File → Export as, Copy to clipboard; Local API export sdf3d; reactio convert --format sdf3d).
- **Carbenes and their like.** A lone pair on an atom with as many electrons as carbon (C, Si, Ge, Sn; N+, P+, As+; B−, Ga−) takes the place of two hydrogens: an NHC, a silylene, a phosphenium, a nitrenium, a borylene; formula, mass and SMILES follow. Electrons put in the lobes of its orbitals count the same way (one in each of two lobes: a triplet carbene; a pair in one: a singlet). On N, O or a carbanion a lone pair stays a drawing, as their pairs are there anyway.
- **Tables.** The Table tool (at the end of the Tools group) puts a table on the sheet with a click, ruled as journals rule them: above and under the head and under the last row. Type in a cell (the text buttons work on the picked cells: bold, italic, underline, alignment, size, font); Tab goes right, Enter down, the arrow keys move, Shift picks a range, a double-click opens a cell again. Columns and rows size themselves to what is in them. Right-click for rows and columns (insert, move, delete), the borders of the picked cells (top, bottom, left, right, an outer box, all, none, or the whole table in journal style), colour and fill, the first column numbered by itself (1, 2, 3…, again as rows come and go), a structure in a cell (it sits in the middle of the cell and goes with the table), footnotes under the table (^{a} in a cell for the mark) and the letter size. CDXML and CDX get the table as texts, lines and boxes. [[key]] marks in cells are numbered with the others by Number compounds in Word.
- **Width and height of a text.** Select one text and drag a side of its box: left or right makes it narrower or wider, top or bottom lower or higher, and the lines flow again (a number keeps its unit, bold and sub- and superscripts carry over the break). Dragged out to its full width it has its own lines again. The corners still scale the letters.
- **Electrons with their spin**, ↿, ⇂ and the pair ↿⇂, at the end of the Symbols group: in a lobe of an orbital they stand along it and go with it, or stand upright beside it (Local API addSymbol spinUp, spinDown, spinPair).

## Changed

- **Clean Up of an atom with orbitals** (a carbene with its sp2 lobe and p orbital): its two bonds 105° apart, on the side away from the lobe, so the orbitals have room.
- **A carbon with two like large branches is drawn symmetric**: a bis(oxazoline) or two pyridines on CMe2 or CEt2 come out as the mirror of themselves across the upright line through that carbon, the two small branches alike below, on paste and after Clean Up (it turned one ring over and laid the ethyls unlike); a Bn-box, whose benzyls ran into each other, has its benzyls swung clear and is fanned too.
- The bonds of a cod to its metal are dashed.
- **Arrows into and out of a catalytic cycle** are one round bend: they leave the cycle along it and end aimed at the middle of their structure, the tail of one going in and the head of one coming out looking at the molecule.
- **The usual solvents start as solvents** in a new reagent table (THF, DCM, MeCN, DMF, DMSO, toluene, EtOAc, Et2O, dioxane, hexane and others), drawn or written by name, so a volume of solvent gives the concentration; THF and EtOAc are known by their drawing, not only their formula. Methanol, water, acids and amines still start as reactants.
- **A selected label is marked round its letters**, as Highlight marks it (F, S, OMe, CO2Et in one even shape), not by the band of its bond running under the letters; the band along selected bonds is as wide as the structure is large.
- **Chairs fuse by a bond.** The cyclohexane chairs are templates as the bridged systems are: a click on a bond fuses the chair by it, Tab (or a right-click on the button) picks which bond of the chair; a click in the air places it alone as before.

## Fixed

- File → Export as → Word document: the drawing goes in whole (as Ctrl+Shift+D puts it), not only as CDX, so nothing of it is lost when it is opened again.
- **A pasted copy keeps its own texts.** A reaction copied and pasted: the pasted arrow took hold of the original's texts over the arrow (Et3N, iPrOH), so they jumped to the copy and the original's reagent table lost them. Each copy now holds its own texts, and the original stays as it was.
- A text of several lines whose line starts with a superscript (a footnote, ^{b} 48 h) drew that line over the one above.
- **CDXML from other editors.** A bridge drawn with WedgeEnd bonds keeps both its wedges, their narrow ends at the bridgehead (one was drawn plain); a hashed wedge drawn from its far end the same. A label standing alone (a cell of a table, a reagent) comes in centred where it was written, at its size, bold and coloured as written, with its sub- and superscripts (R1, iPrOH, PF6−). Filled circles and boxes lie in the file's order (a coloured ball over its black rim).
- A text dragged next to a plain line (a rule of a table) stays where it is put; it held on to the line and moved by itself.
- Zoom and dragging on large sheets are faster.
- Compound numbers from the panel go below a label under the structure (OMe, CO2Me), not over it.
- A reaction copied together with its reagent table pastes with the table and its data (roles, amounts, limiting reagent, conditions); before, only the reaction was pasted.
- **A structure made larger or smaller keeps its size** (issues #4, #5): Clean Up lays it out at its own bond length, not the document's, and Expand Label opens its labels at that size (bonds, line width, atoms), without the oversized selection shadow on the opened atom.
- A structure made larger or smaller: its double bonds keep their lines as far apart against the bond (they drew closer as it grew); a label typed on one of its atoms comes at its size; a charge clicked anywhere on its letters goes to that atom, drawn at its size.
- Screenshots paste on Windows (Win+Shift+S, Print Screen): the picture the clipboard holds as a bitmap is placed on the sheet.
- Compound marks under the structures of a row are read as one row for numbering in Word, however tall each structure is (a mark under a taller structure was taken for the next row).

# Reactio Draw 1.10

## New

- **Repeat units.** A SMILES with a piece repeated ten times or more (poly-L-alanine, PEG, polystyrene, isotactic polypropylene) asks first: one repeat unit in brackets with its n, H–[NH–CH(CH3)–CO]50–OH, or the whole chain. The unit sits centred between its brackets, the bonds through them level, its side groups clear of them; n stands at the foot of the right bracket and can be typed over. Formula, mass, SMILES, InChI and name are those of the whole chain, with its configuration (each unit's wedges checked against the SMILES); the brackets follow the unit when it is moved or cleaned up and come along when it is copied. Pieces that cannot be one unit as written (a double bond into the first one, a ring running through) are drawn whole.
- **Repeat units in files.** Molfile, SDF and RXN write a repeat unit as a polymer Sgroup (SRU: its atoms, the two bonds through the brackets, head-to-tail, n as its label); CDXML and CDX as a bracket group (BracketUsage SRU, RepeatCount, the crossing bonds). Both are read back as a repeat unit, from any program that writes them.
- Abbreviations Morph (morpholino) and Th (2-thienyl, typed on an atom); thorium is an element of its own in files and the periodic table.

## Fixed

- **Each reagent table shows its own reaction.** A table made while the sheet had one reaction was not tied to it, so once a second reaction got its table the first showed whichever step was open, and changed with the second. Tables are now tied to their reaction from the start; a table saved untied takes the reaction nearest above it that no other table shows.
- **Reagents of a reaction SMILES are written as chemists write them** over the arrow, not as SMILES: a known reagent by its usual short name (NaBH4, K2CO3, Et3N, THF, Pd(OAc)2, MeMgBr), each cation with the anion that balances it as one salt (Na+ and BH4− as NaBH4, Mg2+ and two Br− as MgBr2; K2CO3, Ca(OH)2, (NH4)2SO4), other ions with their charge (Na+, Cl−), and an organic compound with no short name drawn over the arrow. The reagent table counts each of them.
- **A group typed back to front** (MeO, BnO, MeO2C, TBSO, tBuO, AcHN, HO) is kept the usual way round (OMe, OBn, CO2Me…), so the atom that bonds stays at the bond on either side of a ring and the label turns with its side; NC (isocyanide) and MeS (mesityl) stay as typed. Through the local API, direction: keep still writes a label as given.
- A formula with a charge (BH4−, Mg2+) over an arrow is centred as drawn.
- **Labels drawn out in 3D.** Ball and stick, Tubes and Spheres draw every group written as a label (CF3, OMe, Ph, tBu) atom by atom, so it has its shape in 3D instead of one ball; Lines (as drawn) keeps the labels.
- **Clean Up keeps every stereocentre.** A centre whose two bonds came out in a straight line (N–Cα–C′ of a peptide, its methyl at 90°) is bent back to 120°, and the small turn that makes room for labels is not taken when it would read a centre the other way (oligoalanine came back with centres turned over).
- **A carbon with two large branches drawn as chemists draw it**: on CEt2, CMe2 and the like, the two large branches (the rings of a bis(oxazoline), two aryl groups) go up to either side, 120° apart, the two small ones down; rings with a donor next to that carbon (the N of an oxazoline or a pyridine) turn so the donors face each other, as a ligand is drawn. On paste and on Clean Up.
- **Long chains in rows.** A long open chain (a peptide, PEG, a long alkane: 40 atoms or more on its longest path) is laid out in rows that turn back at the ends, like lines of text, each side group on the outer side of its bend and turned clear of its neighbours, instead of curling into itself; on paste and on Clean Up. Clean Up of such a chain also keeps its configuration (poly-L-alanine and polyleucine came back with centres turned over). The whole chain of a 50-unit peptide comes in about a second (it took 11); 500 units (2500 atoms) in about 6 s (70), PEG of 1000 units in about 5 s (52), isotactic polypropylene of 400 units in about 3 s (66): the configuration of a long chain is read piece by piece.
- **Large structures with Stop.** A structure of more than 600 atoms from a SMILES is drawn in steps under a bar with the time and Stop (or Esc), which takes it off again; the page answers between the steps. Above 800 atoms the panel makes SMILES and InChI when asked (a button), not on every change.
- **More than 999 atoms in Molfiles.** A structure that large is written as V3000 (V2000 has three digits for the counts), so its SMILES and InChI keep their stereo; the SMILES of a chain of thousands of atoms is written (it was too deep before).
- **Metal complexes laid out as chemists draw them**: a metal whose ligands are separate branches gets them evenly round it, four as a + ([PdCl4]2−, Ni(CO)4, cisplatin), two in a line, six at 60° (W(CO)6, [Co(NH3)6]3+), each branch turned as a whole; a ligand written as letters (Cl, NH3) sits a little farther out so its bond shows, a C≡O or N≡C–R ligand stays straight, and the charge finds the free corner. On a second Clean Up every ligand stays where it was. Chelates and sandwich compounds are left as they are.
- **PPh3 on a metal has no H**: P or As with three bonds and one to a metal (Cl–Au–PPh3, Pd(PPh3)4) is a ligand, its bond to the metal a coordinate one, so it takes no H from its valence of 5 (the H also landed on a bond, as all four sides were taken). Written to SMILES as [P], so other programs read it the same way; HP(O)(OH)2 keeps its H.
- ¹H NMR prediction: a very specific match that rests on only one or two spectra no longer outvotes the next sphere when they disagree beyond its usual error (paracetamol's ring H next to the OH 6.7 ppm, was 5.5; salicylic and acetylsalicylic acid COOH about 12.9). ¹³C is unchanged.

# Reactio Draw 1.9

## New

- **Update from the app.** Info → Check for updates: when a newer version is out, the apps for Windows, Mac and Linux ask whether to download and install it, and only on Update download it (with the AI-assistants add-on, when it is installed), check it against the SHA-256 GitHub gives for it, put it in place and start again. Unsaved documents are asked about first. The Mac app builds the new version on the Mac, as its installer does (it needs Apple's Command Line Tools).

## Changed

- **Clearer wedges.** A wedge or hash no longer runs from one stereocentre to another: the centre's H is drawn with the wedge on it (as at ring junctions), or the wedge moves to a bond out to an atom that is no stereocentre; the same where InChI found the wedges ambiguous. The configuration is checked after every move. Strychnine and paclitaxel come out as they are usually drawn.
- **Known molecules drawn as chemists draw them.** 83 natural products and drugs from the name tables (strychnine, paclitaxel, morphine, quinine, artemisinin, the steroids, opioids, penicillins, statins…), added from a name or a SMILES, take ChEBI's drawing (EMBL-EBI, CC BY 4.0) with its wedges and the H at ring junctions; each drawing was checked against its InChIKey. Clean Up draws them that way again. The local API's addSmiles does too (depiction: false keeps the computed layout).
- Clean Up turns a chain end (a methyl, an OH) off another bond it lay on.

## Fixed

- CDXML and CDX keep the side of an atom's H: HN (H to the left) and an H above or below the symbol are written as drawn and stay there when the file is opened again.
- The name reader could not start where a page may not import a module (some previews and embedded views): it now runs there too.

# Reactio Draw 1.8.1

## Changed

- **Narrow windows** (701–1060 px) keep the sheet large: the left tools in one column, with Bonds, Symbols, Atoms and Rings as one button each (the last used, the rest in its menu); the compact top bar; the side panel opens over the sheet. The left tools scroll when they do not fit.
- **Very narrow windows** (up to 700 px): the tools in two compact rows, the sheet as tall as the window allows, and the panel folded to its tabs under the sheet (the arrow opens it as a window on the right).

## Fixed

- In the compact top bar, the ⋮ of the File buttons folds them too.
- In a narrow window the side panel kept its labels hidden (SMILES, InChI, Name, NMR prediction).

# Reactio Draw 1.8

## New

- **Names everywhere.** Paste name reads systematic names, common and trade names, abbreviations, CAS numbers, InChIKeys and condensed formulas (CH3CH2OH, PhCH2OH) in the browser too, with no Java and nothing sent anywhere.
- **Alternative name.** A second namer beside Name it that works in the browser too, coordination compounds included; every name is checked against the drawing.
- **Catalytic cycle.** An oval arrow that structures and texts cut into arcs, with arrows going into and out of the cycle.
- **NMR spectrum.** Predicted spectra drawn at any frequency with solvent peaks and coloured signals; the spectrum, the table or the data go under the structure.
- **Texts on arrows.** Texts above and below a straight arrow stay centred on it and move with it; the arrow grows to fit them.
- **Bonds.** Quadruple, double with E/Z not known, and dative bonds; a dot on allenes.
- **Bridged rings** attach to a bond or an atom as templates do; right-click to choose the bond and atom.
- **(M) and (P)** for allenes and hindered biaryls.
- **Faster Clean Up** with the same result, and a Stop button.
- **Ctrl+K** (⌘K) finds and runs any command (a test).

## Fixed

- Templates attach to a selected structure.
- Lone pairs keep off the H of NH and OH.

# Reactio Draw 1.7.1

## Changed

- Hotkeys follow the letters printed on the keys: on French (AZERTY), German (QWERTZ) and other Latin keyboards the key marked Z is Z, also with Ctrl or Cmd (Ctrl+Z undoes), and the same for A, Q, W, Y, M and the , . ; / - = keys. Digits and other keys stay where they are; keyboards whose letters are not Latin (Russian, Greek…) use the place of the key, as before. Settings → Hotkeys → Keys follow: their place on a US keyboard brings the old way back (reported by Ranini)

# Reactio Draw 1.7

## New

- Excel, a test version: a column of SMILES becomes pictures in their cells and properties beside them; the REACTIO formula gives one property in any cell (formula, mass, name, predicted 1H and 13C NMR) and is described in Excel's formula help; a Formula menu and an Update formulas button on the tab. Chapter 8 of Getting started
- MCP for AI assistants (Info → MCP): Claude and other assistants draw, check and name structures in the open app; a figure to copy is laid under the drawing (place_reference), and view_drawing shows the whole sheet or a part of it
- Local API, drawing from a figure: a whole scheme in one command and one undo step (addScheme, batch); structures laid onto the figure without bending them (skeleton templates for perspective norbornanes and chairs, letters and balls matched, bold bonds where the figure's lines are thick); the figure's structures, texts, arrows and fills found (findStructures), its texts read (recognizeText, Mac), its scale found from its bonds
- Structures read from a figure atom by atom with MolScribe, when it is installed apart (Mac app; see its README): balls, stereo marks and bold bonds sorted out, warnings where the figure's letters or bonds disagree with what was read, and with a SMILES given only the places are taken from it
- Local API, looks: a label and a fill in a ring (Het), colours of a structure, of single atoms and of bonds, bond widths, shapes, bent arrows, the side of the H of an NH, balls drawn as rings
- Local API, documents: a new document in its own tab, the list of open documents, going to one
- Local API: change a label in place (setLabel, with its reading direction), duplicate a structure (mirrored or turned), join two atoms (bondAtoms), press an editor key on an atom or bond (key: an η6-arene, a Cp sandwich, tBu, a fused ring…; keys lists them), make only the rings regular (clean rings), and batch answers each command
- A skill for Claude Code, Codex and Claude Desktop (reactio-draw): how to draw and copy schemes with Reactio Draw, and to take structures and numbers only from it
- Local API, mechanisms: orbitals on atoms (addOrbital, or in addScheme), curved arrows from an atom, a bond or an orbital to another, smooth curves and arcs (a dashed tether), lone pairs, δ+ / δ−, attachment points, radicals and hydrogens set per atom (setAtom), bold atom labels
- Local API, orbitals: on a labelled atom (N, O, N⁺) lobes start at the label's edge, as bonds do; electrons drawn inside a lobe; setOrbital changes an orbital in place with its arrows; an arrow can aim at either half of a p orbital; orbitals go with their structure when it is deleted; objects describe orbitals in full
- Orbitals: the square handle resizes all orbitals on the same atom together (Alt: the one alone); curved arrows tied to a lobe follow
- Free symbols: a lone pair or a radical/electron clicked on the sheet stands on its own; put (or dragged) into an orbital's lobe it sits inside it and goes with the orbital, sliding along it when dragged (Alt: no snapping; the lobe is outlined while dragging). Local API: addSymbol, setSymbol, addScheme "symbols"
- Hashed bonds always have at least four separate strokes; on a short bond they get thinner rather than run together
- findStructures finds orbitals' lobes in a figure (teardrops and p orbitals, outlined or filled)
- Local API: setStyle labelGap (room between a label and its bonds) and hashSpacing
- Orbitals start just off the atom's letter (the charge is not counted; setStyle orbitalGap); charges, lone pairs and radicals keep off an atom's lobes, and a charge goes upper right when that is free
- Local API: setAtom chargePos, partialPos, radicalPos, lonePairAngles, and atoms tells where each symbol stands; addSymbol type charge (a free charge); an arrow can enter a lobe from its side (at: side) or end inside it; orbitals' boxes are the lobes themselves; scheme orbitals numbered from 1 ("tag.1") or named by structure, atom and angle
- A charge dragged to another place keeps its look (a plain + no longer turns into ⊕); setAtom chargeStyle and setStyle chargeStyle choose plain or circled
- Charge corner: an atom's sign erased inside a charge corner ⌉ goes out of sight only, the species keeps its charge (shown once at the corner); Local API addBracket chargeCorner, setAtom chargeVisible
- Local API: texts over or under an arrow that follow it; arrows from a text; objects describe arrows in full; arcs from atom to atom (tethers) follow their atoms; tidyRings keepShape; setRole and list roles by every arrow; setStyle fromReference (the figure's letter size and line width, measured); findStructures atomLabels with their ink colour and fewer false lobes; pictures in WebP and GIF (HEIC, TIFF converted by the MCP)
- Copying from pictures: findStructures finds arrows of any slope (straight or curved, with their heads), dashed and dotted lines and arcs, where the bonds of each structure meet (its unlabelled atoms), lobes that touch their letters, and reads atom labels' letters; structures whose bonds are cut short by labels are no longer taken for text; recognizeText gives each letter on its own (letters) and sizes lines by their capitals
- Charge corner: short by default, at the structure's top right, down to its charged atom; its sign goes and moves with it
- Roles in a scheme follow each arrow's tail and head (a scheme branching both ways reads right)
- The Mac installer waits for an open Reactio Draw to quit (it asks about unsaved documents) instead of going on while it is open
- Isotopes: ¹⁵N, ¹³C, ²H and the usual tracer labels in SMILES ([15N]), Molfiles and CDXML; drawn as a mass number upper left of the symbol (or upper right); counted with their own mass in formula, masses, elemental analysis and isotope pattern
- Rich text colour \c[#e8251f]{P} in texts and atom labels; a text can carry a group on one of its letters (KPPh2 with =O over the P)
- Delocalization arcs (addShape delocalization) over atoms with their sign; arcs bow up, down, left or right as asked; arc ends at a side of an atom's letters
- Fitting to a figure: among equally good layouts the one whose wedges and hashes fall on the figure's wins, and a mirrored layout is said; groups off the figure are turned about the atom they hang on toward their lines and letters
- check {"layout": true}: an arrow or line counts by its own line, not its box; texts tied to an arrow are no overlap
- setStyle fromReference measures the line width across straight bond lines (wedges, heads and bold letters left out)
- Local API: setStyle can restyle what is already drawn (or only the atom labels); check warns of wedges and hashes too short to read; a wedge's narrow end is reported; undo takes back a whole addScheme, shapes included
- Delocalization arcs bow toward the atoms between, small (a ∩ under a bent N–N–N, its ends beside the end letters), clear of every atom, the sign just under them
- Fitting to a figure keeps the molecule: where a layout lays a stereocentre over (a mirror image, a flipped chain), its wedges and hashes are swapped, and among equal layouts the one whose wedges fall on the figure's wins; groups may swing right round their atom; bold bonds only where a line is clearly thicker than the figure's own (each reported)
- Isotope mass numbers in the colour of text (isotopeColor), on the side of the atom free of bonds; atom numbers (locants) beside atoms (setAtom number), going with them; shaded 3D balls as marks
- Local API: texts over an arrow keep half a line's gap (gap); an arc's bulge read from the figure (fit); the charge corner's shelf level with the uppermost atom on the right; tidyRings keepShape leaves atoms with letters where they are; setStyle textFontPerBond (fromReference measures labels and texts apart, line widths as the median, to a fraction of a pixel)
- Copying from pictures: findStructures leaves out lobes and arrows inside text, braces, and corners of letters; straight arrows with a head are found with their texts run into them; recognizeText letters gives signs apart from their letters, with "or" for doubtful ones; recognizeStructures with a SMILES answers "not read" under nine tenths matched instead of a tangle
- Windows: structures read with MolScribe (as on the Mac) and text recognition that loads its Windows types itself; the model is also found in .reactio-ocsr\models
- MCP: batch writes pictures and exports to their path; place_reference says where the picture came from, its size, and warns when the clipboard holds the same picture as last time
- Structures read with MolScribe: labels as figures write them (R¹, ⁱPr, ᵗBu), stray pieces beside a molecule left out, impossible graphs (five-bonded C, C=C=C in a ring) warned about; the answer goes to addScheme as it is, and a figure laid again since is said
- Local API: ring fills from the figure (ringFills "fromReference"), ring atoms in any order, delete one piece of a group (part), an id given where an index is asked taken as the id; MCP writes the answer of a long command to its file when it comes (result), with the time it was written
- Clean Up keeps the molecule: where turning the tidied structure back onto its place lays a stereocentre over, its wedge and hash are swapped. Local API: clean rings lays each ring system out whole (fused rings together) and keeps the chains as drawn; keepBox keeps the old size; the answer lists overlaps; fitToReference and addScheme answer how even the bonds are and tidy: true cleans in place after a fit; flipPart mirrors a ring system or a group over its own axis
- Structures read with MolScribe: one atom read twice close together is made one (the molecule no longer comes in two pieces); a figure rescaled on reading is said at once; laying a new figure keeps the pictures cut from earlier ones; atoms answers atom numbers
- Clean Up of a part: with only some atoms of a structure selected, only they are tidied and joined to the rest where it stands; the rest does not move (Local API: clean {index, atoms}, select {index, atoms})
- Local API: stretch makes a ring bond longer as a figure draws it (a Togni reagent's O–I), the ring rebuilt symmetric; a ball given a colour is solid; fitting prefers the layout whose labels stand on the figure's letters (H2N and CF3 at the right ends); setStyle fromReference guesses the figure's bond when it is not measured yet
- Equilibrium arrows with thin half heads (harpoons), straight and curved, at the end of the Equilibrium group; half heads sit flush on the shaft, straight or curved, with no notch or step
- Texts in formula style subscript the digits of formulas only: names such as Int1 or TS2 keep their digits on the line
- Local API: arrows along a circle (through three points, or an arc round a centre; a catalytic cycle's arrows on one circle in addScheme); the size of an atom's charge, radical and lone pairs (symbolSize) and of free symbols; setImage; pieces cut from a figure without its drawing (eraseInk); addScheme lists every object it made; coords made regular; a clearly better fitted layout taken; frames and crossing arrows are no overlap in check
- Local API: arrows leaving another along its way or touching it from outside; check finds arrows that nearly touch; one electron in an atom's orbital is its radical (counted, drawn in the lobe); findStructures splits a catalytic cycle into its structures (free arrows no longer join them)
- A double bond shared by a five- and a six-membered ring (an indole's, a fluorenone's) has its second line in the six-membered ring; Local API setBond side puts it where asked
- Local API: groups round one atom with different labels are laid each on its own letters of a figure, and Clean Up keeping the orientation keeps each group on its side; a small structure fitted to a figure is set level; bond colours stay over a structure's colour; arcs of turned ellipses; a lobe's length in bonds and its electron dots' size; every command answers the objects it made besides those it says (alsoMade); findStructures gives straight arrows with heads among the arrows, and a letter beside a line's end is no head
- Pictures and answers in the background, for AI assistants (MCP: render_structure, render_grid, render_reaction, analyze_structure) and scripts: a grid of structures labelled a, b, c or by name, a reaction scheme, and one structure in full (masses, isotopes, cLogP, TPSA, R/S and E/Z, specified or not), without touching the open sheet

- Reactio Draw — AI assistants, a separate download added on top of Reactio Draw: the local API, MCP, the skill and their notes come only with it, so a chemist who only draws installs none of it ("Install AI assistants" and "Remove AI assistants" for Mac and Windows, install-ai.sh for Linux)
- Folders for AI assistants (Info → API): AI assistants read and write only in the folders you add there, only drawings, pictures and their data, never hidden files, Library or AppData; the list starts empty, and only you can change it, in the app
- Check for updates (Info): asks GitHub for the newest release only when you press it
- ¹H NMR prediction gives multiplicities and coupling constants (dq, J = 7.0, 1.5 Hz): open chains from the substituents' electronegativity, cis and trans alkenes from the drawing, aromatic ortho and meta couplings, and rigid rings from their 3D shape with a Karplus equation; in the panel, the text and the API
- Chair templates (two chair cyclohexanes) in the palette after Cubane; bridged templates drawn as chemists draw them (adamantane, bicyclo[3.2.1], [2.1.1], [1.1.1]) and the bicyclobutane butterfly
- Mirror label, a new button at the end of the Structure group: OtBu ↔ ᵗBuO, OTBS ↔ TBSO, CO2Me ↔ MeO2C, the attaching atom at the bond (Local API setLabel mirror)
- Highlights: bonds as wide as the atoms' circles (no "dumbbells"), larger circles for atoms with letters, a whole label (OH) highlighted in one piece
- Clean Up: fused rings made regular, explicit ring H taken off and put back on its stereocentre; Clean Up of a part keeps its joints
- Local API: placeLike (a structure laid like another on a figure, with boxes and checks against the figure's ink), check geometry and clean level, closeDocument, clear resetIds, setAtom numberSize, bold texts, units of the figure for every place; long commands show a bar with Stop and never wait endlessly
- Open documents are kept in memory when the browser's storage is full, with a warning

## Changed

- Windows: a drawing opened from Word or PowerPoint (double-click) comes into a tab "Word object" of the open Reactio Draw window instead of a window of its own (Reactio Draw starts if it is not open); closing that tab gives the drawing back to Word and leaves the window open
- Reagent table: typing the mass, moles or volume of the limiting reagent keeps its equivalents and rescales the other reagents and the solvent volumes (the concentration stays); its equivalents can still be changed by hand
- Local API.txt arranged by task (basics, documents, reading, drawing, changing, look, a whole scheme, copying a figure), each command once with all its arguments; the MCP instructions as one workflow
- Markush structures: Enumerate draws substituents written as SMILES as atoms and lays the compounds out by their real size; Collect into Markush writes its list under the series and selects it

## Fixed

- A one-letter label (X, R, M) stood off its atom (it was set from the atom's side, as long labels are): it is centred on it now, as element symbols are
- The command line run beside the open app took over the app's local API address (api.json) and could change its open documents: it now keeps to itself, so AI assistants keep reaching the app
- A label on a bond from straight above or below (SO2Ar under an N) no longer turns round when the bond leans a little
- Two wedges whose wide ends meet at one atom left a notch between them
- NO2 and N3 written as labels lost the charges inside the group (N+ and O−), which cancel each other, and could come out with a wrong valence in SMILES
- Collect into Markush rewrote an older list of another series, or a caption under an enumerated compound, instead of writing the new list
- Wedges and hashes read from a figure: few-stroke hashes, short fat wedges and wedges cut at labels are read right; wedges are kept only at stereocentres

# Reactio Draw 1.6

## New

- XYZ files: open, and save with a conformer search (MMFF94s+), charge and multiplicity for quantum chemistry (issue #1; the export by Onelightayear)
- R/S and E/Z labels on the structures
- cLogP, TPSA, H-bond donors and acceptors, rule of five
- Markush structures: R-groups with value lists, Enumerate, and Collect into Markush
- η-rings (Cp, arenes): proper line breaks where the bond to the metal crosses the ring; drag the ring centre to move the ligand round its metal
- Structures from .cif and .xyz keep their R/S (wedges from the 3D shape)

## Changed

- Cleaner layouts for porphyrins, fused cages (benzonorbornene) and bicyclo[2.2.2]octanes; crossing bonds get a gap after Clean Up
- Much faster on big sheets: opening, Select All, Clean Up, dragging, 3D turning and zooming
- Side panel tabs scroll when they do not fit

## Fixed

- Zooming or turning a sheet of crystal structures could make the app hang
- In the apps, the Check line and the licence link opened the browser

# Reactio Draw 1.5.1

## Changed

- Rings across a biaryl bond (BINOL phosphoric acids, BINOL acetonides and dioxepins, biphenyl phosphates, dibenzoxepines): the second aryl is drawn as the mirror image of the first, both upright, and the bridge between them (the O–P–O) takes up the strain, as these are usually drawn. The structure stands with its mirror line upright or level. Before, the ring was a regular heptagon and one naphthalene leaned.
- Carbazole, fluorene, fluorenone, dibenzofuran and other fused rings whose benzene rings cannot both stand upright: the tilt is shared between them, so the drawing comes out symmetric (carbazole with its NH at the top).

## Fixed

- A CDX or CDXML scheme with several steps and a stoichiometry grid for each: a grid could go to the wrong step, the product of a step with a short arrow was left out (no Products block), and with the limiting reagent above 1 equiv every amount came out too high.
- Clean Up turned a phosphoric acid by up to 45° because the labels of P and its O touched at a corner.

# Reactio Draw 1.5

## What changed since 1.4

- 3D styles: a new button at the end of the Colors group, and the same menu on a right-click on a structure: Lines (as drawn), Ball and stick, Tubes or Spheres. The look follows xyzrender by Alister S. Goodfellow (MIT): shaded balls with a black outline, double bonds as two lines, an aromatic ring as one solid and one dashed line, η5 and η6 rings with a dot at the centre and a dashed bond to the metal, spheres that cut into each other, fading with depth. Hydrogens on N, O and S and at stereocentres are drawn. A flat structure gets its 3D shape turned to fit the drawing, so only its look changes. The same menu switches the depth fade and adds an atom color legend beside the structure.
- Crystal structures (CIF), a test version: Open and drag-and-drop take .cif files. Every data block comes in its measured 3D geometry, drawn ball and stick, with the molecules of a salt or solvate grouped as they sit in the crystal. Bond orders and charges (N+, B−, PF6−, the charge of a metal that balances its ions) are worked out from the hydrogens in the file and the usual valences, so check them. A crystal structure keeps its measured shape: moving, turning and flipping move it as a whole, and Clean Up works on a copy put beside it.
- A 3D Molfile or SD file keeps its z coordinates: it opens in its own 3D geometry.
- Clean Up:
  - pressed again on the same structure, not changed since, it gives another layout (a branch turned over, the structure grown from another atom), each with its configuration kept; the message says which of how many it is;
  - crowded structures: three or four rings on one atom (BArF−, Ph4C) are set out as a cross; labels that cover each other are cleared by turning the structure a little; groups that do not fit are written as labels (CF3, OMe, tBu, iPr, PCy2…), all copies of the group alike, and a ring squashed for lack of room makes the whole structure use labels, so XPhos comes out as it is usually drawn;
  - an H drawn on N, O or S goes into the label (NH, OH, SH);
  - cages are drawn from their framework: homoadamantane is new (the Baeyer–Villiger lactone of adamantanone), a cage that came out with crossing bonds is drawn from its 3D shape, and Clean Up 2D keeps adamantane, cubane and bicyclo[2.2.2]octane in perspective;
  - Settings → Drawing has two new choices: a methoxy drawn as O–CH3 and a methyl drawn as a bond end can be left as drawn (the default) or written as OMe / OCH3 and Me / CH3.
- Contract Labels also knows iPr, Cy, PCy2 and PtBu2.
- Messages are shown in a small box over the sheet while the stoichiometry grid under the editor is hidden; before, most of them could not be seen.

## Fixed

- 3D shape built the mirror image of a drawn stereocentre (Clean Up 2D turned it back, so a round trip looked right).
- The simple 3D builder used when OpenChemLib cannot make a shape could turn stereocentres over; a shape that does not keep the configuration is no longer used.
- A SMILES with written hydrogens (N([H])…[C@H]…) lost the configuration of its stereocentres.
- With two reaction steps, deleting the step that was shown left the other step's grid with the deleted step's roles and amounts (a solvent came back as a reactant).
- A pasted group lost its grouping.
- A ferrocene drawn with the J key showed valence warnings on its Cp carbons.

## 1.4

- Clean Up 2D, a new button at the end of the Structure group: lays the selected structures out flat. A structure turned in 3D (3D shape, 3D rotate) becomes a flat drawing again, its configuration kept as wedges and hashes. Bridged rings such as norbornane, norbornene or camphor are drawn flat, as a regular hexagon with the bridge inside it, and turned onto the hexagon grid. Clean Up Structure is unchanged and keeps bridged systems in perspective. The local API does it with `clean {flat: true}`.
- The side panel folds away: the arrow at the left of its tabs hides it to a thin strip at the right edge, so the sheet gets the room, and the arrow on the strip opens it again. Remembered on the computer; a hotkey can be set for it.
- Reagent table: a volume can be entered for a reagent that has neither density nor molarity (not the limiting one). It is kept and follows the amounts: twice the equivalents, or twice the limiting reagent, twice the volume. Until its equivalents are entered they, its moles and its mass stay empty; enter the density later and they are calculated from that volume. In a CDXML file the volume is written as entered and read back.
- Text of several lines: the selection box covers every line, not only the first, and so do aligning, distributing and Clean Up making room around it.

## 1.3

- Clean Up keeps the configuration: after the new layout it checks R/S at every centre with wedges and E/Z at every double bond, and puts back what turned over (the mirror image, a branch turned back over its double bond, or the wedges of a centre swapped); when it cannot, the structure stays as drawn and a message says why.
- Fused rings are laid out as they are usually drawn: the layout starts from the largest ring system and puts it on the hexagon grid, hexagons regular and a five-membered ring between them taking up the strain (acenaphthene with its naphthalene flat), and symmetric when it can be (fluorene, carbazole); substituents grow from it. Bridged systems keep the layout they had.
- Reagents written as text: a caption such as MeMgBr, K2CO3 or nBuLi stays text on the sheet and is counted in the reagent table with its formula and mass. The new button Count text as a structure (at the end of the Text group) attaches the structure to a text or removes it; Shift+click draws the structure instead. These reagents are also in the reaction SMILES.
- More abbreviations and reagent names, from the Beilstein Chemical Lookup Collection (BChemLookup, CC0).
- Structure checks: a wedge or hash to a drawn H atom is checked on the right atom (a correct drawing was marked "not at a stereocentre").
- Links in the Windows, Mac and Linux apps (Info: what is new, the project page, the credits) open in the computer's own browser.
- The version is shown in Info, with a link to what is new; the local API has `version` and the command line `reactio --version`.
- How to cite: CITATION.cff, and each release is archived on Zenodo with its own DOI.
- The code is easier to read: the CSS and JavaScript of index.html are laid out one statement per line, and ARCHITECTURE.md is a map of the file for anyone who wants to change it.

## 1.2

- Opening CDXML and CDX files:
  - a bold double or triple bond stays double or triple, its main line bold;
  - labels with a generic group (OR, OR2, NR2, CO2R, NHAr) stay one label, and R, R1, R', Ar and X are no longer marked as unrecognized (Ar is the aryl group, not argon);
  - captions written in formula style keep their text, with the digits as subscripts; centred and right-aligned captions stay where they were;
  - curved arrows drawn on a structure, curved equilibrium arrows (two arcs), brackets, and ‡, † and charges next to them are kept;
  - dots hidden in white stay hidden.
- A group bonded to a metal (PPh2 on Ru, NMe2 on Pd) is no longer marked as having too many bonds.
- Opening a file shows the whole drawing (fit to the window).
- The mouse wheel scrolls the row of tabs when they do not all fit.
- New color theme, Color-blind safe: the eight colors of Okabe and Ito, which people with any kind of color blindness can tell apart.

## 1.1

- Top bar: a click on a group's grip ⋮ folds the group into one named menu (and back); Settings → Interface → Top bar → Compact puts everything but the file buttons into four menus in one row.
- Arrows: while you drag, the arrow itself is shown, faint, with its curve and heads. Curved (mechanism) arrows start and end on an atom or the middle of a bond, a small gap off it (Settings → Drawing → Ends of curved arrows: touching, small or larger gap). At an atom with a label the arrow stops short of the letters.
- Orbitals: lobes in the classic teardrop (dumbbell) shape; the menu has s (empty or filled), dxy, a single lobe (filled or empty), dz² (the ring or the lobes filled), p, and sp³ (the big or the small lobe filled); filling is always one phase; shaded orbitals in CDX and CDXML files open as shaded. An orbital put on an atom moves with it; selected, a round handle turns it about the atom and a square one changes its size. Overlap lines start and end at the tip or the middle of a lobe, or at the centre or edge of an s orbital; drawn with the dashed bond tool they stay dashed.

## 1.0.1

- Clean Up Reaction keeps conditions that are not one compound (Pd(PPh3)4, K2CO3; rt, 2 h) over or under the arrow, and the arrow grows to fit them; before, the product could land on top of such text.

1.0 was the first public version.

## Downloads

| File | For |
| --- | --- |
| `ReactioDraw-Windows-x64.zip` | Windows 11 on Intel or AMD: unzip, double-click `Install Reactio Draw.cmd` |
| `ReactioDraw-Windows-ARM.zip` | Windows 11 on ARM (for example Parallels on an Apple-silicon Mac) |
| `ReactioDraw-Mac.zip` | macOS: double-click `Install Reactio Draw.command`; it builds the app on your Mac |
| `ReactioDraw-Linux-x64.tar.gz` | Linux on Intel or AMD: unpack, run `./install.sh` (needs WebKitGTK) |
| `ReactioDraw-Linux-ARM.tar.gz` | Linux on ARM |
| `ReactioDraw-Web.zip` | the browser version as one file, to keep offline |
| `…-AI-assistants.zip` / `.tar.gz` | only for AI assistants (Claude, Codex and other MCP clients) and scripts: the add-on with the local API, MCP and the skill, one for each of the downloads above; install the program first, then the add-on (`Install with AI assistants.txt`) |

The complete source code is the “Source code” archive GitHub attaches below: everything needed to build every version offline.

Every download carries `Reactio Draw - Getting started.pdf` (every function and button explained) and `Reactio Draw - Hotkeys.reactio`, a one-page hotkey chart that opens in Reactio Draw.

## Notes

- The Windows program is not signed with a certificate: Windows may say “Windows protected your PC” (More info → Run anyway).
- The Mac app is built on your own Mac by the installer (Apple's free Command Line Tools), so macOS does not block it.
- Paste name reads about 600 built-in names and abbreviations without extra software; other names need Java (OPSIN). Name it needs Python with openclatura and Java (each name is read back with OPSIN to check it). Everything else works without extra software, and nothing goes online.
