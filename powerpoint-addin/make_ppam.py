#!/usr/bin/env python3
"""Builds "Reactio Draw.ppam": a PowerPoint add-in with a Reactio Draw tab (compound numbers, the drawing style of every
structure, editing a drawing). On Windows the Reactio Draw program puts it into the add-ins folder and lists it with
AutoLoad; on a Mac "Install PowerPoint tab.command" puts it there, and Tools > PowerPoint Add-ins turns it on once.

The package (Office Open XML: an add-in holds a presentation with no slides) and the tab (Office custom UI,
[MS-CUSTOMUI]) are written here. The macros come from vbaProject.bin: the VBA project PowerPoint itself saved after
ReactioPowerPoint.bas was imported into an empty presentation (PowerPoint for Mac: Tools > Macro > Visual Basic Editor >
File > Import File, then File > Save As > PowerPoint Macro-enabled Presentation; vbaProject.bin is ppt/vbaProject.bin of
that file: PowerPoint for Mac cannot save an add-in itself). The project is read only to check that it still holds
ReactioPowerPoint.bas, line for line; after changing ReactioPowerPoint.bas, import it again and replace vbaProject.bin.

usage: python3 make_ppam.py [out.ppam]      (needs Python 3 with Pillow for the button pictures)
"""
import io, math, os, sys, zipfile

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, os.path.join(HERE, '..', 'word-addin'))
from make_dotm import module_source, icons as word_icons  # [MS-CFB] and [MS-OVBA] reading, and the Word tab's pictures

def icons():
    from PIL import Image, ImageDraw
    res = dict(word_icons())
    S, ink, acc = 256, (40, 44, 52, 255), (37, 99, 235, 255)
    def hexagon(d, cx, cy, r, w, col):
        pts = [(cx + r * math.cos(math.radians(90 + 60 * k)), cy + r * math.sin(math.radians(90 + 60 * k))) for k in range(7)]
        d.line(pts, fill=col, width=w, joint='curve')
    # the drawing style of every structure: a slide with a thick ring on it, and a brush
    im = Image.new('RGBA', (S, S)); d = ImageDraw.Draw(im)
    d.rounded_rectangle((14, 40, 200, 180), 14, outline=ink, width=10)
    hexagon(d, 96, 110, 44, 16, ink)
    d.polygon([(150, 236), (224, 128), (246, 144), (172, 250)], fill=acc); d.ellipse((132, 214, 170, 252), fill=ink)
    b = io.BytesIO(); im.resize((64, 64), Image.LANCZOS).save(b, 'PNG'); res['rdStyle'] = b.getvalue()
    return res

