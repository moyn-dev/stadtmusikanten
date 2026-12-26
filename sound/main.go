// Command sound lays the recorded voices, the music and the effects of the
// Stadtmusikanten on one clock. For one language it writes film.wav, the table
// the picture reads, and the subtitles:
//
//	go run . de          the original
//	go run . en          the English version
//	go run . special/en  the Halloween special, in either language
//	go run . record en   record what is missing first
//
// All times below are the score: the clock of the German film, for which the
// scenes were written. Another language stretches or shrinks the score under
// its own lines and leaves everything between them alone.
package main

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

const (
	rate  = 48000
	poses = 12 // a second
	// A scene may play this much faster under a short line. Past that, it waits.
	quickest = 1.25
)

// line places one segment of a take. dB shifts it from the common voice level.
type line struct {
	at    float64
	scene string
	seg   int
	dB    float64
	pan   float64
}

// run is the length of the German film, in seconds of score.
var run = 265.0

var lines = []line{
	{1.6, "title", 0, 0, 0},
	{8.0, "mill", 0, 0, 0}, {17.4, "mill", 1, 0, -0.3}, {20.5, "mill", 2, 0, 0.1},
	{31.10, "dog", 0, 0, 0}, {38.44, "dog", 1, 0, -0.1}, {41.12, "dog", 2, 0, 0.1}, {50.30, "dog", 3, 0, -0.1}, {55.94, "dog", 4, 0, 0.1},
	{64.2, "cat", 0, 0, 0}, {70.9, "cat", 1, 0, -0.2}, {75.5, "cat", 2, 0, 0.2}, {84.3, "cat", 3, 0, -0.3}, {86.6, "cat", 4, 0, -0.1}, {89.5, "cat", 5, 0, 0.2},
	{101.0, "rooster", 0, 0, 0}, {106.0, "rooster", 1, 0, -0.2}, {110.5, "rooster", 2, 0, 0.2}, {114.7, "rooster", 3, 0, -0.1}, {121.8, "rooster", 4, 0, 0.2},
	{127.4, "parade", 0, 0, 0},
	{136.4, "forest", 0, -0.5, 0}, {142.2, "forest", 1, -1, -0.1}, {144.7, "forest", 2, -0.5, -0.1},
	{151.0, "feast", 0, -0.5, 0}, {157.2, "feast", 1, -2, -0.1}, {159.4, "feast", 2, -2, -0.3}, {161.7, "feast", 3, -2, 0.1},
	{165.9, "tower", 0, -0.5, 0}, {168.8, "tower", 1, -0.5, 0}, {172.2, "tower", 2, -0.5, 0}, {175.2, "tower", 3, -0.5, 0}, {179.2, "tower", 4, -1.5, -0.1},
	{189.7, "rout", 0, 0, 0.3},
	{197.3, "rest", 0, -0.5, 0}, {207.6, "rest", 1, -2, 0.3}, {210.2, "rest", 2, -2, -0.2},
	{218.0, "statue", 0, 0, 0},
	{256.4, "credits", 0, -2, 0.2}, {258.3, "credits", 1, -2, -0.2},
}

// sound places music or an effect. Times are seconds; from skips into the file.
type sound struct {
	at, stop float64
	file     string
	dB       float64
	in, out  float64
	from     float64
	loop     bool
	pan      float64
	filter   string
}

var music = []sound{
	{at: 0, stop: 29.6, file: "m_title", dB: -4, in: 0.1, out: 2},
	{at: 63.7, stop: 98.4, file: "m_cat", dB: -5, in: 0.4, out: 1.5},
	{at: 100.9, stop: 126.2, file: "m_rooster", dB: -6, in: 0.4, out: 0.8},
	{at: 126.2, stop: 136.2, file: "m_parade", dB: -3, out: 1.8},
	{at: 135.6, stop: 149.4, file: "m_night", dB: -5, in: 0.8, out: 1.2},
	{at: 149.0, stop: 157.0, file: "m_feast", dB: -6, in: 0.5, out: 0.8},
	// Seen from outside, the party sinks behind the wall.
	{at: 156.2, stop: 165.8, file: "m_feast", dB: -9, in: 0.8, out: 1.2, from: 7.2, filter: "lowpass=f=700"},
	{at: 165.4, stop: 184.0, file: "m_tower", dB: -4, in: 0.4, out: 0.25},
	{at: 184.0, stop: 196.6, file: "m_rout", dB: -3, out: 1.0},
	{at: 196.2, stop: 213.4, file: "m_rest", dB: -5, in: 0.8, out: 2},
	{at: 212.4, stop: 230.4, file: "m_end", dB: -4, in: 0.1, out: 0.4},
	{at: 229.4, stop: 255.4, file: "m_credits", dB: -3, out: 0.3},
}

