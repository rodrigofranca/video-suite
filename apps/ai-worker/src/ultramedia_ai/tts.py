"""Text-to-speech providers (docs/adr/0045).

Every provider takes a piece of text and returns the speech as 16-bit mono
PCM, so the narration job can join pieces from any of them. Which provider,
voice and key are used is configuration (TTS_* variables): no job names a
provider. The providers are called over plain HTTPS, with no SDK (except
``edge``, which speaks a websocket protocol of its own):

- ``google``: Google Cloud Text-to-Speech (Chirp 3 HD voices, e.g.
  ``pt-BR-Chirp3-HD-Charon``), with an API key.
- ``azure``: Azure AI Speech, neural voices (e.g. ``pt-BR-FranciscaNeural``),
  with a resource key and its region.
- ``elevenlabs``: ElevenLabs, a voice ID from the voice library and the
  multilingual model.
- ``gemini``: Gemini's speech generation (e.g. voice ``Kore``), with an API key.
- ``openai``: any OpenAI-compatible ``/audio/speech`` endpoint: OpenAI itself,
  or the LiteLLM gateway with a speech model defined in it.
- ``edge``: the voices of Microsoft Edge's "read aloud" (e.g.
  ``pt-BR-FranciscaNeural``), through the ``edge-tts`` package: no key, no
  account. An unofficial service with no guarantee, for trying voices and
  one-off tests, not for production.
- ``tone``: no voice at all, a quiet tone as long as the text would take to
  read. Only for trying the pipeline without a provider.

The text is speech to read, and goes to the provider as it is.

A text may ask for a provider other than the default and for a female or a
male voice in place of a voice's name (docs/adr/0048): Voices holds every
provider the worker has settings for, and each provider knows a voice of
each kind in each language (TTS_<PROVIDER>_FEMALE and _MALE replace them).
"""

from __future__ import annotations

import asyncio
import base64
import io
import json
import math
import os
import struct
import threading
import time
import urllib.error
import urllib.parse
import urllib.request
import wave
from collections.abc import Callable
from dataclasses import dataclass
from typing import ClassVar
from xml.sax.saxutils import escape

SAMPLE_RATE = 24_000  # what every provider is asked for
RETRY_STATUSES = {408, 409, 425, 429, 500, 502, 503, 504}
ATTEMPTS = 4

# The language each provider is told, from the script's ISO 639-1 code.
LOCALES = {"pt": "pt-BR", "en": "en-US", "es": "es-ES", "fr": "fr-FR", "de": "de-DE", "it": "it-IT"}

PROVIDERS = ("google", "azure", "elevenlabs", "gemini", "openai", "edge", "tone")


class TTSError(Exception):
    """The provider could not speak the text."""


@dataclass(frozen=True)
class Speech:
    """Speech as 16-bit little-endian mono PCM."""

    pcm: bytes
    rate: int

    @property
    def seconds(self) -> float:
        return len(self.pcm) / 2 / self.rate


Send = Callable[[urllib.request.Request, float], tuple[int, dict, bytes]]


def _send(req: urllib.request.Request, timeout: float) -> tuple[int, dict, bytes]:
    try:
        with urllib.request.urlopen(req, timeout=timeout) as resp:
            return resp.status, dict(resp.headers), resp.read()
    except urllib.error.HTTPError as e:  # the body says why
        with e:
            return e.code, dict(e.headers or {}), e.read()


