# A página do vídeo em tela larga

O segundo passo do visual novo (docs/adr/0042) fez a página do vídeo para o celular e deixou a tela larga com a mesma estrutura, numa coluna de 960 px: sobrava tela dos dois lados, e ler a transcrição escondia os cortes. O protótipo de computador mostra outra coisa: o vídeo com os cortes embaixo, numa tabela, e a transcrição ao lado. Este é o terceiro dos quatro passos.

**Decisão: a partir de 1200 px a página do vídeo tem duas colunas que cabem na tela, e os cortes são uma tabela.**

**As duas colunas:**

- À esquerda ficam o título, o vídeo e, embaixo dele, as abas **Cortes · N** e **Detalhes**. À direita, as abas **Transcrição** e **Resumo**. Assim dá para ler e cortar ao mesmo tempo, que é o trabalho de quem faz um corte por citação.
- A coluna do texto tem entre 400 e 560 px (38% da página), a medida em que a serifada se lê bem. O resto é do vídeo.
- A página vai até 1440 px, e o conteúdo do topo acompanha (`--largura-app`, em `app.css`).
- Abaixo de 1200 px continua a coluna única, com as quatro abas. A tabela precisa de uns 670 px, e um tablet deitado (1024 px) não tem isso ao lado da transcrição.

**Continua cabendo na tela.** No protótipo a página rola inteira. No painel cada coluna cabe na tela e rola por dentro, como no celular, por dois motivos:

- Num notebook, com uns 650 px de altura, a tabela começaria abaixo da dobra.
- Escolher um corte leva o vídeo ao começo dele. Com a página rolada até a tabela, o vídeo não estaria à vista.

O vídeo tem no máximo 38% da altura da tela, ou 30% em telas baixas. Com menos de 640 px de altura útil a página rola, como qualquer outra.

**Duas escolhas de aba:**

- Cada coluna guarda a sua escolha. A página abre com Cortes e Transcrição, ou com Detalhes no lugar dos Cortes enquanto não há transcrição.
- As quatro vistas são as mesmas do celular e não são montadas de novo quando a largura muda: as duas colunas são invólucros que, na coluna única, não contam no layout (`display: contents`). Girar um tablet não perde o corte escolhido nem a citação marcada.
- Na coluna única vale a última aba escolhida, de qualquer coluna.
- Criar um corte de uma citação mostra os Cortes na coluna do vídeo, e a transcrição continua onde estava.

**A tabela de cortes:**

- É a Tabela de escolher do DS uol (`table.escolher`), que já existia: os mesmos dois grupos da lista, com as colunas Corte, Início, Duração, Nota e Estado.
- O cabeçalho fica parado enquanto as linhas rolam.
- Clicar em qualquer ponto da linha escolhe o corte. Pelo teclado, o título da linha é um botão.
- Cada linha oferece o próximo passo, num botão discreto: **Exportar**, **Exportar de novo**, **Baixar** ou "Baixar · N". Enquanto o corte é exportado, a linha só mostra o estado. A regra está em `rowAction` (`clips.ts`), com teste.
- A barra do corte escolhido continua no pé, agora numa linha só. Ver o corte e Editar não cabem em cada linha, e a ação principal da tela continua sendo uma só.

**O que não veio do protótipo:**

- O botão "Sugerir de novo com IA" em cima da tabela. Sugerir de novo troca cortes, pede confirmação, e já está na etapa Sugestão de cortes, em Detalhes.
- Os "Detalhes técnicos" como uma linha que se abre embaixo da tabela. Viraram a aba Detalhes, que já existia.

**Corrigido no caminho:** em tela larga o topo tinha 1,6 px a mais do que a altura com que as páginas contam (`--altura-topo`), por causa da altura de linha dos links. Uma página que cabe na tela rolava 2 px.

**Limites conhecidos:**

- Quando o quadro é mais largo do que o vídeo na altura permitida, o vídeo fica com faixas pretas dos lados.
- Em 1200 px os títulos longos quebram em duas linhas na tabela.
- Conferido no Chromium, de 1200 a 1920 px. Não foi conferido no Safari nem num tablet de verdade.