var effects = []sound{
	{at: 0, stop: 29.5, file: "mill", dB: -10, in: 1, out: 2, loop: true, pan: -0.4},
	{at: 0, stop: 29.5, file: "../dog/raw/birds", dB: 0, in: 1, out: 1, loop: true},
	{at: 63.7, stop: 126.4, file: "../dog/raw/birds", dB: 0, in: 1, out: 1, loop: true},
	{at: 98.55, stop: 101.5, file: "crow", dB: -8, out: 0.2, pan: 0.2},
	{at: 123.65, stop: 125.1, file: "flap", dB: -8, out: 0.2},
	{at: 135.4, stop: 184.0, file: "night", dB: -4, in: 1, out: 0.3, loop: true},
	{at: 149.1, stop: 157.0, file: "laugh", dB: -14, in: 0.4, out: 1, pan: 0.3},
	{at: 157.0, stop: 183.5, file: "laugh", dB: -19, in: 0.8, out: 1, loop: true, pan: 0.4, filter: "lowpass=f=600"},
	{at: 171.05, stop: 172, file: "thump", dB: 4}, {at: 174.68, stop: 175.6, file: "thump", dB: 1},
	{at: 177.6, stop: 178.9, file: "flap", dB: -10, out: 0.2}, {at: 178.28, stop: 179.2, file: "thump", dB: -4},
	{at: 184.05, stop: 187.4, file: "bray", dB: -8, out: 0.3, pan: -0.2}, {at: 184.5, stop: 188.0, file: "howl", dB: -9, out: 0.3, pan: 0.2},
	{at: 185.0, stop: 188.4, file: "yowl", dB: -9, out: 0.3, pan: -0.1}, {at: 185.6, stop: 188.6, file: "crow", dB: -10, out: 0.3, pan: 0.1},
	{at: 187.0, stop: 189.4, file: "bray", dB: -9, out: 0.4, pan: -0.2},
	{at: 189.45, stop: 191.9, file: "crash", dB: -6, out: 0.4},
	{at: 190.3, stop: 195.3, file: "run", dB: -2, out: 1.2, pan: 0.4},
	{at: 190.8, stop: 194.3, file: "howl", dB: -15, out: 1, pan: 0.2},
	{at: 196.0, stop: 213.9, file: "fire", dB: -12, in: 0.6, out: 0.8, loop: true, pan: 0.3},
	{at: 203.0, stop: 213.5, file: "purr", dB: -9, in: 1.5, out: 1, loop: true, pan: 0.1},
	{at: 213.8, stop: 230.4, file: "../dog/raw/birds", dB: 0, in: 0.8, out: 1, loop: true},
	{at: 215.1, stop: 218, file: "dawncrow", dB: -10, out: 0.3, pan: -0.1},
	{at: 229.4, stop: 255.0, file: "../dog/raw/birds", dB: -2, in: 0.5, out: 1, loop: true},
	{at: 255.2, stop: 264.8, file: "fire", dB: -12, in: 0.8, out: 1.5, loop: true, pan: 0.3},
}

// The dog scene. In German it was mixed first, by dog/mix.sh, and comes in one piece.
var dogScene = []sound{
	{at: 29.5, stop: 55.95, file: "../dog/raw/bed", dB: -5, in: 0.3, out: 0.85},
	{at: 58.63, stop: 63.7, file: "../dog/raw/march", dB: -3, out: 1.5},
	{at: 29.5, stop: 63.7, file: "../dog/raw/birds", dB: 1, in: 0.4, out: 1, loop: true},
	{at: 29.9, stop: 33.9, file: "../dog/tracks/steps.wav", dB: 2, in: 1.4, loop: true},
	{at: 33.7, stop: 39.7, file: "../dog/raw/pant", dB: 2, in: 0.6, out: 0.8},
	{at: 58.2, stop: 59.6, file: "../dog/raw/jump", dB: -2},
	{at: 59.6, stop: 60.8, file: "../dog/raw/bark", dB: -7},
	{at: 60.1, stop: 63.7, file: "../dog/tracks/steps.wav", out: 1.4, loop: true},
}

// mark pins a second of the film to a second of the score.
type mark struct{ film, score float64 }

