package jobcontracts

// Job types. The Go media worker runs the FFmpeg jobs (metadata, thumbnail,
// HLS, audio and clip export); the Python AI worker (apps/ai-worker) runs
// transcribe-audio, analyze-transcript, suggest-clips, track-faces and
// translate-transcript. See StreamFor.
const (
	JobTypeExtractMetadata   = "extract-metadata"
	JobTypeGenerateThumbnail = "generate-thumbnail"
	JobTypeTranscodeHLS      = "transcode-hls"
	JobTypeExtractAudio      = "extract-audio"
	JobTypeTranscribeAudio   = "transcribe-audio"
	JobTypeAnalyzeTranscript = "analyze-transcript"
	JobTypeSuggestClips      = "suggest-clips"
	JobTypeTrackFaces        = "track-faces"
	// JobTypeExportClip runs on request, not in the Pipeline.
	JobTypeExportClip = "export-clip"
	// JobTypeTranslateTranscript runs before an export with captions in a
	// language the transcript has no translation into yet (docs/adr/0029).
	JobTypeTranslateTranscript = "translate-transcript"

	// Listening (docs/adr/0045). A text asset's script is written from its
	// source text, then narrated; every asset's sound is then packaged as a
	// file to listen to.
	JobTypeWriteScript      = "write-script"
	JobTypeSynthesizeSpeech = "synthesize-speech"
	JobTypePackageAudio     = "package-audio"
)

// Asset kinds (media_assets.kind, docs/adr/0045): what was uploaded or
// written, which decides the asset's pipeline.
const (
	// KindVideo: an MP4 video, with the whole pipeline.
	KindVideo = "video"
	// KindAudio: a sound file (a podcast episode): no picture, no clips.
	KindAudio = "audio"
	// KindText: a text (an article, a book) that becomes a narrated script.
	KindText = "text"
)

// Kinds lists the asset kinds.
var Kinds = []string{KindVideo, KindAudio, KindText}

// Script modes (scripts.mode): how a text becomes the script that is read.
const (
	// ScriptSummary: a language model retells the text in about the minutes
	// asked for, in chapters, as a spoken summary ("microbook").
	ScriptSummary = "summary"
	// ScriptFull: the text is read as written, split into its chapters and
	// paragraphs (an audiobook, an article read in full). No model is asked.
	ScriptFull = "full"
)

// ScriptModes lists the script modes; the first is the default.
var ScriptModes = []string{ScriptSummary, ScriptFull}

// Text-to-speech providers a text can be narrated by (scripts.provider;
// empty means the AI worker's default, TTS_PROVIDER), and the kinds of voice
// that can be asked for instead of a voice's name (scripts.gender; empty
// means the provider's configured voice) (docs/adr/0048).
var (
	TTSProviders     = []string{"google", "azure", "elevenlabs", "gemini", "openai", "edge", "tone"}
	NarrationGenders = []string{"female", "male"}
)

// Limits of a summary's length, in minutes of speech.
const (
	MinScriptMinutes, MaxScriptMinutes, DefaultScriptMinutes = 1, 30, 12
)

// Clip export formats (ExportClipInput.Format).
const (
	// ClipFormatOriginal keeps the video's shape, at most 1920 px on the long side.
	ClipFormatOriginal = "original"
	// ClipFormatVertical crops the middle of the frame to 9:16 (1080x1920).
	ClipFormatVertical = "vertical"
	// ClipFormatVerticalFace crops 9:16 around the main face, following it
	// (the clip's face track); the middle when there is no face.
	ClipFormatVerticalFace = "vertical-face"
	// ClipFormatVerticalBlur fits the whole frame into 9:16 over a blurred copy.
	ClipFormatVerticalBlur = "vertical-blur"
)

// ClipFormats lists the export formats, in the order the dashboard shows them.
var ClipFormats = []string{ClipFormatOriginal, ClipFormatVertical, ClipFormatVerticalFace, ClipFormatVerticalBlur}

