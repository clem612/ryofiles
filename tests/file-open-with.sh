#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Ryofiles contributors
# SPDX-License-Identifier: GPL-3.0-only

# Exercise the real app and backend with a pinned fake gio and disposable
# desktop entries, so app handlers, type metadata and the picker catalog stay
# deterministic.
set -Eeuo pipefail
# a failing line says which one it was; 124 means the time ran out
trap 'code=$?; echo "FAILED at $0:$LINENO, exit $code: $BASH_COMMAND" >&2' ERR
cd "$(dirname "$0")/.."
scratch=$(mktemp -d)
trap 'rm -rf -- "$scratch"' EXIT
mkdir -p "$scratch"/{backend,config/ryofiles,cache,runtime,home/Documents/folder,data/applications,data-system/applications,data-system/mime/packages}
chmod 700 "$scratch/runtime"
docs="$scratch/home/Documents"
mkdir -p "$scratch/config/ryofiles"
printf '{"version":1,"activeTabId":1,"tabs":[{"id":1,"path":"%s","history":["%s"],"historyIndex":0}]}\n' "$docs" "$docs" > "$scratch/config/ryofiles/session.json"
printf 'plain words\n' > "$docs/notes.txt"
printf 'other words\n' > "$docs/other.txt"
printf 'broken mime\n' > "$docs/failmime.txt"
printf 'fake video bytes\n' > "$docs/video.mp4"
printf 'fake matroska bytes\n' > "$docs/video.mkv"
printf 'fake audio bytes\n' > "$docs/song.mp3"
printf 'fake png bytes\n' > "$docs/shot.png"
printf 'generic bytes\n' > "$docs/blob.bin"
ln -s folder "$docs/linkdir"
cat > "$scratch/config/mimeapps.list" <<'EOF'
# seeded comment
[Default Applications]
text/html=firefox.desktop
application/pdf=evince.desktop
[Added Associations]
text/html=firefox.desktop;
EOF
: > "$scratch/gio.log"

cat > "$scratch/data-system/mime/packages/test.xml" <<'EOF'
<?xml version="1.0" encoding="UTF-8"?>
<mime-info xmlns="http://www.freedesktop.org/standards/shared-mime-info">
  <mime-type type="text/plain">
    <comment>Plain text document</comment>
    <comment xml:lang="de">Nur Text</comment>
  </mime-type>
  <mime-type type="video/mp4">
    <comment>MP4 video</comment>
  </mime-type>
  <mime-type type="video/x-matroska">
    <comment>Matroska video</comment>
  </mime-type>
  <mime-type type="image/png">
    <comment>PNG image</comment>
  </mime-type>
</mime-info>
EOF

write_desktop() {
    local id=$1 name=$2 exec=$3 extra=${4:-}
    printf '[Desktop Entry]\nType=Application\nName=%s\nExec=%s\n%b' "$name" "$exec" "$extra" > "$scratch/data/applications/$id"
}

write_desktop writer.desktop "Writer" "writer %F" "MimeType=text/plain;\n"
write_desktop vim.desktop "Vim" "vim %F" "MimeType=text/plain;\n"
write_desktop quiet.desktop "Quiet Handler" "quiet %F" "NoDisplay=true\nMimeType=text/plain;\n"
write_desktop hidden.desktop "Hidden Handler" "hidden %F" "Hidden=true\nMimeType=text/plain;\n"
write_desktop editor.desktop "Editor" "editor --new %F" "GenericName=Text Editor\nKeywords=notes;writing;\nMimeType=text/html;\n"
write_desktop zeta.desktop "Zeta" "zeta %F" "GenericName=Archive Tool\nKeywords=zip;pack;\n"
write_desktop broken.desktop "Broken App" "broken %F"
write_desktop mpv.desktop "mpv Media Player" "mpv -- %U" "Categories=AudioVideo;Audio;Video;Player;TV;\nMimeType=video/mp4;\n"
write_desktop umpv.desktop "umpv Media Player" "umpv %U" "NoDisplay=true\nCategories=AudioVideo;Audio;Video;Player;TV;\nMimeType=video/mp4;\n"
write_desktop vlc.desktop "VLC media player" "vlc %U" "Categories=AudioVideo;Video;\nMimeType=video/mp4;\n"
write_desktop gwenview.desktop "Gwenview" "gwenview %F" "Categories=Graphics;Viewer;\nMimeType=image/png;\n"
write_desktop mkvplayer.desktop "MKV Player" "mkvplayer %F" "GenericName=Video Player\nMimeType=video/x-matroska;\n"
# A music-only app that looks like a media player by categories/keywords but
# only declares an audio MIME type. It must not be offered as a video handler.
write_desktop valen.desktop "Valen" "valen %U" "GenericName=Music Player\nKeywords=music;songs;\nCategories=AudioVideo;Audio;Player;\nMimeType=audio/mpeg;\n"

