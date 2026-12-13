package jobs

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"ultramedia/media-core/domain"
	"ultramedia/media-core/storage"
	"ultramedia/worker/internal/ffmpeg"

	jobcontracts "ultramedia/job-contracts"
)

// PackageAudio makes the file people listen to (docs/adr/0045): the sound of
// the input (the source of a video or a sound file, or a text's narration)
// at an even loudness, as AAC in an M4A file under assets/{id}/listen/,
// which is public. With AudioKey it also stores the FLAC that transcription
// reads, for a text, which has no extract-audio step. An input without
// sound is an error: there would be nothing to listen to.
func (m Media) PackageAudio(ctx context.Context, job Job, in jobcontracts.PackageAudioInput) error {
	if err := validInput(in.AssetID, in.InputKey); err != nil {
		return err
	}
	prefix := storage.AssetPrefix(in.AssetID)
	if in.OutputKey != storage.ListenKey(in.AssetID) || !strings.HasPrefix(in.InputKey, prefix) ||
		(in.AudioKey != "" && in.AudioKey != storage.AudioKey(in.AssetID)) {
		return fmt.Errorf("invalid input: input_key %q, output_key %q, audio_key %q", in.InputKey, in.OutputKey, in.AudioKey)
	}
	url, err := m.Storage.PresignGet(ctx, in.InputKey, sourceURLExpiry)
	if err != nil {
		return err
	}
	_, s, err := ffmpeg.ProbeAny(ctx, url, in.InputKey)
	if err != nil {
		return err
	}
	if s.AudioCodec == "" {
		return fmt.Errorf("%s has no sound: there is nothing to listen to", in.InputKey)
	}

	dir, err := os.MkdirTemp(m.TempDir, "listen-"+in.AssetID+"-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	out := filepath.Join(dir, "audio.m4a")
	flac := ""
	if in.AudioKey != "" {
		flac = filepath.Join(dir, "audio.flac")
	}

	args := ffmpeg.ListenArgs(url, out, flac)
	job.Log.Info("running " + ffmpeg.CommandLine(args, url))
	opts := ffmpeg.Options{Redact: []string{url}}
	if duration := time.Duration(s.DurationSeconds * float64(time.Second)); duration > 0 {
		opts.Progress = func(written time.Duration) { job.Progress(min(int(written*100/duration), 99)) }
	}
	if err := ffmpeg.Run(ctx, args, job.Log, opts); err != nil {
		return err
	}

	_, listened, err := ffmpeg.ProbeAny(ctx, out, "audio.m4a")
	if err != nil {
		return fmt.Errorf("could not read the listening file: %w", err)
	}
	info, err := os.Stat(out)
	if err != nil {
		return err
	}
	if err := m.Storage.UploadFile(ctx, in.OutputKey, out, "audio/mp4"); err != nil {
		return err
	}
	job.Log.Info("uploaded listening file", "key", in.OutputKey, "bytes", info.Size(),
		"duration", fmt.Sprintf("%.1fs", listened.DurationSeconds))

	if flac != "" {
		if err := m.Storage.UploadFile(ctx, in.AudioKey, flac, "audio/flac"); err != nil {
			return err
		}
		meta, _ := json.Marshal(map[string]any{"sampleRate": 16000, "channels": 1, "durationSeconds": listened.DurationSeconds})
		if err := m.Store.CreateArtifact(ctx, domain.Artifact{ID: domain.NewID(), AssetID: in.AssetID, JobID: job.ID,
			Type: domain.ArtifactAudio, StorageKey: in.AudioKey, MetadataJSON: meta}); err != nil {
			return err
		}
		job.Log.Info("uploaded audio for transcription", "key", in.AudioKey)
	}

	meta, _ := json.Marshal(map[string]any{
		"durationSeconds": listened.DurationSeconds, "sizeBytes": info.Size(),
		"codec": "aac", "bitrate": ffmpeg.ListenBitrate, "loudness": "-16 LUFS",
	})
	return m.Store.CreateArtifact(ctx, domain.Artifact{ID: domain.NewID(), AssetID: in.AssetID, JobID: job.ID,
		Type: domain.ArtifactListen, StorageKey: in.OutputKey, MetadataJSON: meta})
}
