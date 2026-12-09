# Voz feminina ou masculina, e vários serviços de voz ao mesmo tempo

Até aqui, a narração usava um serviço só (`TTS_PROVIDER`) e a voz configurada nele (docs/adr/0045). Um texto podia pedir outra voz, mas pelo nome que aquele serviço dá a ela: `pt-BR-AntonioNeural` no Edge, um ID como `nPczCjzI2devNBz1zQrb` na ElevenLabs. Para o hackathon, duas coisas faltavam:

- escolher só "voz feminina" ou "voz masculina", sem saber nomes;
- comparar os serviços de mercado (Google, Azure, ElevenLabs, Gemini, OpenAI, Edge) com o mesmo texto, sem trocar o `.env` e subir tudo de novo a cada teste.

**Decisão: um texto pode pedir o serviço (`provider`) e o tipo de voz (`gender`: `female` ou `male`), e o worker de IA mantém todos os serviços que têm chave configurada, não só o padrão.**

**O pedido** (`POST /texts`):

- `provider`: um de `google`, `azure`, `elevenlabs`, `gemini`, `openai`, `edge` ou `tone` (`jobcontracts.TTSProviders`). Vazio: o serviço padrão, `TTS_PROVIDER`.
- `gender`: `female` ou `male` (`jobcontracts.NarrationGenders`). Vazio: a voz configurada no serviço, como antes.
- `voice` continua valendo e ganha dos outros dois: quem sabe o nome da voz escolhe a voz.
- Os dois ficam na tabela `scripts` (colunas `provider` e `gender`, migração 0025) e aparecem em `GET /assets/{id}/script`.
- A API só confere se o nome é conhecido. Ela não sabe quais chaves o worker tem; um serviço sem chave falha na Narração, dizendo qual variável falta (por exemplo, `TTS_ELEVENLABS_API_KEY is not set`).

**Uma voz de cada tipo, por serviço e idioma** (`apps/ai-worker/src/ultramedia_ai/tts.py`):

| Serviço | Feminina | Masculina |
|---|---|---|
| `edge` e `azure` | `pt-BR-FranciscaNeural` | `pt-BR-AntonioNeural` |
| `google` | `pt-BR-Chirp3-HD-Kore` | `pt-BR-Chirp3-HD-Charon` |
| `elevenlabs` | Sarah (`EXAVITQu4vr4xnSDxMaL`) | Brian (`nPczCjzI2devNBz1zQrb`) |
| `gemini` | `Kore` | `Charon` |
| `openai` | `nova` | `onyx` |

- Edge e Azure têm uma voz de cada tipo também em inglês, espanhol, francês, alemão e italiano; o Google monta o nome pelo idioma (`en-US-Chirp3-HD-Kore`).
- Na ElevenLabs, Sarah e Brian são vozes prontas que toda conta tem, e falam português com os modelos multilíngues. Por isso a ElevenLabs deixou de exigir `TTS_VOICE`.
- `TTS_<SERVIÇO>_FEMALE` e `TTS_<SERVIÇO>_MALE` trocam essas vozes, em qualquer idioma: por exemplo, uma voz brasileira da biblioteca da ElevenLabs.

**As chaves de cada serviço:** toda variável `TTS_*` existe também por serviço, como `TTS_<SERVIÇO>_*`: `TTS_ELEVENLABS_API_KEY`, `TTS_AZURE_API_KEY` e `TTS_AZURE_REGION`, `TTS_GOOGLE_API_KEY`, `TTS_GEMINI_API_KEY`, `TTS_OPENAI_API_KEY`, e também `_VOICE`, `_MODEL` e `_BASE_URL`. As variáveis sem serviço no nome (`TTS_API_KEY`, `TTS_VOICE`...) continuam valendo para o serviço padrão, e o `.env` de quem já usava um serviço só não muda. O worker cria cada serviço no primeiro texto que pede por ele, e no início lista no log quais estão prontos.

**Comparar de ouvido:** `make vozes` lê um texto curto (original, com hora, data, números, uma pergunta e dois nomes) com a voz feminina e a masculina de cada serviço pronto. O comando grava um WAV de cada uma e uma página `vozes/index.html` com um player para cada voz, lado a lado. Ele roda no contêiner do worker de IA, com as chaves do `.env`, e não grava nada no banco nem no S3: gasta só os caracteres dos serviços, uns 300 por voz. `SERVICOS=edge,elevenlabs`, `VOZES=male` e `TEXTO="..."` limitam o teste.

**Na interface:**

- no painel, a seção "Matéria do UOL" ganhou "Voz" (feminina ou masculina) e "Serviço de voz";
- `make text` e `make url` aceitam `VOZ=feminina|masculina` e `SERVICO=...`;
- no app do ouvinte, a página do título diz quem narra ("voz sintética (ElevenLabs, Brian)"), para comparar os títulos ouvindo.

**Por que assim:**

- Um tipo de voz é o que quem faz a curadoria quer escolher; o nome técnico fica para quem já sabe qual voz quer.
- Manter os serviços juntos permite pôr o mesmo texto lado a lado no catálogo, cada um com um serviço, e decidir ouvindo, sem reiniciar nada.
- Os nomes dos serviços ficam em `packages/job-contracts`, como os outros valores que o Go e o Python dividem.

**O que fica de fora:**

- Escolher a voz no app do ouvinte: quem ouve recebe a voz que o título já tem. Narrar de novo com outra voz é mandar o texto de novo.
- Listar as vozes de cada serviço pela API: os nomes mudam com frequência, e cada serviço tem sua página de vozes.
- Estimar custo por serviço: os preços mudam; o worker registra os caracteres enviados (`characters`) de cada narração, que é como todos cobram.
