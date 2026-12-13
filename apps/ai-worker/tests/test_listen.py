"""Listening (docs/adr/0045): the script of a text, read in full or retold
by the model, its narration by a text-to-speech provider, and the providers'
requests and answers. No database, storage or provider is needed."""

import base64
import io
import json
import logging
import struct
import threading
import wave
from dataclasses import replace
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from typing import ClassVar

import pytest
from fake_llm import FakeLLM, demo_answer
from test_analyze import make_ctx

from ultramedia_ai import contracts, narrate, script, tts
from ultramedia_ai.answers import InvalidAnswer, NotConfigured
from ultramedia_ai.llm import ChatClient

ASSET = "11111111-1111-4111-8111-111111111111"

BOOK = """O ALIENISTA

CAPÍTULO I
De como Itaguaí ganhou uma casa de Orates

As crônicas da vila de Itaguaí dizem que em tempos remotos vivera ali um
certo médico, o Dr. Simão Bacamarte, filho da nobreza da terra.

Estudara em Coimbra e Pádua. Aos trinta e quatro anos regressou ao Brasil.

* * *

CAPÍTULO II
Torrente de loucos

Três dias depois, numa expansão íntima com o boticário Crispim Soares,
desvendou o alienista o mistério do seu coração.
"""


# ---- Fakes ----


class FakeStore:
    def __init__(self, mode="full", minutes=12, chapters=None, voice="", title="O Alienista", author="Machado de Assis",
                 provider="", gender=""):
        self.script = {"mode": mode, "minutes": minutes, "language": "pt", "voice": voice,
                       "provider": provider, "gender": gender,
                       "chapters": chapters or [], "narration": []}
        self.entry = {"title": title, "author": author, "category": "Clássicos", "format": "audiobook"}
        self.saved, self.narrated, self.artifacts, self.usage = None, None, [], []

    def get_script(self, asset_id):
        return dict(self.script)

    def get_catalog_entry(self, asset_id):
        return self.entry

    def save_script(self, asset_id, job_id, chapters, model):
        self.saved = (chapters, model)
        self.script["chapters"] = chapters

    def save_narration(self, asset_id, job_id, narration, narrator, seconds, characters):
        self.narrated = {"narration": narration, "narrator": narrator, "seconds": seconds, "characters": characters}

    def create_artifact(self, *args):
        self.artifacts.append(args)


class FakeStorage:
    def __init__(self, text=""):
        self.text, self.uploaded = text, {}

    def read_text(self, key):
        return self.text

    def upload_file(self, key, path, content_type):
        with open(path, "rb") as f:
            self.uploaded[key] = (f.read(), content_type)


class FakeVoice(tts.Provider):
    """One second of sound for every 20 characters, at 8 kHz."""

    name = "fake"
    default_voice = "narrador"
    max_chars = 60

    def check(self):
        pass

    def __init__(self, **kw):
        super().__init__(**kw)
        self.spoken = []

    def speak(self, text, *, voice="", language="pt", sleep=None, check=None):
        self.spoken.append((text, voice, language))
        return tts.Speech(b"\x10\x00" * int(len(text) / 20 * 8000), 8000)


def payload(job, **kw):
    if job == "script":
        return json.dumps({"asset_id": ASSET, "source_key": contracts.source_text_key(ASSET), **kw})
    return json.dumps({"asset_id": ASSET, "narration_key": contracts.narration_key(ASSET), **kw})


# ---- A text read in full ----


def test_split_text_finds_chapters_and_joins_wrapped_lines():
    chapters = script.split_text(BOOK, default_title="O Alienista")
    assert [c["title"] for c in chapters] == [
        "CAPÍTULO I. De como Itaguaí ganhou uma casa de Orates",  # the book's title is read in the opening
        "CAPÍTULO II. Torrente de loucos",
    ]
    assert script.split_text(BOOK)[0]["title"].startswith("O ALIENISTA. CAPÍTULO I")
    assert chapters[0]["paragraphs"][0].startswith("As crônicas da vila de Itaguaí dizem que em tempos remotos vivera ali um certo")
    assert len(chapters[0]["paragraphs"]) == 2  # the separator is not read
    assert chapters[1]["paragraphs"] == [
        "Três dias depois, numa expansão íntima com o boticário Crispim Soares, desvendou o alienista o mistério do seu coração."
    ]


