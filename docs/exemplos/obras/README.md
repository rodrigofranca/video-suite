# Obras em domínio público para a demo

Dezoito obras do século XIX e do começo do XX, brasileiras e portuguesas, todas em domínio público no Brasil (os autores morreram há mais de 70 anos), tiradas do [Projeto Gutenberg](https://www.gutenberg.org). O endereço de cada uma está em `catalogo.json`, no campo `source`.

| Arquivo | Obra | Autor | Modo |
|---|---|---|---|
| `dom-casmurro.txt` | Dom Casmurro (1899) | Machado de Assis | resumo de 12 minutos |
| `memorias-postumas-de-bras-cubas.txt` | Memórias Póstumas de Brás Cubas (1881) | Machado de Assis | resumo |
| `o-cortico.txt` | O Cortiço (1890) | Aluísio Azevedo | resumo |
| `triste-fim-de-policarpo-quaresma.txt` | Triste Fim de Policarpo Quaresma (1915) | Lima Barreto | resumo |
| `iracema.txt` | Iracema (1865) | José de Alencar | resumo |
| `o-alienista.txt` | O Alienista (1882) | Machado de Assis | na íntegra |
| `a-igreja-do-diabo.txt` | A Igreja do Diabo (1884) | Machado de Assis | na íntegra |
| `teoria-do-medalhao.txt` | Teoria do Medalhão (1882) | Machado de Assis | na íntegra |
| `o-espelho.txt` | O Espelho (1882) | Machado de Assis | na íntegra |
| `quincas-borba.txt` | Quincas Borba (1891) | Machado de Assis | resumo |
| `o-guarani.txt` | O Guarani (1857) | José de Alencar | resumo |
| `inocencia.txt` | Inocência (1872) | Visconde de Taunay | resumo |
| `a-escrava-isaura.txt` | A Escrava Isaura (1875) | Bernardo Guimarães | resumo |
| `o-primo-basilio.txt` | O Primo Basílio (1878) | Eça de Queirós | resumo |
| `o-crime-do-padre-amaro.txt` | O Crime do Padre Amaro (1875) | Eça de Queirós | resumo |
| `pai-contra-mae.txt` | Pai contra Mãe (1906) | Machado de Assis | na íntegra |
| `noite-de-almirante.txt` | Noite de Almirante (1884) | Machado de Assis | na íntegra |
| `a-serenissima-republica.txt` | A Sereníssima República (1882) | Machado de Assis | na íntegra |

Para mandar todas para o app: `make obras` (veja `docs/teste-local.md`, seção 5b).

## Resumos prontos

Os onze resumos estão em `resumos/`, já escritos e revisados (`scripts/obras/resumir.py`, com os mesmos prompts do worker). O `make obras` manda cada um para ser lido como está, no formato microbook: a demo não precisa de modelo de linguagem nem da `OPENCODE_API_KEY`. Para o modelo escrever na hora, como antes: `python3 scripts/obras/carregar.py --ao-vivo`.

Os nomes ficaram na grafia de hoje (Peri, Ceci, Cirino, Sofia, Luísa). Os fatos centrais de cada livro foram conferidos, mas vale ouvir antes do pitch.

## Como foram preparadas

`scripts/obras/preparar.py` baixa cada obra e:

- tira o cabeçalho e a licença do Gutenberg, as folhas de rosto, o índice, as notas e as biografias;
- junta as linhas quebradas em parágrafos e tira as marcas de itálico e de nota;
- marca os capítulos como títulos (`## Do título`, sem o número, que o narrador já diz: "Capítulo 1."), que o Roteiro lê como capítulos.

**Ortografia.** As edições do Gutenberg têm a grafia da época ("elle", "theatro", "tres"). Nos quatro contos lidos na íntegra, o modelo de linguagem passou o texto para a ortografia de hoje, trecho a trecho, sem trocar palavras. Um trecho que voltou com outro número de parágrafos ou de palavras foi pedido de novo. Os romances ficaram com a grafia original, porque deles só sai um resumo, e o modelo já escreve o resumo em português de hoje.

A atualização pode ter deixado escapar alguma troca: revise antes de usar fora da demo.

Para preparar de novo, ou para acrescentar uma obra à lista `WORKS` do script:

```sh
python3 scripts/obras/preparar.py                 # usa o gateway (LLM_BASE_URL, LLM_API_KEY, LLM_MODEL)
python3 scripts/obras/preparar.py o-espelho       # só uma
python3 scripts/obras/preparar.py --sem-modernizar
```