class Provider:
    """A text-to-speech provider. Subclasses build the request and read the
    answer; retries and errors are handled here."""

    name = ""
    default_voice = ""
    max_chars = 2500  # the longest piece of text sent in one request
    # A voice of each kind ("female", "male") by language; "*" for any.
    kinds: ClassVar[dict[str, dict[str, str]]] = {}

    def __init__(
        self, *, api_key: str = "", voice: str = "", model: str = "", region: str = "", base_url: str = "",
        female: str = "", male: str = "", timeout: float = 120, send: Send = _send, backoff: float = 2.0,
        settings: str = "TTS_",
    ):
        self.api_key, self.model, self.region = api_key, model, region
        self.voice = voice or self.default_voice
        self.base_url = base_url.rstrip("/")
        self.timeout, self._send, self.backoff = timeout, send, backoff
        self.chosen = {k: v for k, v in (("female", female), ("male", male)) if v}
        self.settings = settings  # where the settings come from, for the error messages

    @property
    def narrator(self) -> str:
        """Who speaks, for the record: "provider/voice"."""
        return f"{self.name}/{self.voice}"

    def voice_for(self, language: str, voice: str = "", gender: str = "") -> str:
        """The voice to read a text in language: the one asked for by name,
        else one of the kind asked for, else the configured one."""
        return voice or (self.voice_of(gender, language) if gender else "") or self.voice

    def voice_of(self, gender: str, language: str) -> str:
        """A female or a male voice that speaks language; empty for none."""
        if gender in self.chosen:
            return self.chosen[gender]
        voices = self.kinds.get(gender, {})
        return voices.get(language) or voices.get("*") or ""

    def check(self) -> None:
        """Fails when the settings cannot work (a missing key or voice)."""
        if not self.api_key:
            raise TTSError(f"{self.settings}API_KEY is not set: the {self.name} provider needs a key")

    def speak(
        self, text: str, *, voice: str = "", language: str = "pt",
        sleep: Callable[[float], object] = time.sleep, check: Callable[[], None] | None = None,
    ) -> Speech:
        """Speaks text (at most max_chars) in voice (empty: the configured
        one), retrying the failures that may pass."""
        voice = voice or self.voice
        error: TTSError | None = None
        for attempt in range(1, ATTEMPTS + 1):
            if check is not None:
                check()
            req = self.request(text, voice, LOCALES.get(language, language))
            try:
                status, headers, raw = self._send(req, self.timeout)
            except (urllib.error.URLError, TimeoutError, OSError) as e:
                error = TTSError(f"could not reach {self.name} at {urllib.parse.urlsplit(req.full_url).hostname}: {e}")
            else:
                if status == 200:
                    speech = self.read(raw, headers)
                    if not speech.pcm:
                        raise TTSError(f"{self.name} returned no sound")
                    return speech
                error = TTSError(f"{self.name} answered {status}: {_error_message(raw)}{_hint(status)}")
                if status not in RETRY_STATUSES:
                    raise error
            if attempt < ATTEMPTS:
                sleep(self.backoff * 2 ** (attempt - 1))
        assert error is not None
        raise error

    def request(self, text: str, voice: str, locale: str) -> urllib.request.Request:
        raise NotImplementedError

    def read(self, raw: bytes, headers: dict) -> Speech:
        return from_wav_or_pcm(raw, SAMPLE_RATE)


# Microsoft's neural voices, the same names in Azure and in Edge.
NEURAL = {
    "female": {"pt": "pt-BR-FranciscaNeural", "en": "en-US-AriaNeural", "es": "es-ES-ElviraNeural",
               "fr": "fr-FR-DeniseNeural", "de": "de-DE-KatjaNeural", "it": "it-IT-ElsaNeural"},
    "male": {"pt": "pt-BR-AntonioNeural", "en": "en-US-GuyNeural", "es": "es-ES-AlvaroNeural",
             "fr": "fr-FR-HenriNeural", "de": "de-DE-ConradNeural", "it": "it-IT-DiegoNeural"},
}


def _json_request(url: str, body: dict, headers: dict) -> urllib.request.Request:
    return urllib.request.Request(
        url, data=json.dumps(body).encode(), method="POST",
        headers={"Content-Type": "application/json", **headers},
    )


class Google(Provider):
    """Google Cloud Text-to-Speech, v1 text:synthesize. Requests are limited
    to 5000 bytes, so pieces stay well under that in Portuguese."""

    name = "google"
    default_voice = "pt-BR-Chirp3-HD-Charon"
    max_chars = 2000
    # Chirp 3 HD voices have the same names in every language.
    chirp: ClassVar[dict[str, str]] = {"female": "Kore", "male": "Charon"}

    def voice_of(self, gender, language):
        if gender in self.chosen:
            return self.chosen[gender]
        star = self.chirp.get(gender)
        return f"{LOCALES.get(language, language)}-Chirp3-HD-{star}" if star else ""

    def request(self, text, voice, locale):
        base = self.base_url or "https://texttospeech.googleapis.com"
        body = {
            "input": {"text": text},
            "voice": {"languageCode": voice[:5] if voice[2:3] == "-" else locale, "name": voice},
            "audioConfig": {"audioEncoding": "LINEAR16", "sampleRateHertz": SAMPLE_RATE},
        }
        return _json_request(base + "/v1/text:synthesize", body, {"X-Goog-Api-Key": self.api_key})

    def read(self, raw, headers):
        content = json.loads(raw).get("audioContent") or ""
        return from_wav_or_pcm(base64.b64decode(content), SAMPLE_RATE)


