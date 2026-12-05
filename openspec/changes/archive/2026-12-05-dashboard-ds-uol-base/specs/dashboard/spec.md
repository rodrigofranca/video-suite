## ADDED Requirements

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

## MODIFIED Requirements

### Requirement: Uso de IA no dashboard
Os detalhes do vídeo SHALL mostrar **AI usage**: tokens, custo e a divisão por ação, ou "None yet". A página **AI usage**, **Uso de IA** no menu, SHALL ter os períodos Today, 7, 30 e 90 dias e All time; os totais de custo, tokens de entrada, tokens de saída e chamadas, com aviso quando há chamadas sem preço ou lidas dos logs; um gráfico de tokens por dia, com os valores de cada dia ao passar o mouse ou focar a barra, e a mesma série como tabela; e tabelas por ação, modelo e vídeo, com link para o vídeo.

#### Scenario: Passar o mouse num dia
- **WHEN** o usuário passa o mouse na barra de um dia
- **THEN** o painel SHALL mostrar os tokens de entrada e de saída, as chamadas e o custo daquele dia

### Requirement: Busca no dashboard
No celular, a barra inferior SHALL ter **Buscar**, e a página **Videos** SHALL ter uma caixa "Search what was said…". Em tela larga, o topo SHALL ter o campo "Buscar o que foi dito nos vídeos", que SHALL mostrar a busca feita enquanto a página de busca está aberta, e as caixas das páginas SHALL sumir. A página de busca SHALL mostrar dicas antes da primeira busca. Os resultados SHALL ter, por vídeo, a miniatura, o nome, a data, o idioma e os momentos com o tempo e as palavras marcadas, e quantos momentos a mais o vídeo tem. Sem resultado, SHALL dizer em quantos vídeos com transcrição procurou. **More videos** SHALL trazer a página seguinte.

#### Scenario: Nada encontrado
- **WHEN** a busca não acha nada em 32 vídeos com transcrição
- **THEN** o painel SHALL dizer "Nothing found for “…” in 32 videos with a transcript."

#### Scenario: Buscar pelo topo
- **WHEN** em tela larga o usuário digita uma palavra no campo do topo e envia
- **THEN** a página de busca SHALL abrir com os resultados, e o campo SHALL manter a palavra