CUSTOM_UI = '''<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<customUI xmlns="http://schemas.microsoft.com/office/2006/01/customui" onLoad="RD_Load">
  <ribbon>
    <tabs>
      <tab id="rdTab" label="Reactio Draw">
        <group id="rdNumbers" label="Compound numbers">
          <box id="rdStyleBox" boxStyle="vertical">
            <comboBox id="rdFmt" label="Style" sizeString="SI-{n}xx" getText="RD_FmtText" onChange="RD_FmtChange"
              screentip="Style of the numbers" supertip="How the numbers of this presentation look: {n} gives 1, 2, 3; S{n} gives S1, S2, S3; any text with {n} in it. Kept in the presentation.">
              <item id="rdFmt1" label="{n}"/>
              <item id="rdFmt2" label="S{n}"/>
              <item id="rdFmt3" label="({n})"/>
            </comboBox>
            <editBox id="rdStart" label="From" sizeString="0000" getText="RD_StartText" onChange="RD_StartChange"
              screentip="First number" supertip="The number the first compound gets (1 when left empty). Kept in the presentation."/>
          </box>
          <box id="rdTickBox" boxStyle="vertical">
            <checkBox id="rdBoldText" label="Bold in text" getPressed="RD_TickState" onAction="RD_TickSet"
              screentip="Bold numbers in the text" supertip="The numbers in the text of the slides bold, whatever the mark is written in. Kept in the presentation."/>
            <checkBox id="rdBoldDraw" label="Bold in drawings" getPressed="RD_TickState" onAction="RD_TickSet"
              screentip="Bold numbers in the drawings" supertip="The numbers in Reactio Draw drawings bold, whatever the mark is written in. Kept in the presentation."/>
            <checkBox id="rdHidden" label="Hidden slides" getPressed="RD_TickState" onAction="RD_TickSet"
              screentip="Count hidden slides" supertip="Ticked: compounds on hidden slides get numbers too, in their turn. Not ticked: hidden slides are left out of the count. Kept in the presentation."/>
          </box>
          <button id="rdNumber" label="Number compounds" size="large" image="rdNumber" onAction="RD_Number"
            screentip="Number compounds" supertip="Numbers the compounds from their marks, in the text of the slides and in Reactio Draw drawings, slide by slide, each from top to bottom and left to right: [[aldehyde]] 7, [[aldehyde.OMe.letter]] 7a. The presentation is saved, numbered and opened again; the version before is kept in Reactio Draw's folder."/>
          <button id="rdMarks" label="Show marks" size="large" image="rdMarks" onAction="RD_ShowMarks"
            screentip="Show marks" supertip="Shows the marks ([[aldehyde]]) instead of the numbers, to see which mark to write. Number compounds puts the numbers back."/>
          <button id="rdUnmark" label="Remove marks" size="large" image="rdUnmark" onAction="RD_Unmark"
            screentip="Remove marks" supertip="Makes a copy of the presentation with the numbers as plain text and no marks left, and opens it. This presentation keeps its marks."/>
          <button id="rdFinal" label="Final copy" size="large" image="rdFinal" onAction="RD_Final"
            screentip="Final copy" supertip="Makes a copy to send: numbers as plain text, no marks, and plain pictures without Reactio Draw data; opens it. This presentation keeps its marks and drawings."/>
        </group>
        <group id="rdLook" label="Drawing style">
          <dropDown id="rdStyle" label="Style" getItemCount="RD_StyleCount" getItemLabel="RD_StyleLabel" getSelectedItemIndex="RD_StyleIndex" onAction="RD_StyleChange"
            screentip="Drawing style" supertip="The style every Reactio Draw drawing of this presentation is drawn in by Apply to all: Presentation (thick bonds, arrows a little thinner), ACS for slides, or a journal style. Kept in the presentation."/>
          <button id="rdStyleAll" label="Apply to all" size="large" image="rdStyle" onAction="RD_StyleApply"
            screentip="Apply to all drawings" supertip="Draws every Reactio Draw drawing of the presentation again in the style chosen; the pictures grow or shrink with the drawings, about their middle. The presentation is saved and opened again; the version before is kept in Reactio Draw's folder."/>
        </group>
        <group id="rdDrawing" label="Drawing">
          <button id="rdEdit" label="Edit drawing" size="large" image="rdEdit" onAction="RD_Edit"
            screentip="Edit drawing" supertip="Opens the selected drawing in Reactio Draw. On a Mac, Save there and press Update to put it back in its place; on Windows a Reactio Draw object updates itself."/>
          <button id="rdUpdate" label="Update" size="large" image="rdUpdate" onAction="RD_Update"
            screentip="Update from Reactio Draw" supertip="Puts drawings saved in Reactio Draw back in place of their pictures (Mac)."/>
        </group>
        <group id="rdPres" label="Reactio Draw">
          <button id="rdOpen" label="Open in Reactio Draw" size="large" image="rdOpen" onAction="RD_Open"
            screentip="Open in Reactio Draw" supertip="Opens all structures of the presentation on one sheet in Reactio Draw."/>
          <button id="rdCdxml" label="Export to CDXML" size="large" image="rdCdxml" onAction="RD_Cdxml"
            screentip="Export to CDXML" supertip="Saves all structures of the presentation in one CDXML file next to it, one under another."/>
          <button id="rdPlain" label="Plain pictures" size="large" image="rdPlain" onAction="RD_Plain"
            screentip="Plain pictures" supertip="Makes a copy of the presentation with plain pictures, without Reactio Draw data, and opens it."/>
        </group>
      </tab>
    </tabs>
  </ribbon>
</customUI>
'''

P = 'http://schemas.openxmlformats.org/presentationml/2006/main'
A = 'http://schemas.openxmlformats.org/drawingml/2006/main'
RN = 'http://schemas.openxmlformats.org/officeDocument/2006/relationships'
RT = 'http://schemas.openxmlformats.org/officeDocument/2006/relationships/'
XML = '<?xml version="1.0" encoding="UTF-8" standalone="yes"?>'
RELS = XML + '<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">'
SPTREE = ('<p:spTree><p:nvGrpSpPr><p:cNvPr id="1" name=""/><p:cNvGrpSpPr/><p:nvPr/></p:nvGrpSpPr><p:grpSpPr><a:xfrm>'
          '<a:off x="0" y="0"/><a:ext cx="0" cy="0"/><a:chOff x="0" y="0"/><a:chExt cx="0" cy="0"/></a:xfrm></p:grpSpPr></p:spTree>')
