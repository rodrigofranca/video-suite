.PHONY: help up down demo demo-api demo-logs sample sample-speech llm-check text url vozes obras mock tunel tunel-checar tunel-parar jobs migrate migrate-down dev-api dev-worker dev-ai-worker dev-dashboard dev-listener build test test-go test-ai test-dashboard test-listener env-check

# Load local settings (copy .env.example to .env first).
-include .env
export

GO_PACKAGES := ./apps/api/... ./apps/worker/... ./packages/job-contracts/... ./packages/media-core/...
MIGRATIONS  := apps/api/migrations
# Runs the golang-migrate CLI without installing it globally.
MIGRATE     := go run -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@v4.19.1

help: ## Show available targets
	@grep -hE '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}'

up: ## Start infrastructure (postgres, redis, storage, LiteLLM gateway) and create the bucket
	docker compose up -d --wait postgres redis storage litellm
	docker compose run --rm storage-init

down: ## Stop and remove all containers, including the demo stack (data volumes are kept)
	docker compose --profile app down

demo: ## Build and start everything in Docker; open http://localhost:5173 (dashboard) and :5174 (listening app)
	docker compose --profile app up -d --build --wait
	@echo "UltraMedia is running: dashboard http://localhost:5173, listening app http://localhost:5174, API http://localhost:8080"

demo-api: ## Start only the REST API and the media worker, without the AI stack (AI_ENABLED=false); docs/subir-api.md
	AI_ENABLED=false docker compose up -d --build --wait postgres redis storage storage-init migrate api worker
	@echo "APIs running: API http://localhost:8080 (add 'dashboard listener' to the command to serve the fronts)"

demo-logs: ## Follow the API and worker logs of the demo stack
	docker compose --profile app logs -f api worker ai-worker litellm

sample: ## Create samples/sample.mp4 (30 s, 720p, with sound) with the worker image's FFmpeg
	@mkdir -p samples
	docker compose --profile app build worker
	docker run --rm --user "$$(id -u):$$(id -g)" -v "$(CURDIR)/samples:/out" --entrypoint ffmpeg \
		ultramedia/worker:dev -hide_banner -loglevel error -y \
		-f lavfi -i "testsrc2=duration=30:size=1280x720:rate=30" \
		-f lavfi -i "sine=frequency=440:duration=30" \
		-c:v libx264 -preset veryfast -c:a aac -shortest /out/sample.mp4
	@echo "Created samples/sample.mp4"

sample-speech: ## Create samples/speech.mp4 with spoken English, to try transcription (local FFmpeg with flite)
	@mkdir -p samples
	@ffmpeg -hide_banner -filters 2>/dev/null | grep -q " flite " || \
		(echo "Your FFmpeg has no flite filter (Ubuntu and Debian builds do). Use any MP4 with speech instead." && exit 1)
	ffmpeg -hide_banner -loglevel error -y \
		-f lavfi -i "testsrc2=duration=30:size=1280x720:rate=30" \
		-f lavfi -i "flite=voice=slt:text='Welcome to the ultra media platform. This video was uploaded, encoded and transcribed automatically. The transcript and the subtitles were created by an A I worker running Whisper on this machine.'" \
		-c:v libx264 -preset veryfast -c:a aac -ar 44100 -shortest samples/speech.mp4
	@echo "Created samples/speech.mp4"

llm-check: ## Ask the language model one short question through the gateway (checks OPENCODE_API_KEY)
	@curl -sS --max-time 60 http://localhost:4000/v1/chat/completions \
		-H "Authorization: Bearer $${LITELLM_MASTER_KEY:-sk-ultramedia-dev}" -H "Content-Type: application/json" \
		-d '{"model": "ultramedia-text", "max_tokens": 20, "messages": [{"role": "user", "content": "Reply with: OK"}]}' \
		| python3 -c 'import json, sys; d = json.load(sys.stdin); print(d["choices"][0]["message"]["content"] if "choices" in d else d)'

text: ## Narrate a text file: make text FILE=livro.txt TITLE="O alienista" [AUTHOR=... MODE=full MINUTES=12 VOZ=masculina SERVICO=elevenlabs]
	@test -n "$(FILE)" -a -n "$(TITLE)" || (echo 'Usage: make text FILE=livro.txt TITLE="O alienista" [AUTHOR=... CATEGORY=... MODE=summary|full MINUTES=12 VOZ=feminina|masculina SERVICO=edge|google|azure|elevenlabs|gemini|openai]' && exit 1)
	@python3 scripts/send_text.py "$(FILE)" --title "$(TITLE)" --author "$(AUTHOR)" --category "$(CATEGORY)" \
		--mode "$(or $(MODE),summary)" --minutes "$(or $(MINUTES),0)" --gender "$(VOZ)" --provider "$(SERVICO)"

