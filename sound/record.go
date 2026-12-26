package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// cue is a piece of music or an effect, as sounds.json asks for it.
type cue struct {
	File    string  `json:"file"`
	Seconds float64 `json:"seconds"`
	Prompt  string  `json:"prompt"`
	Exact   float64 `json:"exact"`
}

func eleven(args ...string) []byte {
	cmd := exec.Command("elevenlabs", args...)
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	if err != nil {
		log.Fatalf("elevenlabs %s %s: %v\n%s", args[0], args[1], err, out)
	}
	return out
}

func missing(path string) bool {
	_, err := os.Stat(path)
	return err != nil
}

func save(path string, b []byte) {
	if err := os.WriteFile(path, b, 0o644); err != nil {
		log.Fatal(err)
	}
}

// record makes every take, piece of music and effect that is not there yet.
// It needs the ElevenLabs CLI, signed in, on a plan with commercial rights.
func record(lang string) {
	for _, d := range []string{lang + "/takes", lang + "/tracks", "raw", "dog/takes", "dog/raw", "dog/tracks"} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			log.Fatal(err)
		}
	}
	var s struct {
		Voices map[string]string      `json:"voices"`
		Scenes map[string][][2]string `json:"scenes"`
	}
	if err := json.Unmarshal(must(os.ReadFile(lang+"/script.json")), &s); err != nil {
		log.Fatal(err)
	}
	for name, lines := range s.Scenes {
		path := lang + "/takes/" + name
		if lang == "de" && name == "dog" {
			path = "dog/takes/dog"
		}
		if !missing(path + ".wav") {
			continue
		}
		var in []map[string]string
		for _, l := range lines {
			in = append(in, map[string]string{"voice_id": s.Voices[l[0]], "text": l[1]})
		}
		out := eleven("text-to-dialogue", "convert_with_timestamps", "--inputs", string(must(json.Marshal(in))),
			"--model-id", "eleven_v4", "--language-code", filepath.Base(lang), "--output-format", "pcm_48000", "--format", "json")
		var r struct {
			Audio string `json:"audio_base64"`
		}
		if err := json.Unmarshal(out, &r); err != nil {
			log.Fatal(err)
		}
		cmd := exec.Command("ffmpeg", "-v", "error", "-y", "-f", "s16le", "-ar", "48000", "-ac", "1", "-i", "-", path+".wav")
		cmd.Stdin = strings.NewReader(string(must(base64.StdEncoding.DecodeString(r.Audio))))
		if b, err := cmd.CombinedOutput(); err != nil {
			log.Fatalf("%s: %s", path, b)
		}
		save(path+".json", out)
		fmt.Println("voices ", path)
	}
	var c struct{ Music, Effects []cue }
	if err := json.Unmarshal(must(os.ReadFile("sounds.json")), &c); err != nil {
		log.Fatal(err)
	}
	for _, q := range c.Music {
		if !missing(q.File) {
			continue
		}
		body := must(json.Marshal(map[string]any{"prompt": q.Prompt, "music_length_ms": int(q.Seconds * 1000), "force_instrumental": true, "model_id": "music_v2"}))
		eleven("music", "compose", "-o", q.File, "--output-format", "mp3_48000_192", "--json", string(body))
		fmt.Println("music  ", filepath.Base(q.File))
	}
	for _, q := range c.Effects {
		if !missing(q.File) {
			continue
		}
		eleven("text-to-sound-effects", "convert", "-o", q.File, "--text", q.Prompt, "--duration-seconds", fmt.Sprint(q.Seconds),
			"--prompt-influence", fmt.Sprint(q.Exact), "--output-format", "mp3_44100_192")
		fmt.Println("effect ", filepath.Base(q.File))
	}
}