class Azure(Provider):
    """Azure AI Speech, the REST endpoint of the resource's region, with SSML."""

    name = "azure"
    default_voice = "pt-BR-FranciscaNeural"
    max_chars = 3000
    kinds: ClassVar[dict[str, dict[str, str]]] = NEURAL

    def check(self):
        super().check()
        if not self.region and not self.base_url:
            raise TTSError(
                f"{self.settings}REGION is not set: the azure provider needs the Speech resource's region (e.g. brazilsouth)"
            )

    def request(self, text, voice, locale):
        base = self.base_url or f"https://{self.region}.tts.speech.microsoft.com"
        lang = voice[:5] if voice[2:3] == "-" else locale
        ssml = (
            f"<speak version='1.0' xml:lang='{lang}'><voice name='{escape(voice, {chr(39): '&apos;'})}'>"
            f"{escape(text)}</voice></speak>"
        )
        return urllib.request.Request(
            base + "/cognitiveservices/v1", data=ssml.encode("utf-8"), method="POST",
            headers={
                "Ocp-Apim-Subscription-Key": self.api_key,
                "Content-Type": "application/ssml+xml",
                "X-Microsoft-OutputFormat": "riff-24khz-16bit-mono-pcm",
                "User-Agent": "ultramedia-ai-worker",
            },
        )


class ElevenLabs(Provider):
    """ElevenLabs text-to-speech, raw PCM at 24 kHz. Voices are IDs; the
    defaults are two of the premade voices every account has, which speak
    Portuguese with the multilingual models."""

    name = "elevenlabs"
    max_chars = 2500
    default_voice = "EXAVITQu4vr4xnSDxMaL"  # Sarah
    kinds: ClassVar[dict[str, dict[str, str]]] = {"female": {"*": "EXAVITQu4vr4xnSDxMaL"}, "male": {"*": "nPczCjzI2devNBz1zQrb"}}  # Sarah, Brian

    def request(self, text, voice, locale):
        base = self.base_url or "https://api.elevenlabs.io"
        url = f"{base}/v1/text-to-speech/{urllib.parse.quote(voice)}?output_format=pcm_{SAMPLE_RATE}"
        body = {"text": text, "model_id": self.model or "eleven_multilingual_v2", "language_code": locale[:2]}
        return _json_request(url, body, {"xi-api-key": self.api_key, "Accept": "audio/pcm"})

    def read(self, raw, headers):
        return Speech(_even(raw), SAMPLE_RATE)


class Gemini(Provider):
    """Gemini speech generation: the model answers with 24 kHz PCM."""

    name = "gemini"
    default_voice = "Kore"
    max_chars = 3000
    kinds: ClassVar[dict[str, dict[str, str]]] = {"female": {"*": "Kore"}, "male": {"*": "Charon"}}

    def request(self, text, voice, locale):
        base = self.base_url or "https://generativelanguage.googleapis.com"
        model = self.model or "gemini-2.5-flash-preview-tts"
        body = {
            "contents": [{"parts": [{"text": text}]}],
            "generationConfig": {
                "responseModalities": ["AUDIO"],
                "speechConfig": {"voiceConfig": {"prebuiltVoiceConfig": {"voiceName": voice}}},
            },
        }
        return _json_request(f"{base}/v1beta/models/{model}:generateContent", body, {"x-goog-api-key": self.api_key})

    def read(self, raw, headers):
        try:
            parts = json.loads(raw)["candidates"][0]["content"]["parts"]
            data = next(p["inlineData"]["data"] for p in parts if "inlineData" in p)
        except (KeyError, IndexError, StopIteration, json.JSONDecodeError) as e:
            raise TTSError(f"gemini returned no sound ({e.__class__.__name__})") from None
        return from_wav_or_pcm(base64.b64decode(data), SAMPLE_RATE)