# the theme: the least PowerPoint asks for (twelve colours, two fonts, three of each fill, line and effect style)
THEME = (XML + '<a:theme xmlns:a="%s" name="Office Theme"><a:themeElements><a:clrScheme name="Office">' % A +
         '<a:dk1><a:sysClr val="windowText" lastClr="000000"/></a:dk1><a:lt1><a:sysClr val="window" lastClr="FFFFFF"/></a:lt1>'
         + ''.join('<a:%s><a:srgbClr val="%s"/></a:%s>' % (k, v, k) for k, v in (
             ('dk2', '44546A'), ('lt2', 'E7E6E6'), ('accent1', '4472C4'), ('accent2', 'ED7D31'), ('accent3', 'A5A5A5'),
             ('accent4', 'FFC000'), ('accent5', '5B9BD5'), ('accent6', '70AD47'), ('hlink', '0563C1'), ('folHlink', '954F72'))) +
         '</a:clrScheme><a:fontScheme name="Office"><a:majorFont><a:latin typeface="Calibri Light"/><a:ea typeface=""/><a:cs typeface=""/></a:majorFont>'
         '<a:minorFont><a:latin typeface="Calibri"/><a:ea typeface=""/><a:cs typeface=""/></a:minorFont></a:fontScheme>'
         '<a:fmtScheme name="Office"><a:fillStyleLst>' + '<a:solidFill><a:schemeClr val="phClr"/></a:solidFill>' * 3 + '</a:fillStyleLst>'
         '<a:lnStyleLst>' + ''.join('<a:ln w="%d"><a:solidFill><a:schemeClr val="phClr"/></a:solidFill></a:ln>' % w for w in (6350, 12700, 19050)) + '</a:lnStyleLst>'
         '<a:effectStyleLst>' + '<a:effectStyle><a:effectLst/></a:effectStyle>' * 3 + '</a:effectStyleLst>'
         '<a:bgFillStyleLst>' + '<a:solidFill><a:schemeClr val="phClr"/></a:solidFill>' * 3 + '</a:bgFillStyleLst></a:fmtScheme>'
         '</a:themeElements></a:theme>')

