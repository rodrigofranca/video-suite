package jobcontracts

import (
	"slices"
	"testing"
)

// MediaPipeline is PipelineFor minus the AI worker's steps, in order.
func TestMediaPipelineLeavesOutTheAIWorker(t *testing.T) {
	for _, kind := range Kinds {
		full := PipelineFor(kind)
		want := make([]string, 0, len(full))
		for _, step := range full {
			if jt, ok := Lookup(step); ok && jt.Worker == WorkerAI {
				continue
			}
			want = append(want, step)
		}
		got := MediaPipeline(kind)
		if !slices.Equal(got, want) {
			t.Fatalf("%s: MediaPipeline = %v, want %v", kind, got, want)
		}
		for _, step := range got {
			if jt, _ := Lookup(step); jt.Worker == WorkerAI {
				t.Fatalf("%s: MediaPipeline kept the AI job %s", kind, step)
			}
		}
	}
	// A video keeps its playback and listening file without the AI.
	if !slices.Contains(MediaPipeline(KindVideo), JobTypePackageAudio) ||
		!slices.Contains(MediaPipeline(KindVideo), JobTypeTranscodeHLS) {
		t.Fatalf("a media-only video pipeline must still play and be listened to")
	}
}