class OpenAICompatible(Provider):
    """POST {base}/audio/speech, as OpenAI and the LiteLLM gateway offer it."""

    name = "openai"
    default_voice = "alloy"
    max_chars = 3500
    kinds: ClassVar[dict[str, dict[str, str]]] = {"female": {"*": "nova"}, "male": {"*": "onyx"}}

    def check(self):
        if not self.base_url and not self.api_key:
            raise TTSError(
                f"{self.settings}API_KEY is not set: the openai provider needs a key (or {self.settings}BASE_URL for a gateway)"
            )

    def request(self, text, voice, locale):
        base = self.base_url or "https://api.openai.com/v1"
        body = {"model": self.model or "gpt-4o-mini-tts", "input": text, "voice": voice, "response_format": "wav"}
        headers = {"Authorization": f"Bearer {self.api_key}"} if self.api_key else {}
        return _json_request(base + "/audio/speech", body, headers)


class Edge(Provider):
    """Microsoft Edge's read-aloud voices through edge-tts: no key. The
    service answers MP3 at 24 kHz, decoded here to PCM. Unofficial: for tests,
    not for production. Uses HTTPS_PROXY when set."""

    name = "edge"
    default_voice = "pt-BR-FranciscaNeural"
    max_chars = 2000
    kinds: ClassVar[dict[str, dict[str, str]]] = NEURAL
    # A voice for each language, when none is configured.
    voices: ClassVar[dict[str, str]] = NEURAL["female"]

    def __init__(self, *, voice: str = "", fetch: Callable[[str, str, float], bytes] | None = None, **kw):
        super().__init__(voice=voice, **kw)
        self.configured = bool(voice)
        self.fetch = fetch or _edge_mp3

    def check(self):
        if self.fetch is _edge_mp3:
            try:
                import edge_tts  # noqa: F401
            except ImportError:
                raise TTSError("the edge provider needs the edge-tts package") from None

    def voice_for(self, language, voice="", gender=""):
        # Without a configured voice, one that speaks the language.
        return (
            voice or (self.voice_of(gender, language) if gender else "")
            or (self.voice if self.configured else self.voices.get(language, self.voice))
        )

    def speak(self, text, *, voice="", language="pt", sleep=time.sleep, check=None):
        voice = self.voice_for(language, voice)
        error: TTSError | None = None
        for attempt in range(1, ATTEMPTS + 1):
            if check is not None:
                check()
            try:
                mp3 = self.fetch(text, voice, self.timeout)
            except TTSError:
                raise
            except Exception as e:  # the service's and the network's errors alike
                error = TTSError(f"edge could not speak: {e.__class__.__name__}: {e}")
            else:
                speech = decode_audio(mp3, SAMPLE_RATE)
                if not speech.pcm:
                    raise TTSError("edge returned no sound")
                return speech
            if attempt < ATTEMPTS:
                sleep(self.backoff * 2 ** (attempt - 1))
        assert error is not None
        raise error


def _edge_mp3(text: str, voice: str, timeout: float) -> bytes:
    """Asks the read-aloud service for text in voice, as MP3."""
    import edge_tts

    async def run() -> bytes:
        proxy = os.environ.get("HTTPS_PROXY") or os.environ.get("https_proxy") or None
        talk = edge_tts.Communicate(text, voice, proxy=proxy, receive_timeout=int(timeout))
        out = bytearray()
        async for chunk in talk.stream():
            if chunk["type"] == "audio":
                out += chunk["data"]
        return bytes(out)

    try:
        return asyncio.run(asyncio.wait_for(run(), timeout))
    except ValueError as e:  # a voice name edge-tts does not accept
        raise TTSError(f"edge: {e}") from None
    except edge_tts.exceptions.NoAudioReceived:
        # A voice that does not exist answers nothing: no use trying again.
        raise TTSError(f"edge returned no sound for voice {voice!r}: is it one of `edge-tts --list-voices`?") from None


class Tone(Provider):
    """No provider: a quiet tone, as long as the text would take to read
    (about 15 characters a second). For trying the pipeline only."""

    name = "tone"
    default_voice = "tone"
    max_chars = 3000

    def check(self):
        pass

    def speak(self, text, *, voice="", language="pt", sleep=time.sleep, check=None):
        if check is not None:
            check()
        frames = int(max(0.5, len(text) / 15) * SAMPLE_RATE)
        amplitude = 1200
        pcm = b"".join(
            struct.pack("<h", int(amplitude * math.sin(2 * math.pi * 220 * i / SAMPLE_RATE))) for i in range(frames)
        )
        return Speech(pcm, SAMPLE_RATE)


_CLASSES = {c.name: c for c in (Google, Azure, ElevenLabs, Gemini, OpenAICompatible, Edge, Tone)}


