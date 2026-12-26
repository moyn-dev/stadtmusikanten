// Command sound lays the recorded voices, the music and the effects of the
// Stadtmusikanten on one clock. It writes film.wav, the mouth table for the
// picture and the subtitles. Run it from sound with `go run .`; `go run . record` records everything first.
package main

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
)

const (
	rate  = 48000
	run   = 265.0 // seconds, as RUN_S in shots.blood
	poses = 12    // a second
	table = "../film/mouths.blood"
)

// line places one segment of a take. dB shifts it from the common voice level.
type line struct {
	at    float64
	scene string
	seg   int
	dB    float64
	pan   float64
}

var lines = []line{
	{1.6, "title", 0, 0, 0},
	{8.0, "mill", 0, 0, 0}, {17.4, "mill", 1, 0, -0.3}, {20.5, "mill", 2, 0, 0.1},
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

func add(bus []float32, s sound) {
	x := decode("raw/"+s.file+".mp3", s.filter)
	gain, side := db(s.dB), sides(s.pan)
	first, n := int(s.at*rate), int((s.stop-s.at)*rate)
	skip := int(s.from * rate)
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
	} `json:"voice_segments"`
}

var tag = regexp.MustCompile(`\[[^\]]*\] ?`)

func stamp(t float64) string {
	ms := int(t*1000 + 0.5)
	return fmt.Sprintf("%02d:%02d:%02d,%03d", ms/3600000, ms/60000%60, ms/1000%60, ms%1000)
}

