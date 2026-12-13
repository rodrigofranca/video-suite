package ffmpeg

import (
	"context"
	"log/slog"
	"math"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func streamOf(t *testing.T, path string) string {
	t.Helper()
	out, err := exec.Command("ffprobe", "-v", "error", "-select_streams", "a:0",
		"-show_entries", "stream=codec_name,sample_rate,channels", "-of", "csv=p=0", path).Output()
	if err != nil {
		t.Fatalf("ffprobe %s: %v", path, err)
	}
	return strings.TrimSpace(string(out))
}

// A video, a mono WAV narration and a quiet tone all come out as stereo AAC
// at the same loudness, with the FLAC for transcription when asked.
func TestListenArgs(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg not installed")
	}
	dir := t.TempDir()
	video := filepath.Join(dir, "video.mp4")
	colorVideo(t, video, "red", "320x240", 25, 4, true)
	wav := filepath.Join(dir, "narration.wav")
	if out, err := exec.Command("ffmpeg", "-v", "error", "-y", "-f", "lavfi", "-i", "sine=frequency=300:duration=4",
		"-af", "volume=0.05", "-ac", "1", "-ar", "24000", "-c:a", "pcm_s16le", wav).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}

	for _, in := range []string{video, wav} {
		out := filepath.Join(dir, filepath.Base(in)+".m4a")
		flac := filepath.Join(dir, filepath.Base(in)+".flac")
		if err := Run(context.Background(), ListenArgs(in, out, flac), slog.New(slog.DiscardHandler), Options{}); err != nil {
			t.Fatalf("%s: %v", in, err)
		}
		if got := streamOf(t, out); got != "aac,44100,2" {
			t.Fatalf("%s: listening file %q, want aac,44100,2", in, got)
		}
		if got := streamOf(t, flac); got != "flac,16000,1" {
			t.Fatalf("%s: transcription file %q, want flac,16000,1", in, got)
		}
		_, s, err := ProbeAny(context.Background(), out, "out")
		if err != nil || math.Abs(s.DurationSeconds-4) > 0.3 || s.VideoCodec != "" {
			t.Fatalf("%s: %+v, %v; want 4 s of sound only", in, s, err)
		}
		// The quiet tone was brought up to speech level.
		vol, _ := exec.Command("ffmpeg", "-hide_banner", "-i", out, "-af", "volumedetect", "-f", "null", "-").CombinedOutput()
		if !strings.Contains(string(vol), "mean_volume: -1") && !strings.Contains(string(vol), "mean_volume: -2") {
			t.Fatalf("%s: loudness not evened out:\n%s", in, vol)
		}
	}

	if args := ListenArgs("in", "out.m4a", ""); strings.Contains(strings.Join(args, " "), "flac") {
		t.Fatalf("no transcription file was asked for: %v", args)
	}
}
