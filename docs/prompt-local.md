# Prompt para o Claude local

Para subir o projeto numa máquina com Docker e testar a narração com o Edge e a ElevenLabs. Depois do clone (ou de `git pull` no branch `ccr-47cb680e-02l5qu`), abra o Claude Code na pasta do repositório e cole o texto abaixo.

Antes de colar, deixe a chave da ElevenLabs à mão: o Claude vai pedir que você mesmo a cole no `.env`.

---

```text
Suba o projeto e teste a narração com dois serviços de voz: o Edge como padrão e a ElevenLabs só quando eu pedir. Siga o CLAUDE.md e me responda em português.

1. Confira a máquina (Docker, portas livres, espaço) como está no CLAUDE.md.
2. Prepare o .env:
   - crie a partir do .env.example se não existir;
   - TTS_PROVIDER=edge (o padrão);
   - TTS_ELEVENLABS_API_KEY: não escreva nem imprima a chave. Me peça para colar no .env e espere eu confirmar. Depois só confira que a linha não está vazia, sem mostrar o valor.
   Nunca mostre, copie ou comite o .env.
3. Rode make demo e confira os quatro endereços do passo 4 do CLAUDE.md.
4. Teste com o Edge, sem gastar cota:
   make text FILE=docs/exemplos/ouvir-com-atencao.md TITLE="Ouvir com atenção (Edge)" AUTHOR="Texto de exemplo" CATEGORY=Comportamento MODE=full VOZ=feminina
   Acompanhe com make jobs ID=<id> até o asset ficar ready. O passo Resumo pode falhar sem OPENCODE_API_KEY, e isso é esperado.
5. Compare as vozes de ouvido:
   make vozes SERVICOS=edge,elevenlabs
   Isso gasta uns 600 caracteres da ElevenLabs. Me diga para abrir vozes/index.html.
6. Um teste completo com a ElevenLabs (uns 1.700 caracteres):
   make text FILE=docs/exemplos/ouvir-com-atencao.md TITLE="Ouvir com atenção (ElevenLabs)" AUTHOR="Texto de exemplo" CATEGORY=Comportamento MODE=full SERVICO=elevenlabs VOZ=masculina
   Acompanhe até ficar ready.
7. Me entregue:
   - os endereços (app http://localhost:5174, painel http://localhost:5173, API http://localhost:8080);
   - os dois títulos no app: a página de cada um diz qual voz leu ("Edge, Francisca" e "ElevenLabs, Brian");
   - quanto tempo cada narração levou.

Cuidados:
- A ElevenLabs está no plano gratuito: 10.000 caracteres por mês. Não narre obras inteiras com ela (nada de make obras com SERVICO=elevenlabs) e não repita o passo 6 sem me perguntar.
- Se a ElevenLabs falhar com 401 ou 403, a chave está errada ou sem a permissão Text to Speech: me avise, não tente de novo em loop.
- Se o Edge falhar ("edge could not speak"), siga a seção "If Narração fails" do CLAUDE.md.
- Pergunte antes de apagar dados (docker compose down -v) ou mexer em arquivos fora do repositório.
```

---

## Para trocar de serviço depois

- **Um texto:** `SERVICO=elevenlabs` (ou `edge`) em `make text` e `make url`; `VOZ=feminina|masculina`.
- **No painel:** os campos "Serviço de voz" e "Voz" na tela Enviar.
- **O padrão:** `TTS_PROVIDER` no `.env`, depois `make demo`.

Mais detalhes na seção 5d de [teste-local.md](teste-local.md) e na [ADR 0048](adr/0048-voice-kind-and-several-voice-services.md).