def test_split_text_without_headings_or_blank_lines():
    assert script.split_text("Primeira frase.\nSegunda linha, outro parágrafo.", "Artigo") == [
        {"title": "Artigo", "paragraphs": ["Primeira frase.", "Segunda linha, outro parágrafo."]}
    ]
    assert script.split_text("# Título\n\nTexto.\n\n## Parte dois\n\nMais.") == [
        {"title": "Título", "paragraphs": ["Texto."]}, {"title": "Parte dois", "paragraphs": ["Mais."]}
    ]
    assert script.split_text("   \n\n ") == []


def test_full_script_is_saved_without_a_model():
    store = FakeStore(mode="full")
    writer = script.ScriptWriter(None, FakeStorage(BOOK), store, None, logging.getLogger("test"))
    writer(make_ctx("job"), payload("script"))
    chapters, model = store.saved
    assert len(chapters) == 2 and model == ""


def test_script_rejects_a_foreign_key():
    writer = script.ScriptWriter(None, FakeStorage(BOOK), FakeStore(), None, logging.getLogger("test"))
    with pytest.raises(ValueError, match="invalid input"):
        writer(make_ctx("job"), payload("script", source_key="assets/other/source/input.txt"))


# ---- A summary ----


def test_parse_summary_cleans_markdown_and_checks_length():
    answer = {"chapters": [
        {"title": "## 1. Abertura", "paragraphs": ["**Simão Bacamarte** volta  a Itaguaí.", "- Funda a Casa Verde."]},
        {"title": "Fim", "paragraphs": "Primeiro parágrafo.\n\nSegundo parágrafo."},
        {"title": "Vazio", "paragraphs": []},
    ]}
    chapters = script.parse_summary(json.dumps(answer, ensure_ascii=False), 10)
    assert chapters == [
        {"title": "1. Abertura", "paragraphs": ["Simão Bacamarte volta a Itaguaí.", "Funda a Casa Verde."]},
        {"title": "Fim", "paragraphs": ["Primeiro parágrafo.", "Segundo parágrafo."]},
    ]
    with pytest.raises(InvalidAnswer, match="words"):
        script.parse_summary(json.dumps(answer), 1800)
    with pytest.raises(InvalidAnswer):
        script.parse_summary('{"chapters": []}', 10)


def test_summary_asks_the_model_for_the_minutes_asked(cfg):
    store = FakeStore(mode="summary", minutes=3)
    text = " ".join(f"Frase número {i} do livro sobre a loucura em Itaguaí." for i in range(300))
    with FakeLLM() as fake:
        fake.default = demo_answer
        client = ChatClient(fake.base_url, "sk-test", "ultramedia-text", timeout=5, backoff=0.01)
        writer = script.ScriptWriter(cfg, FakeStorage(text), store, client, logging.getLogger("test"))
        writer(make_ctx("job"), payload("script"))
        prompt = fake.requests[-1]["body"]["messages"][1]["content"]
    assert "in Brazilian Portuguese" in prompt and "about 3 minutes: about 450 words" in prompt
    assert "and its author, Machado de Assis," in prompt and "Title: O Alienista" in prompt
    chapters, model = store.saved
    assert len(chapters) == 4 and model == "fake-model"
    assert script.count_words(chapters) >= 450


