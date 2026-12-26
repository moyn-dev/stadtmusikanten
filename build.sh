#!/bin/bash
# Fetches Bloodshot at the version this film was made with, puts the film into it and builds it.
#   ./build.sh            build and check the film
#   ./build.sh render     then render it to bremer-stadtmusikanten.mp4
set -euo pipefail
cd "$(dirname "$0")"
PIN=262da24
B=bloodshot
if [ ! -d "$B" ]; then
  git clone https://github.com/anomalyco/bloodshot.git "$B"
  git -C "$B" checkout -q "$PIN"
  (cd "$B" && ./scripts/bloodshot setup)
fi
DEST="$B/src/examples/flagship/stadtmusikanten"
mkdir -p "$DEST" "$B/sound"
rsync -a --delete film/ "$DEST/"
SILENT=
if [ -f sound/film.wav ]; then
  cp sound/film.wav "$B/sound/film.wav"
else
  echo "No sound/film.wav: the film stays silent. See README, 'Ton'."
  SILENT=--no-audio
  ffmpeg -v error -y -f lavfi -i anullsrc=r=48000:cl=stereo -t 265 -c:a pcm_s16le "$B/sound/film.wav"
fi
cd "$B"
./scripts/bloodshot build stadtmusikanten
./target/stadtmusikanten --lint $SILENT
if [ "${1:-}" = render ]; then
  # No --size here: the film knows its own, and the captions depend on it.
  BLOODSHOT_SPP=16 ./target/stadtmusikanten $SILENT -o ../poses.mp4
  # Twelve poses a second, each shown twice.
  ffmpeg -v error -y -i ../poses.mp4 -i sound/film.wav -map 0:v -map 1:a -vf fps=24 -c:v libx264 -crf 17 -pix_fmt yuv420p -c:a aac -b:a 256k -movflags +faststart ../bremer-stadtmusikanten.mp4
fi