// Burned-in caption styles (ExportClipInput.CaptionStyle). All but
// CaptionStyleLines follow the transcript's word timings; without them the
// export falls back to CaptionStyleLines (docs/adr/0021).
const (
	// CaptionStyleHighlight shows a short phrase with the word being said in yellow.
	CaptionStyleHighlight = "highlight"
	// CaptionStyleBox shows a short phrase with a box behind the word being said.
	CaptionStyleBox = "box"
	// CaptionStyleKaraoke shows a short phrase whose words fill with color as they are said.
	CaptionStyleKaraoke = "karaoke"
	// CaptionStyleOneWord shows only the word being said, big and in capitals.
	CaptionStyleOneWord = "one-word"
	// CaptionStyleLines shows the subtitle lines, as in the player.
	CaptionStyleLines = "lines"
)

// CaptionStyles lists the caption styles, in the order the dashboard shows
// them; the first is the default.
var CaptionStyles = []string{CaptionStyleHighlight, CaptionStyleBox, CaptionStyleKaraoke, CaptionStyleOneWord, CaptionStyleLines}

// Where burned-in captions sit (ExportClipInput.CaptionPosition; empty means
// the bottom), and the colors of the highlighted word, the box and the
// karaoke fill (ExportClipInput.CaptionColor; empty means the style's own:
// yellow, or violet for the box) (docs/adr/0025).
var (
	CaptionPositions = []string{"bottom", "middle", "top"}
	CaptionColors    = []string{"yellow", "green", "pink", "blue", "violet"}
)

// CaptionLanguages are the languages captions can be translated into
// (ExportClipInput.CaptionLanguage, TranslateTranscriptInput.Language), as
// ISO 639-1 codes. All are written in the Latin alphabet, which the caption
// font covers (docs/adr/0029).
var CaptionLanguages = []string{"en", "es", "pt", "fr", "de", "it"}

type ExtractMetadataInput struct {
	AssetID    string `json:"asset_id"`
	StorageKey string `json:"storage_key"`
}

type GenerateThumbnailInput struct {
	AssetID    string  `json:"asset_id"`
	StorageKey string  `json:"storage_key"`
	AtSecond   float64 `json:"at_second"`
}

type TranscodeHLSInput struct {
	AssetID    string `json:"asset_id"`
	StorageKey string `json:"storage_key"`
}

// ExtractAudioInput asks for the source's first audio track as 16 kHz mono
// FLAC, the format Whisper works with, stored at AudioKey.
type ExtractAudioInput struct {
	AssetID    string `json:"asset_id"`
	StorageKey string `json:"storage_key"`
	AudioKey   string `json:"audio_key"`
}

// TranscribeAudioInput asks the AI worker to transcribe the audio at AudioKey.
// Language is an ISO 639-1 code; empty means detect it.
type TranscribeAudioInput struct {
	AssetID  string `json:"asset_id"`
	AudioKey string `json:"audio_key"`
	Language string `json:"language,omitempty"`
}

// AnalyzeTranscriptInput asks the AI worker for a summary, tags and chapters
// of the asset's transcript, written by a language model (docs/adr/0019).
// The transcript is read from the database, not from the message.
type AnalyzeTranscriptInput struct {
	AssetID string `json:"asset_id"`
}

// SuggestClipsInput asks the AI worker for the moments of the transcript that
// work as short standalone clips (docs/adr/0020). The suggestions replace the
// asset's earlier ones.
type SuggestClipsInput struct {
	AssetID string `json:"asset_id"`
}

// TrackFacesInput asks the AI worker to follow the main face through each
// of the asset's clips, for vertical exports that keep it in frame
// (docs/adr/0022). It reads the source through a signed URL. With ClipID,
// only that clip is tracked, after it was edited (docs/adr/0024).
type TrackFacesInput struct {
	AssetID    string `json:"asset_id"`
	StorageKey string `json:"storage_key"`
	ClipID     string `json:"clip_id,omitempty"`
}