def create(name: str, **settings) -> Provider:
    """The provider called name, with its settings (api_key, voice, model,
    region, base_url, timeout)."""
    cls = _CLASSES.get(name)
    if cls is None:
        raise TTSError(f"unknown text-to-speech provider {name!r}: use one of {', '.join(PROVIDERS)}")
    return cls(**settings)


class Voices:
    """The providers a worker can narrate with (docs/adr/0048): the default
    one (TTS_PROVIDER) and any other a text asks for, made on first use from
    its settings (TTS_<PROVIDER>_*). A provider with no settings is still
    made: edge and tone need none, and the others fail their check() saying
    which setting is missing."""

    def __init__(self, default: str, settings: dict[str, dict] | None = None, **common):
        self.default = default
        self.settings = settings or {}
        self.common = common  # timeout, send...
        self._made: dict[str, Provider] = {}
        self._lock = threading.Lock()

    @classmethod
    def of(cls, *providers: Provider) -> Voices:
        """Only these providers, already made; the first is the default."""
        voices = cls(providers[0].name)
        voices._made.update((p.name, p) for p in providers)
        return voices

    def get(self, name: str = "") -> Provider:
        """The provider called name; empty for the default."""
        name = (name or self.default).strip().lower()
        if not name:
            raise TTSError("no text-to-speech provider is configured: set TTS_PROVIDER (see .env.example)")
        with self._lock:
            if name not in self._made:
                prefix = "TTS_" if name == self.default else f"TTS_{name.upper()}_"
                self._made[name] = create(name, **self.settings.get(name, {}), settings=prefix, **self.common)
            return self._made[name]

    def ready(self) -> list[str]:
        """The providers whose check() passes, default first."""
        names = [self.default] if self.default else []
        names += [n for n in PROVIDERS if n not in names and (n in self.settings or n in ("edge", "tone"))]
        out = []
        for name in names:
            try:
                self.get(name).check()
            except TTSError:
                continue
            out.append(name)
        return out


# ---- Audio ----


def from_wav_or_pcm(raw: bytes, rate: int) -> Speech:
    """Reads a WAV file, or raw 16-bit mono PCM at rate."""
    if raw[:4] != b"RIFF":
        return Speech(_even(raw), rate)
    with wave.open(io.BytesIO(raw)) as w:
        if w.getsampwidth() != 2:
            raise TTSError(f"the provider returned {8 * w.getsampwidth()}-bit sound; 16-bit was asked for")
        pcm = w.readframes(w.getnframes())
        if w.getnchannels() == 2:  # keep one channel
            pcm = b"".join(pcm[i : i + 2] for i in range(0, len(pcm), 4))
        elif w.getnchannels() != 1:
            raise TTSError(f"the provider returned {w.getnchannels()} channels")
        return Speech(pcm, w.getframerate())


def decode_audio(raw: bytes, rate: int) -> Speech:
    """Decodes a compressed file (MP3 and the like) into mono PCM at rate."""
    import av

    pcm = bytearray()
    try:
        with av.open(io.BytesIO(raw)) as f:
            resampler = av.AudioResampler(format="s16", layout="mono", rate=rate)
            for frame in f.decode(audio=0):
                for out in resampler.resample(frame):
                    pcm += out.to_ndarray().tobytes()
            for out in resampler.resample(None):
                pcm += out.to_ndarray().tobytes()
    except (av.error.FFmpegError, ValueError, IndexError) as e:
        raise TTSError(f"could not read the sound the provider returned: {e}") from None
    return Speech(bytes(pcm), rate)


def silence(seconds: float, rate: int) -> bytes:
    return b"\x00\x00" * int(seconds * rate)


def _even(raw: bytes) -> bytes:
    return raw[: len(raw) - len(raw) % 2]


def _error_message(raw: bytes) -> str:
    try:
        data = json.loads(raw)
    except (json.JSONDecodeError, UnicodeDecodeError):
        return (raw[:300].decode("utf-8", "replace").strip() or "no details")
    if isinstance(data, dict):
        err = data.get("error") or data.get("detail") or data
        if isinstance(err, dict):
            return str(err.get("message") or err.get("status") or err)[:300]
        return str(err)[:300]
    return str(data)[:300]


def _hint(status: int) -> str:
    if status in (401, 403):
        return " (check TTS_API_KEY and that the key may use this service)"
    if status == 429:
        return " (the provider's quota or rate limit was reached)"
    return ""