cat > "$scratch/gio" <<'EOF'
#!/bin/sh
log="${RYOFILES_GIO_LOG:-/dev/null}"
case "$1" in
  info)
    case "$5" in
      *failmime*) printf '  standard::content-type: application/x-broken\n' ;;
      *video.mp4*) printf '  standard::content-type: video/mp4\n' ;;
      *video.mkv*) printf '  standard::content-type: video/x-matroska\n' ;;
      *song.mp3*) printf '  standard::content-type: audio/mpeg\n' ;;
      *shot.png*) printf '  standard::content-type: image/png\n' ;;
      *blob.bin*) printf '  standard::content-type: application/octet-stream\n' ;;
      *) printf '  standard::content-type: text/plain\n' ;;
    esac
    exit 0
    ;;
  mime)
    default_for() {
      if [ -f "$XDG_CONFIG_HOME/mimeapps.list" ]; then
        awk -F= -v key="$1" '
          /^\[/ { section=$0; next }
          section=="[Default Applications]" && $1==key {
            sub(/^[^=]*=/, ""); print; exit
          }
        ' "$XDG_CONFIG_HOME/mimeapps.list"
      fi
    }
    default_line() {
      d=$(default_for "$1")
      [ -n "$d" ] || d=$2
      printf 'Default application for “%s”: %s\n' "$1" "$d"
    }
    case "$2" in
      application/x-broken)
        printf 'gio: No default application\n' >&2
        exit 1
        ;;
      application/x-zerosize)
        printf 'No default applications for “application/x-zerosize”\nRegistered applications:\n\twriter.desktop\n'
        ;;
      text/plain)
        default_line text/plain writer.desktop
        printf 'Registered applications:\n\twriter.desktop\n\tvim.desktop\nRecommended applications:\n\tquiet.desktop\n'
        ;;
      video/mp4)
        default_line video/mp4 mpv.desktop
        printf 'Registered applications:\n\tmpv.desktop\n\tumpv.desktop\n'
        ;;
      video/x-matroska)
        default_line video/x-matroska mkvplayer.desktop
        printf 'Registered applications:\n\tmkvplayer.desktop\n'
        ;;
      audio/mpeg)
        default_line audio/mpeg valen.desktop
        printf 'Registered applications:\n\tvalen.desktop\n'
        ;;
      image/png)
        default_line image/png gwenview.desktop
        printf 'Registered applications:\n\tgwenview.desktop\nRecommended applications:\n\twriter.desktop\n'
        ;;
      *)
        printf 'No default applications for “%s”\n' "$2"
        ;;
    esac
    exit 0
    ;;
  launch)
    printf '%s|%s\n' "$3" "$4" >> "$log"
    case "$3" in
      *broken.desktop) printf 'gio: launch failed\n' >&2; exit 1 ;;
    esac
    exit 0
    ;;
esac
exit 1
EOF
chmod +x "$scratch/gio"

cp -R quickshell/. "$scratch/quickshell"
{ grep '^//@ pragma' quickshell/shell.qml; cat tests/FileOpenWith.qml; } > "$scratch/entry.qml"
mv -f "$scratch/entry.qml" "$scratch/quickshell/shell.qml"
cp tests/Case.qml "$scratch/quickshell/"
(cd backend && go build -ldflags "${RYOFILES_LDFLAGS:-} -X main.gioBin=$scratch/gio" -o "$scratch/backend/ryofiles-backend" .)

env -i PATH="$PATH" HOME="$scratch/home" LANG=C.UTF-8 \
    XDG_RUNTIME_DIR="$scratch/runtime" XDG_CONFIG_HOME="$scratch/config" XDG_CACHE_HOME="$scratch/cache" \
    XDG_DATA_HOME="$scratch/data" XDG_DATA_DIRS="$scratch/data-system" \
    RYOFILES_GIO_LOG="$scratch/gio.log" \
    QT_QPA_PLATFORM=offscreen QT_QUICK_BACKEND=software RYOFILES_AUTOUPDATE=0 \
    LITHIC_DESIGN="${LITHIC_DESIGN:-lithic}" LITHIC_MODE="${LITHIC_MODE:-dark}" \
    timeout 90 "${RYOKU_QS:-qs}" -p "$scratch/quickshell" 2>&1 | tee "$scratch/log"
grep -q 'Open with passed' "$scratch/log"
if grep -q 'Binding loop detected' "$scratch/log"; then
    echo "A menu binding loop occurred in Open with" >&2
    exit 1
fi
cat > "$scratch/expected-gio.log" <<EOF
$scratch/data/applications/writer.desktop|$docs/notes.txt
$scratch/data/applications/editor.desktop|$docs/notes.txt
$scratch/data/applications/vim.desktop|$docs/notes.txt
$scratch/data/applications/vlc.desktop|$docs/video.mp4
$scratch/data/applications/vim.desktop|$docs/notes.txt
$scratch/data/applications/vlc.desktop|$docs/video.mp4
$scratch/data/applications/editor.desktop|$docs/shot.png
$scratch/data/applications/broken.desktop|$docs/notes.txt
$scratch/data/applications/editor.desktop|$docs/blob.bin
$scratch/data/applications/zeta.desktop|$docs/failmime.txt
EOF
diff -u "$scratch/expected-gio.log" "$scratch/gio.log"
cat > "$scratch/expected-mimeapps.list" <<'EOF'
# seeded comment
[Default Applications]
text/html=firefox.desktop
application/pdf=evince.desktop
text/plain=vim.desktop
[Added Associations]
text/html=firefox.desktop;
EOF
diff -u "$scratch/expected-mimeapps.list" "$scratch/config/mimeapps.list"
