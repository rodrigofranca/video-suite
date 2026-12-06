## MODIFIED Requirements

### Requirement: Escolher a citação no painel
A transcrição SHALL ter, no pé, **Marcar citação**: o primeiro toque marca a primeira palavra, o segundo a última, em qualquer ordem, e um terceiro recomeça; as palavras marcadas SHALL levar o grifo. Sem tempo de palavra, SHALL marcar falas inteiras. O intervalo SHALL ir do começo da primeira palavra ao fim da última, com até 0,15 s antes e 0,25 s depois, sem alcançar a palavra vizinha. Uma barra no pé SHALL dizer o que tocar e, com a citação marcada, mostrar o intervalo e a duração, com o botão de parar, **Ouvir** e **Criar corte →**; **Criar corte →** SHALL ficar desligado com menos de 3 s, mais de 3 minutos ou enquanto uma etapa do vídeo roda. O título SHALL ser a citação, e SHALL poder ser mudado depois, em **Editar**. O corte criado SHALL aparecer em **Suas citações**, na vista **Cortes**, que SHALL abrir com ele escolhido.

#### Scenario: Uma palavra só
- **WHEN** o usuário marca duas palavras curtas seguidas
- **THEN** a barra SHALL dizer "Um corte dura pelo menos 3 s: marque mais palavras." e **Criar corte →** SHALL ficar desligado

#### Scenario: Corte criado
- **WHEN** o usuário marca uma frase de 7 s e toca **Criar corte →**
- **THEN** a vista **Cortes** SHALL abrir, com o corte novo escolhido e a barra dele no pé

### Requirement: Achar na transcrição
A transcrição SHALL ter o campo **Achar na transcrição**, que acha o texto sem ligar para acentos nem maiúsculas, grifa onde ele está, mostra "n de N" (ou "Nada encontrado") e, com mais de um achado, pula entre eles com os botões **Anterior** e **Próximo** ou com Enter.

#### Scenario: Sem acento
- **WHEN** o usuário procura `tributaria`
- **THEN** "Tributária" SHALL aparecer marcada
