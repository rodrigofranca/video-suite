#!/usr/bin/env bash
# Exposes the API (port 8080) on a public HTTPS address, for a front made in
# Figma Make (or anywhere else). The audio and video go through the same
# address, at /files, so one tunnel is enough. See docs/tunel.md.
#
#   scripts/tunel.sh checar               # can this network open a tunnel?
#   scripts/tunel.sh iniciar [cloudflared|ngrok]
#   scripts/tunel.sh parar
#
# Works with the bash of macOS (3.2) and Linux.

set -u
cd "$(dirname "$0")/.."
DIR=.tunel
mkdir -p "$DIR"
API=http://localhost:8080

ok()   { printf '  \033[32mok\033[0m   %s\n' "$*"; }
bad()  { printf '  \033[31mfalha\033[0m %s\n' "$*"; }
info() { printf '  ...  %s\n' "$*"; }

tcp() { # host port: can we open a TCP connection?
  if command -v nc >/dev/null 2>&1; then nc -z -w 6 "$1" "$2" >/dev/null 2>&1; else
    (exec 3<>"/dev/tcp/$1/$2") >/dev/null 2>&1; fi
}

issuer() { # who signed the certificate this network shows for a host
  curl -sv --max-time 10 -o /dev/null "https://$1" 2>&1 | sed -n 's/^.*issuer: //p' | head -1
}

checar() {
  echo "1. A API local"
  if curl -fsS --max-time 5 "$API/healthz" >/dev/null 2>&1; then ok "API respondendo em $API"; else bad "a API não responde em $API: rode make demo antes"; fi

  echo "2. Proxy da rede"
  local p="${HTTPS_PROXY:-${https_proxy:-}}"
  [ -n "$p" ] && info "variável HTTPS_PROXY definida: $p"
  if command -v scutil >/dev/null 2>&1; then
    scutil --proxy | grep -Eq 'HTTPSEnable : 1|ProxyAutoConfigEnable : 1' && info "o macOS usa proxy (HTTPS ou PAC): veja scutil --proxy" || ok "o macOS não usa proxy"
  fi

  echo "3. Inspeção de TLS (proxies como Zscaler e Netskope trocam os certificados)"
  local who; who=$(issuer api.trycloudflare.com)
  case "$who" in
    "") bad "não deu para abrir https://api.trycloudflare.com" ;;
    *Google*|*Let*Encrypt*|*DigiCert*|*Cloudflare*|*Sectigo*|*GlobalSign*|*Amazon*) ok "certificado público ($who)" ;;
    *) bad "certificado de $who: a rede inspeciona TLS, e o túnel pode ser recusado" ;;
  esac

  echo "4. Cloudflare Tunnel (recomendado: sem conta, sem tela de aviso)"
  if curl -sS --max-time 10 -o /dev/null https://api.trycloudflare.com 2>/dev/null; then ok "api.trycloudflare.com (cria o endereço)"; else bad "api.trycloudflare.com bloqueado"; fi
  if tcp region1.v2.argotunnel.com 7844; then ok "porta 7844 TCP aberta (o túnel usa --protocol http2)"; else bad "porta 7844 TCP fechada: o cloudflared não conecta nesta rede"; fi
  command -v cloudflared >/dev/null 2>&1 && ok "cloudflared instalado" || info "instale: brew install cloudflared"

  echo "5. ngrok (plano B: precisa de conta gratuita)"
  if tcp connect.ngrok-agent.com 443; then ok "connect.ngrok-agent.com:443"; else bad "connect.ngrok-agent.com:443 bloqueado"; fi
  command -v ngrok >/dev/null 2>&1 && ok "ngrok instalado" || info "instale: brew install ngrok, e ngrok config add-authtoken <token>"

  echo
  echo "Se os passos 4 e 5 falharem: use o 4G do celular (roteador) só para o túnel, ou o plano C de docs/tunel.md."
}

