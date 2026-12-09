"""Job contracts shared with the Go code (packages/job-contracts).

The Go package is the source of truth. tests/test_contracts.py checks these
values against packages/job-contracts/testdata/contracts.json, so a change on
one side that is not mirrored on the other fails a test suite.
"""

from __future__ import annotations

import json
import re
from dataclasses import dataclass
from typing import Mapping

JOB_EXTRACT_METADATA = "extract-metadata"
JOB_GENERATE_THUMBNAIL = "generate-thumbnail"
JOB_TRANSCODE_HLS = "transcode-hls"
JOB_EXTRACT_AUDIO = "extract-audio"
JOB_TRANSCRIBE_AUDIO = "transcribe-audio"
JOB_ANALYZE_TRANSCRIPT = "analyze-transcript"
JOB_SUGGEST_CLIPS = "suggest-clips"
JOB_TRACK_FACES = "track-faces"
JOB_EXPORT_CLIP = "export-clip"  # runs in the Go media worker
JOB_TRANSLATE_TRANSCRIPT = "translate-transcript"
# Listening (docs/adr/0045).
JOB_WRITE_SCRIPT = "write-script"
JOB_SYNTHESIZE_SPEECH = "synthesize-speech"
JOB_PACKAGE_AUDIO = "package-audio"  # runs in the Go media worker

# Asset kinds (see jobcontracts.Kinds).
KIND_VIDEO, KIND_AUDIO, KIND_TEXT = "video", "audio", "text"
KINDS = [KIND_VIDEO, KIND_AUDIO, KIND_TEXT]

# Script modes (see jobcontracts.ScriptModes) and a summary's length in minutes.
SCRIPT_SUMMARY, SCRIPT_FULL = "summary", "full"
SCRIPT_MODES = [SCRIPT_SUMMARY, SCRIPT_FULL]
MIN_SCRIPT_MINUTES, MAX_SCRIPT_MINUTES, DEFAULT_SCRIPT_MINUTES = 1, 30, 12

# Text-to-speech providers and kinds of voice a text may ask for (see
# jobcontracts.TTSProviders and NarrationGenders, docs/adr/0048).
TTS_PROVIDERS = ["google", "azure", "elevenlabs", "gemini", "openai", "edge", "tone"]
NARRATION_GENDERS = ["female", "male"]

# Every pipeline step, in order (see jobcontracts.Steps), and the steps each
# kind runs (see jobcontracts.Pipelines).
STEPS = [
    JOB_WRITE_SCRIPT,
    JOB_SYNTHESIZE_SPEECH,
    JOB_EXTRACT_METADATA,
    JOB_GENERATE_THUMBNAIL,
    JOB_TRANSCODE_HLS,
    JOB_EXTRACT_AUDIO,
    JOB_PACKAGE_AUDIO,
    JOB_TRANSCRIBE_AUDIO,
    JOB_ANALYZE_TRANSCRIPT,
    JOB_SUGGEST_CLIPS,
    JOB_TRACK_FACES,
]
PIPELINES = {
    KIND_VIDEO: [
        JOB_EXTRACT_METADATA, JOB_GENERATE_THUMBNAIL, JOB_TRANSCODE_HLS, JOB_EXTRACT_AUDIO, JOB_PACKAGE_AUDIO,
        JOB_TRANSCRIBE_AUDIO, JOB_ANALYZE_TRANSCRIPT, JOB_SUGGEST_CLIPS, JOB_TRACK_FACES,
    ],
    KIND_AUDIO: [JOB_EXTRACT_METADATA, JOB_EXTRACT_AUDIO, JOB_PACKAGE_AUDIO, JOB_TRANSCRIBE_AUDIO, JOB_ANALYZE_TRANSCRIPT],
    KIND_TEXT: [JOB_WRITE_SCRIPT, JOB_SYNTHESIZE_SPEECH, JOB_PACKAGE_AUDIO, JOB_TRANSCRIBE_AUDIO, JOB_ANALYZE_TRANSCRIPT],
}

# Order in which a video's jobs run (see jobcontracts.Pipeline).
PIPELINE = PIPELINES[KIND_VIDEO]

# For a job outside the pipeline, the job that may wait for it (see jobcontracts.After).
AFTER = {JOB_TRANSLATE_TRANSCRIPT: JOB_EXPORT_CLIP}

# Languages captions can be translated into (see jobcontracts.CaptionLanguages).
CAPTION_LANGUAGES = ["en", "es", "pt", "fr", "de", "it"]

STREAM_MEDIA = "jobs"  # Go media worker
STREAM_AI = "jobs:ai"  # this worker
CONSUMER_GROUPS = {STREAM_MEDIA: "workers", STREAM_AI: "ai-workers"}

FIELD_JOB_ID = "job_id"
FIELD_TYPE = "type"
FIELD_PAYLOAD = "payload"

# Domain events (docs/adr/0034). Finishing a job records job.finished in the
# outbox, in the same transaction as the result; the relay in the Go
# processes then moves the pipeline on and sends queued jobs to Redis.
EVENT_JOB_QUEUED = "job.queued"
EVENT_JOB_FINISHED = "job.finished"
OUTBOX_CHANNEL = "outbox_events"

# The job types this worker runs: those of worker "ai" in the job table of
# packages/job-contracts (docs/adr/0036), which the tests compare.
AI_JOB_TYPES = {
    JOB_WRITE_SCRIPT, JOB_SYNTHESIZE_SPEECH,
    JOB_TRANSCRIBE_AUDIO, JOB_ANALYZE_TRANSCRIPT, JOB_SUGGEST_CLIPS, JOB_TRACK_FACES, JOB_TRANSLATE_TRANSCRIPT,
}

