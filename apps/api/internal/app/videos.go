package app

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"ultramedia/media-core/domain"
	"ultramedia/media-core/storage"

	jobcontracts "ultramedia/job-contracts"
)

// thumbnailAtSecond is where the thumbnail is taken until the metadata job
// provides the duration.
const thumbnailAtSecond = 3

// ErrUnknownJobType is returned for a job type that is not in the job
// table; ErrNotRerunnable for one that runs only with an export.
var (
	ErrUnknownJobType = errors.New("unknown job type")
	ErrNotRerunnable  = errors.New("job type cannot be run again by hand")
)

// subject is what a pipeline job's input is built from: the asset, its
// kind and where its source is stored.
type subject struct {
	AssetID, SourceKey, Kind string
}

// inputs builds, for each job type that can run again by hand (Rerun in
// jobcontracts.JobTypes), its input from the asset alone. A test checks
// that it covers exactly those types.
var inputs = map[string]func(s subject) any{
	jobcontracts.JobTypeWriteScript: func(s subject) any {
		return jobcontracts.WriteScriptInput{AssetID: s.AssetID, SourceKey: s.SourceKey}
	},
	jobcontracts.JobTypeSynthesizeSpeech: func(s subject) any {
		return jobcontracts.SynthesizeSpeechInput{AssetID: s.AssetID, NarrationKey: storage.NarrationKey(s.AssetID)}
	},
	jobcontracts.JobTypeExtractMetadata: func(s subject) any {
		return jobcontracts.ExtractMetadataInput{AssetID: s.AssetID, StorageKey: s.SourceKey}
	},
	jobcontracts.JobTypeGenerateThumbnail: func(s subject) any {
		return jobcontracts.GenerateThumbnailInput{AssetID: s.AssetID, StorageKey: s.SourceKey, AtSecond: thumbnailAtSecond}
	},
	jobcontracts.JobTypeTranscodeHLS: func(s subject) any {
		return jobcontracts.TranscodeHLSInput{AssetID: s.AssetID, StorageKey: s.SourceKey}
	},
	jobcontracts.JobTypeExtractAudio: func(s subject) any {
		return jobcontracts.ExtractAudioInput{AssetID: s.AssetID, StorageKey: s.SourceKey, AudioKey: storage.AudioKey(s.AssetID)}
	},
	// A video or a sound file is listened to from its source; a text from
	// its narration, which also gives the audio to transcribe (docs/adr/0045).
	jobcontracts.JobTypePackageAudio: func(s subject) any {
		in := jobcontracts.PackageAudioInput{AssetID: s.AssetID, InputKey: s.SourceKey, OutputKey: storage.ListenKey(s.AssetID)}
		if s.Kind == jobcontracts.KindText {
			in.InputKey, in.AudioKey = storage.NarrationKey(s.AssetID), storage.AudioKey(s.AssetID)
		}
		return in
	},
	// Empty language: Whisper detects it.
	jobcontracts.JobTypeTranscribeAudio: func(s subject) any {
		return jobcontracts.TranscribeAudioInput{AssetID: s.AssetID, AudioKey: storage.AudioKey(s.AssetID)}
	},
	jobcontracts.JobTypeAnalyzeTranscript: func(s subject) any { return jobcontracts.AnalyzeTranscriptInput{AssetID: s.AssetID} },
	jobcontracts.JobTypeSuggestClips:      func(s subject) any { return jobcontracts.SuggestClipsInput{AssetID: s.AssetID} },
	jobcontracts.JobTypeTrackFaces: func(s subject) any {
		return jobcontracts.TrackFacesInput{AssetID: s.AssetID, StorageKey: s.SourceKey}
	},
}

// JobInput builds the JSON input of a pipeline job for a video.
func JobInput(jobType, assetID, sourceKey string) ([]byte, error) {
	return jobInput(jobType, subject{AssetID: assetID, SourceKey: sourceKey, Kind: jobcontracts.KindVideo})
}

func jobInput(jobType string, s subject) ([]byte, error) {
	build, ok := inputs[jobType]
	if !ok {
		return nil, fmt.Errorf("%w %q", ErrUnknownJobType, jobType)
	}
	return json.Marshal(build(s))
}

// pipelineJobs builds one pending job per step of the asset kind's pipeline,
// in order, with distinct times that keep the order when the jobs are listed.
// With skipAI it leaves out the steps the AI worker runs (AI_ENABLED=false).
func pipelineJobs(s subject, skipAI bool, base time.Time, newID func() string) ([]domain.Job, error) {
	steps := jobcontracts.PipelineFor(s.Kind)
	if skipAI {
		steps = jobcontracts.MediaPipeline(s.Kind)
	}
	jobs := make([]domain.Job, 0, len(steps))
	for i, jobType := range steps {
		payload, err := jobInput(jobType, s)
		if err != nil {
			return nil, err
		}
		jobs = append(jobs, domain.Job{ID: newID(), AssetID: s.AssetID, Type: jobType, InputJSON: payload,
			Status: domain.JobPending, CreatedAt: base.Add(time.Duration(i) * time.Millisecond)})
	}
	return jobs, nil
}

