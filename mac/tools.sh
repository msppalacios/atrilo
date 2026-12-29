#!/usr/bin/env bash
# Builds the two tools the Mac app carries, so nobody has to install anything:
# a small FFmpeg and espeak-ng, both from pinned sources.
# Usage: mac/tools.sh <work-dir> <out-dir>
set -euo pipefail

work=$(mkdir -p "$1" && cd "$1" && pwd)
out=$(mkdir -p "$2" && cd "$2" && pwd)
jobs=$(getconf _NPROCESSORS_ONLN)

fetch() { # name url sha256
  [[ -f $work/$1.tar.gz ]] || curl -fsSL "$2" -o "$work/$1.tar.gz"
  echo "$3  $work/$1.tar.gz" | shasum -a 256 -c - >/dev/null
  rm -rf "${work:?}/$1" && mkdir "$work/$1"
  tar -xzf "$work/$1.tar.gz" -C "$work/$1" --strip-components=1
}

fetch opus https://github.com/xiph/opus/releases/download/v1.5.2/opus-1.5.2.tar.gz 65c1d2f78b9f2fb20082c38cbe47c951ad5839345876e46941612ee87f9a7ce1
fetch ffmpeg https://codeload.github.com/FFmpeg/FFmpeg/tar.gz/refs/tags/n8.0 dd4030dbfdc34d9ff255a116bdd1caade42500ac2981efa27f8b151cc54c7b9e
fetch espeak https://codeload.github.com/espeak-ng/espeak-ng/tar.gz/refs/tags/1.52.0 bb4338102ff3b49a81423da8a1a158b420124b055b60fa76cfb4b18677130a23

(cd "$work/opus" && ./configure --prefix="$work/prefix" --disable-shared --enable-static \
  --disable-doc --disable-extra-programs >/dev/null && make -s -j"$jobs" install >/dev/null)

# Only what Atrilo asks of it. No network code at all.
(cd "$work/ffmpeg" && PKG_CONFIG_PATH="$work/prefix/lib/pkgconfig" ./configure \
  --disable-everything --disable-autodetect --disable-network --disable-doc --disable-debug \
  --disable-ffplay --disable-ffprobe --enable-gpl --enable-version3 --enable-libopus \
  --pkg-config-flags=--static \
  --enable-protocol=pipe,file \
  --enable-demuxer=pcm_s16le,mp3,ogg,flac,wav,aac,mov,ffmetadata \
  --enable-muxer=pcm_s16le,hls,mpegts,ogg,opus,flac,ffmetadata,image2pipe,ipod \
  --enable-decoder=pcm_s16le,mp3float,libopus,opus,flac,aac,mjpeg,png \
  --enable-encoder=pcm_s16le,aac,libopus,flac,mjpeg \
  --enable-parser=mpegaudio,opus,flac,aac,vorbis,mjpeg,png \
  --enable-filter=loudnorm,aresample,aformat,volume,amix,anull,abuffer,abuffersink,format,scale,null,buffer,buffersink \
  >/dev/null && make -s -j"$jobs" ffmpeg >/dev/null)
cp "$work/ffmpeg/ffmpeg" "$out/ffmpeg"

(cd "$work/espeak" && cmake -S . -B build -DCMAKE_BUILD_TYPE=Release -DBUILD_SHARED_LIBS=OFF \
  -DCMAKE_INSTALL_PREFIX="$work/prefix" -DUSE_MBROLA=OFF -DUSE_LIBSONIC=OFF \
  -DUSE_LIBPCAUDIO=OFF -DUSE_ASYNC=OFF -DUSE_KLATT=ON >/dev/null &&
  cmake --build build -j"$jobs" >/dev/null && cmake --install build >/dev/null)
cp "$work/prefix/bin/espeak-ng" "$out/espeak-ng"
rm -rf "$out/espeak-ng-data" && cp -R "$work/prefix/share/espeak-ng-data" "$out/espeak-ng-data"
strip "$out/ffmpeg" "$out/espeak-ng"

mkdir -p "$out/licenses"
cp "$work/opus/COPYING" "$out/licenses/opus.txt"
cp "$work/ffmpeg/COPYING.GPLv3" "$out/licenses/ffmpeg.txt"
cp "$work/espeak/COPYING" "$out/licenses/espeak-ng.txt"