// clock runs through marks in order, straight from one to the next.
type clock []mark

func (c clock) film(score float64) float64 {
	for i := 1; i < len(c); i++ {
		if a, b := c[i-1], c[i]; score <= b.score || i == len(c)-1 {
			return a.film + (score-a.score)*(b.film-a.film)/(b.score-a.score)
		}
	}
	return score
}

// word is one spoken word, in seconds of film.
type word struct {
	text     string
	from, to float64
}

func must[T any](v T, err error) T {
	if err != nil {
		if e, ok := err.(*exec.ExitError); ok {
			log.Fatalf("%v: %s", err, e.Stderr)
		}
		log.Fatal(err)
	}
	return v
}

func db(x float64) float64 { return math.Pow(10, x/20) }

// decode reads a file as interleaved stereo.
func decode(path, filter string) []float32 {
	args := []string{"-v", "error", "-i", path}
	if filter != "" {
		args = append(args, "-af", filter)
	}
	b := must(exec.Command("ffmpeg", append(args, "-ac", "2", "-ar", strconv.Itoa(rate), "-f", "f32le", "-")...).Output())
	out := make([]float32, len(b)/4)
	for i := range out {
		out[i] = math.Float32frombits(binary.LittleEndian.Uint32(b[4*i:]))
	}
	return out
}

func encode(path string, x []float32) {
	cmd := exec.Command("ffmpeg", "-v", "error", "-y", "-f", "f32le", "-ar", strconv.Itoa(rate), "-ac", "2", "-i", "-", "-c:a", "pcm_f32le", path)
	in := must(cmd.StdinPipe())
	if err := cmd.Start(); err != nil {
		log.Fatal(err)
	}
	if err := binary.Write(in, binary.LittleEndian, x); err != nil {
		log.Fatal(err)
	}
	in.Close()
	if err := cmd.Wait(); err != nil {
		log.Fatal(err)
	}
}

var integrated = regexp.MustCompile(`(?m)^ +I: +(-?[0-9.]+) LUFS`)

func loudness(path string) float64 {
	b := must(exec.Command("ffmpeg", "-hide_banner", "-i", path, "-af", "ebur128", "-f", "null", "-").CombinedOutput())
	m := integrated.FindAllStringSubmatch(string(b), -1)
	if m == nil {
		log.Fatalf("no loudness for %s", path)
	}
	return must(strconv.ParseFloat(m[len(m)-1][1], 64))
}

func sides(pan float64) [2]float64 {
	return [2]float64{1 - 0.35*math.Max(pan, 0), 1 + 0.35*math.Min(pan, 0)}
}

// on moves a sound from the score to the film. An effect keeps its length.
func (s sound) on(c clock) sound {
	long := s.stop - s.at
	s.at, s.stop = c.film(s.at), c.film(s.stop)
	if !s.loop && !strings.Contains(s.file, "m_") {
		s.stop = s.at + long
	}
	return s
}

func add(bus []float32, s sound) {
	path := "raw/" + s.file
	if !strings.HasSuffix(path, ".wav") {
		path += ".mp3"
	}
	x := decode(path, s.filter)
	gain, side := db(s.dB), sides(s.pan)
	first, n := int(s.at*rate), int((s.stop-s.at)*rate)
	skip := int(s.from * rate)
	if missing := s.from + s.stop - s.at - float64(len(x)/2)/rate; missing > 0.05 && !s.loop && strings.Contains(s.file, "m_") {
		log.Printf("SHORT: %s ends %.1f s early", s.file, missing)
	}
	for i := 0; i < n; i++ {
		k := i + skip
		if s.loop {
			k %= len(x) / 2
		}
		if 2*k+1 >= len(x) || 2*(first+i)+1 >= len(bus) {
			break
		}
		g := gain
		if t := float64(i) / rate; t < s.in {
			g *= t / s.in
		}
		if t := float64(n-i) / rate; t < s.out {
			g *= t / s.out
		}
		for c := range 2 {
			bus[2*(first+i)+c] += float32(float64(x[2*k+c]) * g * side[c])
		}
	}
}

type script struct {
	Scenes map[string][][2]string `json:"scenes"`
}
type take struct {
	Segments []struct {
		Start float64 `json:"start_time_seconds"`
		End   float64 `json:"end_time_seconds"`
		First int     `json:"character_start_index"`
		Last  int     `json:"character_end_index"`
	} `json:"voice_segments"`
	Alignment struct {
		Chars []string  `json:"characters"`
		From  []float64 `json:"character_start_times_seconds"`
		To    []float64 `json:"character_end_times_seconds"`
	} `json:"alignment"`
}