// clock and IDs, fixed by tests.
type clock struct {
	Now   func() time.Time
	NewID func() string
}

func (c clock) now() time.Time {
	if c.Now != nil {
		return c.Now()
	}
	return time.Now()
}

func (c clock) newID() string {
	if c.NewID != nil {
		return c.NewID()
	}
	return domain.NewID()
}

// ---- Upload ----

// UploadVideo stores an uploaded MP4 video, or a sound file (MP3, M4A or
// WAV: a podcast episode, docs/adr/0045), and starts its pipeline
// (docs/adr/0009): it creates the asset, streams the file to storage while
// counting and hashing it, and records the source with one job per step of
// its kind's pipeline, the first one queued (docs/adr/0034).
type UploadVideo struct {
	Assets   AssetWriter
	Files    Files
	Log      *slog.Logger
	MaxBytes int64
	// SkipAI leaves the AI steps out of the pipeline (AI_ENABLED=false): the
	// media worker alone still makes the asset playable and listenable.
	SkipAI bool
	clock
}

// UploadRequest is the file as it arrives.
type UploadRequest struct {
	Filename string
	Body     io.Reader
}

// Run returns the new asset's ID.
func (uc UploadVideo) Run(ctx context.Context, req UploadRequest) (string, error) {
	log := orDiscard(uc.Log)
	filename := CleanFilename(req.Filename)
	ext := strings.ToLower(filepath.Ext(filename))
	format, ok := uploadFormats[ext]
	if !ok {
		return "", fail(Unsupported, "only .mp4 videos and .mp3, .m4a or .wav sound files are accepted")
	}
	head := make([]byte, 12)
	if _, err := io.ReadFull(req.Body, head); err != nil || !format.sniff(head) {
		return "", fail(Unsupported, "the file is not "+format.what)
	}

	asset := domain.Asset{ID: uc.newID(), Filename: filename, Kind: format.kind, Status: domain.AssetUploading}
	if err := uc.Assets.CreateAsset(ctx, asset); err != nil {
		return "", err
	}
	key := storage.SourceKey(asset.ID)
	if format.kind == jobcontracts.KindAudio {
		key = storage.SourceAudioKey(asset.ID, ext)
	}
	body := &countingReader{r: io.MultiReader(strings.NewReader(string(head)), req.Body), hash: sha256.New(), limit: uc.MaxBytes}
	err := uc.Files.Upload(ctx, key, body, format.mime)
	if err == nil && body.err != nil {
		err = body.err
	}
	if err != nil {
		uc.discard(ctx, asset.ID, key)
		if errors.Is(body.err, errTooLarge) {
			return "", fail(TooLarge, fmt.Sprintf("file is larger than %d MB", uc.MaxBytes>>20))
		}
		cause := err
		if body.err != nil {
			cause = body.err // the request's own error, such as a body over its size limit
		}
		log.Error("upload failed", "asset_id", asset.ID, "error", err)
		return "", &Error{Kind: Unavailable, Msg: "upload failed", Err: cause}
	}

	src := domain.Source{ID: uc.newID(), AssetID: asset.ID, StorageKey: key, MimeType: format.mime,
		SizeBytes: body.n, Checksum: hex.EncodeToString(body.hash.Sum(nil))}
	jobs, err := pipelineJobs(subject{AssetID: asset.ID, SourceKey: key, Kind: format.kind}, uc.SkipAI, uc.now(), uc.newID)
	if err == nil {
		err = uc.Assets.CompleteUpload(ctx, src, jobs)
	}
	if err != nil {
		uc.discard(ctx, asset.ID, key)
		return "", err
	}
	log.Info("asset uploaded", "asset_id", asset.ID, "bytes", src.SizeBytes)
	return asset.ID, nil
}

// discard removes what a failed upload left behind, even if the caller went away.
func (uc UploadVideo) discard(ctx context.Context, assetID, key string) {
	log := orDiscard(uc.Log)
	removeFile(ctx, uc.Files, log, key)
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	if err := uc.Assets.DeleteAsset(ctx, assetID); err != nil {
		log.Warn("could not delete asset of failed upload", "asset_id", assetID, "error", err)
	}
}

// ---- Delete ----

// DeleteVideo removes a video, everything recorded about it and all its
// stored files (docs/adr/0027). The database goes first: once it is done the
// video is gone for everyone, and a storage failure only leaves files
// behind, which are logged with where they are. It waits until no job of the
// asset is pending or running, and an upload in progress cannot be deleted.
type DeleteVideo struct {
	Assets Assets
	Writer AssetWriter
	Files  Files
	Log    *slog.Logger
}

func (uc DeleteVideo) Run(ctx context.Context, assetID string) error {
	if err := assetExists(ctx, uc.Assets, assetID); err != nil {
		return err
	}
	if err := deleteProblem(uc.Writer.DeleteAssetIfIdle(ctx, assetID), "the video"); err != nil {
		return err
	}
	prefix := storage.AssetPrefix(assetID)
	n, err := uc.Files.DeletePrefix(context.WithoutCancel(ctx), prefix)
	logDeleted(orDiscard(uc.Log), err, "asset deleted", "asset_id", assetID, "files", n, "prefix", prefix)
	return nil
}

