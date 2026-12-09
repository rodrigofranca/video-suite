"""Configuration from environment variables (same names as the Go services)."""

from __future__ import annotations

import os
import socket
from dataclasses import dataclass, field

from . import contracts


class ConfigError(Exception):
    pass


@dataclass(frozen=True)
class Config:
    redis_url: str
    database_url: str
    s3_endpoint: str
    s3_region: str
    s3_access_key: str
    s3_secret_key: str
    s3_bucket: str
    worker_name: str
    whisper_model: str
    whisper_device: str
    whisper_compute_type: str
    temp_dir: str | None
    job_timeout_seconds: float
    # Language model gateway (LiteLLM, docs/adr/0018). Empty base URL: not configured.
    llm_base_url: str = ""
    llm_api_key: str = ""
    llm_model: str = "ultramedia-text"
    llm_timeout_seconds: float = 120
    llm_max_input_chars: int = 200_000
    # Text-to-speech (docs/adr/0045). Empty provider: not configured.
    tts_provider: str = ""
    tts_api_key: str = ""
    tts_voice: str = ""
    tts_model: str = ""
    tts_region: str = ""
    tts_base_url: str = ""
    tts_timeout_seconds: float = 120
    tts_concurrency: int = 3  # pieces asked for at once; a long book takes minutes, not an hour
    # Each provider's settings (api_key, voice, model, region, base_url,
    # female, male), from TTS_<PROVIDER>_* and, for the default provider,
    # TTS_*: a text may ask for any of them (docs/adr/0048).
    tts_settings: dict = field(default_factory=dict)


def from_env(env: dict[str, str] | None = None) -> Config:
    env = dict(os.environ if env is None else env)
    required = ["REDIS_URL", "DATABASE_URL", "S3_ENDPOINT", "S3_ACCESS_KEY", "S3_SECRET_KEY", "S3_BUCKET"]
    missing = [name for name in required if not env.get(name)]
    if missing:
        raise ConfigError("missing environment variables: " + ", ".join(missing))
    return Config(
        redis_url=env["REDIS_URL"],
        database_url=env["DATABASE_URL"],
        s3_endpoint=env["S3_ENDPOINT"],
        s3_region=env.get("S3_REGION") or "us-east-1",
        s3_access_key=env["S3_ACCESS_KEY"],
        s3_secret_key=env["S3_SECRET_KEY"],
        s3_bucket=env["S3_BUCKET"],
        # A stable name lets a restarted worker pick up the job it was running.
        worker_name=env.get("AI_WORKER_NAME") or socket.gethostname(),
        # "base" balances speed and quality on a CPU; "small" or "medium" are
        # more accurate and slower. Models download on first use.
        whisper_model=env.get("WHISPER_MODEL") or "base",
        whisper_device=env.get("WHISPER_DEVICE") or "cpu",
        whisper_compute_type=env.get("WHISPER_COMPUTE_TYPE") or "int8",
        temp_dir=env.get("WORKER_TEMP_DIR") or None,
        job_timeout_seconds=30 * 60,  # same limit as the Go worker (CONTEXT.md)
        # OpenAI-compatible endpoint of the LiteLLM gateway, e.g. http://localhost:4000/v1.
        llm_base_url=(env.get("LLM_BASE_URL") or "").rstrip("/"),
        llm_api_key=env.get("LLM_API_KEY") or "",
        # A model name defined in the gateway (infra/litellm/config.yaml), not a provider's.
        llm_model=env.get("LLM_MODEL") or "ultramedia-text",
        llm_timeout_seconds=_number(env, "LLM_TIMEOUT_SECONDS", 120),
        llm_max_input_chars=int(_number(env, "LLM_MAX_INPUT_CHARS", 200_000)),
        # google, azure, elevenlabs, gemini, openai, edge or tone (see tts.py).
        tts_provider=(env.get("TTS_PROVIDER") or "").strip().lower(),
        tts_api_key=env.get("TTS_API_KEY") or "",
        tts_voice=env.get("TTS_VOICE") or "",
        tts_model=env.get("TTS_MODEL") or "",
        tts_region=env.get("TTS_REGION") or "",
        tts_base_url=(env.get("TTS_BASE_URL") or "").rstrip("/"),
        tts_timeout_seconds=_number(env, "TTS_TIMEOUT_SECONDS", 120),
        tts_concurrency=max(1, int(_number(env, "TTS_CONCURRENCY", 3))),
        tts_settings=tts_settings(env, (env.get("TTS_PROVIDER") or "").strip().lower()),
    )


def _number(env: dict[str, str], name: str, default: float) -> float:
    raw = env.get(name)
    if not raw:
        return default
    try:
        value = float(raw)
    except ValueError:
        raise ConfigError(f"{name} must be a number, got {raw!r}") from None
    if value <= 0:
        raise ConfigError(f"{name} must be positive, got {raw!r}")
    return value


# A provider's settings and the variable each comes from: TTS_<PROVIDER>_<NAME>,
# or TTS_<NAME> for the default provider (TTS_PROVIDER).
TTS_FIELDS = {"api_key": "API_KEY", "voice": "VOICE", "model": "MODEL", "region": "REGION",
              "base_url": "BASE_URL", "female": "FEMALE", "male": "MALE"}


def tts_settings(env: dict[str, str], default: str) -> dict[str, dict[str, str]]:
    """The settings of every text-to-speech provider that has some, and of
    the default one (docs/adr/0048). TTS_ELEVENLABS_API_KEY is the
    elevenlabs key whichever provider is the default; TTS_API_KEY is the
    default provider's, when its own is not set."""
    out: dict[str, dict[str, str]] = {}
    for name in contracts.TTS_PROVIDERS:
        own = {k: (env.get(f"TTS_{name.upper()}_{v}") or "").strip() for k, v in TTS_FIELDS.items()}
        if name == default:
            own = {k: own[k] or (env.get(f"TTS_{v}") or "").strip() for k, v in TTS_FIELDS.items()}
        own["base_url"] = own["base_url"].rstrip("/")
        own = {k: v for k, v in own.items() if v}
        if own or name == default:
            out[name] = own
    return out