// words reads the spoken words of one segment, in seconds of the take. What
// stands in brackets is direction, not text.
func (t take) words(seg int) []word {
	var out []word
	var now word
	flush := func() {
		if strings.IndexFunc(now.text, unicode.IsLetter) >= 0 {
			out = append(out, now)
		}
		now = word{}
	}
	aside := false
	for i := t.Segments[seg].First; i < t.Segments[seg].Last; i++ {
		c := t.Alignment.Chars[i]
		switch {
		case c == "[":
			flush()
			aside = true
		case c == "]":
			aside = false
		case aside:
		case strings.TrimSpace(c) == "":
			flush()
		default:
			if now.text == "" {
				now.from = t.Alignment.From[i]
			}
			now.text += c
			now.to = t.Alignment.To[i]
		}
	}
	flush()
	return out
}

// settle moves each border between two speakers to the quietest spot close by.
// The borders in a take can fall into the last sound of a word.
func settle(t *take, path string) {
	x := decode(path, "")
	for i := 1; i < len(t.Segments); i++ {
		best, at := math.Inf(1), t.Segments[i].Start
		for b := at - 0.15; b < at+0.4; b += 0.01 {
			e := 0.0
			for k := int((b - 0.03) * rate); k < int((b+0.03)*rate) && 2*k < len(x); k++ {
				e += float64(x[2*k]) * float64(x[2*k])
			}
			if e < best {
				best = e
				t.Segments[i-1].End, t.Segments[i].Start = b, b
			}
		}
	}
}

var tag = regexp.MustCompile(`\[[^\]]*\] ?`)

func stamp(t float64) string {
	ms := int(t*1000 + 0.5)
	return fmt.Sprintf("%02d:%02d:%02d,%03d", ms/3600000, ms/60000%60, ms/1000%60, ms%1000)
}