url: ## Narrate a UOL article from its address: make url URL=https://... [MODE=full MINUTES=2 VOZ=masculina SERVICO=elevenlabs]
	@test -n "$(URL)" || (echo 'Usage: make url URL=https://noticias.uol.com.br/... [MODE=summary|full MINUTES=2 VOZ=feminina|masculina SERVICO=...]' && exit 1)
	@python3 scripts/send_text.py --url "$(URL)" --mode "$(or $(MODE),summary)" --minutes "$(or $(MINUTES),0)" \
		--gender "$(VOZ)" --provider "$(SERVICO)"

vozes: ## Hear every configured voice service side by side: make vozes [SERVICOS=edge,elevenlabs VOZES=female,male TEXTO="..."]
	@mkdir -p vozes
	docker compose --profile app run --rm --no-deps --entrypoint python -v "$(CURDIR)/vozes:/out" ai-worker \
		-m ultramedia_ai.voices --out /out $(if $(SERVICOS),--providers "$(SERVICOS)",) \
		$(if $(VOZES),--genders "$(VOZES)",) $(if $(TEXTO),--text "$(TEXTO)",)
	@echo "Abra vozes/index.html no navegador para ouvir lado a lado."

obras: ## Load the demo's works and their curation: make obras [QUAIS=integra|resumos|extras] [OBRAS=dom-casmurro,o-cortico] [FILME=<video asset id>]
	@python3 scripts/obras/carregar.py $(if $(QUAIS),--$(QUAIS),) $(if $(OBRAS),--obras $(OBRAS),) $(if $(FILME),--filme $(FILME),)

mock: ## Static files for a front-end prototype without the API (Figma Make, say) (JSON, MP3, covers) in mock/: make mock [TITULOS=dom-casmurro,o-cortico] [MAX=15]
	@python3 scripts/mock/exportar.py $(if $(TITULOS),--titulos $(TITULOS),) $(if $(MAX),--max-minutos $(MAX),)

tunel: ## Public HTTPS address of the local API, for a front hosted elsewhere: make tunel [COM=ngrok] (docs/tunel.md)
	@scripts/tunel.sh iniciar $(or $(COM),cloudflared)

tunel-checar: ## Can this network open a tunnel? (docs/tunel.md)
	@scripts/tunel.sh checar

tunel-parar: ## Close the tunnel; files go back to localhost:9000
	@scripts/tunel.sh parar

jobs: ## Show an asset's steps and where they are: make jobs ID=<asset id>
	@test -n "$(ID)" || (echo 'Usage: make jobs ID=<asset id>' && exit 1)
	@curl -sS --max-time 10 http://localhost:8080/assets/$(ID) | python3 -c 'import json, sys; a = json.load(sys.stdin); print(a.get("error") or "%s (%s): %s" % (a["filename"], a.get("kind", "video"), a["status"])); [print("  %-8s %s%s" % (j["status"], j["label"], " - " + j["error"] if j.get("error") else "")) for j in a.get("jobs", [])]; l = a.get("listen"); print("  listen: " + l["url"]) if l else None'

migrate: env-check ## Apply all pending database migrations
	@$(MIGRATE) -path $(MIGRATIONS) -database "$(DATABASE_URL)" up

migrate-down: env-check ## Revert all database migrations
	@$(MIGRATE) -path $(MIGRATIONS) -database "$(DATABASE_URL)" down -all

dev-api: env-check ## Start API development server on port 8080
	@go run ./apps/api/cmd/api

dev-worker: env-check ## Start worker development process
	@go run ./apps/worker/cmd/worker

dev-ai-worker: env-check ## Start the AI worker (Python, needs uv); downloads the Whisper model on first run
	@cd apps/ai-worker && uv run python -m ultramedia_ai

dev-dashboard: ## Start SvelteKit dashboard dev server on port 5173
	@cd apps/dashboard && (test -d node_modules || npm install) && npm run dev

dev-listener: ## Start the listening app's dev server on port 5174
	@cd apps/listener && (test -d node_modules || npm install) && npm run dev

build: ## Build all Go modules
	go build $(GO_PACKAGES)

test: test-go test-ai test-dashboard test-listener ## Run all tests (Go, Python, the dashboard and the listening app)

test-go: ## Run Go vet and tests
	go vet $(GO_PACKAGES)
	go test $(GO_PACKAGES)

test-ai: ## Run the AI worker tests (Python, needs uv; transcription tests download the tiny model)
	cd apps/ai-worker && uv run pytest -q

test-dashboard: ## Run the dashboard's type check and unit tests (needs npm ci in apps/dashboard)
	cd apps/dashboard && npm run check && npm test

test-listener: ## Run the listening app's type check and unit tests (needs npm ci in apps/listener)
	cd apps/listener && npm run check && npm test

env-check:
	@test -n "$(DATABASE_URL)" || (echo "DATABASE_URL is not set. Run: cp .env.example .env" && exit 1)
