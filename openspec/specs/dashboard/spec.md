# dashboard Specification

## Purpose
Define o dashboard web (SvelteKit) onde o usuário envia vídeos, acompanha os jobs e assiste ao resultado em HLS.

## Requirements

### Requirement: Lista de vídeos
A rota `/assets`, **Vídeos** no menu, SHALL listar os assets, o mais novo primeiro, cada um com o quadro do vídeo ao lado, o nome e uma linha com o dia, a duração e a resolução, e SHALL atualizar a cada 3 segundos. Uma linha SHALL dizer o estado, com símbolo e palavra, só enquanto o vídeo não está pronto. A raiz `/` SHALL redirecionar para `/assets`.

#### Scenario: Nenhum vídeo
- **WHEN** não há assets
- **THEN** a página SHALL dizer "Nenhum vídeo ainda." e oferecer **Enviar vídeo →**

#### Scenario: API fora do ar
- **WHEN** a API não responde
- **THEN** a página SHALL dizer que não conseguiu falar com a API e em qual endereço

#### Scenario: Vídeo processado
- **WHEN** um asset está pronto, com miniatura e metadados
- **THEN** a linha SHALL mostrar a miniatura e, por exemplo, "10 nov · 40 s · 1920×1080", sem o estado

#### Scenario: Vídeo com falha
- **WHEN** um asset está `failed`
- **THEN** a linha SHALL dizer "✗ Falhou"

### Requirement: Upload com progresso
A rota `/upload`, **Enviar vídeo**, SHALL aceitar um arquivo `.mp4` de até 2 GB, mostrar o progresso do envio numa barra com a porcentagem em palavras ("Enviando… 42%", depois "Salvando…") e abrir a página do vídeo ao terminar. Um arquivo que não é `.mp4` ou passa de 2 GB SHALL ser recusado no campo, antes do envio. Erros da API SHALL aparecer na tela.

#### Scenario: Arquivo recusado
- **WHEN** a API recusa o arquivo
- **THEN** a mensagem de erro da API SHALL aparecer no campo do arquivo, depois de ✗

#### Scenario: Arquivo que não é MP4
- **WHEN** o usuário escolhe `notas.txt`
- **THEN** o campo SHALL dizer "✗ Só arquivos .mp4 são aceitos." e o botão **Enviar vídeo →** SHALL ficar desligado

### Requirement: Página do vídeo
A rota `/assets/{id}` SHALL mostrar o estado do vídeo e, na vista **Detalhes**, as etapas com o estado em palavras e a duração (ou a porcentagem, enquanto rodam), os registros de cada etapa ao tocar nela, os metadados técnicos e os detalhes do arquivo. Enquanto o asset não estiver `ready` ou `failed`, a página SHALL atualizar a cada 3 segundos.

#### Scenario: Vídeo em processamento
- **WHEN** o asset está `processing`
- **THEN** o quadro do vídeo SHALL mostrar que o vídeo está sendo processado

#### Scenario: Vídeo com falha
- **WHEN** o asset está `failed`
- **THEN** o quadro do vídeo SHALL dizer "✗ Este vídeo não pôde ser processado." com o erro da codificação

#### Scenario: Conversão em andamento
- **WHEN** a codificação está `running` com progresso
- **THEN** o quadro do vídeo SHALL mostrar a miniatura com `Codificando o vídeo… N%` e a etapa SHALL ter uma barra de progresso

#### Scenario: Metadados
- **WHEN** os metadados foram extraídos
- **THEN** **Sobre o arquivo** SHALL mostrar duração, resolução, codecs, quadros por segundo e taxa de bits, com um link para o JSON completo do ffprobe

### Requirement: Player HLS
Quando o asset estiver `ready`, a página SHALL reproduzir a playlist com `hls.js`, ou com o HLS nativo do navegador quando Media Source Extensions não existirem.

