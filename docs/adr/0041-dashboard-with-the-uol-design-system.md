# O painel com o DS uol

O painel nasceu com um visual provisório: 16 variáveis de cor no layout, um destaque roxo, a fonte do sistema operacional e cada componente com o seu próprio estilo. Em dezembro de 2026 o visual foi discutido em protótipos, e o escolhido foi o do canvas "UltraMedia com DS uol": o sistema de design uol, com a transcrição em serifada, o marca-texto amarelo e a lista de cortes. Faltava levar isso ao painel de verdade, que tem cerca de 5.800 linhas, 19 componentes e 6 telas.

**Decisão: o painel carrega o DS uol como ele é, e as telas são refeitas em quatro passos.** Este ADR registra o primeiro, a base: todas as telas mudam de aparência de uma vez, e nenhuma muda de lugar.

**O sistema dentro do painel** (`apps/dashboard/src/lib/ds`):

- É uma cópia do sistema: `tokens.json`, `bundle.css` (os componentes, sem alteração), as fontes e a licença da Source Serif 4. É o que o README do sistema pede para uma tela de aplicativo.
- `tokens.css` é gerado de `tokens.json` por `npm run ds:tokens`. Cada token vira uma variável CSS com o mesmo nome, há um bloco por tema, os estilos de texto viram classes, e as fontes, `@font-face`.
- Um teste falha se `tokens.css` não for o que `tokens.json` gera. Assim ninguém copia um `tokens.json` novo e esquece de gerar, nem edita o CSS à mão.
- O layout carrega `tokens.css`, `bundle.css` e depois `src/app.css`, com o pouco que é só do painel: a coluna de 960 px, os títulos no tamanho de aplicativo e a altura da barra inferior.
- Para atualizar: copiar os arquivos do sistema, rodar `npm run ds:tokens` e os testes. O que faltar no sistema entra primeiro nele e volta numa cópia.

**Um vocabulário só:**

- As 16 variáveis antigas saíram, e cada uso passou para o token do sistema: `--bg` virou `--fundo`, `--muted` virou `--esmaecido`. Não há camada de apelidos.
- O destaque roxo se dividiu nos papéis do sistema. O laranja marca a aba atual, o foco, o progresso e o gráfico. O amarelo do grifo fica só no texto marcado ou encontrado e na opção escolhida. O link tem a cor de link, e o botão principal é o neutro escuro.
- Os estados (`Ready`, `Failed`, `Processing`) usam o selo do sistema, sempre com a palavra.
- Não há sombras: a profundidade vem das bordas.

**Tema:** o sistema lê o tema em `data-theme` na raiz, `claro` ou `escuro`. Um script no `app.html` segue a preferência do sistema operacional antes da primeira pintura e acompanha a troca. Uma parte da tela pode vestir o outro tema com o mesmo atributo: o texto sobre a miniatura de um vídeo em processamento fica no escuro nos dois temas.

**Moldura** (`routes/+layout.svelte`):

- No celular, a faixa da marca fica no topo, e uma barra fixa no pé da tela leva a Vídeos, Buscar, Enviar, Presets e Uso de IA. Cada item tem a largura do seu nome, porque cinco partes iguais não cabem em 320 px.
- A partir de 901 px, o topo compacto tem a marca, Vídeos, Presets, Uso de IA, a busca e **Enviar vídeo**. A busca do topo é a única: as caixas das páginas Videos e Search somem, e o campo do topo mostra o que foi buscado.
- O que gruda no pé da tela para acima da barra (`--altura-barra`). Hoje é a barra do corte por citação.

**O que ainda não mudou:** o lugar das coisas em cada tela e o tamanho dos controles.

- Os botões e cartões antigos (`.button`, `button.primary`, `button.secondary`, `button.danger`, `.card`) mantêm as medidas e vestem o visual do sistema em `app.css`. Eles saem quando a tela for refeita com as classes do sistema.
- A página de uso de IA mantém os títulos de coluna simples, porque as maiúsculas do sistema tiravam o espaço dos nomes no celular. No computador as três tabelas passaram de três colunas para duas.

**Idioma:** o painel está em inglês, e os protótipos, em português. Cada tela passa para o português quando for refeita. Neste passo só a moldura mudou, e ela leva `lang="pt-BR"`. O `<html lang>` vira `pt-BR` no último passo.

**Fontes:** UOL Text na interface, Source Serif 4 na leitura longa (licença aberta, que vai junto) e mono nos tempos. A UOL Text é de uso interno, então os três arquivos só entram com o repositório privado. Sem eles o texto cai para Arial, e o build avisa que não achou os arquivos.

**Os quatro passos:**

1. **Base** (este): o sistema, o tema e a moldura.
2. **Vídeo no celular:** abas, a transcrição em serifada com o marca-texto, a lista de cortes com a barra do corte escolhido e a gaveta de exportação.
3. **Vídeo no computador:** duas colunas e a tabela de cortes.
4. **O restante:** busca, envio, biblioteca, presets e uso de IA. Saem as classes antigas, e o `<html lang>` vira `pt-BR`.

**Corrigido no caminho:** depois de passar pela lista, o player abria sem a imagem de capa. A lista pedia a miniatura sem CORS, o navegador guardava essa resposta, e o player, que pede a mesma imagem com CORS, a recusava. Agora toda miniatura é pedida com `crossorigin="anonymous"`.

**Limites conhecidos:**

- Até o passo 4 convivem dois tamanhos de controle: os do sistema, de 44 px, na moldura, e os antigos, menores, nas telas.
- O tema segue o sistema operacional. Não há escolha no painel.
- O seletor, a caixa de marcar e o campo de arquivo são os do navegador.