_UUID = re.compile(r"^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$")


def is_id(value: str) -> bool:
    """Whether value looks like a UUID (see domain.IsID)."""
    return bool(_UUID.match(value or ""))


def stream_for(job_type: str) -> str:
    """The stream a job type is queued on (see jobcontracts.StreamFor)."""
    return STREAM_AI if job_type in AI_JOB_TYPES else STREAM_MEDIA



@dataclass(frozen=True)
class Message:
    """One entry of a jobs stream. The job row in PostgreSQL is the source of truth."""

    job_id: str
    type: str
    payload: str  # JSON of the typed input

    def values(self) -> dict[str, str]:
        return {FIELD_JOB_ID: self.job_id, FIELD_TYPE: self.type, FIELD_PAYLOAD: self.payload}

    @property
    def stream(self) -> str:
        return stream_for(self.type)

    @classmethod
    def parse(cls, values: Mapping[str, str]) -> "Message":
        missing = [f for f in (FIELD_JOB_ID, FIELD_TYPE, FIELD_PAYLOAD) if not values.get(f)]
        if missing:
            raise ValueError("missing field(s): " + ", ".join(missing))
        payload = values[FIELD_PAYLOAD]
        try:
            json.loads(payload)
        except json.JSONDecodeError as e:
            raise ValueError(f"field {FIELD_PAYLOAD!r} is not valid JSON") from e
        return cls(job_id=values[FIELD_JOB_ID], type=values[FIELD_TYPE], payload=payload)


@dataclass(frozen=True)
class TranscribeAudioInput:
    """See jobcontracts.TranscribeAudioInput. An empty language means detect it."""

    asset_id: str
    audio_key: str
    language: str = ""

    @classmethod
    def from_json(cls, payload: str | bytes) -> "TranscribeAudioInput":
        data = json.loads(payload)
        return cls(
            asset_id=str(data.get("asset_id", "")),
            audio_key=str(data.get("audio_key", "")),
            language=str(data.get("language") or ""),
        )


@dataclass(frozen=True)
class AnalyzeTranscriptInput:
    """See jobcontracts.AnalyzeTranscriptInput. The transcript is read from the database."""

    asset_id: str

    @classmethod
    def from_json(cls, payload: str | bytes) -> "AnalyzeTranscriptInput":
        data = json.loads(payload)
        return cls(asset_id=str(data.get("asset_id", "")))


@dataclass(frozen=True)
class SuggestClipsInput:
    """See jobcontracts.SuggestClipsInput."""

    asset_id: str

    @classmethod
    def from_json(cls, payload: str | bytes) -> "SuggestClipsInput":
        data = json.loads(payload)
        return cls(asset_id=str(data.get("asset_id", "")))


@dataclass(frozen=True)
class TrackFacesInput:
    """See jobcontracts.TrackFacesInput."""

    asset_id: str
    storage_key: str
    clip_id: str = ""  # only this clip, after an edit; empty for all of them

    @classmethod
    def from_json(cls, payload: str | bytes) -> "TrackFacesInput":
        data = json.loads(payload)
        return cls(
            asset_id=str(data.get("asset_id", "")),
            storage_key=str(data.get("storage_key", "")),
            clip_id=str(data.get("clip_id", "")),
        )


@dataclass(frozen=True)
class TranslateTranscriptInput:
    """See jobcontracts.TranslateTranscriptInput. The transcript is read from the database."""

    asset_id: str
    language: str

    @classmethod
    def from_json(cls, payload: str | bytes) -> "TranslateTranscriptInput":
        data = json.loads(payload)
        return cls(asset_id=str(data.get("asset_id", "")), language=str(data.get("language", "")))


@dataclass(frozen=True)
class WriteScriptInput:
    """See jobcontracts.WriteScriptInput. The settings are read from the database."""

    asset_id: str
    source_key: str

    @classmethod
    def from_json(cls, payload: str | bytes) -> "WriteScriptInput":
        data = json.loads(payload)
        return cls(asset_id=str(data.get("asset_id", "")), source_key=str(data.get("source_key", "")))


@dataclass(frozen=True)
class SynthesizeSpeechInput:
    """See jobcontracts.SynthesizeSpeechInput. The script is read from the database."""

    asset_id: str
    narration_key: str

    @classmethod
    def from_json(cls, payload: str | bytes) -> "SynthesizeSpeechInput":
        data = json.loads(payload)
        return cls(asset_id=str(data.get("asset_id", "")), narration_key=str(data.get("narration_key", "")))


def source_text_key(asset_id: str) -> str:
    """See storage.SourceTextKey in packages/media-core."""
    return f"assets/{asset_id}/source/input.txt"


def narration_key(asset_id: str) -> str:
    """See storage.NarrationKey in packages/media-core."""
    return f"assets/{asset_id}/narration/narration.wav"


def source_key(asset_id: str) -> str:
    """See storage.SourceKey in packages/media-core."""
    return f"assets/{asset_id}/source/input.mp4"


def audio_key(asset_id: str) -> str:
    """See storage.AudioKey in packages/media-core."""
    return f"assets/{asset_id}/audio/audio.flac"


def subtitles_key(asset_id: str, language: str) -> str:
    """See storage.SubtitlesKey in packages/media-core."""
    return f"assets/{asset_id}/subtitles/{language}.vtt"
