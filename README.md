# Die Bremer Stadtmusikanten

An experiment with the film engine [Bloodshot](https://github.com/anomalyco/bloodshot): a short film after the Brothers Grimm, four and a half minutes long, in German and English. There is no camera and there are no puppets: a program computes every picture.

![The four walk past a signpost to Bremen at sunset](site/public/img/card.jpg)

- **Watch it:** [in English](https://youtu.be/4Ln4u1D7wr8), [in German](https://youtu.be/3fvroO8rPAI)
- **The Halloween special:** [in English](https://youtu.be/MGgZQ9VHnrg), [in German](https://youtu.be/yndGqvlD45Q)
- **How it works, in pictures:** https://stadtmusikanten.moyn.dev/en/ ([German](https://stadtmusikanten.moyn.dev))

Bloodshot is a film engine in the Blood language. A film there is a function from a time to a picture.

## Build it

You need a Mac with an Apple chip, `git`, `rsync`, `ffmpeg` and `go`.

```bash
./build.sh            # fetch Bloodshot at the pinned version, build the film, check it
./build.sh render en  # the same, then render bremen-town-musicians.mp4
```

`./build.sh render` without `en` makes the German film. A render takes a bit over an hour on an M3 Pro.

`render/` keeps the film in pieces of five seconds. Next time it draws small pictures of the whole film first, which takes a minute or two, and renders only the pieces whose pictures have changed. `go run . -dry en` in that folder just says which ones. A change too small to show in those pictures goes unseen; `-all` renders everything.

To look at single pictures first:

```bash
cd bloodshot
BLOODSHOT_SPP=8 ./target/stadtmusikanten --set lang=en --size 960x540 --scale 1 --stills stills --at f1560,f2172
```

The bloody picture on the page is the same program with `--set blood=on --stills stills --at f1555`, without `--size`. `--set blood=eyes` only reddens the eyes, for the link previews. The films never use that setting.

Do not pass `--size` to the final render. The captions are laid out for the film's own size.

## The Halloween special

"Something Worse Than Death" is a second, 87-second film in the same program. Every owner in the tale wanted his animal dead; here every owner managed it, and the animals set off all the same. The script is in [`special/SCRIPT.md`](special/SCRIPT.md), the scenes are in `film/special.blood`. The toys, the places and the voices are the film's own.

```bash
./build.sh render special/en   # something-worse-than-death.mp4
./build.sh render special/de   # etwas-schlimmeres-als-der-tod.mp4
```

For single pictures add `--set film=special`. Its sound is made like the film's: `go run . record special/en`, then `go run . special/en`. It needs the film's music and effects, so record those first. Both languages play the scenes at the same seconds.

## Two languages

The scenes never ask which language they play in. A language is one file with its texts, such as `film/english.blood`, and one table made from its recordings, `film/voices_en.blood`.

- **Time.** The scenes are timed to the German film. We call that clock the score. The table pins the start and end of every line to it, and the story runs slower or faster under a line until the picture fits.
- **Mouths.** The German ones open as wide as the voice is loud. The English ones follow the letters, with `bloodshot.viseme`, which knows English only.

For a third language, write a script in `sound/`, record and mix it, add its text file, and name it in `run()` in `film/main.blood` and in `sound/main.go` and `render/main.go`.

## Sound

The recordings are not in this repository, so the film is silent until you make your own. The words and stage directions are in `sound/de/script.json` and `sound/en/script.json`, the prompts for music and effects in `sound/sounds.json`. With the [ElevenLabs CLI](https://elevenlabs.io) signed in, plus `go` and `jq`:

```bash
cd sound
go run . record de   # voices, music, effects; uses up credits on your plan
./dog/mix.sh         # the German dog scene has its own mix
go run . de          # film.wav, the table for the picture, the subtitles
go run . record en   # the English voices; music and effects are the same
go run . en
```

Mix German before English: the English clock is set against the German lines. New German recordings run a little longer or shorter than the ones the film was cut to. `go run . de` reports lines that overlap; move them in the table at the top of `sound/main.go`, and the pictures with them.

## Where things are

| Path | What it holds |
| --- | --- |
| `film/toys.blood` | the animals and people, built from lumps of paint |
| `film/sets.blood` | ground, sky, trees, mill, house, signpost |
| `film/shots.blood` | cuts, light, walking and leaping |
| `film/journey.blood`, `dog_scene.blood`, `night.blood`, `credits.blood` | the scenes |
| `film/special.blood`, `tongue_special.blood` | the Halloween special |
| `film/gore.blood` | blood: for the picture on the page and for the special |
| `film/tongue.blood` | what a language brings: words, clock, mouths |
| `film/deutsch.blood`, `english.blood` | the texts on screen |
| `film/voices_de.blood`, `voices_en.blood` | clock and mouths, measured from the recordings |
| `render/` | renders the pieces that changed and joins the film, in Go |
| `sound/` | the scripts, the prompts and the mixing tool, in Go |
| `site/` | the page at stadtmusikanten.moyn.dev |

## Licence

The code is under the [MIT licence](LICENSE), and so are the words we added to the Grimms' tale. The licence does not cover the finished film's voices, music and effects: they were made with ElevenLabs and fall under its terms. The page uses Libre Baskerville under the [SIL Open Font License](site/public/fonts/OFL.txt). The film itself uses the Baskerville that comes with macOS.

A film by Sebastian Korfmann, with Claude.
