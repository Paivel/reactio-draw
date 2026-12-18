Attribute VB_Name = "ReactioPowerPoint"
' Reactio Draw tab in PowerPoint (Windows and Mac). Its buttons run Reactio Draw on the saved presentation:
'   Number compounds      numbers the compounds from their marks ([[key]] 7, [[key.sub.letter]] 7a, [[key.sub.num]] 7.1),
'                         in the text of the slides and in Reactio Draw drawings, slide by slide, each slide from top to
'                         bottom and left to right; hidden slides are left out unless Hidden slides is ticked. The
'                         presentation is closed, numbered and opened again; the version before is kept beside Reactio
'                         Draw's files (Mac: Office's Reactio Draw folder; Windows: the TEMP folder)
'   Show marks            the same with the marks shown instead of the numbers, to see which key is which
'   Style, From, Bold     how the numbers look ({n}, S{n}, ...), the first one, and bold in the text or the drawings, kept
'                         in the presentation as its tags RDFORMAT, RDSTART, RDBOLDTEXT, RDBOLDDRAW
'   Remove marks          a copy with the numbers as plain text and no marks left, opened in PowerPoint
'   Final copy            the same with plain pictures too: the copy to send
'   Drawing style         every Reactio Draw drawing of the presentation drawn again in a style (Presentation: thick
'                         bonds, arrows a little thinner); the pictures grow or shrink with the drawings, about their
'                         middle; the style chosen is kept in the presentation (tag RDSTYLE)
'   Edit drawing          the selected drawing in Reactio Draw (Mac); Save there, then Update puts it back in its place.
'                         On Windows a Reactio Draw object opens with a double-click
'   Update                puts drawings saved in Reactio Draw back in place of their pictures (Mac)
'   Open in Reactio Draw  all structures of the presentation on one sheet in Reactio Draw
'   Export to CDXML       all structures of the presentation in one CDXML file next to it
'   Plain pictures        a copy with plain pictures and no Reactio Draw data, opened in PowerPoint
' Reactio Draw (c) 2026 Pavel Sakharov. This Source Code Form is subject to the terms of the Mozilla
' Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at
' https://mozilla.org/MPL/2.0/.
Option Explicit

Private Const TTL As String = "Reactio Draw"
Private RDRibbon As Object   ' the tab, to show the settings of the presentation in front
Private Const NSTY As Long = 8

' ---------- the tab ----------
Public Sub RD_Load(ribbon As Object)
    Set RDRibbon = ribbon
End Sub

' the boxes show the presentation in front: redrawn when a button is pressed (PowerPoint has no timer for macros)
Private Sub Refresh()
    On Error Resume Next
    If Not RDRibbon Is Nothing Then RDRibbon.Invalidate
End Sub

' ---------- the presentation's file ----------

' the presentation in front: saved, on this computer, as .pptx; "" (with a message) otherwise
Private Function PresPath() As String
    Dim p As Object
    If Presentations.Count = 0 Then
        MsgBox "Open a presentation first.", vbInformation, TTL
        Exit Function
    End If
    Set p = ActivePresentation
    If p.Path = "" Then
        MsgBox "Save the presentation first (as a PowerPoint presentation, .pptx).", vbInformation, TTL
        Exit Function
    End If
    If InStr(p.FullName, "://") > 0 Then
        MsgBox "This presentation is stored online. Save a copy on this computer, then try again.", vbInformation, TTL
        Exit Function
    End If
    If LCase$(Right$(p.FullName, 5)) <> ".pptx" Then
        MsgBox "Reactio Draw reads presentations saved as .pptx. Save the presentation as .pptx, then try again.", vbInformation, TTL
        Exit Function
    End If
    If Not p.Saved Then
        On Error Resume Next
        p.Save
        If Err.Number <> 0 Then
            MsgBox "PowerPoint could not save the presentation (" & Err.Description & "). Save it, then try again.", vbExclamation, TTL
            Exit Function
        End If
        On Error GoTo 0
    End If
    PresPath = p.FullName
End Function

' a file beside the presentation: its name with " (what).pptx" in place of ".pptx"
Private Function Beside(p As String, what As String, ext As String) As String
    Beside = Left$(p, Len(p) - 5) & what & ext
End Function

' ---------- settings kept in the presentation (tags) ----------
Private Function PTag(nm As String) As String
    On Error Resume Next
    If Presentations.Count = 0 Then Exit Function
    PTag = ActivePresentation.Tags(nm)
End Function

' an empty value takes the tag away
Private Sub SetPTag(nm As String, v As String)
    On Error Resume Next
    If Presentations.Count = 0 Then Exit Sub
    If v = "" Then
        ActivePresentation.Tags.Delete nm
    Else
        ActivePresentation.Tags.Add nm, v
    End If
End Sub

Public Sub RD_FmtText(control As Object, ByRef txt)
    txt = PTag("RDFORMAT")
    If txt = "" Then txt = "{n}"
End Sub

Public Sub RD_FmtChange(control As Object, txt As String)
    txt = Trim$(txt)
    If txt <> "" And InStr(txt, "{n}") = 0 Then
        MsgBox "Write {n} where the number goes: {n}, S{n}, ({n}).", vbInformation, TTL
        Refresh
        Exit Sub
    End If
    If txt = "{n}" Then txt = ""
    SetPTag "RDFORMAT", txt
End Sub

Public Sub RD_StartText(control As Object, ByRef txt)
    txt = PTag("RDSTART")
End Sub

Public Sub RD_StartChange(control As Object, txt As String)
    txt = Trim$(txt)
    If txt <> "" And Not (txt Like "#*" And Not txt Like "*[!0-9]*") And Not (Len(txt) = 1 And LCase$(txt) Like "[a-z]") Then
        MsgBox "The first number: 1, 5, 12 (or a letter: a, b).", vbInformation, TTL
        Refresh
        Exit Sub
    End If
    If txt = "1" Then txt = ""
    SetPTag "RDSTART", txt
End Sub

' Bold in text, Bold in drawings, Hidden slides: ticks kept in the presentation
Public Sub RD_TickState(control As Object, ByRef pressed)
    pressed = (PTag(TickTag(control)) = "1")
End Sub

Public Sub RD_TickSet(control As Object, pressed As Boolean)
    If pressed Then SetPTag TickTag(control), "1" Else SetPTag TickTag(control), ""
End Sub

Private Function TickTag(control As Object) As String
    If control.ID = "rdBoldText" Then TickTag = "RDBOLDTEXT"
    If control.ID = "rdBoldDraw" Then TickTag = "RDBOLDDRAW"
    If control.ID = "rdHidden" Then TickTag = "RDHIDDEN"
End Function

' the options Reactio Draw is given for the numbers of this presentation
Private Function NumOpts() As String
    Dim o As String
    If PTag("RDFORMAT") <> "" Then o = o & " --number " & Q(PTag("RDFORMAT"))
    If PTag("RDSTART") <> "" Then o = o & " --start " & Q(PTag("RDSTART"))
    If PTag("RDBOLDTEXT") = "1" Then o = o & " --bold-text"
    If PTag("RDBOLDDRAW") = "1" Then o = o & " --bold-draw"
    If PTag("RDHIDDEN") = "1" Then o = o & " --hidden"
    NumOpts = o
End Function

Private Function Q(s As String) As String
    Q = """" & Replace(s, """", "") & """"
End Function

' ---------- drawing style: the styles' names and Reactio Draw's own names for them ----------
Private Function StyKey(i As Long) As String
    StyKey = Split("present,acsslides,journal,nature,rsc,angew,synth,screen", ",")(i)
End Function

Private Function StyName(i As Long) As String
    StyName = Split("Presentation,ACS for slides,ACS,Nature,RSC,Angewandte,Synthesis / Synlett,Large (screen)", ",")(i)
End Function

Public Sub RD_StyleCount(control As Object, ByRef n)
    n = NSTY
End Sub

Public Sub RD_StyleLabel(control As Object, index As Integer, ByRef label)
    label = StyName(CLng(index))
End Sub

Public Sub RD_StyleIndex(control As Object, ByRef index)
    Dim i As Long, k As String
    k = PTag("RDSTYLE")
    index = 0
    For i = 0 To NSTY - 1
        If StyKey(i) = k Then index = i
    Next i
End Sub

Public Sub RD_StyleChange(control As Object, id As String, index As Integer)
    If index = 0 Then SetPTag "RDSTYLE", "" Else SetPTag "RDSTYLE", StyKey(CLng(index))
End Sub

Public Sub RD_StyleApply(control As Object)
    Dim k As String
    k = PTag("RDSTYLE")
    If k = "" Then k = "present"
    InPlace "pptx-style", " --style " & k, "Every Reactio Draw drawing is drawn again in the style chosen."
End Sub

' ---------- compound numbers ----------
Public Sub RD_Number(control As Object)
    InPlace "pptx-number", NumOpts(), ""
End Sub

Public Sub RD_ShowMarks(control As Object)
    InPlace "pptx-number", NumOpts() & " --marks", ""
End Sub

Public Sub RD_Unmark(control As Object)
    Dim p As String
    p = PresPath()
    If p = "" Then Exit Sub
    Copy "pptx-number", p, Beside(p, " (no marks)", ".pptx"), NumOpts() & " --strip"
End Sub

Public Sub RD_Final(control As Object)
    Dim p As String
    p = PresPath()
    If p = "" Then Exit Sub
    Copy "pptx-clean", p, Beside(p, " (final)", ".pptx"), NumOpts() & " --strip"
End Sub

Public Sub RD_Plain(control As Object)
    Dim p As String
    p = PresPath()
    If p = "" Then Exit Sub
    Copy "pptx-clean", p, Beside(p, " (plain)", ".pptx"), ""
End Sub

Public Sub RD_Cdxml(control As Object)
    Dim p As String, o As String
    Refresh
    p = PresPath()
    If p = "" Then Exit Sub
    o = Beside(p, "", ".cdxml")
    If RunRD("convert", p, o, "") <> "" Then Exit Sub
    MsgBox "All structures of the presentation, one under another, are saved in" & vbCr & o, vbInformation, TTL
End Sub

Public Sub RD_Open(control As Object)
    Dim p As String
    Refresh
    p = PresPath()
    If p = "" Then Exit Sub
    RunRD "open", p, "", ""
End Sub

' a command that changes the presentation itself: it is saved, Reactio Draw makes the new one beside its own files, the
' presentation is closed, the new one takes its place (the one before is kept) and it is opened again on the same slide
Private Sub InPlace(cmd As String, opts As String, done As String)
    Dim p As String, t As String, r As String, sl As Long
    Refresh
    p = PresPath()
    If p = "" Then Exit Sub
    t = WorkFile()
    If t = "" Then Exit Sub
    r = RunRD(cmd, p, t, opts)
    If r <> "" Then Exit Sub
    On Error Resume Next
    sl = ActiveWindow.View.Slide.SlideIndex
    Err.Clear
    ActivePresentation.Close
    If Err.Number <> 0 Then
        MsgBox "PowerPoint did not close the presentation, so the change was not made. Try again.", vbExclamation, TTL
        Exit Sub
    End If
    On Error GoTo 0
    If RunRD("replace", p, t, "") <> "" Then
        Presentations.Open p
        Exit Sub
    End If
    On Error Resume Next
    Presentations.Open p
    If Err.Number <> 0 Then
        MsgBox "The presentation is ready but PowerPoint could not open it again: open it yourself." & vbCr & p, vbInformation, TTL
        Exit Sub
    End If
    If sl > 0 Then ActiveWindow.View.GotoSlide sl
    On Error GoTo 0
    If done <> "" Then MsgBox done, vbInformation, TTL
End Sub

' a copy beside the presentation, opened in PowerPoint (on a Mac the helper opens it: PowerPoint may not open a new file
' by itself there)
Private Sub Copy(cmd As String, p As String, o As String, opts As String)
    Refresh
    If RunRD(cmd, p, o, opts) <> "" Then Exit Sub
#If Mac Then
    AskHelper "ppt-open", o, ""
#Else
    On Error Resume Next
    Presentations.Open o
    If Err.Number <> 0 Then MsgBox "The copy is saved:" & vbCr & o, vbInformation, TTL
#End If
End Sub

' ---------- editing one drawing ----------

' the picture or object that is selected (one click on it)
Private Function SelectedShape() As Object
    On Error Resume Next
    If ActiveWindow.Selection.Type = 2 Then Set SelectedShape = ActiveWindow.Selection.ShapeRange(1)
End Function

' a Reactio Draw drawing: a picture with the drawing in its alt text (Mac), or a Reactio Draw object (Windows)
Private Function IsRD(s As Object) As Boolean
    Dim a As String, p As String
    On Error Resume Next
    a = s.AlternativeText
    p = s.OLEFormat.ProgID
    On Error GoTo 0
    IsRD = InStr(a, "RDRAW1:") > 0 Or InStr(p, "ReactioDraw") > 0
End Function

' the id that ties a picture to its drawing open in Reactio Draw: [RD:...] at the end of its alt text (an id that is not
' 1 to 64 letters, digits, _ or -, as Reactio Draw accepts, is replaced by a new one)
Private Function DrawingId(s As Object) As String
    Dim a As String, i As Long, j As Long, id As String
    a = s.AlternativeText
    i = InStr(a, "[RD:")
    If i > 0 Then
        j = InStr(i, a, "]")
        If j > i Then
            id = Mid$(a, i + 4, j - i - 4)
            If Len(id) >= 1 And Len(id) <= 64 And Not id Like "*[!A-Za-z0-9_-]*" Then DrawingId = id: Exit Function
            a = Left$(a, i - 1) & Mid$(a, j + 1)
        End If
    End If
    Randomize
    DrawingId = Format$(Now, "yymmddhhnnss") & CStr(Int(Rnd * 9000) + 1000)
    s.AlternativeText = a & " [RD:" & DrawingId & "]"
End Function

Public Sub RD_Edit(Optional control As Object)
    Dim s As Object
    Set s = SelectedShape()
    If s Is Nothing Then
        MsgBox "Click a Reactio Draw picture once to select it, then press Edit.", vbInformation, TTL
        Exit Sub
    End If
    If Not IsRD(s) Then
        MsgBox "This picture has no Reactio Draw drawing in it.", vbInformation, TTL
        Exit Sub
    End If
#If Mac Then
    RunRD "edit", DrawingId(s), s.AlternativeText, ""
#Else
    On Error Resume Next
    s.OLEFormat.DoVerb 1
    If Err.Number <> 0 Then MsgBox "Double-click the Reactio Draw object to edit it.", vbInformation, TTL
#End If
End Sub

' for keys and the Macros list: PowerPoint lists only macros without arguments
Public Sub ReactioDrawEdit()
    RD_Edit Nothing
End Sub

Public Sub ReactioDrawUpdate()
    RD_Update Nothing
End Sub

' drawings saved in Reactio Draw go back in place of their pictures
Public Sub RD_Update(Optional control As Object)
#If Mac Then
    Dim list As String, ids() As String, i As Long, n As Long, xdir As String
    list = AskHelper("pending", "", "")
    If Left$(list, 13) = "Reactio Draw " Then MsgBox list, vbExclamation, TTL: Exit Sub
    If list = "" Then
        If Not control Is Nothing Then MsgBox "No drawings are waiting: edit one with Edit, then Save in Reactio Draw.", vbInformation, TTL
        Exit Sub
    End If
    xdir = AskHelper("dir", "", "")
    ids = Split(list, vbTab)
    For i = LBound(ids) To UBound(ids)
        If ids(i) <> "" Then
            If PutBack(ids(i), AskHelper("tag", ids(i), ""), xdir) Then n = n + 1: AskHelper "done", ids(i), ""
        End If
    Next i
#Else
    MsgBox "On Windows a Reactio Draw object updates itself: double-click it, edit, and save.", vbInformation, TTL
#End If
End Sub

' the picture with this id, on any slide of an open presentation, replaced by the new one about the same middle, as
' much bigger or smaller as the drawing got (Reactio Draw writes "RDSIZE <width ratio> <height ratio>" on the first line
' of the tag file), in the same place among the shapes of its slide
Private Function PutBack(wid As String, tag As String, xdir As String) As Boolean
    Dim pr As Object, sl As Object, s As Object, n As Object, key As String, i As Long, p() As String
    Dim rw As Single, rh As Single, w As Single, h As Single, cx As Single, cy As Single, z As Long
    key = "[RD:" & wid & "]"
    If Left$(tag, 7) = "RDSIZE " Then
        i = InStr(tag, vbLf): If i = 0 Then i = InStr(tag, vbCr)
        If i > 0 Then
            p = Split(Trim$(Mid$(tag, 8, i - 8)), " ")
            If UBound(p) >= 1 Then rw = Val(p(0)): rh = Val(p(1))
            tag = Mid$(tag, i + 1)
            Do While Left$(tag, 1) = vbLf Or Left$(tag, 1) = vbCr: tag = Mid$(tag, 2): Loop
        End If
    End If
    If InStr(tag, "RDRAW1:") = 0 Then Exit Function
    For Each pr In Presentations
        For Each sl In pr.Slides
            For Each s In sl.Shapes
                If InStr(s.AlternativeText, key) > 0 Then
                    w = s.Width: h = s.Height
                    If rw > 0 Then w = w * rw
                    If rh > 0 Then h = h * rh
                    cx = s.Left + s.Width / 2: cy = s.Top + s.Height / 2
                    z = s.ZOrderPosition
                    Set n = Nothing
                    On Error Resume Next
                    Set n = sl.Shapes.AddPicture(xdir & wid & ".svg", False, True, cx - w / 2, cy - h / 2, w, h)
                    If n Is Nothing Then Err.Clear: Set n = sl.Shapes.AddPicture(xdir & wid & ".png", False, True, cx - w / 2, cy - h / 2, w, h)
                    On Error GoTo 0
                    If n Is Nothing Then
                        MsgBox "PowerPoint could not insert the new picture.", vbExclamation, TTL
                        Exit Function
                    End If
                    n.AlternativeText = tag & " " & key
                    n.Name = s.Name
                    s.Delete
                    Do While n.ZOrderPosition > z
                        n.ZOrder 3
                    Loop
                    PutBack = True
                    Exit Function
                End If
            Next s
        Next sl
    Next pr
    MsgBox "The picture this drawing came from is not on a slide of an open presentation (or it is in a group: ungroup it). Open that presentation, then press Update.", vbInformation, TTL
End Function

' ---------- running Reactio Draw ----------

#If Mac Then
' PowerPoint on a Mac may run other programs only through a script in ~/Library/Application Scripts/com.microsoft.Powerpoint;
' it runs the helper compiled (ReactioDraw.scpt, made by the installer): the same script as text it does not run
Private Function AskHelper(cmd As String, a As String, b As String, Optional c As String = "") As String
    Dim e As String
    On Error Resume Next
    AskHelper = AppleScriptTask("ReactioDraw.scpt", "rd", cmd & vbTab & a & vbTab & b & vbTab & c)
    If Err.Number <> 0 Then
        Err.Clear
        AskHelper = AppleScriptTask("ReactioDraw.applescript", "rd", cmd & vbTab & a & vbTab & b & vbTab & c)
    End If
    If Err.Number <> 0 Then
        e = Err.Description
        AskHelper = "Reactio Draw is not connected to PowerPoint (" & e & "). Run ""Install PowerPoint tab.command"" from the Reactio Draw folder again."
    End If
End Function

' Office's own folder, where Reactio Draw's files for PowerPoint go (a folder PowerPoint may read)
Private Function WorkFile() As String
    Dim d As String
    d = AskHelper("dir", "", "")
    If Left$(d, 13) = "Reactio Draw " Then MsgBox d, vbExclamation, TTL: Exit Function
    WorkFile = d & "presentation.pptx"
End Function

' "" when all went well; otherwise the message, shown
Private Function RunRD(cmd As String, p As String, o As String, opts As String) As String
    Dim r As String
    r = AskHelper(cmd, p, o, opts)
    If r <> "" Then MsgBox r, vbExclamation, TTL
    RunRD = r
End Function
#Else
Private Function WorkFile() As String
    WorkFile = Environ$("TEMP") & "\ReactioDraw presentation.pptx"
End Function

' ReactioDraw.exe writes its folder (and its own path) here when it starts; "" when all went well, else the message, shown
Private Function RunRD(cmd As String, p As String, o As String, opts As String) As String
    Dim f As String, sh As Object, code As Long, m As String
    f = GetSetting("ReactioDraw", "App", "Folder", "")
    If f = "" Then m = "Reactio Draw was not found. Start ReactioDraw.exe once: it connects itself to PowerPoint."
    If m = "" And Dir$(f & "\reactio.exe") = "" Then m = "Reactio Draw was not found in " & f & ". Start ReactioDraw.exe once from its new folder."
    If m <> "" Then
        MsgBox m, vbExclamation, TTL
        RunRD = m
        Exit Function
    End If
    Set sh = CreateObject("WScript.Shell")
    If cmd = "open" Then
        sh.Run """" & GetSetting("ReactioDraw", "App", "Exe", f & "\ReactioDraw.exe") & """ """ & p & """", 1, False
        Exit Function
    End If
    If cmd = "replace" Then
        ' the presentation before is kept in TEMP; the new one takes its place
        On Error Resume Next
        FileCopy p, Environ$("TEMP") & "\ReactioDraw presentation before.pptx"
        Err.Clear
        FileCopy o, p
        If Err.Number <> 0 Then m = "The new presentation could not take the place of the old one (" & Err.Description & ")."
        Kill o
        On Error GoTo 0
        If m <> "" Then MsgBox m, vbExclamation, TTL: RunRD = m
        Exit Function
    End If
    If cmd = "edit" Then Exit Function
    If Dir$(o) <> "" Then Kill o
    code = sh.Run("""" & f & "\reactio.exe"" " & cmd & " """ & p & """ -o """ & o & """" & opts, 0, True)
    If code <> 0 Then
        m = "Reactio Draw could not do this (exit code " & code & ")."
    ElseIf Dir$(o) = "" Then
        If cmd = "pptx-number" Then
            m = "There are no [[key]] marks in this presentation: write [[name]] where a compound's number goes."
        Else
            m = "There are no Reactio Draw drawings in this presentation."
        End If
    End If
    If m <> "" Then MsgBox m, vbInformation, TTL: RunRD = m
End Function
#End If
