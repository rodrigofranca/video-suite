# Túnel: a API num endereço público para o Figma Make

O front feito no Figma Make roda num site HTTPS, fora do seu Mac. Para ele chamar a API que está no Docker, a porta 8080 precisa de um endereço público HTTPS: um túnel.

Um túnel só basta. A API também entrega o áudio e o vídeo, em `/files`, e o script faz o catálogo devolver os endereços dos arquivos pelo próprio túnel.

## 1. Validar a rede (antes do dia, e de novo na rede do evento)

```sh
make demo            # a API precisa estar no ar
make tunel-checar    # ou: scripts/tunel.sh checar
```

O que ele confere, e o que cada falha quer dizer:

| Passo | Se falhar |
|---|---|
| API local | Rode `make demo`. |
| Proxy da rede | Só informa. Com proxy obrigatório, o cloudflared costuma não passar, e o ngrok pode passar. |
| Inspeção de TLS | A rede troca os certificados (Zscaler, Netskope...). Os túneis verificam o certificado do servidor e podem ser recusados. |
| Cloudflare: `api.trycloudflare.com` e a porta **7844 TCP** | A rede bloqueia o Cloudflare Tunnel. A 7844 é a que mais costuma estar fechada em redes corporativas. |
| ngrok: `connect.ngrok-agent.com:443` | A rede bloqueia o ngrok. |

Instalação no Mac:

```sh
brew install cloudflared
brew install ngrok          # plano B; crie uma conta gratuita e rode: ngrok config add-authtoken <token>
```

## 2. Abrir o túnel

```sh
make tunel              # Cloudflare (recomendado: sem conta e sem tela de aviso)
make tunel COM=ngrok    # plano B
```

O script:

1. abre o túnel para `localhost:8080` (o Cloudflare com `--protocol http2`, que usa TCP e passa por mais redes);
2. recria só o contêiner da API com `PUBLIC_FILES_URL=<túnel>/files`, para o catálogo devolver os arquivos pelo túnel;
3. valida de fora: `/healthz`, o CORS para um site do Figma e um trecho de áudio do catálogo, como um navegador faria;
4. imprime o endereço para colar no Figma Make.

O endereço do Cloudflare muda a cada `make tunel`. Se ele mudar, troque no Figma Make.

Para fechar: `make tunel-parar`. A API volta a servir os arquivos em `localhost:9000`.

## 3. No Figma Make

- **Endereço da API:** o que o script imprimiu, como `https://algo.trycloudflare.com`.
- **Rotas e formatos:** em `docs/listening-api.md`.
- **Ouvinte:** cada pedido leva o cabeçalho `X-Listener` com um identificador aleatório guardado no navegador.
- **Áudio:** `audioUrl` toca direto num `<audio>`. O filme (`film.playUrl`), quando termina em `.m3u8`, precisa do hls.js no Chrome.
- **Com ngrok gratuito:** mande também o cabeçalho `ngrok-skip-browser-warning: true` nos `fetch`. O `<audio>` não manda cabeçalhos, então a tela de aviso do ngrok pode impedir o som. Se a validação do áudio falhar com o ngrok, use o Cloudflare ou o plano C.

## Se a rede corporativa bloquear os dois

- **4G do celular:** ligue o Mac no roteador do celular só para a demo. É o caminho mais rápido.
- **Plano C, sem túnel (só no Mac que roda o Docker, no Chrome):** use `http://localhost:8080` como endereço da API no Figma Make. O Chrome trata `localhost` como seguro e pede permissão para "acessar dispositivos da rede local"; aceite. Os arquivos saem de `localhost:9000`. O Safari bloqueia esse caminho.
- **Pedir liberação à TI:** `*.trycloudflare.com`, `api.trycloudflare.com` e a porta 7844 TCP de saída para `region1.v2.argotunnel.com` e `region2.v2.argotunnel.com`.

## Cuidados

- O túnel deixa a API aberta para quem tiver o endereço: o catálogo, o envio de textos e a curadoria. Não há dados pessoais, mas feche o túnel quando não estiver usando.
- O endereço gratuito do Cloudflare não tem garantia de disponibilidade. Teste no dia, antes da apresentação.
