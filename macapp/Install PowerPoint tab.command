#!/bin/sh
# Adds the Reactio Draw tab to PowerPoint for Mac (PowerPoint 2016 or later): the add-in goes into Office's add-ins
# folder, and a small helper script into PowerPoint's scripts folder (PowerPoint's macros may start other programs only
# through a script there). Then, once: PowerPoint > Tools > PowerPoint Add-ins… > + > Reactio Draw.ppam (it stays on).
# Run it again after moving Reactio Draw.app; with --remove it takes the tab away.
cd "$(dirname "$0")" || exit 1
g="$HOME/Library/Group Containers/UBF8T346G9.Office"
c="User Content.localized"; [ -d "$g/$c" ] || { [ -d "$g/User Content" ] && c="User Content"; }
a="Add-Ins.localized"; [ -d "$g/$c/$a" ] || { [ -d "$g/$c/Add-Ins" ] && a="Add-Ins"; }
if [ "$1" = "--remove" ]; then
  rm -f "$g/$c/$a/Reactio Draw.ppam"
  rm -f "$HOME/Library/Application Scripts/com.microsoft.Powerpoint/ReactioDraw.applescript" "$HOME/Library/Application Scripts/com.microsoft.Powerpoint/ReactioDraw.scpt"
  echo "The Reactio Draw tab is removed from PowerPoint (restart PowerPoint)."; exit 0
fi
app=""
for d in "/Applications/Reactio Draw.app" "$HOME/Applications/Reactio Draw.app"; do [ -d "$d" ] && { app="$d"; break; }; done
[ -n "$app" ] || { echo "Reactio Draw.app is not in Applications: run Install Reactio Draw.command first."; exit 1; }
[ -d "$g" ] || { echo "Microsoft PowerPoint for Mac was not found (open PowerPoint once, then run this again)."; exit 1; }
mkdir -p "$g/$c/$a" && cp "Reactio Draw.ppam" "$g/$c/$a/" || exit 1
mkdir -p "$HOME/Library/Application Scripts/com.microsoft.Powerpoint"
sd="$HOME/Library/Application Scripts/com.microsoft.Powerpoint"
sed "s|__APP__|$app|" ReactioDraw.applescript > "$sd/ReactioDraw.applescript" || exit 1
# PowerPoint runs the helper only compiled
osacompile -o "$sd/ReactioDraw.scpt" "$sd/ReactioDraw.applescript" || exit 1
echo "Reactio Draw.ppam is in Office's add-ins folder. In PowerPoint: Tools > PowerPoint Add-ins… > + > Reactio Draw.ppam"
echo "(once; it stays on). To take it away: sh \"Install PowerPoint tab.command\" --remove"