#### Scenario: Reprodução
- **WHEN** o usuário abre um vídeo `ready` e aperta play
- **THEN** o vídeo SHALL tocar a partir da playlist pública

### Requirement: Rodar um job de novo pelo dashboard
A vista **Detalhes** SHALL listar as etapas numa linha do tempo e oferecer **Rodar de novo** na tentativa mais recente de cada etapa `done` ou `failed` que a API marca com `canRerun`, visível direto quando a etapa falhou e ao abrir a etapa nos demais casos. O botão SHALL ficar oculto enquanto alguma etapa do asset estiver pendente ou rodando. Quando houver mais de uma tentativa de um tipo, cada uma SHALL mostrar seu número, com as antigas esmaecidas. Os nomes das etapas SHALL vir do `label` da API, e o estado SHALL ter símbolo e palavra ("✓ Concluída", "✗ Falhou", "→ Rodando", "○ Na fila").

#### Scenario: Refazer a miniatura
- **WHEN** o usuário abre a etapa **Miniatura** e toca **Rodar de novo**
- **THEN** uma nova linha `tentativa 2` SHALL aparecer e a página SHALL acompanhar a etapa até ela terminar

#### Scenario: Tradução
- **WHEN** o usuário abre uma etapa de tradução terminada
- **THEN** **Rodar de novo** SHALL não aparecer

### Requirement: Transcrição e legendas no dashboard
A página do vídeo SHALL carregar as legendas do asset no player e mostrar, na vista **Transcrição**, as falas com o tempo, na fonte de leitura. Tocar numa fala SHALL levar o player àquele ponto, e a fala em reprodução SHALL ficar destacada. O idioma, o modelo e o número de falas SHALL estar em **Detalhes**. Enquanto a transcrição roda, a vista SHALL mostrar o progresso; se o vídeo não tem áudio ou a transcrição falhou, SHALL dizer isso.

#### Scenario: Toque numa fala
- **WHEN** o usuário toca na fala que começa em 0:07
- **THEN** o player SHALL ir para cerca de 7 segundos e a fala SHALL ficar destacada

#### Scenario: Legendas no player
- **WHEN** o vídeo tem legendas em inglês
- **THEN** o player SHALL ter uma faixa de legendas `inglês` carregada do storage

### Requirement: Resumo, tags e capítulos no dashboard
A vista **Resumo** SHALL mostrar o resumo, na fonte de leitura, os assuntos, os capítulos com o tempo e o modelo que os escreveu. Tocar num capítulo SHALL levar o player ao início dele, e o capítulo em reprodução SHALL ficar destacado. Enquanto a análise roda, a vista SHALL dizer que o resumo está sendo escrito; se a análise falhou ou o vídeo não tem fala, SHALL dizer isso.

#### Scenario: Toque num capítulo
- **WHEN** o usuário toca no capítulo que começa em 0:49
- **THEN** o player SHALL ir para cerca de 49 segundos e esse capítulo SHALL ficar destacado

#### Scenario: Análise com falha
- **WHEN** a etapa de resumo falhou
- **THEN** a vista SHALL dizer que o resumo não pôde ser escrito e oferecer **Ver em Detalhes**, onde a etapa tem **Rodar de novo**

### Requirement: Cortes no dashboard
A vista **Cortes** SHALL listar os cortes em dois grupos: **Suas citações**, na ordem do vídeo, e **Sugestões da IA**, da maior nota para a menor. Cada linha SHALL ter o título, o intervalo, a duração, a nota (nas sugestões) e o estado das exportações em símbolo e palavra ("✓ pronto", "exportando… 40%", "! exportar de novo", "✗ falhou"). Tocar numa linha SHALL escolher o corte: o player SHALL mostrar o começo dele, sem tocar, e uma barra no pé da lista SHALL mostrar o título, o intervalo e o estado, com o botão de ver, que toca só o intervalo, **Editar** e a ação principal. Enquanto a sugestão roda, falhou ou não achou cortes, o grupo das sugestões SHALL dizer isso.

