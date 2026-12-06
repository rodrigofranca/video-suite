# As outras telas em português

Depois da página do vídeo (docs/adr/0042 e 0043), as outras telas ainda eram as de antes do visual novo: em inglês, com os botões e os cartões antigos, vestindo o DS uol só pelas cores. Quem saía da página do vídeo trocava de língua e de jeito. Este é o quarto e último passo do visual novo (docs/adr/0041).

**Decisão: a lista de vídeos, o envio, a busca, os presets com a biblioteca e o uso de IA passam a ser feitos das peças do DS uol, em português, e o que era só das telas antigas sai.**

**A lista de vídeos:**

- É a Lista do DS uol dentro de uma caixa: o quadro do vídeo ao lado (96 px, 128 px a partir de 640 px), o nome e uma linha com o dia, a duração e a resolução.
- A linha só diz o estado enquanto o vídeo não está pronto, com símbolo e palavra ("→ Processando", "✗ Falhou"). Pronto é o normal, e repetir "Pronto" em todas as linhas escondia as que pedem atenção.
- A duração saiu de cima da miniatura e foi para a linha de detalhes: sobre o vídeo não vai texto solto.
- No celular a caixa de busca continua no alto da lista. Em tela larga ela some, porque a busca está no topo.

**O envio:**

- Um cartão com o campo **Arquivo**, a barra de progresso com a frase ("Enviando… 42%", depois "Salvando…") e um botão principal, **Enviar vídeo →**.
- O arquivo errado (que não é `.mp4`, ou passa de 2 GB) é recusado no campo, antes do envio, com ✗ e o motivo.

**A busca:**

- Um cartão por vídeo: o quadro, o nome e uma linha com o dia, o idioma e "N momentos"; embaixo, os momentos nas Falas do DS, em serifada, com o tempo e as palavras achadas no grifo. Cada momento abre o vídeo naquele ponto.
- "Mais N momentos neste vídeo" quando o vídeo tem mais do que os três mostrados, e **Mostrar mais vídeos** para a página seguinte.
- Antes da primeira busca, as dicas de como escrever: "aspas", -palavra e **or**. O `or` continua em inglês porque é o que a busca entende (docs/adr/0038).

**Os presets e a biblioteca:**

- Cada preset é um cartão com o nome, **Editar**, **Apagar** e o que ele faz, em palavras: "Caixa na palavra, rosa · idioma do vídeo · cortes secos", "Badge, em cima à esquerda, 20%, opacidade de 100%".
- **Criar preset** é o único botão principal da página. O formulário abre na própria página, em cima da lista, com os grupos Legenda, Edição, Abertura, Encerramento e Marca-d'água. Ele é longo demais para uma gaveta, que no DS serve para decidir uma coisa.
- Apagar um preset usa o botão de perigo e pede a confirmação no próprio cartão, dizendo o que fica: as vinhetas, as imagens e os arquivos já exportados.
- **Vinhetas** e **Marcas-d'água** são a mesma peça (`Library.svelte`): um cartão para enviar, com o nome e o arquivo, e um cartão por arquivo. O que está em uso diz em qual preset e fica com o **Apagar** desligado.

**O uso de IA:**

- Os períodos são uma Escolha (Hoje, 7 dias, 30 dias, 90 dias, Tudo), os totais são os Indicadores, e o que falta no custo é um Aviso.
- O gráfico de tokens por dia continua, com os valores de um dia ao passar o mouse ou focar a barra, e a mesma série em **Ver como tabela**.
- As tabelas Por ação, Por modelo e Por vídeo rolam dentro de si. Num celular estreito (até 480 px) a coluna Chamadas some, para o nome caber: o número continua nos totais e na tabela dos dias.
- O custo de um grupo se escreve do mesmo jeito na tabela e no gráfico: "—" quando nenhuma chamada tem preço, e "+" depois do valor quando alguma não tem (`formatCost`, com teste).

**O que saiu:**

- As classes antigas de `app.css` (`.button`, `button.primary`, `.card`, `.muted`, `.error`) e o `StatusBadge`.
- As versões em inglês dos nomes (`captionStyleLabelEn`, `languageNameEn` e as outras). Os nomes, os números e as datas têm uma forma só, em `format.ts`.
- `lang="pt-BR"` em cada tela: agora está no `<html>`, uma vez.

**O que entrou no DS uol**, e voltou como cópia (docs/adr/0041):

- **Progresso** (`div.progresso`): a barra do envio. A das etapas do vídeo passou a ser a mesma.
- **Campo de arquivo:** o `input type="file"` do navegador dentro de `label.campo`, com o botão dele como um chip.
- **Escolha com cinco opções**, quando cada nome é uma palavra ou um número. A regra era de duas a quatro.

**Limites conhecidos:**

- As mensagens de erro que vêm da API, e os registros das etapas, continuam em inglês. O painel só traduz o que é dele: "Não consegui falar com a API em …".
- O botão do campo de arquivo ("Choose File") e o texto de "nenhum arquivo" são do navegador, na língua dele.
- Apagar uma vinheta ou uma imagem que não está em uso não pede confirmação, como antes.
- Num celular de 320 px os nomes de arquivo quebram no meio na tabela Por vídeo.
- A UOL Text continua de fora enquanto o repositório é público (docs/adr/0041).
- Conferido no Chromium, em 320, 390 e 1440 px, nos dois temas. Não foi conferido no Safari nem num celular de verdade.
