# Mock para o Figma Make: áudio, texto no tempo e capas

O front do Figma Make roda sem API e sem túnel: lê arquivos estáticos gerados a partir da plataforma local.

## 1. Gerar os arquivos (no Mac)

Para o OpenCode (ou o Claude Code) fazer tudo sozinho, cole o prompt de [prompt-mock.md](prompt-mock.md).

```sh
make demo
make obras                 # espere os títulos ficarem ready (45 a 60 min na primeira vez)
make mock                  # todos os títulos prontos
make mock TITULOS=dom-casmurro,memorias-postumas-de-bras-cubas,o-cortico,a-igreja-do-diabo MAX=15
```

Sai a pasta `mock/`:

| Arquivo | O que é |
|---|---|
| `home.json` | O destaque e os trilhos do Início |
| `titulos/<slug>.json` | Um título: capítulos, frases e o tempo de cada palavra |
| `audios/<slug>.mp3` | O áudio, mono, 48 kbps (um resumo de 12 min tem uns 4 MB). Cortado em `MAX` minutos (15 por padrão), no fim de uma frase |
| `capas/<slug>.svg` | A capa tipográfica, 3:4, nas cores da curadoria |

- As 18 capas já estão no repositório, em `mock/capas`. Para gerá-las de novo sem a API: `python3 scripts/mock/exportar.py --so-capas`.
- Os tempos das palavras vêm da transcrição (Whisper), que roda depois da narração. Se um título for exportado antes dela, os tempos são estimados pelo tamanho das palavras. Nesse caso, rode `make mock` de novo mais tarde.
- `mock/audios/` não vai para o git, porque é grande.

## 2. Levar para o Figma Make

- **JSON e capas:** anexe os arquivos no Make. Se ele não aceitar SVG, abra a capa no navegador e salve como imagem.
- **Áudio:** se o Make não aceitar os MP3 como arquivos do projeto, hospede a pasta `audios/` num endereço público e use esse endereço como base. Exemplos: um repositório público no GitHub servido pelo jsDelivr, ou um bucket público no Supabase, que o Make integra.
- **Escolha poucos títulos:** 4 ou 5 bastam, e o Make fica mais leve. Ouça-os antes do pitch.

## 3. O texto para colar no Make

Troque `ASSETS` pelo endereço onde ficaram os arquivos, ou deixe o caminho relativo se eles estiverem no próprio projeto.

```text
Os dados do app vêm de arquivos estáticos, sem API. Use exatamente estes formatos.

ASSETS = "<endereço base dos arquivos, ou vazio se estão no projeto>"

1. home.json: { "featured": Card, "rails": [ { "id", "title", "subtitle", "items": [Card] } ] }
   - featured é o destaque do Início (a sessão dupla). Os trilhos têm id "ouvir" (Para ouvir), "livro-e-filme" (Ouça o livro, veja o filme) e "podcasts".
   - Card: { id, title, author, label, year, genre, category, description, durationSeconds, cover, audioUrl, uol, film, sessionSeconds, featured }
     - label: "resumo", "audiolivro" ou "conto": mostre como está.
     - cover: { lines: ["DOM","CAS","MUR","RO"], tone: "laranja", image: "capas/dom-casmurro.svg" }. Use a imagem (ASSETS + image). Se precisar desenhar a capa, use lines, uma por linha, em negrito, e estas cores por tone: amarelo #ffcc00, laranja #ff8200, vermelho #ff0023, papel #f4f2ee (texto #121316); escuro: fundo #16181d, texto #f4f2ee, borda #3a3d45.
     - uol: { label, why, url } ou null: o card "Continue no UOL" (abre url numa aba nova).
     - film: { title, year, director, durationSeconds } ou null: o filme da sessão dupla.
     - sessionSeconds: resumo + filme, para "Começar a sessão · 1 h 57". Durações em segundos; mostre "12 min" ou "1 h 57".

2. titulos/<id>.json: o Card do título e mais:
   - audioUrl: "audios/<id>.mp3" (tocar ASSETS + audioUrl num elemento <audio>).
   - chapters: [ { title, start, end } ] em segundos.
   - sentences: [ { start, end, text, chapter, words: [ { text, start, end } ] } ], em ordem.
   - narrator: quem leu, por exemplo "edge/pt-BR-FranciscaNeural": mostre "Voz sintética".
   - fullDurationSeconds: quando existe, o áudio foi cortado para a demo. Mostre a duração inteira na página do título se quiser.

3. O player (todas as propostas A, B, C e D):
   - A cada timeupdate do <audio> (ou requestAnimationFrame), t = audio.currentTime.
   - Frase atual: a última de sentences com start <= t. Mostre a anterior e a próxima em volta, menores e esmaecidas.
   - Palavra grifada: dentro da frase atual, a de words com start <= t < end. Monte a frase a partir de words (juntando os text com espaço) para o grifo cair na palavra certa.
   - Capítulo atual: o de chapters com start <= t < end. Ao tocar num capítulo, audio.currentTime = start. Um capítulo com end <= posição salva aparece como "✓ ouvido".
   - Botões: voltar 15 s, avançar 30 s, velocidade (1×, 1,25×, 1,5×, 2× em audio.playbackRate).
   - Ao clicar numa frase, audio.currentTime = start da frase.
   - Quando o áudio termina e há film, mostre a transição para o filme (sessão dupla). O filme não tem vídeo no mock: use um cartaz com title, year e director.

4. O que cada ouvinte faz, guardado no localStorage (não há servidor):
   - progresso por título: { position, finished } (finished quando chegar a 95% da duração);
   - nota de 1 a 5 estrelas e "Guardar na lista";
   - "Continue ouvindo" no Início: os títulos com position > 0 e não finished, do mais recente para o mais antigo.

5. Sem a fonte UOL Text, use Arial em negrito.
```

## Se algo não sincronizar

- **O texto está adiantado ou atrasado em relação à voz:** provavelmente o título foi exportado antes da transcrição. Confira com `make jobs ID=<id>` se o passo "Transcrição" terminou e rode `make mock` de novo.
- **Um título não aparece em `make mock`:** ele ainda não está `ready`. Confira com `curl -s localhost:8080/catalog`.