#### Scenario: Ver um corte
- **WHEN** o usuário escolhe um corte que começa em 1:08 e toca o botão de ver
- **THEN** o player SHALL tocar a partir de 1:08 e pausar no fim do corte

#### Scenario: Ordem das sugestões
- **WHEN** há sugestões com notas 6, 8 e 7
- **THEN** a lista SHALL mostrá-las na ordem 8, 7, 6

### Requirement: Exportar cortes pelo dashboard
A ação principal da barra do corte escolhido SHALL ser **Exportar →** enquanto o corte não tem arquivo, e SHALL abrir a gaveta **Exportar corte**, com o **Formato** (**Original**, **9:16**, **9:16 rosto**, **9:16 fundo**; **9:16 rosto** de início) e o botão "Exportar {formato} →". As escolhas da gaveta SHALL valer para todos os cortes da página. Ao exportar, a gaveta SHALL fechar e a barra SHALL mostrar "Exportando… N%"; ao terminar, **Baixar** SHALL ser a ação principal, e a gaveta SHALL listar em **Arquivos** cada formato exportado, com o tamanho, o que o arquivo tem, **Ver**, que mostra o vídeo ali, e **Baixar**. Com mais de um arquivo, a barra SHALL dizer "Baixar · N" e abrir a gaveta. Exportar SHALL ficar desligado, com o motivo, enquanto alguma etapa do vídeo estiver pendente ou rodando, e as exportações SHALL não aparecer na lista de etapas.

#### Scenario: Exportar em 9:16 com fundo desfocado
- **WHEN** o usuário escolhe **9:16 fundo** e toca "Exportar 9:16 fundo →"
- **THEN** a barra SHALL mostrar o progresso e, ao terminar, "✓ 9:16 fundo pronto" e **Baixar**

#### Scenario: A gaveta fecha
- **WHEN** a gaveta está aberta e o usuário aperta Esc, toca no véu ou no botão de fechar
- **THEN** a gaveta SHALL fechar e o foco SHALL voltar ao botão que a abriu

### Requirement: Escolha das legendas no dashboard
A gaveta de exportar SHALL ter **Legenda**, ligada de início quando a transcrição permite, com o estilo no rótulo ("Legenda: palavra destacada"). **Mais opções de legenda** SHALL mostrar o **Estilo**: **Palavra destacada** (padrão, quando a transcrição tem palavras), **Caixa na palavra**, **Karaokê**, **Uma palavra por vez** e **Linhas** (quando o vídeo tem legendas). Os estilos de palavras SHALL ficar desativados sem palavras na transcrição; nesse caso, se o vídeo tem legendas, a vista **Cortes** SHALL dizer uma vez que basta rodar a transcrição de novo. Desligar e religar a legenda SHALL manter o estilo escolhido.

#### Scenario: Vídeo transcrito antes das palavras
- **WHEN** o usuário abre um vídeo transcrito sem palavras e roda **Transcrição** de novo
- **THEN** antes os estilos de palavras SHALL estar desativados, com o aviso, e depois **Palavra destacada** SHALL ser a escolha padrão, sem o aviso

#### Scenario: Exportar em karaokê
- **WHEN** o usuário escolhe **Karaokê** e exporta **9:16 fundo**
- **THEN** o arquivo SHALL mostrar o estilo **Karaokê**

### Requirement: Rosto no dashboard
Com **9:16 rosto** escolhido, a gaveta SHALL dizer em quanto do corte há rosto (`Rosto em 85% do corte`), que segue quem fala (`Segue quem fala · 2 pessoas`), ou que sai centralizado porque os rostos não foram procurados ou são poucos. Um arquivo que saiu centralizado SHALL mostrar `centralizado`. A página SHALL buscar os cortes de novo quando o rastreio termina.

