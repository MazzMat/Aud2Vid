#!/bin/bash
# Crea in dist/ i pacchetti per Mac (universale), Windows e Linux.
# Uso, dal Mac con Docker attivo: pacchetti/crea-pacchetti.sh <cartella di lavoro>
# La cartella di lavoro contiene:
#   dl/          ffmpeg-9.1.tar.xz e x264.tar.gz (sorgenti)
#   src/         gli stessi sorgenti estratti in ffmpeg/ e x264/
#   out/         risultati di compila-ffmpeg.sh per i sei sistemi
#   go-amd64/ e go-arm64/  Go per Linux
# e servono le immagini Docker aud2vid-app:amd64 e aud2vid-app:arm64.
set -euo pipefail
root=$(cd "$(dirname "$0")/.." && pwd); w=$(cd "$1" && pwd)
wails=${WAILS:-$(go env GOPATH)/bin/wails}
modcache=$(go env GOMODCACHE)
version=$(python3 -c 'import json,sys; print(json.load(open(sys.argv[1]))["info"]["productVersion"])' "$root/wails.json")
code=$w/codice; stage=$(mktemp -d "$w/pacchetti.XXXXXX"); dist=$root/dist
mkdir -p "$code" "$dist" "$w/log"
# Si compila una copia: l'app in build/bin può restare aperta.
rsync -a --delete --exclude build/bin --exclude dist --exclude icone "$root/" "$code/"

# Licenze delle librerie Go usate su almeno un sistema
(cd "$code" && for os in darwin windows linux; do
  GOOS=$os CGO_ENABLED=1 go list -deps -tags desktop,production,webkit2_41 -f '{{with .Module}}{{if .Version}}{{.Path}}|{{.Version}}|{{.Dir}}{{end}}{{end}}' .
done | sort -u | while IFS='|' read -r mod ver dir; do
  printf '\n======== %s %s ========\n\n' "$mod" "$ver"
  found=0
  for f in "$dir"/LICEN[CS]E* "$dir"/COPYING*; do [ -f "$f" ] && { cat "$f"; found=1; }; done
  [ $found = 1 ] || { echo "licenza non trovata: $mod" >&2; echo "(vedi https://$mod)"; }
done; printf '\n======== Go ========\n\n'; cat "$w/go-arm64/go/LICENSE") > "$stage/LICENZE-TERZI.txt"

docs() { cp "$root/pacchetti/LEGGIMI.txt" "$stage/LICENZE-TERZI.txt" "$1/"; cp "$w/src/ffmpeg/COPYING.GPLv2" "$1/GPLv2.txt"; cp "$root/LICENSE" "$1/AGPLv3.txt"; }

linux() { # architettura
  docker run --rm --platform "linux/$1" -v "$code:/code:ro" -v "$w/go-$1/go:/usr/local/go:ro" -v "$modcache:/mod:ro" -v "$stage:/stage" \
    -e GOMODCACHE=/mod -e GOPROXY=off -e GOTOOLCHAIN=local -w /code "aud2vid-app:$1" \
    /usr/local/go/bin/go build -buildvcs=false -trimpath -tags desktop,production,webkit2_41 -ldflags '-s -w' -o "/stage/linux-$1/Aud2Vid/Aud2Vid" .
  d=$stage/linux-$1/Aud2Vid
  cp "$w/out/linux-$1/ffmpeg" "$w/out/linux-$1/ffprobe" "$d/"; docs "$d"
  COPYFILE_DISABLE=1 tar --no-xattrs -C "$stage/linux-$1" -czf "$dist/Aud2Vid-$version-linux-$1.tar.gz" Aud2Vid
}
linux arm64 > "$w/log/linux-arm64.log" 2>&1 & la=$!
linux amd64 > "$w/log/linux-amd64.log" 2>&1 & lx=$!

cd "$code"
"$wails" build -trimpath -platform darwin/universal > "$w/log/mac.log" 2>&1
app=$stage/mac/Aud2Vid.app; mkdir -p "$stage/mac"; cp -R build/bin/Aud2Vid.app "$app"
for f in ffmpeg ffprobe; do
  lipo -create "$w/out/mac-arm64/$f" "$w/out/mac-amd64/$f" -output "$app/Contents/MacOS/$f"
done
docs "$app/Contents/Resources"
for f in ffmpeg ffprobe; do codesign --force -s - "$app/Contents/MacOS/$f"; done
codesign --force -s - "$app"; codesign --verify --deep --strict "$app"
cp "$root/pacchetti/LEGGIMI.txt" "$stage/mac/"
rm -f "$dist/Aud2Vid-$version-mac.zip"
(cd "$stage" && ditto -c -k --norsrc mac "$dist/Aud2Vid-$version-mac.zip")

"$wails" build -trimpath -platform windows/amd64,windows/arm64 > "$w/log/windows.log" 2>&1
for a in amd64 arm64; do
  d=$stage/windows-$a/Aud2Vid; mkdir -p "$d"
  cp "build/bin/Aud2Vid-$a.exe" "$d/Aud2Vid.exe"; cp "$w/out/windows-$a/"*.exe "$d/"; docs "$d"
  sed -i '' $'s/$/\r/' "$d/LEGGIMI.txt"
  rm -f "$dist/Aud2Vid-$version-windows-$a.zip"
  (cd "$stage/windows-$a" && zip -qrX "$dist/Aud2Vid-$version-windows-$a.zip" Aud2Vid)
done

s=$stage/sorgenti/Aud2Vid-sorgenti-ffmpeg; mkdir -p "$s"
cp "$w/dl/ffmpeg-9.1.tar.xz" "$w/dl/x264.tar.gz" "$root/pacchetti/compila-ffmpeg.sh" "$s/"
rm -f "$dist/Aud2Vid-sorgenti-ffmpeg.zip"; (cd "$stage/sorgenti" && zip -qrX "$dist/Aud2Vid-sorgenti-ffmpeg.zip" .)

wait $la || { tail -20 "$w/log/linux-arm64.log"; exit 1; }
wait $lx || { tail -20 "$w/log/linux-amd64.log"; exit 1; }
(cd "$dist" && shasum -a 256 Aud2Vid-*.zip Aud2Vid-*.tar.gz > SHA256.txt)
ls -lh "$dist"