def test_a_news_article_gets_a_short_summary_that_opens_with_the_news(cfg):
    store = FakeStore(mode="summary", minutes=2, title="Cidade testa ônibus elétricos", author="Ana Souza")
    store.entry["format"] = "article"
    text = " ".join(f"Frase {i} da notícia sobre os ônibus elétricos da cidade." for i in range(120))
    with FakeLLM() as fake:
        fake.default = demo_answer
        client = ChatClient(fake.base_url, "sk-test", "ultramedia-text", timeout=5, backoff=0.01)
        writer = script.ScriptWriter(cfg, FakeStorage(text), store, client, logging.getLogger("test"))
        writer(make_ctx("job"), payload("script"))
        prompt = fake.requests[-1]["body"]["messages"][1]["content"]
    assert prompt.startswith("Write a spoken summary of the news article below")
    assert "about 2 minutes: about 300 words" in prompt and "single chapter" in prompt
    # A short article gets a summary of at most half of it.
    short = FakeStore(mode="summary", minutes=2, title="Nota", author="")
    short.entry["format"] = "article"
    with FakeLLM() as fake:
        fake.default = demo_answer
        client = ChatClient(fake.base_url, "sk-test", "ultramedia-text", timeout=5, backoff=0.01)
        script.ScriptWriter(cfg, FakeStorage(text[: len(text) // 3]), short, client, logging.getLogger("test"))(
            make_ctx("job"), payload("script"))
        assert "about 1 minute: about 202 words" in fake.requests[-1]["body"]["messages"][1]["content"]
    assert "Open with the main fact" in prompt and "Title: Cidade testa ônibus elétricos" in prompt
    assert "presents the work" not in prompt
    chapters, _ = store.saved
    assert script.count_words(chapters) >= 300


def test_a_long_text_is_summarized_in_parts(cfg):
    store = FakeStore(mode="summary", minutes=12)
    paragraph = " ".join(f"Frase {i} sobre Simão Bacamarte e a Casa Verde." for i in range(40))
    text = "\n\n".join(f"{paragraph} Parágrafo {n}." for n in range(60))  # about 120,000 characters
    small = replace(cfg, llm_max_input_chars=50_000)
    with FakeLLM() as fake:
        fake.default = demo_answer
        client = ChatClient(fake.base_url, "sk-test", "ultramedia-text", timeout=5, backoff=0.01)
        writer = script.ScriptWriter(small, FakeStorage(text), store, client, logging.getLogger("test"))
        writer(make_ctx("job"), payload("script"))
        prompts = [r["body"]["messages"][1]["content"] for r in fake.requests]
        tokens = [r["body"]["max_tokens"] for r in fake.requests]
    assert len(prompts) == 3 and all(len(p) <= 50_000 for p in prompts)
    assert all(p.startswith(f"The text below is part {i} of 3") for i, p in enumerate(prompts, 1))
    assert "presents the work and its author, Machado de Assis," in prompts[0]
    assert "close with a chapter" in prompts[2] and "Do not close" in prompts[0] and "presents the work" not in prompts[1]
    assert all("about 600 words" in p for p in prompts) and tokens == [7_000] * 3
    # In order, and nothing left out: each part starts where the one before ended.
    assert "Parágrafo 0." in prompts[0] and "Parágrafo 59." in prompts[2]
    chapters, _ = store.saved
    assert len(chapters) == 12 and script.count_words(chapters) >= 1800


def test_split_parts_cuts_between_paragraphs():
    text = "\n\n".join("x" * 90 for _ in range(30))  # 30 paragraphs, 2,758 characters
    parts = script.split_parts(text, 1_000)
    assert len(parts) == 3 and all(len(p) <= 1_000 for p in parts)
    assert "\n\n".join(parts) == text
    assert script.split_parts("curto", 1_000) == ["curto"]
    one = "Uma frase. " * 300  # a single paragraph: cut between sentences
    parts = script.split_parts(one.strip(), 1_000)
    assert all(len(p) <= 1_000 and p.endswith(".") for p in parts)
    assert " ".join(parts) == one.strip()


def test_summary_needs_a_model(cfg):
    writer = script.ScriptWriter(cfg, FakeStorage(BOOK), FakeStore(mode="summary"), None, logging.getLogger("test"))
    with pytest.raises(NotConfigured):
        writer(make_ctx("job"), payload("script"))


# ---- Narration ----


def test_split_for_speech_cuts_at_sentences():
    text = "Primeira frase curta. Segunda frase, um pouco maior que a primeira! Terceira? Sim."
    pieces = narrate.split_for_speech(text, 40)
    assert pieces == ["Primeira frase curta.", "Segunda frase, um pouco maior que a", "primeira! Terceira? Sim."] or all(
        len(p) <= 40 for p in pieces
    )
    assert " ".join(pieces) == text
    assert narrate.split_for_speech("curto", 40) == ["curto"]
    long_word_run = "palavra " * 30
    assert all(len(p) <= 40 for p in narrate.split_for_speech(long_word_run, 40))


def test_narration_reads_opening_chapters_and_paragraphs_with_times():
    chapters = [
        {"title": "Abertura", "paragraphs": ["Um parágrafo de quarenta caracteres....", "Outro parágrafo, este com sessenta caracteres no total......"]},
        {"title": "Fim", "paragraphs": ["Último parágrafo, mais longo que um pedido aceita, então ele vai em duas partes. Assim."]},
    ]
    store, storage, voice = FakeStore(chapters=chapters, voice="Kore"), FakeStorage(), FakeVoice()
    cfg = type("C", (), {"temp_dir": None, "tts_concurrency": 1})()
    narrate.Narrator(cfg, storage, store, voice, logging.getLogger("test"))(make_ctx("job"), payload("speech"))

    said = [t for t, _, _ in voice.spoken]
    assert said[:2] == ["O Alienista, de Machado de Assis.", "Capítulo 1. Abertura."]
    assert "Capítulo 2. Fim." in said
    assert {v for _, v, _ in voice.spoken} == {"Kore"}  # the script's voice wins over the provider's
    last_paragraph = chapters[1]["paragraphs"][0]
    pieces = said[said.index("Capítulo 2. Fim.") + 1 :]
    assert len(pieces) == 2 and all(len(p) <= voice.max_chars for p in pieces) and " ".join(pieces) == last_paragraph

    n = store.narrated
    assert n["narrator"] == "fake/Kore" and n["characters"] == sum(len(t) for t in said)
    first, last = n["narration"]
    assert first["title"] == "Abertura" and first["start"] == pytest.approx(narrate.LEAD_IN)
    assert [p["text"] for p in first["paragraphs"]] == [c for c in chapters[0]["paragraphs"]]
    p1, p2 = first["paragraphs"]
    assert first["start"] < p1["start"] < p1["end"] < p2["start"] < p2["end"] <= first["end"] < last["start"]
    assert p2["start"] - p1["end"] == pytest.approx(narrate.PAUSE_PARAGRAPH, abs=0.01)
    assert last["paragraphs"][0]["end"] == pytest.approx(last["end"])

    raw, content_type = storage.uploaded[contracts.narration_key(ASSET)]
    with wave.open(io.BytesIO(raw)) as w:
        assert (w.getnchannels(), w.getsampwidth(), w.getframerate()) == (1, 2, 8000)
        assert w.getnframes() / 8000 == pytest.approx(n["seconds"], abs=0.01)
    assert content_type == "audio/wav" and store.artifacts[0][2] == narrate.ARTIFACT_NARRATION


def test_a_text_is_narrated_by_the_provider_and_the_kind_of_voice_it_asked_for():
    class Studio(FakeVoice):
        name = "elevenlabs"
        kinds: ClassVar[dict] = {"female": {"*": "Sarah"}, "male": {"pt": "Brian"}}

    default, studio = FakeVoice(), Studio()
    voices = tts.Voices.of(default, studio)
    cfg = type("C", (), {"temp_dir": None, "tts_concurrency": 1})()
    store = FakeStore(chapters=[{"title": "Um", "paragraphs": ["Olá."]}], provider="elevenlabs", gender="male")
    narrate.Narrator(cfg, FakeStorage(), store, voices, logging.getLogger("test"))(make_ctx("job"), payload("speech"))
    assert not default.spoken and {v for _, v, _ in studio.spoken} == {"Brian"}
    assert store.narrated["narrator"] == "elevenlabs/Brian"

    # A voice's name wins over the kind; no kind asked for: the configured voice.
    store = FakeStore(chapters=[{"title": "Um", "paragraphs": ["Olá."]}], gender="male", voice="Outra")
    narrate.Narrator(cfg, FakeStorage(), store, voices, logging.getLogger("test"))(make_ctx("job"), payload("speech"))
    assert store.narrated["narrator"] == "fake/Outra"
    store = FakeStore(chapters=[{"title": "Um", "paragraphs": ["Olá."]}])
    narrate.Narrator(cfg, FakeStorage(), store, voices, logging.getLogger("test"))(make_ctx("job"), payload("speech"))
    assert store.narrated["narrator"] == "fake/narrador"

    # With no default provider, a text that names one is still narrated.
    store = FakeStore(chapters=[{"title": "Um", "paragraphs": ["Olá."]}], provider="tone")
    narrate.Narrator(cfg, FakeStorage(), store, tts.Voices(""), logging.getLogger("test"))(make_ctx("job"), payload("speech"))
    assert store.narrated["narrator"] == "tone/tone"
    with pytest.raises(NotConfigured):
        narrate.Narrator(cfg, FakeStorage(), FakeStore(chapters=[{"title": "Um", "paragraphs": ["Olá."]}]),
                         tts.Voices(""), logging.getLogger("test"))(make_ctx("job"), payload("speech"))


def test_every_provider_has_a_female_and_a_male_voice():
    for name in tts.PROVIDERS:
        if name == "tone":
            continue
        p = tts.create(name, api_key="k", region="brazilsouth")
        female, male = p.voice_for("pt", gender="female"), p.voice_for("pt", gender="male")
        assert female and male and female != male, name
        assert p.voice_for("pt", voice="Nome", gender="male") == "Nome"
    assert tts.create("google").voice_for("en", gender="female") == "en-US-Chirp3-HD-Kore"
    assert tts.create("edge").voice_for("es", gender="male") == "es-ES-AlvaroNeural"
    assert tts.create("edge").voice_for("es") == "es-ES-ElviraNeural"  # no kind: one that speaks the language
    assert tts.create("azure").voice_for("pt", gender="male") == "pt-BR-AntonioNeural"
    # A voice of each kind can be configured, for every language.
    p = tts.create("elevenlabs", female="minha-voz", male="meu-locutor")
    assert (p.voice_for("pt", gender="female"), p.voice_for("en", gender="male")) == ("minha-voz", "meu-locutor")


def test_providers_settings_come_from_their_own_variables():
    from ultramedia_ai.config import tts_settings

    env = {
        "TTS_PROVIDER": "edge", "TTS_VOICE": "pt-BR-AntonioNeural", "TTS_API_KEY": "",
        "TTS_ELEVENLABS_API_KEY": " el-key ", "TTS_ELEVENLABS_MALE": "id-m",
        "TTS_AZURE_API_KEY": "az", "TTS_AZURE_REGION": "brazilsouth", "TTS_GOOGLE_BASE_URL": "http://g/",
    }
    got = tts_settings(env, "edge")
    assert got == {
        "edge": {"voice": "pt-BR-AntonioNeural"},
        "elevenlabs": {"api_key": "el-key", "male": "id-m"},
        "azure": {"api_key": "az", "region": "brazilsouth"},
        "google": {"base_url": "http://g"},
    }
    # The default provider takes TTS_API_KEY when its own is not set.
    assert tts_settings({"TTS_API_KEY": "k"}, "google") == {"google": {"api_key": "k"}}

    voices = tts.Voices("edge", got)
    assert voices.get().voice == "pt-BR-AntonioNeural" and voices.get("elevenlabs").api_key == "el-key"
    assert voices.get("ElevenLabs") is voices.get("elevenlabs")
    with pytest.raises(tts.TTSError, match="TTS_OPENAI_API_KEY is not set"):
        voices.get("openai").check()
    with pytest.raises(tts.TTSError, match="unknown"):
        voices.get("polly")
    assert voices.ready() == ["edge", "azure", "elevenlabs", "tone"]  # google has no key
    with pytest.raises(tts.TTSError, match="no text-to-speech provider"):
        tts.Voices("").get()


def test_a_named_chapter_is_not_numbered_again():
    plan = narrate.reading_plan(
        [{"title": "CAPÍTULO I. Início", "paragraphs": ["a"]}, {"title": "Meio", "paragraphs": ["b"]}], "", "", "pt", 100)
    assert [i["text"] for i in plan if i["kind"] == "chapter"] == ["CAPÍTULO I. Início.", "Capítulo 2. Meio."]


def test_narration_asks_for_a_few_pieces_at_once_and_keeps_their_order():
    paragraphs = [f"Parágrafo número {i}, curto." for i in range(12)]
    store, storage = FakeStore(chapters=[{"title": "Um", "paragraphs": paragraphs}]), FakeStorage()

    class SlowVoice(FakeVoice):
        lock = threading.Lock()
        now = most = 0

        def speak(self, text, **kw):
            with self.lock:
                SlowVoice.now += 1
                SlowVoice.most = max(SlowVoice.most, SlowVoice.now)
            n = int(text.split()[2].rstrip(",")) if text.startswith("Parágrafo") else 0
            threading.Event().wait(0.02 * (12 - n) / 12)  # the early pieces come back last
            with self.lock:
                SlowVoice.now -= 1
            return super().speak(text, **kw)

    cfg = type("C", (), {"temp_dir": None, "tts_concurrency": 3})()
    narrate.Narrator(cfg, storage, store, SlowVoice(), logging.getLogger("test"))(make_ctx("job"), payload("speech"))
    (chapter,) = store.narrated["narration"]
    assert [p["text"] for p in chapter["paragraphs"]] == paragraphs
    starts = [p["start"] for p in chapter["paragraphs"]]
    assert starts == sorted(starts)
    assert 1 < SlowVoice.most <= 3


def test_a_failed_piece_fails_the_narration_without_waiting_for_the_rest():
    store, storage = FakeStore(chapters=[{"title": "Um", "paragraphs": [f"Parágrafo {i}." for i in range(30)]}]), FakeStorage()

    class BrokenVoice(FakeVoice):
        def speak(self, text, **kw):
            if text == "Parágrafo 2.":
                raise tts.TTSError("the voice broke")
            return super().speak(text, **kw)

    voice = BrokenVoice()
    cfg = type("C", (), {"temp_dir": None, "tts_concurrency": 3})()
    with pytest.raises(tts.TTSError, match="the voice broke"):
        narrate.Narrator(cfg, storage, store, voice, logging.getLogger("test"))(make_ctx("job"), payload("speech"))
    assert len(voice.spoken) < 10 and store.narrated is None


def test_a_single_chapter_is_read_without_its_title():
    store, voice = FakeStore(chapters=[{"title": "Artigo", "paragraphs": ["Só um parágrafo."]}], title=""), FakeVoice()
    cfg = type("C", (), {"temp_dir": None, "tts_concurrency": 1})()
    narrate.Narrator(cfg, FakeStorage(), store, voice, logging.getLogger("test"))(make_ctx("job"), payload("speech"))
    assert [t for t, _, _ in voice.spoken] == ["Só um parágrafo."]
    assert [c["title"] for c in store.narrated["narration"]] == ["Artigo"]


def test_narration_needs_a_provider_and_a_script():
    cfg = type("C", (), {"temp_dir": None, "tts_concurrency": 1})()
    with pytest.raises(NotConfigured):
        narrate.Narrator(cfg, FakeStorage(), FakeStore(), None, logging.getLogger("test"))(make_ctx("j"), payload("speech"))
    with pytest.raises(ValueError, match="empty"):
        narrate.Narrator(cfg, FakeStorage(), FakeStore(), FakeVoice(), logging.getLogger("test"))(make_ctx("j"), payload("speech"))
    with pytest.raises(ValueError, match="invalid input"):
        narrate.Narrator(cfg, FakeStorage(), FakeStore(), FakeVoice(), logging.getLogger("test"))(
            make_ctx("j"), payload("speech", narration_key="assets/x/narration/narration.wav"))


# ---- Providers ----


def wav_bytes(seconds=0.1, rate=24000, channels=1):
    buf = io.BytesIO()
    with wave.open(buf, "wb") as w:
        w.setnchannels(channels)
        w.setsampwidth(2)
        w.setframerate(rate)
        w.writeframes(struct.pack("<h", 1000) * int(seconds * rate) * channels)
    return buf.getvalue()


class FakeProvider:
    """An HTTP server that records requests and answers from a queue."""

    def __init__(self):
        self.requests, self.answers = [], []
        fake = self

        class Handler(BaseHTTPRequestHandler):
            def log_message(self, *args):
                pass

            def do_POST(self):
                body = self.rfile.read(int(self.headers.get("Content-Length") or 0))
                headers = {k.lower(): v for k, v in self.headers.items()}
                fake.requests.append({"path": self.path, "headers": headers, "body": body})
                status, raw, content_type = fake.answers.pop(0) if fake.answers else (500, b"{}", "application/json")
                self.send_response(status)
                self.send_header("Content-Type", content_type)
                self.send_header("Content-Length", str(len(raw)))
                self.end_headers()
                self.wfile.write(raw)

        self.server = ThreadingHTTPServer(("127.0.0.1", 0), Handler)
        self.url = f"http://127.0.0.1:{self.server.server_address[1]}"
        threading.Thread(target=self.server.serve_forever, daemon=True).start()

    def close(self):
        self.server.shutdown()
        self.server.server_close()


@pytest.fixture
def server():
    s = FakeProvider()
    yield s
    s.close()


def provider(name, server, **kw):
    return tts.create(name, api_key="key-123", base_url=server.url, timeout=5, **kw)


def test_google_request_and_answer(server):
    server.answers.append((200, json.dumps({"audioContent": base64.b64encode(wav_bytes(0.5)).decode()}).encode(), "application/json"))
    speech = provider("google", server).speak("Olá, mundo.")
    req = server.requests[0]
    body = json.loads(req["body"])
    assert req["path"] == "/v1/text:synthesize" and req["headers"]["x-goog-api-key"] == "key-123"
    assert body["voice"] == {"languageCode": "pt-BR", "name": "pt-BR-Chirp3-HD-Charon"}
    assert body["input"] == {"text": "Olá, mundo."} and body["audioConfig"]["audioEncoding"] == "LINEAR16"
    assert speech.rate == 24000 and speech.seconds == pytest.approx(0.5)


def test_azure_sends_escaped_ssml(server):
    server.answers.append((200, wav_bytes(0.2), "audio/wav"))
    speech = provider("azure", server, region="brazilsouth").speak("Arroz & feijão <bom>", language="pt")
    req = server.requests[0]
    assert req["path"] == "/cognitiveservices/v1"
    assert req["headers"]["ocp-apim-subscription-key"] == "key-123"
    assert req["headers"]["x-microsoft-outputformat"] == "riff-24khz-16bit-mono-pcm"
    ssml = req["body"].decode()
    assert "<voice name='pt-BR-FranciscaNeural'>Arroz &amp; feijão &lt;bom&gt;</voice>" in ssml and "xml:lang='pt-BR'" in ssml
    assert speech.seconds == pytest.approx(0.2)


def test_elevenlabs_reads_raw_pcm_with_a_premade_voice_by_default(server):
    provider("elevenlabs", server).check()  # a voice every account has
    assert provider("elevenlabs", server).voice == "EXAVITQu4vr4xnSDxMaL"
    server.answers.append((200, b"\x01\x00" * 2400 + b"\x00", "audio/pcm"))
    speech = provider("elevenlabs", server, voice="abc123").speak("Oi.")
    req = server.requests[0]
    assert req["path"] == "/v1/text-to-speech/abc123?output_format=pcm_24000" and req["headers"]["xi-api-key"] == "key-123"
    assert json.loads(req["body"])["model_id"] == "eleven_multilingual_v2"
    assert speech.seconds == pytest.approx(0.1)


def test_gemini_and_openai(server):
    pcm = b"\x01\x00" * 4800
    server.answers.append((200, json.dumps({"candidates": [{"content": {"parts": [{"inlineData": {"mimeType": "audio/L16;rate=24000", "data": base64.b64encode(pcm).decode()}}]}}]}).encode(), "application/json"))
    assert provider("gemini", server).speak("Oi.").seconds == pytest.approx(0.2)
    req = server.requests[-1]
    assert req["path"] == "/v1beta/models/gemini-2.5-flash-preview-tts:generateContent"
    assert json.loads(req["body"])["generationConfig"]["speechConfig"]["voiceConfig"]["prebuiltVoiceConfig"]["voiceName"] == "Kore"

    server.answers.append((200, wav_bytes(0.3, channels=2), "audio/wav"))
    speech = provider("openai", server, model="ultramedia-voice").speak("Oi.")
    req = server.requests[-1]
    assert req["path"] == "/audio/speech" and req["headers"]["authorization"] == "Bearer key-123"
    assert json.loads(req["body"]) == {"model": "ultramedia-voice", "input": "Oi.", "voice": "alloy", "response_format": "wav"}
    assert speech.seconds == pytest.approx(0.3)  # one channel of two kept


def test_retries_quota_errors_and_stops_on_bad_keys(server):
    server.answers += [(429, b'{"error": {"message": "slow down"}}', "application/json"), (200, wav_bytes(), "audio/wav")]
    waits = []
    p = provider("azure", server, region="x")
    assert p.speak("Oi.", sleep=waits.append).seconds == pytest.approx(0.1)
    assert len(server.requests) == 2 and len(waits) == 1

    server.answers.append((401, b'{"error": {"message": "invalid key"}}', "application/json"))
    with pytest.raises(tts.TTSError, match=r"401: invalid key \(check TTS_API_KEY"):
        p.speak("Oi.", sleep=waits.append)


def test_create_and_check():
    with pytest.raises(tts.TTSError, match="unknown"):
        tts.create("acme")
    with pytest.raises(tts.TTSError, match="TTS_API_KEY"):
        tts.create("google").check()
    with pytest.raises(tts.TTSError, match="TTS_REGION"):
        tts.create("azure", api_key="k").check()
    tone = tts.create("tone")
    tone.check()
    assert tone.speak("x" * 30).seconds == pytest.approx(2.0)
    assert tone.narrator == "tone/tone"


def test_build_handlers_takes_the_voice(cfg):
    from ultramedia_ai.__main__ import build_handlers, text_to_speech

    voice = text_to_speech(replace(cfg, tts_provider="tone"))
    handlers = build_handlers(cfg, None, None, None, logging.getLogger("test"), object(), object(), voice)
    assert handlers[contracts.JOB_SYNTHESIZE_SPEECH].voices is voice
    assert voice.get().name == "tone"


# ---- The database ----


def test_store_keeps_a_texts_script_and_narration(store):
    import uuid

    asset_id = str(uuid.uuid4())
    store.conn.execute("INSERT INTO media_assets (id, filename, kind, status) VALUES (%s, 'livro.txt', 'text', 'processing')", (asset_id,))
    try:
        store.conn.execute("INSERT INTO scripts (asset_id, mode, minutes, voice, provider, gender)"
                           " VALUES (%s, 'summary', 10, 'Kore', 'gemini', 'female')", (asset_id,))
        store.conn.execute(
            "INSERT INTO catalog_entries (asset_id, title, author, format) VALUES (%s, 'O Alienista', 'Machado', 'microbook')",
            (asset_id,),
        )
        assert store.get_script(asset_id) == {"mode": "summary", "minutes": 10, "language": "pt", "voice": "Kore",
                                              "chapters": [], "narration": [], "provider": "gemini", "gender": "female"}
        assert store.get_catalog_entry(asset_id)["title"] == "O Alienista"
        store.save_narration(asset_id, None, [{"title": "x"}], "fake/Kore", 12.5, 300)
        chapters = [{"title": "Um", "paragraphs": ["Texto."]}]
        store.save_script(asset_id, None, chapters, "fake-model")
        got = store.get_script(asset_id)
        assert got["chapters"] == chapters and got["narration"] == []  # a new script clears the narration
        store.save_narration(asset_id, None, [{"title": "Um", "start": 0.4}], "fake/Kore", 12.5, 300)
        assert store.get_script(asset_id)["narration"] == [{"title": "Um", "start": 0.4}]
        assert store.get_script(str(uuid.uuid4())) is None and store.get_catalog_entry(str(uuid.uuid4())) is None
    finally:
        store.conn.execute("DELETE FROM media_assets WHERE id = %s", (asset_id,))


# ---- edge ----


def mp3_bytes(seconds=0.5, rate=24000):
    """A short MP3 tone, as the read-aloud service answers."""
    import av
    import numpy as np

    out = io.BytesIO()
    with av.open(out, "w", format="mp3") as f:
        stream = f.add_stream("libmp3lame", rate=rate, layout="mono")
        samples = (np.sin(np.arange(int(seconds * rate)) * 2 * np.pi * 440 / rate) * 8000).astype("int16")
        frame = av.AudioFrame.from_ndarray(samples.reshape(1, -1), format="s16", layout="mono")
        frame.sample_rate = rate
        for packet in stream.encode(frame):
            f.mux(packet)
        for packet in stream.encode(None):
            f.mux(packet)
    return out.getvalue()


def test_edge_decodes_mp3_and_picks_a_voice_for_the_language():
    asked = []

    def fetch(text, voice, timeout):
        asked.append((text, voice))
        return mp3_bytes(0.5)

    edge = tts.create("edge", fetch=fetch)
    edge.check()  # no key needed
    speech = edge.speak("Olá, mundo.")
    assert speech.rate == tts.SAMPLE_RATE
    assert 0.4 < speech.seconds < 0.7
    edge.speak("Hello.", language="en")
    edge.speak("Olá.", voice="pt-BR-AntonioNeural")
    assert [v for _, v in asked] == ["pt-BR-FranciscaNeural", "en-US-AriaNeural", "pt-BR-AntonioNeural"]
    assert edge.voice_for("en") == "en-US-AriaNeural"

    # A configured voice is used whatever the language.
    chosen = tts.create("edge", voice="pt-BR-ThalitaMultilingualNeural", fetch=fetch)
    assert chosen.voice_for("en") == "pt-BR-ThalitaMultilingualNeural"


def test_edge_retries_failures_and_rejects_garbage():
    calls = []

    def flaky(text, voice, timeout):
        calls.append(1)
        if len(calls) < 3:
            raise ConnectionError("reset by peer")
        return mp3_bytes(0.3)

    waits = []
    edge = tts.create("edge", fetch=flaky)
    assert edge.speak("Oi.", sleep=waits.append).pcm
    assert len(calls) == 3 and len(waits) == 2

    def down(text, voice, timeout):
        raise ConnectionError("no route")

    with pytest.raises(tts.TTSError, match="no route"):
        tts.create("edge", fetch=down).speak("Oi.", sleep=lambda s: None)

    def bad_voice(text, voice, timeout):
        raise tts.TTSError("edge returned no sound for voice 'x'")

    with pytest.raises(tts.TTSError, match="no sound"):
        tts.create("edge", fetch=bad_voice).speak("Oi.", sleep=lambda s: pytest.fail("no retry"))

    with pytest.raises(tts.TTSError, match="could not read"):
        tts.create("edge", fetch=lambda *a: b"not an mp3").speak("Oi.")


def test_edge_refuses_a_malformed_voice_before_calling():
    with pytest.raises(tts.TTSError, match="Invalid voice"):
        tts._edge_mp3("Oi.", "not a voice", 5)


def test_voices_writes_each_provider_and_kind_of_voice_side_by_side(tmp_path, capsys):
    from ultramedia_ai import voices

    out = tmp_path / "vozes"
    code = voices.main(["--providers", "tone,google", "--out", str(out), "--text", "Olá, mundo."], env={})
    assert code == 0  # one provider failed, the other spoke
    assert sorted(p.name for p in out.iterdir()) == ["index.html", "tone-feminina.wav", "tone-masculina.wav"]
    page = (out / "index.html").read_text()
    assert "Olá, mundo." in page and "tone-masculina.wav" in page and "TTS_GOOGLE_API_KEY is not set" in page
    assert "ERROR" in capsys.readouterr().out
    with pytest.raises(SystemExit):
        voices.main(["--genders", "robot"], env={})