#### Scenario: Rastreio terminado
- **WHEN** o job `track-faces` termina com rosto em 100% do primeiro corte
- **THEN** a gaveta desse corte SHALL mostrar `Rosto em 100% do corte` em **9:16 rosto**, sem recarregar a página

#### Scenario: Duas pessoas
- **WHEN** o primeiro corte segue quem fala, com duas pessoas
- **THEN** **9:16 rosto** SHALL mostrar `Segue quem fala · 2 pessoas`

### Requirement: Editar um corte pelo dashboard
A barra do corte escolhido SHALL ter **Editar**, que abre a gaveta **Editar corte** com o título e o início e o fim com décimos de segundo, cada um com **Frase anterior** e **Próxima frase** (começos de fala para o início, finais para o fim), **−1 s** e **+1 s**. **Ouvir** SHALL tocar o rascunho; **Salvar** SHALL ficar desativado enquanto o rascunho quebra uma regra, com o motivo, nada mudou ou uma etapa do vídeo roda, e SHALL fechar a gaveta ao salvar.

#### Scenario: Pular para as frases
- **WHEN** o usuário abre o editor de um corte de 0:00 a 0:25, toca **Próxima frase** no início, **Frase anterior** no fim e salva
- **THEN** o corte SHALL mostrar o novo intervalo e "editado" na linha, e uma nova exportação SHALL ter a duração do novo intervalo

### Requirement: Depois de editar no dashboard
Enquanto o novo rastreio roda, **9:16 rosto** SHALL mostrar `Procurando rostos…`. Um corte cujos arquivos foram todos feitos antes da edição SHALL mostrar "! exportar de novo" na linha e "! feito antes da edição" na barra, com **Exportar de novo** como ação principal, e cada arquivo antigo SHALL dizer "! Feito antes da edição: exporte de novo."

#### Scenario: Exportação antiga
- **WHEN** o corte tinha uma exportação em **9:16 rosto** e o início muda
- **THEN** a linha SHALL mostrar "! exportar de novo" até o corte ser exportado de novo

### Requirement: Aparência das legendas no dashboard
Em **Mais opções de legenda**, a gaveta SHALL mostrar **Posição** (**Embaixo**, **No meio**, **Em cima**), as cores só para os estilos com destaque, já na cor do estilo e com o nome da cor escolhida, e **Tudo em maiúsculas**, marcado de início só em **Uma palavra por vez**. A exportação SHALL usar essas escolhas, e o arquivo pronto SHALL resumir o que difere do padrão, como `Caixa na palavra, em cima, verde, maiúsculas`.

#### Scenario: Verde em cima
- **WHEN** o usuário escolhe **Em cima**, a cor verde e exporta em **9:16**
- **THEN** o arquivo SHALL mostrar `em cima` e `verde` no resumo e o vídeo SHALL ter a legenda verde em cima

### Requirement: Confirmação ao sugerir de novo
Quando o vídeo tem cortes, **Rodar de novo** na etapa **Sugestão de cortes** SHALL primeiro mostrar na própria etapa o que vai mudar, quantos cortes serão trocados e quantos criados ou editados ficam, com **Rodar de novo mesmo assim** e **Cancelar**. As outras etapas SHALL rodar de novo sem confirmação.

#### Scenario: Um corte editado entre três
- **WHEN** o vídeo tem três cortes, um deles editado, e o usuário toca **Rodar de novo** em **Sugestão de cortes**
- **THEN** a etapa SHALL mostrar `Isso troca os outros 2 cortes por sugestões novas. O corte que você criou ou editou fica.` e só rodar depois de **Rodar de novo mesmo assim**

