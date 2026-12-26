# Die Bremer Stadtmusikanten

A short film after the Brothers Grimm, four and a half minutes long, in German. There is no camera and there are no puppets: a program computes every picture.

![The four walk past a signpost to Bremen at sunset](site/public/img/card.jpg)

- **Watch it:** https://youtu.be/3fvroO8rPAI
- **How it works, in pictures:** https://stadtmusikanten.moyn.dev/en/ ([German](https://stadtmusikanten.moyn.dev))

The film runs on [Bloodshot](https://github.com/anomalyco/bloodshot), a film engine in the Blood language. A film there is a function from a time to a picture.

## Build it

You need a Mac with an Apple chip, `git`, `rsync` and `ffmpeg`.

```bash
./build.sh          # fetch Bloodshot at the pinned version, build the film, check it
./build.sh render   # the same, then render bremer-stadtmusikanten.mp4
```

The render takes a bit over an hour on an M3 Pro. To look at single pictures first:

```bash
cd bloodshot
BLOODSHOT_SPP=8 ./target/stadtmusikanten --size 960x540 --scale 1 --stills stills --at f1560,f2172
```

Do not pass `--size` to the final render. The captions are laid out for the film's own size.

## Ton

The recordings are not in this repository, so the film is silent until you make your own. The words and stage directions are in `sound/script.json`, the prompts for music and effects in `sound/sounds.json`. With the [ElevenLabs CLI](https://elevenlabs.io) signed in, plus `go` and `jq`:

```bash
cd sound
go run . record     # voices, music, effects; uses up credits on your plan
./dog/mix.sh        # the dog scene has its own mix
go run .            # the whole film: film.wav, the mouth table, the subtitles
```

New recordings run a little longer or shorter than the ones the film was cut to. `go run .` reports lines that overlap; move them in the table at the top of `sound/main.go`, and the pictures with them.

## Where things are

| Path | What it holds |
| --- | --- |
| `film/toys.blood` | the animals and people, built from lumps of paint |
| `film/sets.blood` | ground, sky, trees, mill, house, signpost |
| `film/shots.blood` | cuts, light, walking and leaping |
| `film/journey.blood`, `dog_scene.blood`, `night.blood`, `credits.blood` | the scenes |
| `film/mouths.blood`, `dog_voices.blood` | how far each mouth opens, measured from the recordings |
| `sound/` | the script, the prompts and the mixing tool, in Go |
| `site/` | the page at stadtmusikanten.moyn.dev |

## Licence

The code is under the [MIT licence](LICENSE), and so are the words we added to the Grimms' tale. The licence does not cover the finished film's voices, music and effects: they were made with ElevenLabs and fall under its terms. The page uses Libre Baskerville under the [SIL Open Font License](site/public/fonts/OFL.txt). The film itself uses the Baskerville that comes with macOS.

A film by Sebastian Korfmann, with Claude.