func main() {
	log.SetFlags(0)
	if len(os.Args) > 1 && os.Args[1] == "record" {
		record()
		return
	}
	size := 2 * int(math.Ceil(run*rate))
	vox, bed, foley := make([]float32, size), make([]float32, size), make([]float32, size)
	var s script
	if err := json.Unmarshal(must(os.ReadFile("script.json")), &s); err != nil {
		log.Fatal(err)
	}
	mouths := map[string][]float64{}
	for _, who := range []string{"E", "H", "K", "R"} {
		mouths[who] = make([]float64, int(math.Ceil(run*poses))+1)
	}
	type sub struct {
		from, to float64
		text     string
	}
	var subs []sub
	end := 0.0
	for _, l := range lines {
		var tk take
		if err := json.Unmarshal(must(os.ReadFile("takes/"+l.scene+".json")), &tk); err != nil {
			log.Fatal(err)
		}
		g := tk.Segments[l.seg]
		who, text := s.Scenes[l.scene][l.seg][0], s.Scenes[l.scene][l.seg][1]
		clip := fmt.Sprintf("tracks/%s-%d.wav", l.scene, l.seg)
		// The next speaker starts right on the segment border, so cut a hair early.
		f := fmt.Sprintf("atrim=%.3f:%.3f,asetpts=PTS-STARTPTS,highpass=f=65,afade=t=in:d=0.012,areverse,afade=t=in:d=0.04,areverse", math.Max(g.Start-0.03, 0), g.End-0.03)
		if out, err := exec.Command("ffmpeg", "-v", "error", "-y", "-i", "takes/"+l.scene+".wav", "-af", f, clip).CombinedOutput(); err != nil {
			log.Fatalf("%s: %s", clip, out)
		}
		x := decode(clip, "")
		gain := db(-15 + l.dB - loudness(clip))
		side, first := sides(l.pan), int(l.at*rate)
		var from, to float64 = -1, 0
		for i := 0; i < len(x)/2; i++ {
			v := float64(x[2*i]) * gain
			if math.Abs(v) > 0.02 {
				to = float64(i) / rate
				if from < 0 {
					from = to
				}
			}
			for c := range 2 {
				vox[2*(first+i)+c] += float32(v * side[c])
			}
		}
		if l.at+from < end {
			log.Printf("OVERLAP: %s starts at %.2f, the line before ends at %.2f", clip, l.at+from, end)
		}
		end = l.at + to
		fmt.Printf("%-12s %s %7.2f-%7.2f  gain %+5.1f dB\n", strings.TrimSuffix(clip[7:], ".wav"), who, l.at+from, end, 20*math.Log10(gain))
		subs = append(subs, sub{l.at + from, end + 0.3, tag.ReplaceAllString(text, "")})
		if m := mouths[who]; m != nil {
			for p := range m {
				a := int(float64(p)/poses*rate) - first
				e := 0.0
				for i := a; i < a+rate/poses; i++ {
					if i >= 0 && i < len(x)/2 {
						v := float64(x[2*i]) * gain
						e += v * v
					}
				}
				level := 10 * math.Log10(e/(rate/poses)+1e-9)
				m[p] = math.Max(m[p], math.Min(math.Max((level+33)/20, 0), 1))
			}
		}
	}
	for _, m := range music {
		add(bed, m)
	}
	for _, e := range effects {
		add(foley, e)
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
	dog := decode("dog/tracks/premix.wav", "")
	for i, first := 0, 2*int(29.5*rate); i < len(dog) && first+i < size; i++ {
		mix[first+i] += dog[i]
	}
	encode("tracks/premix.wav", mix)
	gain := -16 - loudness("tracks/premix.wav")
	if out, err := exec.Command("ffmpeg", "-v", "error", "-y", "-i", "tracks/premix.wav", "-af", fmt.Sprintf("volume=%.2fdB,alimiter=limit=0.80:attack=4:release=60:level=false", gain), "-c:a", "pcm_s16le", "film.wav").CombinedOutput(); err != nil {
		log.Fatalf("%s", out)
	}
	fmt.Printf("gain %+.2f dB, film %.1f LUFS\n", gain, loudness("film.wav"))

	var b strings.Builder
	b.WriteString("/// Mouth opening per pose, twelve a second from the first frame, measured from the recordings.\n/// Written by sound; do not edit.\nnamespace bloodshot.stadtmusikanten\n")
	for _, w := range [][2]string{{"E", "DONKEY"}, {"H", "DOG"}, {"K", "CAT"}, {"R", "ROOSTER"}} {
		m := mouths[w[0]]
		fmt.Fprintf(&b, "\npub const %s_MOUTH: [f32; %d] = [", w[1], len(m))
		for i, v := range m {
			if i > 0 {
				b.WriteString(", ")
			}
			fmt.Fprintf(&b, "%.2f", v)
		}
		b.WriteString("]\n")
	}
	if err := os.WriteFile(table, []byte(b.String()), 0o644); err != nil {
		log.Fatal(err)
	}
	dogLines := []sub{
		{31.2, 37.6, "Er war noch nicht weit gekommen, da lag ein alter Jagdhund am Weg und japste, als hätte er sich müde gelaufen."},
		{38.5, 41.2, "Na? Was japst du denn so?"}, {42.1, 50.3, "Ach. Ich bin alt. Zur Jagd tauge ich nicht mehr. Da wollte mein Herr mich totschlagen."},
		{50.4, 55.8, "Dann komm mit nach Bremen. Ich spiele die Laute, und du schlägst die Pauke."}, {56.0, 59.0, "Pauke? Pauke kann ich!"},
	}
	var all []sub
	for _, q := range subs {
		if q.from > 60 && dogLines != nil {
			all, dogLines = append(all, dogLines...), nil
		}
		all = append(all, q)
	}
	b.Reset()
	for i, q := range all {
		if i+1 < len(all) {
			q.to = math.Min(q.to, all[i+1].from-0.02)
		}
		fmt.Fprintf(&b, "%d\n%s --> %s\n%s\n\n", i+1, stamp(q.from), stamp(q.to), q.text)
	}
	if err := os.WriteFile("../bremer-stadtmusikanten.srt", []byte(b.String()), 0o644); err != nil {
		log.Fatal(err)
	}
}