### Requirement: Apagar pelo dashboard
A vista **Detalhes** SHALL ter, no fim, **Apagar vídeo**, e a gaveta **Editar corte** SHALL ter, no fim, **Apagar corte**, os dois com o botão de perigo. Os dois SHALL pedir confirmação no próprio lugar, dizendo o que será apagado e que não dá para desfazer, e SHALL ficar desativados enquanto alguma etapa do vídeo roda. Depois de apagar o vídeo, o painel SHALL voltar para a lista; depois de apagar o corte, a gaveta SHALL fechar e a barra do corte SHALL sumir.

#### Scenario: Apagar o vídeo
- **WHEN** o usuário toca **Apagar vídeo** e confirma com **Apagar o vídeo**
- **THEN** o painel SHALL mostrar a lista de vídeos, sem esse vídeo

### Requirement: Qualidade do vídeo no dashboard
Com mais de uma qualidade no stream e `hls.js`, a vista **Detalhes** SHALL mostrar **Qualidade do vídeo**, com **Automática** (e a qualidade em uso) e cada qualidade, da melhor para a pior; escolher uma SHALL fixá-la, e **Automática** SHALL voltar à escolha pela conexão. **Sobre o arquivo** SHALL listar as qualidades.

#### Scenario: Fixar 360p
- **WHEN** o usuário escolhe **360p** num vídeo 1080p
- **THEN** o vídeo SHALL passar a tocar com 360 de altura

### Requirement: Idioma das legendas no dashboard
**Mais opções de legenda** SHALL ter **Idioma**, com o idioma da transcrição ("o do vídeo") e os outros de `CaptionLanguages`. Num idioma ainda sem tradução, o painel SHALL avisar que a primeira exportação traduz a transcrição com o modelo. O arquivo pronto SHALL dizer o idioma da legenda traduzida, e o player SHALL oferecer a legenda traduzida como "(traduzida)", depois da original.

#### Scenario: Corte em espanhol
- **WHEN** o usuário escolhe **Espanhol** e exporta **9:16** num vídeo em inglês
- **THEN** o arquivo SHALL dizer "espanhol" e o player SHALL ter "espanhol (traduzida)"

### Requirement: Tradução em andamento no dashboard
Enquanto a tradução de uma exportação roda, o arquivo, na gaveta, SHALL mostrar "traduzindo para …". A lista de etapas SHALL mostrar a tradução como "Tradução · idioma", sem o botão de rodar de novo.

#### Scenario: Esperando a tradução
- **WHEN** a exportação em espanhol está pendente e a tradução roda
- **THEN** o arquivo SHALL mostrar "traduzindo para espanhol…"

### Requirement: Página de presets
O painel SHALL ter a página **Presets**, no menu, com a seção **Vinhetas**, para enviar, ver e apagar vinhetas, com aviso antes do envio para arquivos que não são MP4, que passam de 100 MB ou de 30 s. Uma vinheta em uso SHALL dizer em qual preset está, com o botão de apagar desligado. A página SHALL criar (**Criar preset**), editar e apagar presets, com as escolhas de legenda e uma vinheta por formato para a abertura e o encerramento, e SHALL descrever cada preset em palavras: a legenda, a abertura, o encerramento e a marca-d'água. Apagar um preset SHALL pedir a confirmação no próprio cartão, dizendo que as vinhetas, as imagens e os arquivos já exportados ficam.

#### Scenario: Novo preset
- **WHEN** o usuário cria `My channel` com caixa rosa, abertura 16:9 e encerramento 9:16
- **THEN** a lista SHALL mostrar o preset com "Caixa na palavra, rosa · idioma do vídeo" e as duas vinhetas com o formato de cada uma

#### Scenario: Apagar um preset
- **WHEN** o usuário toca **Apagar** num preset
- **THEN** o cartão SHALL perguntar antes, e só **Apagar o preset** SHALL apagar

### Requirement: Preset nos cortes
Com presets, a gaveta de exportar SHALL ter o seletor **Preset**. Escolher um SHALL preencher as opções da legenda e os cortes secos, que ainda podem ser mudados, e dizer o que entra com ele ("Com ele: a abertura “Logo” e a marca-d'água “Selo”."). A exportação SHALL enviar o preset, e o arquivo pronto SHALL mostrar o preset e se tem abertura, encerramento e marca-d'água.