// assetExists answers NotFound for a malformed or unknown asset.
func assetExists(ctx context.Context, assets Assets, id string) error {
	if !domain.IsID(id) {
		return fail(NotFound, "not found")
	}
	_, err := assets.GetAsset(ctx, id)
	if isNotFound(err) {
		return fail(NotFound, "not found")
	}
	return err
}

// deleteProblem turns a failed delete into the answer for the caller.
func deleteProblem(err error, what string) error {
	switch {
	case err == nil:
		return nil
	case isNotFound(err):
		return fail(NotFound, "not found")
	case errors.Is(err, domain.ErrBusy):
		return &Error{Kind: Conflict, Msg: what + " cannot be deleted while it is uploading or a job is pending or running", Err: err}
	}
	return err
}

// logDeleted logs a deletion. The records are already gone, so a storage
// error only leaves files behind: it is logged rather than failing.
func logDeleted(log *slog.Logger, err error, msg string, args ...any) {
	if err != nil {
		log.Error(msg+", but some files could not be removed", append(args, "error", err)...)
		return
	}
	log.Info(msg, args...)
}

// ---- Run again ----

// RerunJob runs one pipeline job of an asset again, as a new job row so the
// earlier attempts stay in the history (docs/adr/0015), with the jobs that
// work on its result after it (jobcontracts.RerunWith). Only when every job
// of the asset has finished. Running HLS again makes the asset processing
// until it ends (docs/adr/0003). The job is queued with it (docs/adr/0034).
type RerunJob struct {
	Assets Assets
	Jobs   Jobs
	Log    *slog.Logger
	// SkipAI refuses to run an AI step by hand (AI_ENABLED=false): with no AI
	// worker it would wait forever. The media steps still run.
	SkipAI bool
	clock
}

func (uc RerunJob) Run(ctx context.Context, assetID, jobType string) (domain.Job, error) {
	kind, ok := jobcontracts.Lookup(jobType)
	switch {
	case !ok:
		err := fmt.Errorf("%w %q", ErrUnknownJobType, jobType)
		return domain.Job{}, &Error{Kind: Invalid, Msg: err.Error(), Err: err}
	case !kind.Rerun:
		return domain.Job{}, &Error{Kind: Invalid, Err: ErrNotRerunnable,
			Msg: fmt.Sprintf("%s jobs cannot be run again by hand: they run when a clip is exported", kind.Name)}
	}
	if uc.SkipAI && kind.Worker == jobcontracts.WorkerAI {
		return domain.Job{}, fail(Invalid, "AI jobs are disabled on this API (AI_ENABLED=false)")
	}
	if err := assetExists(ctx, uc.Assets, assetID); err != nil {
		return domain.Job{}, err
	}
	asset, err := uc.Assets.GetAsset(ctx, assetID)
	if err != nil {
		return domain.Job{}, err
	}
	if !slices.Contains(jobcontracts.PipelineFor(asset.Kind), jobType) {
		return domain.Job{}, fail(Invalid, fmt.Sprintf("%s jobs do not run for a %s", jobType, cmp.Or(asset.Kind, jobcontracts.KindVideo)))
	}
	src, err := uc.Assets.GetSource(ctx, assetID)
	if isNotFound(err) {
		return domain.Job{}, fail(Conflict, "the asset has no source file")
	}
	if err != nil {
		return domain.Job{}, err
	}
	subj := subject{AssetID: assetID, SourceKey: src.StorageKey, Kind: asset.Kind}
	input, err := jobInput(jobType, subj)
	if errors.Is(err, ErrUnknownJobType) {
		return domain.Job{}, &Error{Kind: Invalid, Msg: err.Error(), Err: err}
	}
	if err != nil {
		return domain.Job{}, err
	}
	now := uc.now()
	job := domain.Job{ID: uc.newID(), AssetID: assetID, Type: jobType, InputJSON: input, Status: domain.JobPending, CreatedAt: now}
	var then []domain.Job
	for _, typ := range jobcontracts.RerunWith[jobType] {
		in, err := jobInput(typ, subj)
		if err != nil {
			return domain.Job{}, err
		}
		then = append(then, domain.Job{ID: uc.newID(), AssetID: assetID, Type: typ, InputJSON: in, CreatedAt: now})
	}
	assetStatus := ""
	if jobType == jobcontracts.PlayableStep(asset.Kind) {
		assetStatus = domain.AssetProcessing
	}
	err = uc.Jobs.CreateJobIfIdle(ctx, job, assetStatus, then...)
	if errors.Is(err, domain.ErrBusy) {
		return domain.Job{}, &Error{Kind: Conflict, Msg: err.Error(), Err: err}
	}
	if err != nil {
		return domain.Job{}, err
	}
	saved, err := uc.Jobs.GetJob(ctx, job.ID)
	if err != nil {
		return domain.Job{}, err
	}
	orDiscard(uc.Log).Info("job queued again", "asset_id", assetID, "job_id", job.ID, "type", job.Type)
	return saved, nil
}
