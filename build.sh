#!/bin/bash
# Fetches Bloodshot at the version this film was made with, puts the film into it and builds it.
#   ./build.sh              build and check the film
#   ./build.sh render       then render it to bremer-stadtmusikanten.mp4
#   ./build.sh render en    the same in English, to bremen-town-musicians.mp4
# A second render only renders the pieces that have changed.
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
# Without recordings the film stays silent: see README, "Sound".
SILENT=--no-audio
if [ -f sound/de/film.wav ] && [ -f sound/en/film.wav ]; then
  cp sound/de/film.wav "$B/sound/de.wav"
  cp sound/en/film.wav "$B/sound/en.wav"
  SILENT=
fi
(
  cd "$B"
  ./scripts/bloodshot build stadtmusikanten
  for L in de en; do ./target/stadtmusikanten --set "lang=$L" --lint $SILENT; done
)
if [ "${1:-}" = render ]; then
  cd render
  go run . "${2:-de}"
fi