#### Scenario: Exportar com preset
- **WHEN** o usuário escolhe `My channel` e exporta **9:16**
- **THEN** o arquivo SHALL mostrar "My channel (abertura + encerramento)"

### Requirement: Marca d'água no dashboard
A página **Presets** SHALL ter a seção **Marcas-d'água**, para enviar e apagar imagens, com miniatura e tamanho, e o formulário do preset SHALL ter o grupo **Marca-d'água**: imagem, canto, tamanho e opacidade, com uma prévia num quadro 16:9 e num 9:16. A lista de presets SHALL dizer a imagem, o canto, o tamanho e a opacidade, como "Badge, embaixo à esquerda, 15%, opacidade de 80%". Com um preset de marca-d'água, a gaveta de exportar SHALL dizer qual imagem entra, e o arquivo pronto SHALL mostrar que tem marca-d'água.

#### Scenario: Prévia
- **WHEN** o usuário escolhe uma imagem, o canto de baixo à esquerda e 25%
- **THEN** a prévia SHALL mostrar a imagem nesse canto nos dois quadros

### Requirement: Uso de IA no dashboard
**Sobre o arquivo**, na vista **Detalhes** do vídeo, SHALL mostrar **Uso de IA**: tokens, custo e a divisão por ação, ou "Nenhum ainda". A página **Uso de IA**, no menu, SHALL ter os períodos Hoje, 7 dias, 30 dias, 90 dias e Tudo; os totais de custo, tokens de entrada, tokens de saída e chamadas, com aviso quando há chamadas sem preço ou lidas dos registros; um gráfico de tokens por dia, com os valores de cada dia ao passar o mouse ou focar a barra, e a mesma série em **Ver como tabela**; e as tabelas **Por ação**, **Por modelo** e **Por vídeo**, com link para o vídeo. O custo de um grupo SHALL ser "—" quando nenhuma chamada dele tem preço, e SHALL levar "+" quando alguma não tem. Até 480 px de largura, essas três tabelas SHALL esconder a coluna Chamadas.

#### Scenario: Passar o mouse num dia
- **WHEN** o usuário passa o mouse na barra de um dia
- **THEN** o painel SHALL mostrar os tokens de entrada e de saída, as chamadas e o custo daquele dia

#### Scenario: Período sem chamadas
- **WHEN** o usuário escolhe **Hoje** e não houve chamadas hoje
- **THEN** a página SHALL dizer "Nenhuma chamada ao modelo de linguagem neste período."

### Requirement: Busca no dashboard
No celular, a barra inferior SHALL ter **Buscar**, e as páginas **Vídeos** e **Buscar** SHALL ter uma caixa para buscar o que foi dito. Em tela larga, o topo SHALL ter o campo "Buscar o que foi dito nos vídeos", que SHALL mostrar a busca feita enquanto a página de busca está aberta, e as caixas das páginas SHALL sumir. A página de busca SHALL mostrar dicas antes da primeira busca. Os resultados SHALL ter, por vídeo, um cartão com a miniatura, o nome, o dia, o idioma e quantos momentos casam; os momentos, cada um com o tempo e as palavras achadas marcadas; e "Mais N momentos neste vídeo." quando há mais do que os mostrados. Sem resultado, SHALL dizer em quantos vídeos com transcrição procurou. **Mostrar mais vídeos** SHALL trazer a página seguinte.

#### Scenario: Nada encontrado
- **WHEN** a busca não acha nada em 32 vídeos com transcrição
- **THEN** o painel SHALL dizer "Nada encontrado para … em 32 vídeos com transcrição.", com o que foi buscado

