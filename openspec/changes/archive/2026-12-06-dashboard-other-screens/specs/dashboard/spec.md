## MODIFIED Requirements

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

### Requirement: Página de presets
O painel SHALL ter a página **Presets**, no menu, com a seção **Vinhetas**, para enviar, ver e apagar vinhetas, com aviso antes do envio para arquivos que não são MP4, que passam de 100 MB ou de 30 s. Uma vinheta em uso SHALL dizer em qual preset está, com o botão de apagar desligado. A página SHALL criar (**Criar preset**), editar e apagar presets, com as escolhas de legenda e uma vinheta por formato para a abertura e o encerramento, e SHALL descrever cada preset em palavras: a legenda, a abertura, o encerramento e a marca-d'água. Apagar um preset SHALL pedir a confirmação no próprio cartão, dizendo que as vinhetas, as imagens e os arquivos já exportados ficam.

#### Scenario: Novo preset
- **WHEN** o usuário cria `My channel` com caixa rosa, abertura 16:9 e encerramento 9:16
- **THEN** a lista SHALL mostrar o preset com "Caixa na palavra, rosa · idioma do vídeo" e as duas vinhetas com o formato de cada uma

#### Scenario: Apagar um preset
- **WHEN** o usuário toca **Apagar** num preset
- **THEN** o cartão SHALL perguntar antes, e só **Apagar o preset** SHALL apagar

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

### Requirement: Cortes secos no dashboard
A gaveta de exportar SHALL ter **Cortes secos: tirar as pausas**, desligado e com o motivo quando a transcrição não tem o tempo das palavras; escolher um preset SHALL marcar ou desmarcar conforme o preset. O formulário do preset SHALL ter, no grupo **Edição**, **Cortes secos: tirar as pausas**, e a lista de presets SHALL dizer "cortes secos". Um arquivo com cortes secos SHALL mostrar a nova duração, como "27 s, cortes secos".

#### Scenario: Exportar com cortes secos
- **WHEN** o usuário marca **Cortes secos** e exporta **Original** de um corte de 30 s com 3 s de pausas
- **THEN** o arquivo SHALL mostrar "27 s, cortes secos"

## ADDED Requirements

### Requirement: Painel em português
Todas as telas do painel SHALL ser em português do Brasil, feitas das peças do DS uol, e o documento SHALL declarar `lang="pt-BR"`. Números SHALL usar a vírgula decimal e o ponto de milhar, e datas, o dia antes do mês. O que o painel diz por conta própria SHALL ser em português; as mensagens de erro da API e os registros das etapas SHALL aparecer como a API os escreve. O erro de um campo SHALL começar com ✗.

#### Scenario: Leitor de tela
- **WHEN** um leitor de tela abre qualquer página do painel
- **THEN** ele SHALL ler o texto como português do Brasil

#### Scenario: Número grande
- **WHEN** a tabela dos dias mostra 9217 tokens de entrada
- **THEN** ela SHALL escrever "9.217"