// ExportClipInput asks the media worker to cut a clip out of the source as an
// MP4 at OutputKey. The clip's start and end are read from the database when
// the job runs. Captions burns the asset's speech into the picture, in
// CaptionStyle (empty means CaptionStyleHighlight), at CaptionPosition, with
// CaptionColor, in capitals when CaptionCaps is true (nil means only the
// one-word style), and in CaptionLanguage: empty means the transcript's own,
// another language its translation (docs/adr/0029).
type ExportClipInput struct {
	AssetID         string `json:"asset_id"`
	ClipID          string `json:"clip_id"`
	StorageKey      string `json:"storage_key"`
	Format          string `json:"format"`
	Captions        bool   `json:"captions"`
	CaptionStyle    string `json:"caption_style,omitempty"`
	CaptionPosition string `json:"caption_position,omitempty"`
	CaptionColor    string `json:"caption_color,omitempty"`
	CaptionCaps     *bool  `json:"caption_caps,omitempty"`
	CaptionLanguage string `json:"caption_language,omitempty"`
	// Intro and Outro are vignettes joined before and after the clip, from
	// the Preset named in Preset (docs/adr/0030); nil for none.
	Intro *Vignette `json:"intro,omitempty"`
	Outro *Vignette `json:"outro,omitempty"`
	// Watermark is an image over the clip, also from the Preset
	// (docs/adr/0031); nil for none.
	Watermark *Watermark `json:"watermark,omitempty"`
	// JumpCuts cuts the pauses and filler sounds out of the clip, from the
	// transcript's word timings (docs/adr/0040).
	JumpCuts  bool   `json:"jump_cuts,omitempty"`
	Preset    string `json:"preset,omitempty"`
	OutputKey string `json:"output_key"`
}

// Watermark is an image laid over a clip (not over its vignettes), below the
// captions: the storage key of a PNG or JPEG, the corner, its width as a
// percentage of the clip's shorter side, and its opacity in percent.
type Watermark struct {
	Key      string `json:"key"`
	Position string `json:"position"`
	Size     int    `json:"size"`
	Opacity  int    `json:"opacity"`
}

// Watermark corners, and the limits of its size and opacity (percentages).
var WatermarkPositions = []string{"top-right", "top-left", "bottom-right", "bottom-left"}

const (
	MinWatermarkSize, MaxWatermarkSize       = 5, 40
	MinWatermarkOpacity, MaxWatermarkOpacity = 10, 100
)

// Vignette is an opening or closing, as storage keys of its versions: the
// export uses the one in its own orientation, else the other one fitted
// over a blurred copy of itself. At least one is set.
type Vignette struct {
	Horizontal string `json:"horizontal,omitempty"`
	Vertical   string `json:"vertical,omitempty"`
}

// MaxVignetteSeconds is the longest vignette an export joins.
const MaxVignetteSeconds = 30

// TranslateTranscriptInput asks the AI worker to translate the asset's
// transcript into Language, one of CaptionLanguages, for captions in that
// language (docs/adr/0029). The translation replaces an earlier one into the
// same language; it is read from the database, not from the message.
type TranslateTranscriptInput struct {
	AssetID  string `json:"asset_id"`
	Language string `json:"language"`
}

// WriteScriptInput asks the AI worker for the script of a text asset: the
// text at SourceKey retold or split into chapters, as the asset's script
// settings say (mode, minutes). The script replaces an earlier one.
type WriteScriptInput struct {
	AssetID   string `json:"asset_id"`
	SourceKey string `json:"source_key"`
}

// SynthesizeSpeechInput asks the AI worker to narrate the asset's script
// with a text-to-speech provider, as a WAV file at NarrationKey, with the
// time each chapter and paragraph starts (docs/adr/0045).
type SynthesizeSpeechInput struct {
	AssetID      string `json:"asset_id"`
	NarrationKey string `json:"narration_key"`
}

// PackageAudioInput asks the media worker for the file people listen to:
// the sound of InputKey (a video, a sound file or a narration) at an even
// loudness, as AAC at OutputKey. With AudioKey, it also writes the 16 kHz
// mono FLAC that transcription reads, for assets that have no extract-audio
// step.
type PackageAudioInput struct {
	AssetID   string `json:"asset_id"`
	InputKey  string `json:"input_key"`
	OutputKey string `json:"output_key"`
	AudioKey  string `json:"audio_key,omitempty"`
}

// Steps is the order of every pipeline step. Each asset kind runs some of
// them, in this order (Pipelines). Transcription and analysis come after HLS
// so a video is playable before the slower AI steps (docs/adr/0017).
var Steps = []string{
	JobTypeWriteScript,
	JobTypeSynthesizeSpeech,
	JobTypeExtractMetadata,
	JobTypeGenerateThumbnail,
	JobTypeTranscodeHLS,
	JobTypeExtractAudio,
	JobTypePackageAudio,
	JobTypeTranscribeAudio,
	JobTypeAnalyzeTranscript,
	JobTypeSuggestClips,
	JobTypeTrackFaces,
}