def build(out):
    vba = open(os.path.join(HERE, 'vbaProject.bin'), 'rb').read()
    norm = lambda t: [l.rstrip().lower() for l in t.replace('\r\n', '\n').replace('\r', '\n').split('\n') if l.strip()]
    bas = open(os.path.join(HERE, 'ReactioPowerPoint.bas'), encoding='utf-8').read()
    # PowerPoint for Mac reads an imported module as Mac Roman: anything past ASCII would come out garbled
    if any(ord(ch) > 127 for ch in bas):
        sys.exit('ReactioPowerPoint.bas has characters past ASCII: PowerPoint would garble them; write them in ASCII')
    if norm(module_source(vba, 'ReactioPowerPoint')) != norm(bas):
        sys.exit('vbaProject.bin does not hold the current ReactioPowerPoint.bas: import it in PowerPoint again (see the notes at the top of make_ppam.py)')
    ic = icons()
    ns = 'xmlns:a="%s" xmlns:r="%s" xmlns:p="%s"' % (A, RN, P)
    parts = {
        '[Content_Types].xml': XML + '<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">'
            '<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/>'
            '<Default Extension="png" ContentType="image/png"/><Default Extension="bin" ContentType="application/vnd.ms-office.vbaProject"/>'
            '<Override PartName="/ppt/presentation.xml" ContentType="application/vnd.ms-powerpoint.addin.macroEnabled.main+xml"/>'
            '<Override PartName="/ppt/slideMasters/slideMaster1.xml" ContentType="application/vnd.openxmlformats-officedocument.presentationml.slideMaster+xml"/>'
            '<Override PartName="/ppt/slideLayouts/slideLayout1.xml" ContentType="application/vnd.openxmlformats-officedocument.presentationml.slideLayout+xml"/>'
            '<Override PartName="/ppt/theme/theme1.xml" ContentType="application/vnd.openxmlformats-officedocument.theme+xml"/>'
            '<Override PartName="/docProps/core.xml" ContentType="application/vnd.openxmlformats-package.core-properties+xml"/>'
            '<Override PartName="/docProps/app.xml" ContentType="application/vnd.openxmlformats-officedocument.extended-properties+xml"/></Types>',
        '_rels/.rels': RELS + '<Relationship Id="rId1" Type="%sofficeDocument" Target="ppt/presentation.xml"/>' % RT +
            '<Relationship Id="rId2" Type="http://schemas.openxmlformats.org/package/2006/relationships/metadata/core-properties" Target="docProps/core.xml"/>'
            '<Relationship Id="rId3" Type="%sextended-properties" Target="docProps/app.xml"/>' % RT +
            '<Relationship Id="rdUI" Type="http://schemas.microsoft.com/office/2006/relationships/ui/extensibility" Target="customUI/customUI.xml"/></Relationships>',
        'docProps/core.xml': XML + '<cp:coreProperties xmlns:cp="http://schemas.openxmlformats.org/package/2006/metadata/core-properties" '
            'xmlns:dc="http://purl.org/dc/elements/1.1/"><dc:title>Reactio Draw for PowerPoint</dc:title><dc:creator>Pavel Sakharov</dc:creator></cp:coreProperties>',
        'docProps/app.xml': XML + '<Properties xmlns="http://schemas.openxmlformats.org/officeDocument/2006/extended-properties"><Application>Microsoft Office PowerPoint</Application></Properties>',
        'ppt/presentation.xml': XML + '<p:presentation %s><p:sldMasterIdLst><p:sldMasterId id="2147483648" r:id="rId1"/></p:sldMasterIdLst>' % ns +
            '<p:sldSz cx="12192000" cy="6858000"/><p:notesSz cx="6858000" cy="9144000"/></p:presentation>',
        'ppt/_rels/presentation.xml.rels': RELS + '<Relationship Id="rId1" Type="%sslideMaster" Target="slideMasters/slideMaster1.xml"/>' % RT +
            '<Relationship Id="rId2" Type="%stheme" Target="theme/theme1.xml"/>' % RT +
            '<Relationship Id="rId3" Type="http://schemas.microsoft.com/office/2006/relationships/vbaProject" Target="vbaProject.bin"/></Relationships>',
        'ppt/slideMasters/slideMaster1.xml': XML + '<p:sldMaster %s><p:cSld>%s</p:cSld>' % (ns, SPTREE) +
            '<p:clrMap bg1="lt1" tx1="dk1" bg2="lt2" tx2="dk2" accent1="accent1" accent2="accent2" accent3="accent3" accent4="accent4" accent5="accent5" accent6="accent6" hlink="hlink" folHlink="folHlink"/>'
            '<p:sldLayoutIdLst><p:sldLayoutId id="2147483649" r:id="rId1"/></p:sldLayoutIdLst></p:sldMaster>',
        'ppt/slideMasters/_rels/slideMaster1.xml.rels': RELS + '<Relationship Id="rId1" Type="%sslideLayout" Target="../slideLayouts/slideLayout1.xml"/>' % RT +
            '<Relationship Id="rId2" Type="%stheme" Target="../theme/theme1.xml"/></Relationships>' % RT,
        'ppt/slideLayouts/slideLayout1.xml': XML + '<p:sldLayout %s type="blank" preserve="1"><p:cSld name="Blank">%s</p:cSld><p:clrMapOvr><a:masterClrMapping/></p:clrMapOvr></p:sldLayout>' % (ns, SPTREE),
        'ppt/slideLayouts/_rels/slideLayout1.xml.rels': RELS + '<Relationship Id="rId1" Type="%sslideMaster" Target="../slideMasters/slideMaster1.xml"/></Relationships>' % RT,
        'ppt/theme/theme1.xml': THEME,
        'ppt/vbaProject.bin': vba,
        'customUI/customUI.xml': CUSTOM_UI,
        'customUI/_rels/customUI.xml.rels': RELS + ''.join('<Relationship Id="%s" Type="%simage" Target="images/%s.png"/>' % (k, RT, k) for k in ic) + '</Relationships>',
    }
    for k, v in ic.items(): parts['customUI/images/%s.png' % k] = v
    with zipfile.ZipFile(out, 'w', zipfile.ZIP_DEFLATED) as z:
        for name, data in parts.items():
            zi = zipfile.ZipInfo(name, (2026, 1, 1, 0, 0, 0)); zi.compress_type = zipfile.ZIP_DEFLATED
            z.writestr(zi, data if isinstance(data, bytes) else data.encode('utf-8'))

if __name__ == '__main__':
    out = sys.argv[1] if len(sys.argv) > 1 else os.path.join(HERE, 'Reactio Draw.ppam')
    build(out)
    print('wrote', out)