#### Scenario: Buscar pelo topo
- **WHEN** em tela larga o usuário digita uma palavra no campo do topo e envia
- **THEN** a página de busca SHALL abrir com os resultados, e o campo SHALL manter a palavra

### Requirement: Cortes sem sugestão
A lista de cortes SHALL carregar quando a transcrição termina, mesmo que a sugestão de cortes tenha falhado, e as mensagens de falha e de "nenhuma sugestão" SHALL lembrar que dá para criar um corte de uma citação, na Transcrição.

#### Scenario: Sugestão falhou
- **WHEN** a sugestão falha e o usuário cria um corte de citação
- **THEN** a vista **Cortes** SHALL mostrar o corte em **Suas citações**

### Requirement: Cortes secos no dashboard
A gaveta de exportar SHALL ter **Cortes secos: tirar as pausas**, desligado e com o motivo quando a transcrição não tem o tempo das palavras; escolher um preset SHALL marcar ou desmarcar conforme o preset. O formulário do preset SHALL ter, no grupo **Edição**, **Cortes secos: tirar as pausas**, e a lista de presets SHALL dizer "cortes secos". Um arquivo com cortes secos SHALL mostrar a nova duração, como "27 s, cortes secos".

#### Scenario: Exportar com cortes secos
- **WHEN** o usuário marca **Cortes secos** e exporta **Original** de um corte de 30 s com 3 s de pausas
- **THEN** o arquivo SHALL mostrar "27 s, cortes secos"

### Requirement: Moldura do painel
Todas as telas SHALL ter a faixa da marca no topo, com **UltraMedia** levando à lista de vídeos. No celular, uma barra fixa no pé da tela SHALL levar a **Vídeos**, **Buscar**, **Enviar**, **Presets** e **Uso de IA**, com o lugar atual marcado, e o que gruda no pé da tela SHALL ficar acima dela. A partir de 901 px de largura, a barra SHALL sumir, e o topo SHALL ter **Vídeos**, **Presets**, **Uso de IA**, a busca e **Enviar vídeo**.

#### Scenario: Celular estreito
- **WHEN** a tela tem 320 px de largura
- **THEN** os cinco lugares da barra SHALL caber numa linha, sem cortar nenhum nome

#### Scenario: Tela larga
- **WHEN** a tela tem 901 px de largura
- **THEN** o topo SHALL mostrar os lugares, a busca e **Enviar vídeo** numa linha só

### Requirement: Tema claro e escuro
O painel SHALL usar as cores, as fontes e os componentes do DS uol, e SHALL seguir o tema do sistema operacional, claro ou escuro, desde a primeira pintura e quando ele muda. O texto sobre a miniatura de um vídeo em processamento ou com falha SHALL ser legível nos dois temas.

#### Scenario: Sistema no escuro
- **WHEN** o sistema operacional está no tema escuro
- **THEN** todas as telas SHALL abrir no tema escuro

### Requirement: Página do vídeo em vistas
A página do vídeo SHALL estar em português e SHALL caber na tela: ocupa a altura entre o topo e a barra inferior, com o vídeo parado no alto e, abaixo dele, as abas **Transcrição**, **Cortes** (com a contagem, "Cortes · 5"), **Resumo** e **Detalhes**. Só a vista escolhida SHALL aparecer, rolando por dentro, e cada vista SHALL manter a posição em que foi deixada. Sem escolha, a página SHALL abrir na **Transcrição**, ou em **Detalhes** enquanto não há transcrição. As setas do teclado SHALL trocar de aba. No celular, o topo SHALL mostrar a seta de voltar, o nome do arquivo e uma linha com o estado (enquanto não está pronto), o dia, a duração e o idioma; em tela larga, a página SHALL mostrar o próprio título, com o selo do estado. Uma vista cuja etapa falhou SHALL dizer isso e levar a **Detalhes**.