// Pipelines lists, for each asset kind, the steps its upload runs. The API
// creates one job row per entry and enqueues the first; when a job ends
// (done or failed), the relay enqueues the asset's next pending step.
var Pipelines = map[string][]string{
	KindVideo: {
		JobTypeExtractMetadata, JobTypeGenerateThumbnail, JobTypeTranscodeHLS, JobTypeExtractAudio,
		JobTypePackageAudio, JobTypeTranscribeAudio, JobTypeAnalyzeTranscript, JobTypeSuggestClips, JobTypeTrackFaces,
	},
	KindAudio: {
		JobTypeExtractMetadata, JobTypeExtractAudio, JobTypePackageAudio, JobTypeTranscribeAudio, JobTypeAnalyzeTranscript,
	},
	KindText: {
		JobTypeWriteScript, JobTypeSynthesizeSpeech, JobTypePackageAudio, JobTypeTranscribeAudio, JobTypeAnalyzeTranscript,
	},
}

// Pipeline is a video's pipeline (Pipelines[KindVideo]).
var Pipeline = Pipelines[KindVideo]

// PipelineFor returns a kind's pipeline; an unknown kind is a video.
func PipelineFor(kind string) []string {
	if p, ok := Pipelines[kind]; ok {
		return p
	}
	return Pipeline
}

// MediaPipeline returns a kind's pipeline without the steps that run on the
// AI worker, for an API started with AI_ENABLED=false: the media worker alone
// still makes the asset playable and gives it a listening file, while
// transcription, analysis, clip suggestion and face tracking are left out.
// It keeps PipelineFor's order.
func MediaPipeline(kind string) []string {
	steps := PipelineFor(kind)
	media := make([]string, 0, len(steps))
	for _, step := range steps {
		if t, ok := Lookup(step); ok && t.Worker == WorkerAI {
			continue
		}
		media = append(media, step)
	}
	return media
}

// PlayableStep names the step that makes an asset of a kind playable, and
// so decides whether it is ready or failed (docs/adr/0003): the HLS
// encoding for a video, the listening file for the others.
func PlayableStep(kind string) string {
	if kind == KindAudio || kind == KindText {
		return JobTypePackageAudio
	}
	return JobTypeTranscodeHLS
}

// RerunWith lists, for a job run again by hand, the jobs that run again
// after it because they work on its result: new clip suggestions need their
// faces tracked again (docs/adr/0023). They follow it in Pipeline order.
var RerunWith = map[string][]string{
	JobTypeSuggestClips: {JobTypeTrackFaces},
}

// After names, for a job outside the Pipeline, the job that may wait for
// it: an export with translated captions waits for the translation
// (docs/adr/0029). The worker queues it only when one is pending.
var After = map[string]string{
	JobTypeTranslateTranscript: JobTypeExportClip,
}

// NextJobTypes returns the job types that may follow jobType, nearest
// first: the steps after it (an asset runs only some of them, so the relay
// queues the first one the asset has pending), or the job in After.
func NextJobTypes(jobType string) []string {
	for i, t := range Steps {
		if t == jobType {
			return Steps[i+1:]
		}
	}
	if next, ok := After[jobType]; ok {
		return []string{next}
	}
	return nil
}

// Domain events (docs/adr/0034). A change that should lead to more work
// records an event in the outbox table, in its own transaction; a relay then
// handles the event. So the work is never lost between the database and the
// queue, and the rules that react to an event live in one place.
const (
	// EventJobQueued: a pending job may run. The relay sends its message to
	// the job's stream.
	EventJobQueued = "job.queued"
	// EventJobFinished: a job ended, done or failed. The relay moves the
	// pipeline on: the HLS job decides the asset's status (docs/adr/0003)
	// and the asset's next pending job is queued (NextJobType).
	EventJobFinished = "job.finished"
	// OutboxChannel is the PostgreSQL channel that wakes the relays when
	// events are recorded.
	OutboxChannel = "outbox_events"
)