wait_url() { # how to find the URL, in up to 40 s
  local i=0 url=""
  while [ $i -lt 40 ]; do
    url=$($1)
    [ -n "$url" ] && { echo "$url"; return 0; }
    sleep 1; i=$((i + 1))
  done
  return 1
}
cf_url() { grep -Eo 'https://[a-z0-9-]+\.trycloudflare\.com' "$DIR/cloudflared.log" | head -1; }
ng_url() { curl -s --max-time 2 http://127.0.0.1:4040/api/tunnels 2>/dev/null | grep -Eo '"public_url":"https://[^"]+' | head -1 | cut -d'"' -f4; }

iniciar() {
  local tool="${1:-cloudflared}" url
  curl -fsS --max-time 5 "$API/healthz" >/dev/null || { echo "A API não responde em $API: rode make demo antes."; exit 1; }
  parar quiet
  case "$tool" in
    cloudflared)
      command -v cloudflared >/dev/null || { echo "Instale: brew install cloudflared"; exit 1; }
      nohup cloudflared tunnel --no-autoupdate --protocol http2 --url "$API" >"$DIR/cloudflared.log" 2>&1 &
      echo $! >"$DIR/pid"
      url=$(wait_url cf_url) || { echo "O túnel não abriu. Fim do log:"; tail -20 "$DIR/cloudflared.log"; exit 1; } ;;
    ngrok)
      command -v ngrok >/dev/null || { echo "Instale: brew install ngrok"; exit 1; }
      nohup ngrok http 8080 --log stdout >"$DIR/ngrok.log" 2>&1 &
      echo $! >"$DIR/pid"
      url=$(wait_url ng_url) || { echo "O túnel não abriu. Fim do log:"; tail -20 "$DIR/ngrok.log"; exit 1; } ;;
    *) echo "Use cloudflared ou ngrok."; exit 1 ;;
  esac
  echo "$url" >"$DIR/url"
  echo "Túnel: $url"
  echo "Recriando a API para os arquivos saírem por $url/files..."
  PUBLIC_FILES_URL="$url/files" docker compose --profile app up -d --no-deps api >/dev/null 2>&1
  local i=0; until curl -fsS --max-time 5 "$API/healthz" >/dev/null 2>&1 || [ $i -ge 30 ]; do sleep 1; i=$((i + 1)); done
  validar "$url"
}

validar() { # url: the checks a browser would make
  local url="$1" audio ct
  echo "Validando de fora (pode levar alguns segundos para o endereço propagar)..."
  sleep 3
  if curl -fsS --max-time 20 "$url/healthz" >/dev/null; then ok "$url/healthz"; else bad "$url/healthz não respondeu"; return; fi
  curl -s --max-time 20 -X OPTIONS -H "Origin: https://exemplo.figma.site" -H "Access-Control-Request-Method: GET" \
    -H "Access-Control-Request-Headers: x-listener" -D - -o /dev/null "$url/home" | grep -qi '^access-control-allow-origin' \
    && ok "CORS aceita um site do Figma" || bad "CORS não respondeu ao pré-voo"
  audio=$(curl -s --max-time 20 "$url/catalog" | grep -Eo '"audioUrl":"[^"]+' | head -1 | cut -d'"' -f4)
  if [ -z "$audio" ]; then info "o catálogo está vazio: rode make obras para ter o que tocar"; else
    ct=$(curl -s --max-time 20 -o /dev/null -w '%{http_code} %{content_type}' -H 'Range: bytes=0-1023' \
      -A 'Mozilla/5.0 (Macintosh) AppleWebKit/605.1.15 Safari/605.1.15' "$audio")
    case "$ct" in
      206*audio*|200*audio*) ok "áudio pelo túnel: $audio" ;;
      *) bad "o áudio voltou '$ct' em $audio (com ngrok gratuito, a tela de aviso pode estar no caminho)" ;;
    esac
  fi
  echo
  echo "Endereço da API para o Figma Make: $url"
  echo "Cada pedido leva o cabeçalho X-Listener; veja docs/listening-api.md."
  echo "O túnel fica aberto até: scripts/tunel.sh parar (ou make tunel-parar)."
}

parar() {
  if [ -f "$DIR/pid" ]; then kill "$(cat "$DIR/pid")" 2>/dev/null; rm -f "$DIR/pid"; fi
  if [ -f "$DIR/url" ]; then
    rm -f "$DIR/url"
    docker compose --profile app up -d --no-deps api >/dev/null 2>&1  # back to localhost:9000
    [ "${1:-}" = quiet ] || echo "Túnel fechado; a API voltou a servir os arquivos em localhost:9000."
  fi
}

case "${1:-}" in
  checar) checar ;;
  iniciar) iniciar "${2:-cloudflared}" ;;
  parar) parar ;;
  *) sed -n '2,9p' "$0" | sed 's/^# \{0,1\}//'; exit 1 ;;
esac
