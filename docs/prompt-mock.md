# Prompt para o OpenCode: gerar o mock do Figma Make

Gera a pasta `mock/` (JSON com o tempo de cada palavra, MP3 e capas) para o front do Figma Make, sem API nem túnel no dia. Detalhes em [mock-figma-make.md](mock-figma-make.md).

Antes: Docker Desktop aberto, `git pull` feito, OpenCode aberto na pasta do repositório (`opencode`). Nenhuma chave é necessária.

---

```text
Gere o mock do Figma Make seguindo o AGENTS.md e o docs/mock-figma-make.md. Responda em português e confira cada passo antes de seguir.

Títulos do mock: dom-casmurro, memorias-postumas-de-bras-cubas, o-cortico, quincas-borba, a-igreja-do-diabo.

1. Confira a máquina como está no AGENTS.md (Docker, portas, espaço, memória do Docker Desktop). Se faltar algo, me diga e espere.
2. Prepare o .env: crie a partir do .env.example se não existir e garanta TTS_PROVIDER=edge. Nunca mostre, copie ou comite o .env.
3. Rode make demo e confira curl -s localhost:8080/healthz.
4. Narre só os títulos do mock:
   make obras OBRAS=dom-casmurro,memorias-postumas-de-bras-cubas,o-cortico,quincas-borba,a-igreja-do-diabo
   Anote o id que ele imprime para cada título. Se um título já estiver no catálogo, ele não é enviado de novo: pegue o id em curl -s localhost:8080/catalog.
5. Acompanhe com make jobs ID=<id> a cada minuto, até TODAS as etapas de cada título terminarem, inclusive "Transcrição": ela dá o tempo de cada palavra. Os resumos levam uns 3 a 5 minutos cada. Se uma etapa falhar, me mostre o erro; se for a Narração com "edge could not speak", siga a seção "If Narração fails" do AGENTS.md.
6. Gere o mock:
   make mock TITULOS=dom-casmurro,memorias-postumas-de-bras-cubas,o-cortico,quincas-borba,a-igreja-do-diabo
7. Valide cada título exportado, sem alterar os arquivos:
   - mock/titulos/<slug>.json tem sentences com words, e o número de palavras é maior que zero;
   - o fim da última frase fica a menos de 5 segundos de durationSeconds;
   - o MP3 existe e tem a mesma duração (no Mac: afinfo mock/audios/<slug>.mp3);
   - a capa está em mock/capas/<slug>.svg.
   Se os tempos parecerem estimados (palavras com durações todas proporcionais ao tamanho), a transcrição ainda não tinha terminado: volte ao passo 5 e rode o passo 6 de novo.
8. Me entregue uma tabela por título: duração, frases, palavras, tamanho do MP3 e se passou na validação. Diga o tamanho total de mock/ e me lembre que o texto para colar no Figma Make está na seção 3 do docs/mock-figma-make.md.

Cuidados:
- Não comite mock/audios (está no .gitignore).
- Pergunte antes de apagar dados (docker compose down -v), de instalar programas ou de mexer em arquivos fora do repositório.
```

---

Para incluir mais títulos, acrescente os nomes nos passos 4 e 6. Os nomes são os dos arquivos em `docs/exemplos/obras`, sem o `.txt`. Títulos longos, como `o-alienista`, saem cortados em 15 minutos; para mudar, use `MAX=` no `make mock`.