func main() {
	log.SetFlags(0)
	lang, job := "de", ""
	for _, a := range os.Args[1:] {
		if a == "record" {
			job = a
		} else {
			lang = a
		}
	}
	if job == "record" {
		record(lang)
		return
	}
	special := strings.HasPrefix(lang, "special/")
	if special {
		run, lines, music, effects = specialRun, specialLines, specialMusic, specialEffects
	}
	// These films play the score as it stands.
	home := lang == "de" || special
	var s script
	if err := json.Unmarshal(must(os.ReadFile(lang+"/script.json")), &s); err != nil {
		log.Fatal(err)
	}

	// Cut the lines out of the takes and see when each one starts and ends.
	type spoken struct {
		line
		name, who, text string
		x               []float32
		gain            float64
		from, to        float64 // in seconds from the start of x
		words           []word
	}
	var said []spoken
	for _, l := range lines {
		q := spoken{line: l, name: fmt.Sprintf("%s-%d", l.scene, l.seg), who: s.Scenes[l.scene][l.seg][0]}
		q.text = strings.TrimSpace(tag.ReplaceAllString(s.Scenes[l.scene][l.seg][1], ""))
		if home && l.scene == "dog" {
			said = append(said, q)
			continue
		}
		var tk take
		if err := json.Unmarshal(must(os.ReadFile(lang+"/takes/"+l.scene+".json")), &tk); err != nil {
			log.Fatal(err)
		}
		if special {
			settle(&tk, lang+"/takes/"+l.scene+".wav")
		}
		g := tk.Segments[l.seg]
		clip := lang + "/tracks/" + q.name + ".wav"
		// The next speaker starts right on the segment border, so cut a hair early.
		start := math.Max(g.Start-0.03, 0)
		stop := g.End - 0.03
		if l.seg == len(tk.Segments)-1 {
			// The last segment may be marked too short. Nobody follows, so take it all.
			stop = 1e3
		}
		f := fmt.Sprintf("atrim=%.3f:%.3f,asetpts=PTS-STARTPTS,highpass=f=65,afade=t=in:d=0.012,areverse,afade=t=in:d=0.04,areverse", start, stop)
		if out, err := exec.Command("ffmpeg", "-v", "error", "-y", "-i", lang+"/takes/"+l.scene+".wav", "-af", f, clip).CombinedOutput(); err != nil {
			log.Fatalf("%s: %s", clip, out)
		}
		q.x = decode(clip, "")
		q.gain = db(-15 + l.dB - loudness(clip))
		q.from = -1
		for i := 0; i < len(q.x)/2; i++ {
			if math.Abs(float64(q.x[2*i])*q.gain) > 0.02 {
				q.to = float64(i) / rate
				if q.from < 0 {
					q.from = q.to
				}
			}
		}
		for _, w := range tk.words(l.seg) {
			q.words = append(q.words, word{w.text, w.from - start, w.to - start})
		}
		said = append(said, q)
	}

	// The original writes down when its lines sound. Every other language bends the clock to fit.
	score := map[string][2]float64{}
	when := clock{{0, 0}}
	if special {
		end := 0.0
		for i := range said {
			q := &said[i]
			if q.at < 0 {
				q.at = end - q.at - q.from
			}
			end = q.at + q.to
		}
	} else if home {
		for _, q := range said {
			if q.x != nil {
				score[q.name] = [2]float64{math.Round((q.at+q.from)*1000) / 1000, math.Round((q.at+q.to)*1000) / 1000}
			}
		}
		for i, end := range []float64{37.6, 41.2, 50.3, 55.8, 59.0} {
			score[fmt.Sprintf("dog-%d", i)] = [2]float64{[]float64{31.2, 38.5, 42.1, 50.4, 56.0}[i], end}
		}
		save("score.json", append(must(json.MarshalIndent(score, "", "  ")), '\n'))
	} else if !home {
		if err := json.Unmarshal(must(os.ReadFile("score.json")), &score); err != nil {
			log.Fatal(err)
		}
		for i := range said {
			q, last := &said[i], when[len(when)-1]
			w := score[q.name]
			from := last.film + w[0] - last.score
			long := math.Max(q.to-q.from, (w[1]-w[0])/quickest)
			when = append(when, mark{from, w[0]}, mark{from + long, w[1]})
			q.at = from - q.from
			fmt.Printf("%-10s scene at %.2f of its speed\n", q.name, (w[1]-w[0])/long)
		}
	}
	last := when[len(when)-1]
	length := math.Ceil((last.film+run-last.score)*poses-1e-6) / poses
	when = append(when, mark{length, last.score + length - last.film})

	size := 2 * int(math.Ceil(length*rate))
	vox, bed, foley := make([]float32, size), make([]float32, size), make([]float32, size)
	mouths, words := map[string][]float64{}, map[string][]word{}
	for _, who := range []string{"E", "H", "K", "R"} {
		mouths[who] = make([]float64, int(math.Ceil(length*poses))+1)
	}
	type sub struct {
		from, to float64
		text     string
	}
	var subs []sub
	end := 0.0
	for _, q := range said {
		if q.x == nil {
			subs = append(subs, sub{score[q.name][0], score[q.name][1], q.text})
			continue
		}
		side, first := sides(q.pan), int(q.at*rate)
		for i := 0; i < len(q.x)/2; i++ {
			for c := range 2 {
				if k := 2*(first+i) + c; k >= 0 {
					vox[k] += float32(float64(q.x[2*i]) * q.gain * side[c])
				}
			}
		}
		if q.at+q.from < end {
			log.Printf("OVERLAP: %s starts at %.2f, the line before ends at %.2f", q.name, q.at+q.from, end)
		}
		end = q.at + q.to
		fmt.Printf("%-12s %s %7.2f-%7.2f  gain %+5.1f dB\n", q.name, q.who, q.at+q.from, end, 20*math.Log10(q.gain))
		subs = append(subs, sub{q.at + q.from, end + 0.3, q.text})
		if m := mouths[q.who]; m != nil {
			for _, w := range q.words {
				words[q.who] = append(words[q.who], word{w.text, w.from + q.at, w.to + q.at})
			}
			for p := range m {
				a := int(float64(p)/poses*rate) - first
				e := 0.0
				for i := a; i < a+rate/poses; i++ {
					if i >= 0 && i < len(q.x)/2 {
						v := float64(q.x[2*i]) * q.gain
						e += v * v
					}
				}
				level := 10 * math.Log10(e/(rate/poses)+1e-9)
				m[p] = math.Max(m[p], math.Min(math.Max((level+33)/20, 0), 1))
			}
		}
	}
	for _, m := range music {
		add(bed, m.on(when))
	}
	for _, e := range effects {
		add(foley, e.on(when))
	}
	if !home {
		add(bed, dogScene[0].on(when))
		add(bed, dogScene[1].on(when))
		for _, e := range dogScene[2:] {
			add(foley, e.on(when))
		}
	}
	// Music steps back while somebody speaks: 9 dB, quick down, slow up.
	env, duck := 0.0, 1.0
	mix := make([]float32, size)
	for i := 0; i < size; i += 2 {
		look := min(i+2*rate/12, size-2) // 83 ms ahead
		env = math.Max(math.Abs(float64(vox[look])), env*0.99992)
		goal, step := 1.0, 1.0/(0.45*rate)
		if env > 0.03 {
			goal, step = db(-9), 1.0/(0.07*rate)
		}
		duck += (goal - duck) * step
		for c := range 2 {
			mix[i+c] = vox[i+c] + bed[i+c]*float32(duck) + foley[i+c]*float32(0.6+0.4*duck)
		}
	}
	// The dog scene was mixed first and keeps its own balance.
	if home && !special {
		dog := decode("dog/tracks/premix.wav", "")
		for i, first := 0, 2*int(29.5*rate); i < len(dog) && first+i < size; i++ {
			mix[first+i] += dog[i]
		}
		var jaws map[string][]float64
		if err := json.Unmarshal(must(os.ReadFile("dog/jaws.json")), &jaws); err != nil {
			log.Fatal(err)
		}
		for who, m := range jaws {
			copy(mouths[who][int(29.5*poses):], m)
		}
	}
	premix, film := lang+"/tracks/premix.wav", lang+"/film.wav"
	encode(premix, mix)
	gain := -16 - loudness(premix)
	if out, err := exec.Command("ffmpeg", "-v", "error", "-y", "-i", premix, "-af", fmt.Sprintf("volume=%.2fdB,alimiter=limit=0.80:attack=4:release=60:level=false", gain), "-c:a", "pcm_s16le", film).CombinedOutput(); err != nil {
		log.Fatalf("%s", out)
	}
	fmt.Printf("gain %+.2f dB, film %.2f s, %.1f LUFS\n", gain, length, loudness(film))

	var b strings.Builder
	up := strings.ToUpper(strings.ReplaceAll(lang, "/", "_"))
	fmt.Fprintf(&b, "/// What the recordings in this language tell the picture. Written by sound; do not edit.\nnamespace bloodshot.stadtmusikanten\n\n")
	fmt.Fprintf(&b, "/// Seconds of film against seconds of score.\npub const %s_CLOCK: [Mark; %d] = [\n", up, len(when))
	for _, m := range when {
		fmt.Fprintf(&b, "    Mark { film: %.3f, score: %.3f }\n", m.film, m.score)
	}
	b.WriteString("]\n\n/// How loud each animal is, twelve times a second from the first frame.")
	for _, w := range [][2]string{{"E", "DONKEY"}, {"H", "DOG"}, {"K", "CAT"}, {"R", "ROOSTER"}} {
		m := mouths[w[0]]
		fmt.Fprintf(&b, "\npub const %s_%s: [f32; %d] = [", up, w[1], len(m))
		for i, v := range m {
			if i > 0 {
				b.WriteString(", ")
			}
			fmt.Fprintf(&b, "%.2f", v)
		}
		b.WriteString("]\n")
	}
	// The engine knows lip shapes for English only.
	if filepath.Base(lang) == "en" {
		for _, w := range [][2]string{{"E", "DONKEY"}, {"H", "DOG"}, {"K", "CAT"}, {"R", "ROOSTER"}} {
			fmt.Fprintf(&b, "\npub const %s_%s_WORDS: [bloodshot.viseme.TimedWord; %d] = [\n", up, w[1], len(words[w[0]]))
			for _, q := range words[w[0]] {
				fmt.Fprintf(&b, "    bloodshot.viseme.TimedWord { text: %q, start_s: %.3f, end_s: %.3f }\n", strings.TrimFunc(q.text, func(r rune) bool { return !unicode.IsLetter(r) }), q.from, q.to)
			}
			b.WriteString("]\n")
		}
	}
	save("../film/voices_"+strings.ReplaceAll(lang, "/", "_")+".blood", []byte(b.String()))

	b.Reset()
	for i, q := range subs {
		if i+1 < len(subs) {
			q.to = math.Min(q.to, subs[i+1].from-0.02)
		}
		fmt.Fprintf(&b, "%d\n%s --> %s\n%s\n\n", i+1, stamp(q.from), stamp(q.to), q.text)
	}
	save("../"+map[string]string{"de": "bremer-stadtmusikanten", "en": "bremen-town-musicians", "special/de": "etwas-schlimmeres-als-der-tod", "special/en": "something-worse-than-death"}[lang]+".srt", []byte(b.String()))
}