#### Scenario: Trocar de vista e voltar
- **WHEN** o usuário rola a transcrição, abre **Cortes** e volta para **Transcrição**
- **THEN** a transcrição SHALL estar onde ele a deixou

#### Scenario: Vídeo sem transcrição
- **WHEN** o usuário abre um vídeo em processamento
- **THEN** a página SHALL abrir em **Detalhes**, com as etapas

#### Scenario: Celular de 320 px
- **WHEN** a tela tem 320 px de largura
- **THEN** as quatro abas SHALL caber numa linha e a página SHALL não rolar para o lado

### Requirement: Página do vídeo em duas colunas
A partir de 1200 px de largura, a página do vídeo SHALL ter duas colunas que cabem na tela: à esquerda, o título, o vídeo e, embaixo dele, as abas **Cortes** e **Detalhes**; à direita, as abas **Transcrição** e **Resumo**. Cada coluna SHALL guardar a sua escolha, e a página SHALL abrir com **Cortes** e **Transcrição**, ou com **Detalhes** no lugar de **Cortes** enquanto não há transcrição. A página SHALL ir até 1440 px de largura, com o conteúdo do topo alinhado a ela. Abaixo de 1200 px a página SHALL ter uma coluna só, com as quatro abas, na última vista escolhida. Mudar a largura da janela SHALL manter o corte escolhido.

#### Scenario: Ler e cortar ao mesmo tempo
- **WHEN** em 1440 px, com **Detalhes** aberto, o usuário marca uma citação na transcrição e toca **Criar corte →**
- **THEN** a coluna do vídeo SHALL mostrar **Cortes**, com o corte novo escolhido, e a transcrição SHALL continuar à vista

#### Scenario: Janela estreitada
- **WHEN** o usuário escolhe um corte em 1440 px e estreita a janela para 1000 px
- **THEN** a página SHALL ter uma coluna e quatro abas, e o mesmo corte SHALL estar escolhido na lista

### Requirement: Tabela de cortes
Com duas colunas, os cortes SHALL aparecer numa tabela, com os mesmos dois grupos da lista e as colunas Corte, Início, Duração, Nota e Estado; o cabeçalho SHALL ficar à vista enquanto as linhas rolam. Clicar numa linha, ou acionar pelo teclado o título dela, SHALL escolher o corte. Cada linha SHALL oferecer o próximo passo: **Exportar**, que abre a gaveta de exportar com aquele corte; **Exportar de novo**, quando os arquivos são de antes da edição; **Baixar**, quando há um arquivo; "Baixar · N", que abre a gaveta, quando há mais de um; e nada enquanto o corte é exportado. A barra do corte escolhido SHALL ficar no pé da tabela, numa linha só.

#### Scenario: Exportar pela linha
- **WHEN** o usuário toca **Exportar** na linha de um corte sem arquivos e exporta **Original**
- **THEN** a linha SHALL mostrar "exportando…" e, ao terminar, "✓ pronto" e **Baixar**

#### Scenario: Escolher pelo teclado
- **WHEN** o foco está no título de uma linha e o usuário aperta Enter
- **THEN** essa linha SHALL ficar marcada e a barra do pé SHALL mostrar esse corte

### Requirement: Painel em português
Todas as telas do painel SHALL ser em português do Brasil, feitas das peças do DS uol, e o documento SHALL declarar `lang="pt-BR"`. Números SHALL usar a vírgula decimal e o ponto de milhar, e datas, o dia antes do mês. O que o painel diz por conta própria SHALL ser em português; as mensagens de erro da API e os registros das etapas SHALL aparecer como a API os escreve. O erro de um campo SHALL começar com ✗.

#### Scenario: Leitor de tela
- **WHEN** um leitor de tela abre qualquer página do painel
- **THEN** ele SHALL ler o texto como português do Brasil

#### Scenario: Número grande
- **WHEN** a tabela dos dias mostra 9217 tokens de entrada
- **THEN** ela SHALL escrever "9.217"
