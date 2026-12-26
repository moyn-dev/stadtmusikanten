// Command render makes the film in pieces of five seconds and keeps them. Next
// time it draws every pose at stamp size first, which takes a minute or two, and
// renders only the pieces whose stamps have changed. The captions only fit the
// film's own layout, so every fourth pose is drawn at that size too.
//
//	go run . de          render what changed, then join the film
//	go run . special/de  the same for the Halloween special
//	go run . -dry en     only say what changed
//	go run . -all en     render everything again
//	go run . -keep en    call the pieces up to date as they are
//
// A change to the scene too small to show in these goes unseen: use -all then.
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	poses = 12 // a second
	piece = 60 // poses
)

var names = map[string]string{"de": "bremer-stadtmusikanten", "en": "bremen-town-musicians", "special/de": "etwas-schlimmeres-als-der-tod", "special/en": "something-worse-than-death"}

func must[T any](x T, err error) T {
	if err != nil {
		log.Fatal(err)
	}
	return x
}

func run(cmd *exec.Cmd) {
	if out, err := cmd.CombinedOutput(); err != nil {
		log.Fatalf("%s: %v\n%s", filepath.Base(cmd.Path), err, out[max(0, len(out)-2000):])
	}
}

func film(lang, spp string, args ...string) *exec.Cmd {
	set := []string{"--set", "lang=" + filepath.Base(lang)}
	if strings.HasPrefix(lang, "special/") {
		set = append(set, "--set", "film=special")
	}
	cmd := exec.Command("./target/stadtmusikanten", append(set, args...)...)
	cmd.Dir = "../bloodshot"
	cmd.Env = append(os.Environ(), "BLOODSHOT_SPP="+spp)
	return cmd
}

// length reads the number of poses from the last mark of the clock.
func length(lang string) int {
	marks := regexp.MustCompile(`Mark \{ film: ([\d.]+)`).FindAllStringSubmatch(string(must(os.ReadFile("../film/voices_"+strings.ReplaceAll(lang, "/", "_")+".blood"))), -1)
	return int(math.Round(must(strconv.ParseFloat(marks[len(marks)-1][1], 64)) * poses))
}

// stamps draws the poses small and returns one hash for each piece.
func stamps(lang string, n int) []string {
	small, wide := must(os.MkdirTemp("", "small")), must(os.MkdirTemp("", "wide"))
	defer os.RemoveAll(small)
	defer os.RemoveAll(wide)
	var wg sync.WaitGroup
	draw := func(dir, size string, step int) {
		var at []string
		for i := 0; i < n; i += step {
			at = append(at, fmt.Sprintf("f%d", i))
		}
		wg.Go(func() {
			run(film(lang, "1", "--no-audio", "--size", size, "--scale", "1", "--stills", dir, "--at", strings.Join(at, ",")))
		})
	}
	draw(small, "160x90", 1)
	draw(wide, "960x540", 4)
	wg.Wait()
	var out []string
	for a := 0; a < n; a += piece {
		h := sha256.New()
		for i := a; i < min(a+piece, n); i++ {
			h.Write(must(os.ReadFile(fmt.Sprintf("%s/f%d.png", small, i))))
			if i%4 == 0 {
				h.Write(must(os.ReadFile(fmt.Sprintf("%s/f%d.png", wide, i))))
			}
		}
		out = append(out, hex.EncodeToString(h.Sum(nil)[:12]))
	}
	return out
}

func main() {
	log.SetFlags(0)
	dry := flag.Bool("dry", false, "only say what changed")
	all := flag.Bool("all", false, "render everything")
	keep := flag.Bool("keep", false, "call the pieces up to date without rendering")
	flag.Parse()
	lang := flag.Arg(0)
	if names[lang] == "" {
		log.Fatal("say de, en, special/de or special/en")
	}
	dir := must(filepath.Abs("pieces/" + lang))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		log.Fatal(err)
	}
	// The hash each finished piece was rendered from.
	have := map[string]string{}
	if b, err := os.ReadFile(dir + "/stamps.json"); err == nil {
		if err := json.Unmarshal(b, &have); err != nil {
			log.Fatal(err)
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		log.Fatal(err)
	}
	n := length(lang)
	want := stamps(lang, n)
	var todo []int
	list := ""
	for i, h := range want {
		name := fmt.Sprintf("%03d.mp4", i)
		list += "file '" + name + "'\n"
		if _, err := os.Stat(dir + "/" + name); err != nil || have[name] != h || *all {
			todo = append(todo, i)
			fmt.Printf("%s  %5.1f to %5.1f s\n", name, float64(i*piece)/poses, float64(min(i*piece+piece, n))/poses)
		}
	}
	fmt.Printf("%d of %d pieces to render\n", len(todo), len(want))
	if *dry {
		return
	}
	if *keep {
		for i, h := range want {
			have[fmt.Sprintf("%03d.mp4", i)] = h
		}
		if err := os.WriteFile(dir+"/stamps.json", must(json.MarshalIndent(have, "", "  ")), 0o644); err != nil {
			log.Fatal(err)
		}
		return
	}
	for k, i := range todo {
		began, name := time.Now(), fmt.Sprintf("%03d.mp4", i)
		// No --size here: the film knows its own, and the captions depend on it.
		run(film(lang, "16", "--no-audio", "--from", fmt.Sprintf("f%d", i*piece), "--to", fmt.Sprintf("f%d", min(i*piece+piece, n)), "-o", dir+"/"+name))
		have[name] = want[i]
		if err := os.WriteFile(dir+"/stamps.json", must(json.MarshalIndent(have, "", "  ")), 0o644); err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%s done in %.0f s, %d to go\n", name, time.Since(began).Seconds(), len(todo)-k-1)
	}
	if err := os.WriteFile(dir+"/list.txt", []byte(list), 0o644); err != nil {
		log.Fatal(err)
	}
	// Twelve poses a second, each shown twice.
	args := []string{"-v", "error", "-y", "-f", "concat", "-i", dir + "/list.txt"}
	if wav := "../sound/" + lang + "/film.wav"; must(filepath.Glob(wav)) != nil {
		args = append(args, "-i", wav, "-map", "0:v", "-map", "1:a", "-c:a", "aac", "-b:a", "256k")
	}
	out := "../" + names[lang] + ".mp4"
	run(exec.Command("ffmpeg", append(args, "-vf", "fps=24", "-c:v", "libx264", "-crf", "17", "-pix_fmt", "yuv420p", "-movflags", "+faststart", out)...))
	fmt.Println("wrote", out)
}
