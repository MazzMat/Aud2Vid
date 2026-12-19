#!/bin/bash
# Compila ffmpeg e ffprobe ridotti e autonomi (solo libx264, niente rete).
# Uso: compila-ffmpeg.sh <mac-arm64|mac-amd64|windows-amd64|windows-arm64|linux-amd64|linux-arm64> <sorgenti> <uscita>
# <sorgenti> contiene le cartelle ffmpeg e x264. I bersagli mac si compilano su
# macOS, gli altri in un contenitore Linux arm64 (con llvm-mingw per Windows).
set -euo pipefail
target=$1; src=$(cd "$2" && pwd); mkdir -p "$3"; out=$(cd "$3" && pwd)/$target
jobs=${JOBS:-4}
work=$(mktemp -d); prefix=$work/prefix
x264=(); ff=(); ldflags=""; cflags="-O2"; strip=strip; exe=""

case $target in
  mac-*)
    export MACOSX_DEPLOYMENT_TARGET=13.0
    arch=arm64; [ "$target" = mac-amd64 ] && arch=x86_64
    export CC="clang -arch $arch"
    host=aarch64; [ $arch = x86_64 ] && host=x86_64
    x264=(--host=$host-apple-darwin)
    ff=(--cc="$CC" --arch=$arch --target-os=darwin --enable-cross-compile) ;;
  windows-*)
    cpu=x86_64; [ "$target" = windows-arm64 ] && cpu=aarch64
    cross=$cpu-w64-mingw32-; strip=${cross}strip; exe=.exe; ldflags="-static"
    [ $cpu = aarch64 ] || export AS=nasm
    x264=(--host=$cpu-w64-mingw32 --cross-prefix=$cross)
    export CC=${cross}clang
    ff=(--cc="$CC" --cross-prefix=$cross --arch=$cpu --target-os=mingw32 --enable-cross-compile) ;;
  linux-arm64) ldflags="-static" ;;
  linux-amd64)
    cross=x86_64-linux-gnu-; strip=${cross}strip; ldflags="-static"
    x264=(--host=x86_64-linux-gnu --cross-prefix=$cross)
    ff=(--cross-prefix=$cross --arch=x86_64 --target-os=linux --enable-cross-compile) ;;
  *) echo "bersaglio sconosciuto: $target" >&2; exit 2 ;;
esac

cp -R "$src/x264" "$work/x264"; mkdir "$work/ffmpeg"
cd "$work/x264"
./configure --prefix="$prefix" --enable-static --disable-cli --disable-opencl --enable-pic --bit-depth=8 ${x264[@]+"${x264[@]}"}
make -j"$jobs"; make install

cd "$work/ffmpeg"
unset AS
export PKG_CONFIG_LIBDIR="$prefix/lib/pkgconfig"
"$src/ffmpeg/configure" --prefix="$prefix" ${ff[@]+"${ff[@]}"} \
  --pkg-config=pkg-config --pkg-config-flags=--static \
  --extra-cflags="$cflags -I$prefix/include" --extra-ldflags="$ldflags -L$prefix/lib" \
  --enable-gpl --enable-libx264 --disable-autodetect --disable-network --disable-doc --disable-debug \
  --disable-ffplay --disable-avdevice --disable-hwaccels \
  --disable-encoders --enable-encoder=libx264,aac,pcm_s16le \
  --disable-muxers --enable-muxer=mp4,null,pcm_s16le \
  --disable-filters --enable-filter=scale,format,loop,setpts,asetpts,atrim,trim,aresample,aformat,concat,null,anull,fps \
  || { tail -n 40 ffbuild/config.log; exit 1; }
make -j"$jobs" ffmpeg$exe ffprobe$exe
mkdir -p "$out"
for f in ffmpeg ffprobe; do cp $f$exe "$out/$f$exe"; $strip "$out/$f$exe"; done
rm -rf "${work:?}"
ls -l "$out"
