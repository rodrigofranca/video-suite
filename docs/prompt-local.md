# Prompt para o agente local (OpenCode ou Claude Code)

Para subir o projeto no Mac, carregar os audiolivros e, se precisar, validar o túnel para um front hospedado fora (o Figma Make, por exemplo).

## Antes

1. Docker Desktop instalado e aberto, com pelo menos 8 GB de memória (Settings, Resources).
2. O repositório atualizado:
   ```sh
   git clone https://github.com/rodrigofranca/video-suite.git   # ou, se já tem: git pull
   cd video-suite
   git checkout ccr-47cb680e-02l5qu   # enquanto o trabalho não está no main
   ```
3. O OpenCode instalado (`curl -fsSL https://opencode.ai/install | bash`; veja opencode.ai/docs). Abra-o na pasta do repositório com `opencode`. Ele lê o `AGENTS.md` sozinho. **Não rode `/init`**, que reescreveria esse arquivo.
4. Para o túnel: `brew install cloudflared`.

Nenhuma chave é necessária: a voz é o Edge, e os resumos já estão escritos.

---

```text
Suba o projeto neste Mac, carregue os audiolivros e valide o túnel. Siga o AGENTS.md e me responda em português. Confira cada passo antes de seguir.

1. Confira a máquina como está no AGENTS.md: Docker, portas livres, espaço em disco e memória do Docker Desktop. Se algo estiver faltando, me diga o quê e espere.
2. Prepare o .env: crie a partir do .env.example se não existir e garanta TTS_PROVIDER=edge. Nunca mostre, copie ou comite o .env.
3. Rode make demo e confira os quatro endereços do passo 4 do AGENTS.md.
4. Faça o teste curto de narração do passo 5 (Ouvir com atenção, MODE=full) e acompanhe até ficar ready.
5. Rode make obras. A narração dos 18 títulos leva de 45 a 60 minutos; enquanto isso, siga para o passo 6 e volte para conferir.
6. Rode make tunel-checar e me explique o resultado: se esta rede deixa abrir o túnel do Cloudflare ou do ngrok, se há proxy ou inspeção de TLS. Se o Cloudflare estiver liberado, rode make tunel e me passe o endereço que ele imprimir e o resultado da validação. Se estiver bloqueado, não tente contornar: me mostre as opções do docs/tunel.md.
7. Quando make obras terminar, confira curl -s localhost:8080/home e me diga quantos títulos ficaram ready e quais falharam (com o erro de make jobs ID=<id>).
8. Me entregue: os endereços locais (app http://localhost:5174, painel http://localhost:5173, API http://localhost:8080), o endereço do túnel, se abriu, e o que ficou pendente.

Cuidados:
- Se a narração falhar com "edge could not speak", siga a seção "If Narração fails" do AGENTS.md.
- Pergunte antes de apagar dados (docker compose down -v), de instalar programas ou de mexer em arquivos fora do repositório.
- Não altere configurações de rede, proxy ou firewall do Mac.
```

---

## Depois

- **Fechar o túnel:** `make tunel-parar`. Para reabrir: `make tunel`. O endereço muda a cada vez.
- **O filme da sessão dupla:** envie um vídeo qualquer pelo painel e rode `make obras QUAIS=extras FILME=<id do vídeo>`.
- **Outra voz:** `SERVICO=elevenlabs` em `make text` (seção 5d de [teste-local.md](teste-local.md)). A cota gratuita da ElevenLabs não dá para os livros inteiros.
- **Detalhes:** a API em [listening-api.md](listening-api.md), o túnel em [tunel.md](tunel.md).
