-- Reactio Draw tabs in Word, Excel and PowerPoint on a Mac. Their macros may run other programs only through a script in
-- ~/Library/Application Scripts/com.microsoft.Word (or .Excel, .Powerpoint); "Install Word tab.command", "Install Excel
-- tab.command" and "Install PowerPoint tab.command" put this one there.
-- Reactio Draw (c) 2026 Pavel Sakharov. This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0.
-- If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
property appPath : "__APP__"
-- the handler is written |rd| because rd alone is AppleScript's ordinal suffix (3rd); Word calls it as "rd"
-- the call is "command<tab>a<tab>b"; the answer is "" when all went well, a message otherwise
-- (pending, tag and dir answer with what was asked for)

on |rd|(p)
	set AppleScript's text item delimiters to tab
	set parts to text items of p
	set AppleScript's text item delimiters to ""
	set cmd to item 1 of parts
	set src to item 2 of parts
	set out to ""
	if (count of parts) > 2 then set out to item 3 of parts
	set cli to appPath & "/Contents/MacOS/reactio"
	-- drawings edited for Word pass through Office's own folder, which Word can read
	set xdir to (POSIX path of (path to home folder)) & "Library/Group Containers/UBF8T346G9.Office/Reactio Draw/"
	try
		if cmd is "open" then
			do shell script "open -a " & quoted form of appPath & " " & quoted form of src
		else if cmd is "plain" then
			do shell script quoted form of cli & " word-clean " & quoted form of src & " -o " & quoted form of out
			try
				do shell script "test -f " & quoted form of out
			on error
				return "There are no Reactio Draw drawings in this document."
			end try
			do shell script "open -a 'Microsoft Word' " & quoted form of out
		else if cmd is "unmark" or cmd is "final" then
			-- a copy without the compound marks (final: with plain pictures too), opened in Word
			do shell script "rm -f " & quoted form of out
			if cmd is "unmark" then
				do shell script quoted form of cli & " word-number " & quoted form of src & " -o " & quoted form of out & " --strip"
			else
				do shell script quoted form of cli & " word-clean " & quoted form of src & " -o " & quoted form of out & " --strip"
			end if
			try
				do shell script "test -f " & quoted form of out
			on error
				return "There is nothing to take out of this document: no [[key]] marks and no Reactio Draw drawings."
			end try
			do shell script "open -a 'Microsoft Word' " & quoted form of out
		else if cmd is "number-here" or cmd is "marks-here" then
			-- the compounds numbered from their [[key]] marks, in a copy in Reactio Draw's folder: the Word tab puts its text in
			-- place of the open document's (the document itself stays open and as it was saved)
			do shell script "mkdir -p " & quoted form of xdir
			set tmp to xdir & "numbered.docx"
			set opt to ""
			if cmd is "marks-here" then set opt to " --marks"
			do shell script "rm -f " & quoted form of tmp
			do shell script quoted form of cli & " word-number " & quoted form of src & " -o " & quoted form of tmp & opt
			try
				do shell script "test -f " & quoted form of tmp
			on error
				return "There are no [[key]] marks in this document: write [[name]] where a compound's number goes."
			end try
		else if cmd is "number" or cmd is "marks" then
			-- the compounds numbered from their [[key]] marks, in place: Word has closed the document; the version before
			-- is kept in Reactio Draw's folder
			do shell script "mkdir -p " & quoted form of xdir
			set tmp to xdir & "numbered.docx"
			set opt to ""
			if cmd is "marks" then set opt to " --marks"
			do shell script "rm -f " & quoted form of tmp
			do shell script quoted form of cli & " word-number " & quoted form of src & " -o " & quoted form of tmp & opt
			try
				do shell script "test -f " & quoted form of tmp
			on error
				return "There are no [[key]] marks in this document: write [[name]] where a compound's number goes."
			end try
			do shell script "cp -p " & quoted form of src & " " & quoted form of (xdir & "before numbering.docx") & " && cat " & quoted form of tmp & " > " & quoted form of src & " && rm -f " & quoted form of tmp
		else if cmd is "table" then
			-- Excel's tab: src the SMILES table, out the folder for the pictures and properties, then the options
			set opts to ""
			if (count of parts) > 3 then set opts to item 4 of parts
			do shell script quoted form of cli & " table " & quoted form of src & " -o " & quoted form of out & " " & opts
		else if cmd is "pptx-number" or cmd is "pptx-clean" or cmd is "pptx-style" or cmd is "convert" then
			-- PowerPoint's tab: src the presentation, out the file to write, then the options (read by safeOpts: only the known
			-- ones, each value quoted for the shell)
			set opts to ""
			if (count of parts) > 3 then set opts to item 4 of parts
			do shell script "rm -f " & quoted form of out
			do shell script quoted form of cli & " " & quoted form of cmd & " " & quoted form of src & " -o " & quoted form of out & my safeOpts(opts)
			try
				do shell script "test -f " & quoted form of out
			on error
				if cmd is "pptx-number" then return "There are no [[key]] marks in this presentation: write [[name]] where a compound's number goes."
				return "There are no Reactio Draw drawings in this presentation."
			end try
		else if cmd is "replace" then
			-- PowerPoint has closed the presentation: the new one (out) takes its place; the one before is kept in xdir
			do shell script "cp -p " & quoted form of src & " " & quoted form of (xdir & "presentation before.pptx") & " && cat " & quoted form of out & " > " & quoted form of src & " && rm -f " & quoted form of out
		else if cmd is "ppt-open" then
			do shell script "open -a 'Microsoft PowerPoint' " & quoted form of src
		else if cmd is "cdxml" then
			do shell script quoted form of cli & " convert " & quoted form of src & " -o " & quoted form of out
		else if cmd is "edit" then
			-- src: the picture's id, out: its alt text (the drawing is in it); Reactio Draw opens it in a tab
			if not my plainId(src) then return "Reactio Draw could not do this: the picture's id is not a plain name."
			-- from PowerPoint (in front when its tab asks): .rdppt, so the drawing goes back to PowerPoint, not to Word
			set ext to ".rdword"
			try
				if (POSIX path of (path to frontmost application)) contains "PowerPoint" then set ext to ".rdppt"
			end try
			do shell script "mkdir -p " & quoted form of xdir
			set f to xdir & src & ext
			-- written by the shell (PowerPoint's compiled helper cannot open a file for access: "Parameter error")
			do shell script "printf %s " & quoted form of out & " > " & quoted form of f
			do shell script "open -a " & quoted form of appPath & " " & quoted form of f
		else if cmd is "pending" then
			-- the ids of drawings Reactio Draw has sent back, tab-separated; ones left from ten minutes ago or more (their picture
			-- was not found then) and drawings opened for editing days ago are cleared away first
			return do shell script "cd " & quoted form of xdir & " 2>/dev/null && find . -maxdepth 1 \\( -name '*.tag' -o -name '*.png' -o -name '*.svg' \\) -mmin +10 -delete; find . -maxdepth 1 \\( -name '*.rdword' -o -name '*.rdppt' \\) -mtime +2 -delete; for f in *.tag; do [ -f \"$f\" ] && printf '%s\\t' \"${f%.tag}\"; done; true"
		else if cmd is "tag" then
			if not my plainId(src) then return ""
			return do shell script "cat " & quoted form of (xdir & src & ".tag")
		else if cmd is "dir" then
			do shell script "mkdir -p " & quoted form of xdir
			return xdir
		else if cmd is "done" then
			if not my plainId(src) then return ""
			do shell script "cd " & quoted form of xdir & " && rm -f " & quoted form of (src & ".tag") & " " & quoted form of (src & ".png") & " " & quoted form of (src & ".svg") & " " & quoted form of (src & ".rdword") & " " & quoted form of (src & ".rdppt")
		end if
		return ""
	on error e
		return "Reactio Draw could not do this: " & e
	end try
end |rd|

-- a drawing's id names files in xdir and comes from a picture's alt text: 1 to 64 letters, digits, _ or -, as Reactio
-- Draw itself accepts
on plainId(s)
	if (count of s) < 1 or (count of s) > 64 then return false
	repeat with c in characters of s
		if "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789_-" does not contain (c as text) then return false
	end repeat
	return true
end plainId

-- the options of PowerPoint's tab (--number "S{n}" --start "5" --bold-text …), each value quoted for the shell; anything
-- else is refused (the values come from the presentation's tags, which a presentation from someone else may hold)
on safeOpts(o)
	set toks to {}
	set cur to ""
	set inq to false
	set has to false
	repeat with c in characters of o
		set c to c as text
		if c is "\"" then
			set inq to not inq
			set has to true
		else if c is " " and not inq then
			if has or cur is not "" then set end of toks to cur
			set cur to ""
			set has to false
		else
			set cur to cur & c
		end if
	end repeat
	if has or cur is not "" then set end of toks to cur
	set res to ""
	set needv to false
	repeat with t in toks
		set t to t as text
		if needv then
			set res to res & " " & quoted form of t
			set needv to false
		else if {"--number", "--start", "--style"} contains t then
			set res to res & " " & t
			set needv to true
		else if {"--marks", "--strip", "--bold-text", "--bold-draw", "--hidden"} contains t then
			set res to res & " " & t
		else
			error "unexpected option " & t
		end if
	end repeat
	return res
end safeOpts
