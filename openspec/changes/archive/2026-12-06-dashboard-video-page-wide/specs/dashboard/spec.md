## ADDED Requirements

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
