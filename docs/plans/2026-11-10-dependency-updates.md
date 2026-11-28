# Plano de atualização de dependências — 10/11/2026

> **Status: phases 1–3 are published in PRs #1, #2 and #3; phase 4 is in progress.** User approved the Go phase in one go, with review before phase 5. All seven final phase-3 review perspectives passed. Accepted compatibility decisions and verification limits are recorded in the execution status. Commits/PRs exclude documentation; this plan and README edits remain local. No merges, payments, deployments, global installations or out-of-scope work are authorized. See `docs/plans/2026-11-10-dependency-updates-status.md`.

## 1. Objetivo, arquitetura e limites

Atualizar as dependências dos **sete projetos abaixo**, seus runtimes, locks, testes, imagens e instruções de desenvolvimento. Preservar endpoints, preços, payloads, processamento de imagens, comportamento x402 v2, redes, autenticação, SDKs oficiais e frameworks atuais. Não adicionar funcionalidades.

Arquitetura existente: Hono em Node/Bun, Gin em Go, FastAPI em Python e Actix em Rust. O 007 é um cliente CLI com SDK x402, não um servidor. Há adaptadores standalone, Docker e Cloudflare onde já implementados. Não criar monorepo de pacotes, não trocar frameworks nem unificar as aplicações.

**Exclusão expressa solicitada pelo usuário: `skale-hackaton/**` está totalmente fora do escopo.** Não ler código para implementar migrações desse diretório, não atualizar, testar, instalar, formatar, regenerar locks ou executar automação nele. Resultados antigos de auditoria desse diretório não fundamentam este plano. Não alterar instruções do hackathon em documentação global.

### Diretórios de trabalho

Todos os comandos usam Bash. `R` significa exclusivamente `/home/fabricio/kobaru/api-paywall-cookbook`. As tarefas declaram diretório relativo a `R`; executar nesse diretório, não na raiz por conveniência.

| ID | Diretório exato relativo a `R` | Manifesto / lock | Testes existentes |
|---|---|---|---|
| D | `examples/nodejs/deep-thought-api` | `package.json`, `package-lock.json` | `test/app.test.ts` |
| E | `examples/nodejs/extract-wisdom-api` | `package.json`, `package-lock.json` | Não há suíte Vitest; `tools/test_prompt_builder.ts` é script de diagnóstico |
| B | `examples/bun/socratic-mentor-api` | `package.json`, `bun.lock`; `package-lock.json` obsoleto | `test/{ai,app,history,ledger,pricing,state}.test.ts` |
| G | `examples/go/vulcan-logic-api` | `go.mod`, `go.sum` | `src/app_test.go` |
| P | `examples/python/photo-restoration-api` | `pyproject.toml`, `requirements.txt`; sem lock | `tests/unit/`, `tests/integration/test_api.py`, `tests/conftest.py` |
| O | `examples/rust/oracle-of-babel` | `Cargo.toml`, `Cargo.lock` | Testes inline em `src/api/`, `src/babel/`, `src/x402/` |
| T | `tools/007-test-agent` | `package.json`, `package-lock.json` | `test/cli.test.ts`, `vitest.config.ts` |

São **quatro** projetos JS/TS incluídos após a exclusão, não seis. `helpers/`, `examples/no-code/` e outros diretórios não recebem varreduras ou alterações mecânicas. Arquivos novos de apoio ficam em `scripts/dependencies/` e documentação em `docs/plans/`, conforme este plano.

### Regras de execução

- Usar SDK oficial x402 em TS, Go e Python. Rust conserva a implementação v2 atual; não adicionar SDK terceiro.
- Não executar `npm audit fix --force`, atualizadores globais, `go get -u ./...`, `cargo update` indiscriminado, codemods sem revisão ou substituições recursivas na raiz.
- Não apagar locks para resolver conflitos, exceto **somente** o `package-lock.json` obsoleto de B após o gate 3.1.
- Não usar chaves reais, `.env` real, gateway Kobaru/staging, RPCs, Gemini ou YouTube nos testes. Nenhum pagamento, incluindo testnet. Downloads de registries durante a futura instalação são distintos de tráfego de aplicação e devem ocorrer antes dos testes isolados.
- Não executar `npm start` do 007 contra exemplos ou URLs públicas: o comando cria pagamentos. Testar o cliente com transporte local/mocks, sem fundos.
- Não fazer deploy Cloudflare; usar apenas build, dry-run e ambiente local. Não executar comandos dos READMEs que publicam imagens ou configuram secrets.
- Comandos deste documento são **para a execução futura**, não foram executados durante o planejamento.

## 2. Evidências reutilizadas e interpretação

Fontes locais, coletadas anteriormente; **não repetir as auditorias de baseline**:

```text
/tmp/opencode/paywall-dependency-audit/registry-metadata.json
/tmp/opencode/paywall-dependency-audit/npm-summary.json
/tmp/opencode/paywall-dependency-audit/osv-results.json
/tmp/opencode/paywall-dependency-audit/osv-details.json
/tmp/opencode/paywall-dependency-audit/target-osv-check.json
```

Os arquivos individuais `*.npm-prod-audit.json` do mesmo diretório complementam a separação dev/prod. Copiar apenas resultados incluídos, nunca os relatórios do hackathon. A consulta OSV de um pacote-alvo sem resultados **não comprova** que a futura árvore completa estará limpa.

| Projeto | Ocorrências na árvore npm antiga, total | Críticas | Produção (`--omit=dev`) |
|---|---:|---:|---|
| D | 24 | 1 | 12; zero críticas |
| E | 20 | 2 | 10; zero críticas |
| T | 19 | 3 | 7; zero críticas |
| B | **Não usar a contagem npm como medida do `bun.lock`** | — | O relatório npm corresponde ao lock obsoleto; usar resultados OSV do lock Bun |

Esses números contam **pacotes/ocorrências por árvore, não CVEs distintas**; aliases GHSA/CVE/RUSTSEC/GO também não devem ser somados como vulnerabilidades diferentes. Críticos npm observados estão no ferramental dev; isso não dispensa corrigir runtime. Vitest UI e servidores dev não podem ser expostos.

O advisory `GHSA-qr2g-p6q7-w82m` diz respeito ao papel de facilitador SVM. Os exemplos usam um gateway externo, não operam um facilitador. Atualizar o SDK, mas **não afirmar exploração ou exposição direta confirmada** nestas aplicações. Em Go e Rust, presença no lock não comprova alcance de uma função vulnerável. Em Python, os `>=` auditados são **mínimos declarados**, não evidência de versões instaladas.

### Achados de código que condicionam os gates

- D: `deploy/docker/Dockerfile` começa com `WORKDIR` sem `FROM ... AS builder`. O runner é Node 20; Node 20 encerrou suporte em 30/04/2026. `test/app.test.ts` substitui o resource server x402, portanto não prova integração com a biblioteca nova.
- E: Docker Node 20 copia `node_modules` com dev para produção. `src/presentation/http/app.ts` importa `@x402/extensions/bazaar` sem dependência direta declarada; preservar Bazaar e declarar o pacote. Configuração é lida no import e pode chamar `process.exit(1)`. Não há `/health`: **preservar o 404 atual**, usando `GET /` como smoke gratuito. Não adicionar `/health` neste trabalho.
- B: `bun.lock` é válido e acompanha o manifesto; `package-lock.json` é antigo (better-sqlite3/Vitest, ausentes uuid/tipos Bun). Persistência real usa `bun:sqlite`, não better-sqlite3. Testes fazem muitos mocks dos SDKs e têm risco de contaminação entre módulos/processos. Preservar mini-ledger, saldo, idempotência, histórico, preço dinâmico e uso de helpers oficiais.
- G: `go.mod` exige 1.25.5 e Docker usa Go 1.23; download automático de toolchain pode ocultar divergência. Novo módulo oficial é `github.com/x402-foundation/x402/go/v2`, não o caminho antigo Coinbase. Teste atual de cabeçalho usa `assert.NotEmpty` sobre booleano: trocar por assertiva booleana explícita e conferir o contrato v2. Fixture HTTP existente é reaproveitável, mas precisa fechar servidores.
- P: `python-multipart` só consta em `pyproject.toml`; `httpx` é usado por `src/app.py`, `python-dotenv` pelo adapter standalone, mas aparecem como dev. `requirements.txt` instala pytest na imagem. `tests/conftest.py` pode retornar uma aplicação FastAPI mínima se a app real falhar: isso não pode validar migração.
- O: Docker Rust 1.75 não lê Cargo.lock v4; `time 0.3.45` já requer Rust 1.83, e Actix-alvo requer >=1.89. Imagem Alpine 3.19 está antiga; `reqwest` default utiliza TLS nativo e exige verificar libs de build/runtime. Cache de build tem `|| true`, escondendo erros.
- T: `src/index.ts` importa `@solana/signers`, não `@solana/web3.js`; verificar todos os usos antes de remover web3.js. O kit é peer de SVM; **manter EVM e SVM do 007**. A exclusão do hackathon não muda as capacidades do 007.
- `CLAUDE.md` está listado no `.gitignore` raiz, mas **já é versionado**, conforme `git ls-files CLAUDE.md` confirmado no início da execução. Não é necessário forçar add nem alterar `.gitignore`.

### Runtimes encontrados neste host (não são baseline de compatibilidade)

Node `24.22.1`, npm `11.19.1`, Python `3.15.2`, Docker CLI `29.9.3`. Bun, cargo/rustc e TinyGo ausentes no PATH inicial. Na execução, `mise ls` confirmou Go `1.27.3`, Python `3.12.16` e uv `0.13.6` instalados; Go e uv têm shims sem versão selecionada. `docker info` confirmou acesso ao daemon. Usar Python 3.12 isolado, não o Python 3.15 do host.

## 3. Alvos e decisões conservadoras

Versões referem-se ao snapshot de 10/11/2026. Instalar versões explícitas, validar integridade e commitar locks apenas em execução posterior autorizada. Se uma versão estiver indisponível, **parar**, não substituir por `latest` silenciosamente.

| Família | Alvo recomendado | Decisão / gate |
|---|---|---|
| Node | `24.22.1`; npm `11.19.1`; tipos Node `24.19.2` | `.node-version` por projeto npm; engines `>=24.22.1 <25`; packageManager exato. Confirmar tags/digests das imagens antes de editar Docker |
| Bun | Versão estável exata validada com `bun:sqlite` e testes | Não inferir versão de runtime a partir de `@types/bun` `1.4.4`; selecionar/pinar no gate 1.2 |
| TypeScript | `5.9.3` | Já é último 5.x nos locks. Major `7.0.2` é trabalho separado, não requisito desta correção |
| Hono / adapter Node | `4.13.17` / `2.1.6` | Adapter 2.x é necessário: `1.19.18` continua afetado por `GHSA-rmxm-3fg6-px4f` (correção >=2.1.3). Não declarar 1.x totalmente corrigido |
| `@x402/*` | `2.30.0`, alinhados por árvore | D/E/T hoje locks 2.1.0; B 2.2.0. Declarar `@x402/extensions` em E. Inspecionar exports e peers antes de adaptar código |
| Zod | `4.6.7` | x402 novo depende de `^4.6.6`; não usar override para forçar Zod 4 em AI SDK 4 |
| Solana kit / signers | `8.6.0` / `8.6.0` | `@x402/svm` peer kit >=8.0.0. Remover web3.js 2 de T se realmente sem uso; não migrar para web3.js 3 sem necessidade |
| Vitest / UI / coverage | `4.1.12` todos | Alvo conservador sem achados nas consultas de pacote OSV. E migra de 2.1.9; D/T de 4.0.16. Não misturar versões do trio nem exigir major 5 |
| `tsx`, `viem` | `4.23.15`, `2.57.17` | `viem` traz ws 8.21.0. Verificar também cópias transitivas, não só raiz |
| dotenv | Último patch/minor **do major atual** | 16.6.1 em E/T; 17.4.2 em D/B conforme snapshot. Major 18 adiado sem motivação de compatibilidade/segurança |
| AI SDK Bun | `ai 7.0.168` + `@ai-sdk/google 4.0.116` | Migrar em conjunto com Zod. Alternativa ai 6.0.328/provider 3 somente com versões/peers/segurança documentados e gate humano; não misturar provider 1 |
| Google JS E | `@google/genai 3.0.0` | Substituir `@google/generative-ai 0.24.1`, recomendado pelo SDK Google; inspecionar API real. Não trocar modelo/prompt sem necessidade |
| YouTube | `youtube-transcript-plus 2.0.3` | Major isolado, contrato de transcript/idioma/erros preservado com fixtures; gate 3.4 |
| uuid B | `13.0.2` | Snapshot confirma 13.0.1 e 13.0.2; escolher último patch 13.x. Remover `@types/uuid` stub. Major 14 não necessário |
| Go / x402 | Go `1.26.11`, módulo `/go/v2 v2.30.0` | SDK exige >=1.26.10. Go 1.27.4 é alternativa, não trocar sem necessidade; TinyGo é gate separado |
| Gin / Google Go / workers | `1.12.0` / `1.77.0` / `0.36.0` | Separar batches; testify 1.12.1, godotenv 1.5.1 mantido |
| Rust / Actix / Tokio | Stable suportado exato >=1.89 / `4.19.0` / `1.54.1` | Resolver e pinar toolchain e imagem após inspeção. Exigir actix-http >=3.20.3; não basta atualizar Actix direto |
| reqwest O | Primeiro última versão 0.12 compatível corrigida; `0.13.5` se necessário | Árvore h2/TLS decide; não presumir que 0.12.28 resolve. Major separada e inspecionada |
| Python | Manter 3.12, patch/imagem suportados exatos | `uv.lock` passa a ser fonte resolvida; pyproject fonte dos requisitos; requirements exportado com hashes, somente runtime |
| SDK / imagem Python | x402 `2.27.0`, Pillow `13.0.0`, numpy `2.5.4`, OpenCV `5.0.0.93`, google-genai `3.0.0` | Avaliar em batches; versão instalada anterior desconhecida. OpenCV-headless é opção futura, **não requisito** |
| HTTP Python | FastAPI `0.162.4`, uvicorn `0.54.0`, pydantic `2.14.3`, httpx `0.28.1` | x402[fastapi] novo exige FastAPI >=0.162 e Starlette >=1.3.1; resolução deve provar compatibilidade. Google genai 3 pode trazer httpx2 transitivo, não substituir httpx da aplicação |

Outras dependências diretas devem ser **revisadas**, não necessariamente promovidas ao major mais novo. A tarefa 7.2 gera matriz com justificativa de cada manutenção. `@scure/base` 2.4.0, Rust `num-bigint` 0.5.1 e `base64` 0.23.1 ficam em batches opcionais com inspeção; não são pré-requisito para correções se a árvore mantida estiver segura. Cloudflare workers-types 5.20261110.1 acompanha Wrangler 4.160.0 em batch próprio, não atualizar types 5 sozinho.

## 4. Estado, ordem e estimativa

| Fase | Estado | Dependência | Risco | Esforço aproximado de engenharia |
|---|---|---|---|---|
| 1. Runtimes, reprodutibilidade e baseline | **Aceita com exceção TypeScript; PR #1 aberta** | — | Médio | 0,5–1 dia |
| 2. Segurança JS e testes de contrato | **Concluída e revisada; PR #2 aberta** | — | Alto | 1–2 dias |
| 3. AI, Bun e adapters JS | **Completed and reviewed; PR #3 open** | — | Alto | 1–2 dias |
| 4. Go e compatibilidade Workers | **In progress** | Authorized in one go | Alto | 0,5–1,5 dia |
| 5. Rust e árvore TLS/compressão | **Pendente** | 1 | Alto | 0,5–1,5 dia |
| 6. Python, lock e processamento | **Pendente** | 1 e contratos de 2.1 | Alto | 1–2 dias |
| 7. Automação e validação consolidada | **Pendente** | 2–6 aprovadas | Médio | 0,5–1 dia |

Estimativa total: **5–11 dias**, sem SLA de downloads, provisionamento de runners ou bloqueios upstream. Cada subpasso de inspeção/edição/reexecução deve ser unidade de 2–5 minutos; compilações/testes podem levar mais. Tarefas com SDK novo são **pacotes de investigação com gate**, não promessas de migração em cinco minutos. Só decompor suas alterações após confirmar API/documentação real.

Responsáveis abaixo são **recomendações para futura execução**, não instrução para iniciar agentes neste planejamento: `general` para scripts/docs, expertise TypeScript para Node/Bun, expertise Go/Rust/Python correspondente, DevOps para imagens/CI e QA para contratos. Não delegar automaticamente.

Após cada tarefa registrar nesta tabela ou em `docs/plans/2026-11-10-dependency-updates-status.md`: ID, pendente/em andamento/bloqueada/concluída, responsável, diff, versões, comandos, exit codes, quantidade de testes, skips e impedimentos. Não colocar secrets/logs de pagamentos. Após três tentativas falhas, parar e pedir revisão; não contornar por mocks mais permissivos.

## Fase 1 — Runtimes, reprodutibilidade e baseline

### 1.1 — Preservar estado inicial e restringir a execução

**Target:** shared. **Diretório:** `R`. **Responsável:** general. **Arquivos novos futuros:** `docs/plans/2026-11-10-dependency-updates-status.md`; evidências em `/tmp/opencode/paywall-dependency-execution/`.

1. Ler este plano, `CLAUDE.md`, e o README de cada projeto incluído. Não reler auditorias remotas.
2. Registrar diff/HEAD e copiar apenas arquivos versionados permitidos para backup. O script abaixo não lê nem copia o hackathon, não inclui `.env`, node_modules, bancos ou binários não versionados e preserva o conteúdo atual da árvore de trabalho, inclusive mudanças locais.

```bash
python3 - <<'PY'
import json, subprocess, tarfile
from datetime import datetime, timezone
from pathlib import Path
r = Path('/home/fabricio/kobaru/api-paywall-cookbook')
out = Path('/tmp/opencode/paywall-dependency-execution')
out.mkdir(parents=True, exist_ok=True)
stamp = datetime.now(timezone.utc).strftime('%Y%m%dT%H%M%S%fZ')
prefixes = (
 'examples/nodejs/deep-thought-api/',
 'examples/nodejs/extract-wisdom-api/',
 'examples/bun/socratic-mentor-api/',
 'examples/go/vulcan-logic-api/',
 'examples/python/photo-restoration-api/',
 'examples/rust/oracle-of-babel/',
 'tools/007-test-agent/',
 'scripts/dependencies/', 'docs/plans/', '.github/workflows/',
)
special = {'README.md', 'CLAUDE.md', '.github/renovate.json'}
paths = subprocess.check_output(['git','ls-files','-z'], cwd=r).decode().split('\0')
allowed = sorted(p for p in paths if p and (p in special or p.startswith(prefixes)))
archive = out / f'before-{stamp}.tar.gz'
with tarfile.open(archive, 'w:gz') as tf:
 for name in allowed:
  p = r / name
  if p.is_file() and not p.is_symlink():
   tf.add(p, arcname=name, recursive=False)
 # CLAUDE.md pode ser local e ignorado; salvar sem forçar versionamento.
 if 'CLAUDE.md' not in allowed and (r/'CLAUDE.md').is_file():
  tf.add(r/'CLAUDE.md', arcname='CLAUDE.md', recursive=False)
meta = {'head': subprocess.check_output(['git','rev-parse','HEAD'],cwd=r,text=True).strip(),
        'archive': str(archive), 'files': allowed}
(out/f'before-{stamp}.json').write_text(json.dumps(meta,indent=2)+'\n')
print(archive)
PY
git status --short
git ls-files CLAUDE.md
git diff --binary -- examples/nodejs/deep-thought-api examples/nodejs/extract-wisdom-api examples/bun/socratic-mentor-api examples/go/vulcan-logic-api examples/python/photo-restoration-api examples/rust/oracle-of-babel tools/007-test-agent README.md > /tmp/opencode/paywall-dependency-execution/initial.diff
```

**Esperado:** backup com lista permitida, HEAD e diff registrados; nenhuma modificação da aplicação. Fotografar arquivos novos/ignorados do executor separadamente sem sobrescrever nada. **Gate:** qualquer alteração prévia exige distinguir trabalho do usuário antes da primeira edição. Nunca `git reset`, checkout de arquivos, `git clean` ou stash geral.

### 1.2 — Selecionar toolchains isolados e registrar pins

**Target:** shared. **Diretório:** `R`. **Responsável:** DevOps/general. **Arquivos futuros:** `.node-version` em D/E/T; `.bun-version` em B; `rust-toolchain.toml` em O; `.python-version` em P; manifests correspondentes, READMEs dos sete projetos e `docs/plans/2026-11-10-dependency-updates-status.md`.

1. Validar as ferramentas sem instalá-las globalmente:

```bash
node --version
npm --version
docker info
mise ls
mise ls-remote bun
mise ls-remote rust
mise ls-remote python@3.12
mise ls-remote uv
```

2. Gate humano: selecionar Bun estável exato, Rust stable suportado exato >=1.89, Python 3.12 patch e uv exatos (uv 0.13.6 é candidato do mise local, não prova de instalação). Não usar nightly, canary, prerelease ou `latest` em arquivos finais. Registrar versões, origem e checksums; provisionar via runner/mise local ao projeto **somente na execução autorizada**. Não mudar defaults globais do usuário. Se não houver ferramentas/imagens, marcar bloqueio, sem usar host Python 3.15 para gerar lock de 3.12.
3. Confirmar disponibilidade das imagens e capturar digests antes de modificar Docker:

```bash
docker buildx imagetools inspect node:24.22.1-alpine
docker buildx imagetools inspect golang:1.26.11-alpine
docker buildx imagetools inspect python:3.12-slim
```

Para Rust/Alpine e Bun, inspecionar a **tag exata selecionada no gate**, registrar o comando efetivo no status e fixar digest. Não presumir tag derivada de versão de pacote de tipos. Alpine runtime Go/Rust: selecionar release suportada exata, mesma família compatível com builder quando houver libs dinâmicas; inspecionar manifesto/digest. `alpine:latest` não é pin.

4. Após registrar os valores, criar os pins conhecidos e os metadados npm, sem instalar:

```bash
python3 - <<'PY'
import json
from pathlib import Path
r=Path('/home/fabricio/kobaru/api-paywall-cookbook')
for rel in ['examples/nodejs/deep-thought-api','examples/nodejs/extract-wisdom-api','tools/007-test-agent']:
 p=r/rel; f=p/'package.json'; data=json.loads(f.read_text())
 data.setdefault('engines',{})['node']='>=24.22.1 <25'
 data['packageManager']='npm@11.19.1'
 data['devDependencies']['@types/node']='24.19.2'
 data['devDependencies']['typescript']='5.9.3'
 f.write_text(json.dumps(data,indent=2)+'\n')
 (p/'.node-version').write_text('24.22.1\n')
PY
```

**Esperado:** somente metadados/pins; npm locks serão sincronizados em 1.4 após baseline. B declara `packageManager: bun@<versão aprovada>` e engines Bun compatível com runtime validado; escrever valor literal aprovado, não placeholder. O usa `rust-toolchain.toml` com channel literal, profile minimal, rustfmt/clippy; `Cargo.toml rust-version` é MSRV comprovado, distinto da toolchain atual. P fixa `.python-version` exata e mantém requires-python >=3.12 até a resolução demonstrar limite necessário. G alinha toolchain em fase 4.

**Gate:** runtimes disponíveis em ambiente isolado, pins aprovados. Nenhum lock gerado com versão diferente da declarada.

### 1.3 — Baseline reproduzível sem rede de aplicação

**Target:** shared/backend. **Diretórios:** D/E/B/G/P/O/T, um por vez. **Responsável:** QA + expertise da linguagem. **Arquivos de leitura:** manifests, locks, testes e adaptadores da tabela inicial. **Saída:** logs por projeto em `/tmp/opencode/paywall-dependency-execution/`.

Executar primeiro com conteúdo anterior às mudanças de versões; se 1.2 já editou metadados, usar cópia do backup em diretório novo em `/tmp/opencode`, **não restaurar por cima da árvore atual**. Preparar dependências com rede de registry; executar testes com egress bloqueado. Usar contêiner por projeto com `--network none`, fixtures loopback no mesmo contêiner e sem montar home/credenciais. Não montar a raiz inteira, montar somente o diretório do projeto. Exemplo de teste após preparar `node_modules` compatível com a imagem:

```bash
docker run --rm --network none --mount type=bind,src="$PWD",dst=/app -w /app node:24.22.1-alpine ./node_modules/.bin/vitest run
```

Usar a imagem por digest aprovada em 1.2 no registro definitivo. Binários nativos opcionais precisam ser instalados na mesma plataforma; se o exemplo acima falhar por ABI/esbuild, preparar deps no container com rede de registry e depois repetir offline. Não chamar isso de falha funcional da aplicação.

| Diretório | Preparação exata futura | Verificação exata (com egress bloqueado) | Resultado esperado / lacuna conhecida |
|---|---|---|---|
| D | `npm ci --no-audit --no-fund` | `npm run typecheck`, `npm run build`, `npm test` | Registrar resultados, inclusive testes quebrados previamente; mocks de SDK não são contrato |
| E | `npm ci --no-audit --no-fund` | `npm run typecheck`, `npm run build`, `./node_modules/.bin/vitest run --passWithNoTests`, `./node_modules/.bin/tsx tools/test_prompt_builder.ts` | Zero testes é **lacuna**, não aprovação. Script imprime PASS mas não oferece todas as garantias de uma suíte |
| T | `npm ci --no-audit --no-fund` | `npm run typecheck`, `npm test`, `npm run test:coverage` | CLI parsing offline; não executa `src/index.ts` como smoke |
| B | `bun install --frozen-lockfile` | `bun run typecheck`, `bun test`; depois cada `bun test test/ai.test.ts`, `bun test test/app.test.ts`, `bun test test/history.test.ts`, `bun test test/ledger.test.ts`, `bun test test/pricing.test.ts`, `bun test test/state.test.ts` em processos separados | Registrar contaminação de mocks; DB somente temporário. Não usar `.env`/DB de dev |
| G | `GOTOOLCHAIN=local go mod download` | `GOTOOLCHAIN=local go test -count=1 ./...`, `GOTOOLCHAIN=local go vet ./...` | Usar Go >=1.25.5 selecionado, registrar versão efetiva; sem download automático de toolchain |
| O | `cargo fetch --locked` | `cargo test --locked`, `cargo build --locked --release --bin standalone` | Toolchain moderna lê lock v4; Docker antigo é falha já conhecida |
| P | Ver parágrafo seguinte | `PYTHONPATH=src .venv/bin/python -m pytest -ra` | Não há árvore anterior reproduzível; reportar fallback de app e ausência de teste 402 |

P não tem lock: não declarar seus mínimos como baseline instalado. Em cópia isolada dos arquivos de P, usar Python 3.12 selecionado e `uv venv --python 3.12`, `uv pip install --python .venv/bin/python -r requirements.txt`, `uv pip freeze --python .venv/bin/python`. Isso cria **primeira resolução de referência na data de execução**, não reconstrói produção. Instalar também `python-multipart` conforme pyproject se necessário e registrar a divergência; não escondê-la. Rodar testes offline com `.venv/bin/python -m pytest -ra` e `PYTHONPATH=src`. Não transportar ambiente do host.

Revisar manualmente antes de executar diagnósticos E: `debug-x402.js`, `tools/check_langs_plus.ts`, `tools/investigate_transcript.ts` e `tools/verify_lang_logic.ts` podem acessar rede; **não executar**. O último usa YouTube real mesmo com AI mock.

**Gate:** status distingue PASS/FAIL prévio/BLOCKED/sem cobertura, sem skips ocultos e sem tráfego externo. Baseline falho não impede planejar; impede atribuir falhas novas à atualização sem comparação.

### 1.4 — Corrigir Docker Node e sincronizar metadados, separadamente de SDKs

**Target:** shared. **Diretórios:** D e E. **Responsável:** DevOps. **Arquivos:** `examples/nodejs/deep-thought-api/deploy/docker/Dockerfile`, `examples/nodejs/extract-wisdom-api/deploy/docker/Dockerfile`, manifests/locks D/E/T e READMEs respectivos.

Aplicar script mecânico abaixo em `R`; ele só corrige os dois defeitos conhecidos e troca runtime Node. Depois substituir as duas referências à imagem por tag+digest aprovado em 1.2.

```bash
python3 - <<'PY'
from pathlib import Path
r=Path('/home/fabricio/kobaru/api-paywall-cookbook')
d=r/'examples/nodejs/deep-thought-api/deploy/docker/Dockerfile'
s=d.read_text()
if 'FROM node:24.22.1-alpine AS builder' not in s:
 assert '\nWORKDIR /app' in s and ' AS builder' not in s
 s=s.replace('\nWORKDIR /app','\nFROM node:24.22.1-alpine AS builder\nWORKDIR /app',1)
s=s.replace('FROM node:20-alpine AS runner','FROM node:24.22.1-alpine AS runner')
d.write_text(s)
e=r/'examples/nodejs/extract-wisdom-api/deploy/docker/Dockerfile'
s=e.read_text().replace('FROM node:20-alpine AS base','FROM node:24.22.1-alpine AS base')
old='COPY --from=builder /app/node_modules ./node_modules'
if old in s:
 s=s.replace(old,'RUN npm ci --omit=dev --no-audit --no-fund',1)
else:
 assert 'RUN npm ci --omit=dev --no-audit --no-fund' in s
e.write_text(s)
PY
```

Em D/E/T, separadamente: `npm install --package-lock-only --ignore-scripts --no-audit --no-fund`, depois `npm ci --no-audit --no-fund`, `npm run typecheck`. D/E: `npm run build`, `docker build --pull -f deploy/docker/Dockerfile -t dependency-check/deep-thought:phase1 .` ou `-t dependency-check/extract-wisdom:phase1 .`, respectivamente. Instalação de prod deve ocorrer no runner ou stage prod, nunca copiar node_modules dev de E.

**Esperado:** build encontra stage builder; runtime Node 24; locks alinham package.json; imagem E não contém Vitest/tsx/TypeScript. Conferir com `docker run --rm --network none --entrypoint node dependency-check/extract-wisdom:phase1 -e 'for (const p of ["vitest","tsx","typescript"]) { try { import.meta.resolve(p); process.exitCode=1; } catch {} }'`. Scripts de build da imagem não devem iniciar aplicação. **Revisão R1:** aprovar pins, falhas de baseline e diff de infraestrutura antes de alterar SDKs. Não misturar Go/Rust/Python neste patch.

## Fase 2 — Segurança JS e testes de contrato

### 2.1 — Caracterizar contratos antes das atualizações

**Target:** backend/shared. **Diretórios:** D/E/B/T. **Responsável:** QA + expertise TypeScript. **Arquivos futuros exatos:**

- `examples/nodejs/deep-thought-api/test/x402-contract.test.ts`
- `examples/nodejs/extract-wisdom-api/test/app.test.ts`
- `examples/nodejs/extract-wisdom-api/test/wisdom-service.test.ts`
- `examples/nodejs/extract-wisdom-api/test/adapters.test.ts`
- `examples/bun/socratic-mentor-api/test/x402-contract.test.ts`
- `tools/007-test-agent/test/sdk-contract.test.ts`
- Fixtures locais por projeto: D/E/B/T `test/fixtures/supported-v2.json` quando requerido.

É uma tarefa de **inspeção e especificação de testes primeiro**; não copiar JSON hipotético de protocolo. Em cada projeto usar os comandos abaixo para confrontar código instalado, tipos oficiais e padrões existentes:

```bash
rg -n 'paymentMiddleware|x402HTTPResourceServer|buildPaymentRequirements|processHTTPRequest|processSettlement|getSupported|PAYMENT-REQUIRED|PAYMENT-SIGNATURE|PAYMENT-RESPONSE' src test node_modules/@x402
rg -n 'exports|peerDependencies|peerDependenciesMeta|version' node_modules/@x402/*/package.json
```

E não tinha `test/`; após criar o diretório, o comando funciona. Em B verificar cada método usado em `src/routes/ask.ts`; em T imports e hooks de `src/index.ts`. Registrar assinaturas **reais** e fixtures dos exemplos/testes oficiais da versão instalada no status. Quando não houver fontes completas instaladas, ler os exports `.d.ts` e repositório/tag oficial correspondente, sem implementar protocolo manual em produção.

Checklist de assertivas obrigatórias, com SDK real e apenas fronteiras HTTP/AI simuladas:

| Projeto | Contratos que devem falhar se houver regressão |
|---|---|
| D | `/` e `/health` 200; `GET /answer` sem assinatura 402; decodificar PAYMENT-REQUIRED com helper oficial, versão 2, redes/asset/payTo/amount preservados; testar EVM e SVM configurados separadamente |
| E | `/` 200 e `/health` **404**; `POST /wisdom` sem assinatura 402 e preço dinâmico por transcript local; URL inválida 400; transcript ausente 404/vazio 500 conforme comportamento; não chamar Gemini antes do pagamento; cache/idioma/Bazaar preservados |
| B | `/` e `/health` 200; `/ask` sem saldo/prova 402; saldo e histórico mantidos, replay não credita duas vezes, falha não debita indevidamente; helpers HTTP oficiais realmente importam/executam; fixture SDK separada dos unitários com mocks |
| T | Imports de SDK resolvem; chaves **descartáveis geradas apenas em memória** e signer local; rejeição de rede/asset divergente e confirmação mainnet mantidas; fetch local não chama RPC nem settle externo; CLI atual preservada |

Não basta testar funções mockadas de x402. Um teste de contrato não deve fazer `vi.mock('@x402/hono')`/`mock.module('@x402/hono')`. Pode simular `/supported`, `/verify`, `/settle` localmente conforme tipos oficiais; assinatura inválida não autoriza handler. Para teste de sucesso, usar fixture autorizada local sem blockchain e validar a integração do wrapper, não a segurança criptográfica do facilitador.

**Comandos:** D/T `npm test`; E `./node_modules/.bin/vitest run` (retirar `--passWithNoTests`), `npm run typecheck`, `npm run build`; B `bun test test/x402-contract.test.ts` em processo separado dos mocks e `bun run typecheck`. **Esperado:** testes novos exercitam código real e têm falha demonstrável se o registro/headers forem quebrados em cópia descartável; nenhuma chamada externa. **Gate R2a:** aprovar fixture e casos antes de atualizar bibliotecas. Código completo desses testes é produzido após inspeção, não suposto neste plano.

### 2.2 — Vitest e ferramental seguro (D/E/T)

**Target:** shared/backend. **Diretórios:** D/E/T. **Responsável:** expertise TypeScript. **Arquivos:** package.json/package-lock.json dos três; `tools/007-test-agent/vitest.config.ts` se exigido pelo guia de migração; testes da tarefa 2.1.

Executar **um projeto por revisão**, no respectivo diretório:

```bash
npm install --save-dev --save-exact vitest@4.1.12 tsx@4.23.15 typescript@5.9.3 @types/node@24.19.2 --no-audit --no-fund
npm run typecheck
./node_modules/.bin/vitest run
```

Somente T, no mesmo batch de Vitest: `npm install --save-dev --save-exact @vitest/ui@4.1.12 @vitest/coverage-v8@4.1.12 --no-audit --no-fund`, depois `npm run test:coverage`. E: mudar script `test` para `vitest run` via `npm pkg set 'scripts.test=vitest run'`; não habilitar UI/rede. D/E: `npm run build`.

**Inspeção em E (2→4):** `rg -n 'vi\.|mock|pool|coverage|testTimeout|defineConfig' test package.json`; ler guia oficial Vitest 3 e 4 para APIs realmente utilizadas. Se tipos/config mudarem, adaptar somente casos identificados e repetir suíte. `vitest --passWithNoTests` não é aceito após 2.1.

**Esperado:** trio T exatamente 4.1.12, mocks/coverage compatíveis e suíte não vazia. `npm ls vitest @vitest/ui @vitest/coverage-v8 @vitest/mocker` deve mostrar somente família compatível; falhas de pares não podem ser suprimidas com `--legacy-peer-deps`.

### 2.3 — Migrar servidor de referência D (Hono/x402/adapter)

**Target:** backend. **Diretório:** D. **Responsável:** expertise TypeScript. **Arquivos:** `package.json`, `package-lock.json`, `src/app.ts`, `deploy/node/server.ts`, `deploy/cloudflare/index.ts`, `test/app.test.ts`, `test/x402-contract.test.ts` e `README.md` em D.

```bash
npm install --save-exact hono@4.13.17 @hono/node-server@2.1.6 @x402/core@2.30.0 @x402/hono@2.30.0 @x402/evm@2.30.0 @x402/svm@2.30.0 @solana/kit@8.6.0 dotenv@17.4.2 --no-audit --no-fund
rg -n 'exports|peerDependencies|peerDependenciesMeta' node_modules/@x402/*/package.json node_modules/@hono/node-server/package.json
rg -n 'paymentMiddleware|x402ResourceServer|HTTPFacilitatorClient|ExactSvmScheme|ExactEvmScheme|serve' node_modules/@x402 node_modules/@hono/node-server/dist
npm ls @x402/core @x402/hono @x402/evm @x402/svm @solana/kit hono @hono/node-server zod
npm run typecheck
npm run build
npm test
```

**Gate API:** confirmar imports/subpaths, inicialização do resource server, suporte `/supported`, metadata USDC e configuração do adapter Node 2 pela implementação real. Só editar código se o compilador/contrato evidenciar incompatibilidade. Se `@x402/paywall` peer for obrigatório, adicionar **oficial 2.30.0** após verificar `peerDependenciesMeta`; se opcional e não utilizado, não introduzir UI/pacote extra. Não desabilitar inicialização nem fabricar metadata para fazer testes passarem.

**Esperado:** x402 alinhado, Hono 4, Zod transitivo >=4.6.6, kit 8.6; smoke gratuito e 402 reais sem rede. `dotenv` segue major17. **Revisão R2b:** D serve de referência para E/T, não copiar código de API ainda não inspecionada para outros projetos.

### 2.4 — Migrar E (x402/Zod/adapter), sem misturar o SDK de AI

**Target:** backend. **Diretório:** E. **Responsável:** expertise TypeScript. **Arquivos:** `package.json`, `package-lock.json`, `src/presentation/http/app.ts`, `src/presentation/http/discovery-helper.ts`, `src/presentation/http/server.ts`, `src/infra/config/index.ts`, testes da tarefa 2.1 e `README.md` em E.

```bash
npm install --save-exact hono@4.13.17 @hono/node-server@2.1.6 @x402/core@2.30.0 @x402/hono@2.30.0 @x402/svm@2.30.0 @x402/extensions@2.30.0 @solana/kit@8.6.0 zod@4.6.7 dotenv@16.6.1 --no-audit --no-fund
rg -n 'bazaar|enrichDiscovery|HonoAdapter|price:|createAuthHeaders|\.issues|\.errors' src test node_modules/@x402/extensions node_modules/@x402/hono
npm ls @x402/core @x402/hono @x402/svm @x402/extensions @solana/kit hono zod
npm run typecheck
npm run build
npm test
```

Inspecionar os tipos para dynamic price callback e extensão Bazaar; manter transcript/cache/preço/idioma/error codes e auth de verify/settle/supported. `zod` 4: validar schema de env de `src/infra/config/index.ts` e seus erros, não só compilação. Dependência `extensions` direta deixa de depender de hoisting acidental. Não adicionar EVM ou `/health` a E. Google e YouTube permanecem versões antigas até fase 3.

**Esperado:** contratos 2.1 passam sem Gemini/YouTube, build e tipos passam. **Gate:** qualquer alteração de formato v2/Bazaar/preço exige revisão antes de seguir.

### 2.5 — Migrar T (Solana/x402) e remover apenas dependências comprovadamente sem uso

**Target:** backend/CLI. **Diretório:** T. **Responsável:** expertise TypeScript/Solana. **Arquivos:** `package.json`, `package-lock.json`, `src/index.ts`, `src/cli.ts`, `test/cli.test.ts`, `test/sdk-contract.test.ts`, `README.md` em T.

```bash
rg -n '@solana/web3\.js|@solana/kit|@solana/signers|@scure/base|registerExact|wrapFetchWithPayment|onBeforePayment|onAfterPayment' src test README.md package.json
npm install --save-exact @x402/evm@2.30.0 @x402/fetch@2.30.0 @x402/svm@2.30.0 @solana/kit@8.6.0 @solana/signers@8.6.0 viem@2.57.17 dotenv@16.6.1 --no-audit --no-fund
rg -n 'createKeyPairSignerFromBytes|registerExactSvmScheme|registerExactEvmScheme|wrapFetchWithPayment|onBeforePaymentCreation|onAfterPaymentCreation|getPaymentSettleResponse' node_modules/@solana/signers node_modules/@x402
npm run typecheck
npm test
npm run test:coverage
```

Após confirmar zero usos executáveis de web3.js: `npm uninstall @solana/web3.js --no-audit --no-fund`. README pode ser atualizado para descrever kit/signers, não é razão para manter pacote. Não remover kit porque é peer SVM. Preservar signer e suporte EVM/SVM, aliases CLI, seleção de rede/asset, confirmação mainnet e códigos de saída. Testes de import/integração usam mocks de transporte **sem executar `main()` com carteira real**.

Batch opcional, após gate de API do base58: `npm install --save-exact @scure/base@2.4.0 --no-audit --no-fund`; ler exports e assinaturas de encode/decode em `node_modules/@scure/base`, rodar suíte e gerar par de chave em memória. Se não houver razão de correção/compatibilidade, manter último 1.x e documentar na matriz 7.2. Não fazer esta major apenas por etiqueta “latest”.

**Gate R2c:** todos os projetos npm sem árvore inválida, contratos reais verdes e listas de avisos restantes com pacote-pai. Nenhuma execução CLI de pagamento foi necessária.

## Fase 3 — Migrações AI, Bun e adapters JavaScript

### 3.1 — Bun como único gerenciador de B

**Target:** shared/backend. **Diretório:** B. **Responsável:** expertise Bun + general. **Arquivos:** `package.json`, `bun.lock`, `.bun-version`, `.gitignore`, `README.md`; remover **apenas** `examples/bun/socratic-mentor-api/package-lock.json` após backup.

Antes de remover o lock npm, comparar:

```bash
git diff -- package.json bun.lock package-lock.json
rg -n 'better-sqlite3|vitest|uuid|@types/bun|@x402/core' package.json bun.lock package-lock.json
bun --version
bun install --frozen-lockfile
bun run typecheck
bun test
```

Confirmar com revisor que `bun.lock` é a fonte válida. Remover o lock obsoleto somente após essa confirmação e backup 1.1; nunca apagar `bun.lock` para regenerá-lo do npm. Fazer com patch de exclusão específico ou `Path('package-lock.json').unlink()` no diretório B, não `find ... -delete`.

```bash
bun remove --dev @types/uuid
bun add --exact uuid@13.0.2 dotenv@17.4.2
bun add --dev --exact typescript@5.9.3 @types/bun@1.4.4
bun run typecheck
bun test
bun install --frozen-lockfile
```

`@types/bun` 1.4.4 só é aprovado se compatível com runtime selecionado em 1.2; caso contrário parar e registrar par comprovado, não fingir runtime 1.4.4. Documentar `bun install --frozen-lockfile`, versão Bun literal e que npm não deve gerir esta app. Acrescentar `package-lock.json` ao `.gitignore` **local B** se necessário para prevenir recriação. Não tocar locks dos outros projetos.

**Esperado:** único lock Bun válido, imports de uuid usam tipos próprios, SQLite nativo continua funcional, nenhuma dependência better-sqlite3 introduzida. **Gate R3a:** aprovar remoção exata; resultado npm antigo deixa de ser métrica de segurança de B.

### 3.2 — Inspecionar e migrar AI SDK + Zod + x402 de B em conjunto

**Target:** backend. **Diretório:** B. **Responsável:** expertise TypeScript/Bun/AI. **Arquivos:** `package.json`, `bun.lock`, `src/lib/ai.ts`, `src/lib/validation.ts`, `src/routes/ask.ts`, `src/app.ts`, `test/ai.test.ts`, `test/app.test.ts`, `test/history.test.ts`, `test/ledger.test.ts`, `test/pricing.test.ts`, `test/state.test.ts`, `test/x402-contract.test.ts`, `README.md`.

Não tentar `ai@4` com Zod4 nem atualizar somente o provider. Batch de instalação explícito **em branch/cópia de execução com backup**:

```bash
bun add --exact ai@7.0.168 @ai-sdk/google@4.0.116 zod@4.6.7 hono@4.13.17 @x402/core@2.30.0 @x402/evm@2.30.0 @x402/hono@2.30.0
rg -n 'generateObject|generateText|Output|LanguageModel|Schema|GoogleGenerativeAIProvider|createGoogleGenerativeAI|peerDependencies' node_modules/ai/dist node_modules/@ai-sdk/google/dist node_modules/ai/package.json node_modules/@ai-sdk/google/package.json
rg -n 'generateObject|google\(|ResponseSchema|result\.object|safeParse|\.errors|\.issues|processHTTPRequest|processSettlement|buildPaymentRequirements' src test
bun run typecheck
```

**Gate de investigação R3b (obrigatório antes de editar código):** ler guias oficiais AI SDK 5/6/7 e provider Google4; registrar se `generateObject` permanece suportado/deprecated/removido na versão instalada, export real, API de structured output, schema Zod4, campos de retorno e tipos de erros. Produzir mapa “símbolo atual → assinatura real confirmada → arquivo de uso → teste”. Não presumir `generateText`/`Output.object` ou outro nome como implementação sem confirmar export/tipos. Se ai7 exigir mudança maior que o escopo, propor ai6.0.328/provider3 com versão exata e peers/OSV comprovados, pedir aprovação e atualizar o plano antes de instalar alternativa.

Depois do gate, migração por pequenos passos verificáveis:

1. Atualizar somente `src/lib/ai.ts` e `test/ai.test.ts` usando API confirmada. Manter `gemini-2.5-flash`, prompt, delimitadores, propriedades `reply/context_state/main_goal` e contrato de retorno. Não “corrigir” o parâmetro `apiKey` hoje não usado como feature paralela; registrar limitação se necessário.
2. Validar schemas de `src/lib/validation.ts` e `src/lib/ai.ts` com entradas válidas, ausentes, longas e malformadas; erros continuam mapeados pelos códigos existentes de `src/lib/errors.ts`.
3. Inspecionar helpers x402 reais como em 2.3. Adaptar os usos necessários de `src/routes/ask.ts` e `src/app.ts`, sem reimplementar protocolo nem substituir o mini-ledger por middleware padrão. Não relaxar validação para satisfazer mocks antigos.
4. Executar cada arquivo em processo isolado e depois a suíte completa:

```bash
bun test test/ai.test.ts
bun test test/pricing.test.ts
bun test test/state.test.ts
bun test test/history.test.ts
bun test test/ledger.test.ts
bun test test/app.test.ts
bun test test/x402-contract.test.ts
bun test
bun run typecheck
bun install --frozen-lockfile
```

**Esperado:** structured output validado, entradas/reply conservados; estado/saldo/idempotência preservados; pelo menos um contrato x402 roda sem substituir o SDK. Se só falhar suíte agregada, investigar mocks globais/import order, não excluir testes. DB de teste temporário; não migrar nem limpar banco de dev do usuário.

### 3.3 — Migrar Google SDK em E após inspecionar API real

**Target:** backend. **Diretório:** E. **Responsável:** expertise TypeScript/Google AI. **Arquivos:** `package.json`, `package-lock.json`, `src/infra/adapters/GeminiAdapter.ts`, `src/core/ports/Interfaces.ts` (leitura; preservar interface), `src/core/entities/Types.ts` (leitura), `src/core/prompts/ExtractWisdom.ts` (leitura), `test/adapters.test.ts`, `README.md`.

```bash
npm install --save-exact @google/genai@3.0.0 --no-audit --no-fund
rg -n 'export.*GoogleGenAI|class GoogleGenAI|generateContent|systemInstruction|responseMimeType|usageMetadata|promptTokenCount|candidatesTokenCount|text' node_modules/@google/genai/dist
rg -n '@google/generative-ai|GoogleGenerativeAI|GenerativeModel|getGenerativeModel|generateContent' src tools debug-x402.js test
```

**Gate de inspeção:** confirmar construtor/API key, chamada de geração, posição de systemInstruction/config, acesso a texto (propriedade vs função), token usage e erros de `@google/genai 3`. Usar o guia oficial de migração Google, exemplos/tipos do pacote; não adivinhar a API. O plano exige a inspeção, não código hipotético de adapter.

Primeiro caracterizar adapter atual com transporte mockado: sucesso JSON; JSON com delimitadores; resposta vazia; JSON inválido; exceção do provedor; contagem de tokens; idioma recebido. Depois adaptar apenas `GeminiAdapter`, preservando `extractWisdom(transcript, outputLanguage, originalLanguage)`, model/prompt, parseJsonSafely e erro externo `Failed to extract wisdom` onde já aplicado. Retirar import não usado `GenerativeModel`. Após todos os usos reais migrarem:

```bash
npm uninstall @google/generative-ai --no-audit --no-fund
npm run typecheck
npm run build
npm test
```

**Esperado:** nenhuma dependência antiga, API oficial nova mockada na fronteira HTTP/cliente, nenhuma geração real/cobrada. Não adicionar `@modelcontextprotocol/sdk` apenas por peer opcional: conferir `peerDependenciesMeta` e não introduzir SDK extra sem uso. Se peer obrigatório impedir resolver, registrar bloqueio e revisar versão compatível com usuário.

### 3.4 — Atualizar YouTube e Cloudflare em batches separados

**Target:** backend/shared. **Diretórios:** E para YouTube; D para Cloudflare. **Responsável:** expertise TypeScript + DevOps. **Arquivos:** E `package.json`, `package-lock.json`, `src/infra/adapters/YouTubeAdapter.ts`, `test/adapters.test.ts`; D `package.json`, `package-lock.json`, `deploy/cloudflare/wrangler.jsonc`, `deploy/cloudflare/index.ts`, `README.md`.

**Batch E:**

```bash
npm install --save-exact youtube-transcript-plus@2.0.3 --no-audit --no-fund
rg -n 'fetchTranscript|lang|YoutubeTranscript|export' node_modules/youtube-transcript-plus
npm run typecheck
npm run build
npm test
```

Conferir tipos de retorno/erro reais antes de adaptar `YouTubeAdapter`. Fixtures locais devem provar junção de segmentos, idioma default, vazio, indisponível e cache/preço. Não executar scraping real como teste de atualização. Se major não oferecer compatibilidade sem ampliar escopo, manter 1.x compatível corrigido com justificativa e follow-up aprovado; não proclamar atualização completa sem explicitar adiamento.

**Batch D:**

```bash
npm install --save-dev --save-exact wrangler@4.160.0 @cloudflare/workers-types@5.20261110.1 --no-audit --no-fund
npm run typecheck
npm run build
./node_modules/.bin/wrangler deploy --config deploy/cloudflare/wrangler.jsonc --dry-run --outdir /tmp/opencode/paywall-dependency-execution/deep-thought-worker
npm test
```

`--dry-run` não publica; ainda pode resolver pacotes, portanto preparar ambiente antes de bloquear rede. Executar smoke Worker local com FACILITATOR_URL loopback/fixture e bindings descartáveis; não usar vars default externas. Não alterar `compatibility_date` só porque atualizou Wrangler. Se mudança de date for necessária, tratar como gate separado com diff de runtime. Conferir `$schema` relativo à localização real do config; não introduzir correções de arquitetura não relacionadas.

**Revisão R3c:** aprovar AI/Bun/YouTube/Workers separadamente, com manifests e locks alinhados e matriz de contratos verde.

## Fase 4 — Go, módulo oficial renomeado e Workers

### 4.1 — Alinhar Go e inspecionar módulo x402 novo antes da troca de imports

**Target:** backend/shared. **Diretório:** G. **Responsável:** expertise Go. **Arquivos:** `go.mod`, `go.sum`, `src/app.go`, `src/app_test.go`, `deploy/docker/Dockerfile`, `README.md`; `CLAUDE.md` raiz apenas após confirmar APIs.

Usar Go 1.26.11 isolado selecionado em fase1, com `GOTOOLCHAIN=local`. Não `go get` no módulo antigo com `@latest`.

```bash
go version
GOTOOLCHAIN=local go env GOVERSION GOTOOLCHAIN GOPATH GOPROXY GOSUMDB
GOTOOLCHAIN=local go mod download -json github.com/x402-foundation/x402/go/v2@v2.30.0 > /tmp/opencode/paywall-dependency-execution/go-x402-module.json
python3 - <<'PY'
import json
from pathlib import Path
d=json.loads(Path('/tmp/opencode/paywall-dependency-execution/go-x402-module.json').read_text())
assert not d.get('Error'),d
p=Path(d['Dir'])
print((p/'go.mod').read_text())
for pattern in ['http/gin/*.go','http/*.go','mechanisms/evm/exact/server/*.go']:
 for f in sorted(p.glob(pattern)):
  print(f)
PY
```

**Gate R4a:** módulo baixado é `/go/v2`, exige >=1.26.10, checksum validado; inspecionar APIs HTTP/Gin/EVM efetivas. Usar `rg` e `go doc` na cópia do módulo para confirmar `X402Payment`, Config, PaymentOption, GetSupported e construtores; **se os caminhos/símbolos mudaram, redigir alteração de API com referência antes de editar app**. Não inventar `PaymentMiddleware` em substituição.

Depois da inspeção aprovada, aplicar a troca mecânica dos caminhos atuais e remover requisito antigo. O script só trata estes quatro imports conhecidos:

```bash
python3 - <<'PY'
from pathlib import Path
import re
p=Path('src/app.go')
s=p.read_text()
old='github.com/coinbase/x402/go'
new='github.com/x402-foundation/x402/go/v2'
s=re.sub(r'"'+re.escape(old)+r'(?=/|")', '"'+new, s)
p.write_text(s)
PY
GOTOOLCHAIN=local go mod edit -go=1.26.11
GOTOOLCHAIN=local go mod edit -toolchain=go1.26.11
GOTOOLCHAIN=local go mod edit -droprequire=github.com/coinbase/x402/go
GOTOOLCHAIN=local go get github.com/x402-foundation/x402/go/v2@v2.30.0
GOTOOLCHAIN=local go mod tidy
gofmt -w src/app.go
GOTOOLCHAIN=local go test -count=1 ./...
```

A troca de prefixo só é autorizada se o gate confirmar os subpaths; se não, parar antes do script. Adaptar chamadas somente conforme assinaturas verificadas. `CLAUDE.md`: atualizar tabela, exemplos de imports e padrão Go **somente após** o código compilar/testar, mantendo as seções referentes ao hackathon inalteradas. Verificar condição de arquivo ignorado antes de propor versionamento.

**Esperado:** `go list -m all` sem módulo Coinbase antigo; Go exato suportado, sem download silencioso de toolchain, comportamento x402 v2 preservado.

### 4.2 — Dependências Go em batches e teste real 402

**Target:** backend. **Diretório:** G. **Responsável:** expertise Go + QA. **Arquivos:** `go.mod`, `go.sum`, `src/app.go`, `src/app_test.go` e novo `src/sdk_contract_test.go`.

Batch framework/testes:

```bash
GOTOOLCHAIN=local go get github.com/gin-gonic/gin@v1.12.0 github.com/stretchr/testify@v1.12.1
GOTOOLCHAIN=local go mod tidy
GOTOOLCHAIN=local go test -race -count=1 ./src/...
GOTOOLCHAIN=local go vet ./...
```

Batch AI:

```bash
GOTOOLCHAIN=local go get google.golang.org/genai@v1.77.0
GOTOOLCHAIN=local go mod tidy
GOTOOLCHAIN=local go doc google.golang.org/genai.ClientConfig
GOTOOLCHAIN=local go doc google.golang.org/genai.Models.GenerateContent
GOTOOLCHAIN=local go test -race -count=1 ./src/...
```

Preservar modelo/prompt/timeout/formato `AdviceResponse`. Só adaptar API identificada. godotenv1.5.1 já atual no snapshot, não alterar por ruído.

Melhorar fixture existente: passar `*testing.T` a `createTestApp`, usar `t.Cleanup(server.Close)`, conferir campos reais `/supported` esperados pelo SDK novo. Assert do header deve usar `assert.True` para expressão booleana e adicionalmente decodificar `PAYMENT-REQUIRED` conforme contrato oficial v2. Não aceitar header de outro protocolo como substituto de v2. Testes `GET /`, `/health` e `POST /advice` sem prova não chamam Gemini; adicionar prova inválida e confirmar handler não executado. `src/sdk_contract_test.go` cobre o middleware real contra HTTP local e falha de supported, não emulação manual do servidor.

Para indiretas, usar `GOTOOLCHAIN=local go mod graph`, `GOTOOLCHAIN=local go mod why -m golang.org/x/crypto`, `GOTOOLCHAIN=local go mod why -m golang.org/x/net`, `GOTOOLCHAIN=local go mod why -m github.com/ethereum/go-ethereum`, e os intervalos corrigidos do OSV local. Atualizar o pai correspondente primeiro, depois somente indiretas compatíveis necessárias com versão explícita; registrar qualquer mudança na seleção mínima. Não promover toda árvore com `-u`. Na validação final rodar govulncheck **pinado** em ambiente de ferramentas e diferenciar símbolos alcançáveis/stdlib/dependências não utilizadas; não executar scanner antigo `@latest` nesta tarefa.

**Esperado:** testes/race/vet verdes, nenhuma dependência conhecida afetada sem classificação de alcance e decisão registrada. Sem “OSV zero logo seguro” baseado apenas no pacote direto.

### 4.3 — Docker Go e gate de TinyGo/Workers

**Target:** shared. **Diretório:** G. **Responsável:** expertise Go/DevOps. **Arquivos:** `deploy/docker/Dockerfile`, `Makefile`, `deploy/cloudflare/worker.go`, `wrangler.toml`, `README.md`, `go.mod`, `go.sum`.

Docker: substituir Go1.23 por Go1.26.11+digest aprovado, `ENV GOTOOLCHAIN=local` no builder; runtime Alpine suportado exato+digest, CA certificates disponíveis. Usar `go mod download` e `go mod verify`, `go build -trimpath -o main deploy/standalone/main.go`. Preservar output/CMD. Não usar o binário existente `vulcan-logic-api` como prova de build; não apagá-lo por ser arquivo desconhecido.

```bash
GOTOOLCHAIN=local go mod verify
GOTOOLCHAIN=local go build -o /tmp/opencode/paywall-dependency-execution/vulcan-standalone deploy/standalone/main.go
docker build --pull -f deploy/docker/Dockerfile -t dependency-check/vulcan:phase4 .
```

Workers em batch separado:

```bash
GOTOOLCHAIN=local go get github.com/syumai/workers@v0.36.0
GOTOOLCHAIN=local go mod tidy
tinygo version
make build-wasm
```

**Gate R4b:** verificar release TinyGo com suporte à toolchain/stdlib exigida pelo SDK; TinyGo não está no host. Não supor que compilação Go nativa prova WASM. Se a combinação não compilar, registrar SDK/Go/TinyGo e erro exato, manter fase bloqueada e pedir decisão; não remover adapter, não baixar SDK para versão insegura silenciosamente. Wrangler Go atualmente é invocado via npx sem versão local: usar binário Wrangler pinado de D pelo caminho absoluto abaixo:

```bash
/home/fabricio/kobaru/api-paywall-cookbook/examples/nodejs/deep-thought-api/node_modules/.bin/wrangler deploy --dry-run --outdir /tmp/opencode/paywall-dependency-execution/vulcan-worker
```

Documentar a ferramenta compartilhada ou decidir por dependência dev local em gate específico, não criar novo package.json implícito. Manter `compatibility_date` até revisão de runtime local. **Revisão R4:** standalone, Docker e WASM/local precisam evidência separada; Workers bloqueado não é “fase concluída”.

## Fase 5 — Rust, MSRV e árvore transitiva

### 5.1 — Toolchain/Docker reprodutíveis antes de resolver crates

**Target:** shared/backend. **Diretório:** O. **Responsável:** expertise Rust + DevOps. **Arquivos:** `rust-toolchain.toml`, `Cargo.toml`, `deploy/docker/Dockerfile`, `README.md`.

Usar a toolchain stable exata aprovada em 1.2, >=1.89, e MSRV compatível com a árvore nova. Não manter Rust1.75/README1.70 como promessa. Substituir builder e Alpine3.19 por tags suportadas+digests aprovados. Remover cache com dummy source/`|| true` para que erros não sejam escondidos; inicialmente preferir build multi-stage simples e verdadeiro a cache opaco. Preservar `standalone`, porta e envs.

```bash
rustc --version
cargo --version
cargo metadata --locked --format-version 1 > /tmp/opencode/paywall-dependency-execution/rust-before-metadata.json
cargo tree --locked -e features > /tmp/opencode/paywall-dependency-execution/rust-before-features.txt
cargo test --locked
```

**Gate:** metadata MSRV e Cargo.lock v4 lidos sem regeneração; registrar features TLS default do reqwest e bibliotecas necessárias. Para manter TLS nativo em Alpine instalar `pkgconf`/`openssl-dev`/toolchain C no builder e `libssl`/`libcrypto` compatíveis no runner conforme pacotes efetivos da versão Alpine escolhida; confirmar via `ldd`, não presumir link estático. Trocar para rustls requer decisão explícita e teste HTTPS, não é limpeza automática.

### 5.2 — Atualizar crates com pais identificados e limites de correção

**Target:** backend. **Diretório:** O. **Responsável:** expertise Rust. **Arquivos:** `Cargo.toml`, `Cargo.lock`; adaptar somente usos afetados em `src/x402/http.rs`, `src/x402/middleware.rs`, `src/x402/types.rs`, `src/api/mod.rs`, `src/babel/{address,base29,mod,permutation}.rs`, `deploy/standalone/main.rs`.

```bash
cargo tree --locked -i actix-http
cargo tree --locked -i h2@0.3.27
cargo tree --locked -i h2@0.4.13
cargo tree --locked -i openssl
cargo tree --locked -i rustls
cargo tree --locked -i zstd-safe
```

Cada comando é da árvore antiga; se crate/versão já não existir na execução posterior, usar `cargo tree --locked` para achar pacote atual e registrar ausência como resolução, não falha de aplicação.

Batch inicial explícito:

```bash
cargo update -p actix-web --precise 4.19.0
cargo update -p actix-rt --precise 2.15.0
cargo update -p tokio --precise 1.54.1
cargo test --locked
cargo build --locked --release --bin standalone
```

Resolver indiretas **por pacote** usando intervalos corrigidos de `/tmp/opencode/paywall-dependency-audit/osv-details.json`; registrar versões escolhidas antes dos comandos `cargo update -p PACOTE --precise VERSAO`. Os argumentos não são dados fictícios para copiar: a inspeção abaixo produz a lista concreta de candidatos e um gate antes de aplicar.

```bash
python3 - <<'PY'
import json
from pathlib import Path
d=json.loads(Path('/tmp/opencode/paywall-dependency-audit/osv-details.json').read_text())
names={'actix-http','actix-web','bytes','h2','openssl','rustls','rustls-webpki','time','tokio','zstd','zstd-safe','zstd-sys','rand','pin-utils'}
for key,adv in sorted(d.items()):
 for a in adv.get('affected',[]):
  p=a.get('package',{})
  if p.get('ecosystem')!='crates.io' or p.get('name') not in names: continue
  fixed=[e['fixed'] for rr in a.get('ranges',[]) for e in rr.get('events',[]) if 'fixed' in e]
  print(p['name'],key,'fixed=',','.join(fixed) or 'sem correção registrada',
        'informational=',a.get('database_specific',{}).get('informational'))
PY
```

**Gate R5a:** tabela pacote → pai → features/alcance → versão candidata disponível → correções contempladas. Exigir pelo menos actix-http >=3.20.3, Actix>=4.18.2 (alvo4.19), tokio1.54.1, openssl>=0.10.80 se presente, zstd>=0.13.4 e zstd-safe>=7.4.0 nas famílias atuais. Verificar também bytes/time/rustls/webpki/h2/rand, não só esses mínimos. `pin-utils` é aviso de manutenção, não CVE corrigível inventando versão. `zstd-sys` advisory wasm32 não implica alcance nativo, mas registrar target/features e atualizar via pai quando compatível.

Se o pai bloquear uma versão corrigida, não forçar dependência duplicada e declarar sucesso. Investigar a próxima família no batch 5.3. Após cada grupo transitivo: `cargo test --locked`, `cargo build --locked --release --bin standalone`, `cargo tree --locked -d`. Revisar diff de Cargo.lock, não apenas exit code.

### 5.3 — Gate reqwest/h2, majors opcionais e contratos Rust

**Target:** backend. **Diretório:** O. **Responsável:** expertise Rust + QA. **Arquivos:** `Cargo.toml`, `Cargo.lock`, `src/x402/http.rs`, `src/x402/middleware.rs`; novo `tests/x402_contract.rs`, fixtures `tests/fixtures/supported-v2.json`; `README.md`.

Consultar a árvore e releases de reqwest0.12 para saber se **todos** os caminhos h2 afetados são corrigíveis nessa família. Se forem, escolher versão0.12 corrigida exata e registrar; não fazer major desnecessária. Se não forem, aprovar reqwest0.13.5 e inspecionar APIs/features reais:

```bash
cargo info reqwest@0.13.5
rg -n 'reqwest|Client::builder|timeout|header|json|error_for_status|status' src/x402/http.rs
```

Depois de aprovar, editar apenas versão/features necessárias em Cargo.toml, `cargo update -p reqwest --precise 0.13.5`, `cargo check --locked --all-targets`, `cargo test --locked`. Ler fontes/release notes oficiais para mudanças em TLS/proxy/HTTP; não desligar TLS validation nem mudar contrato verify/settle.

Majors opcionais independentes: `num-bigint 0.4→0.5.1` e `base64 0.22→0.23.1`. Inspecionar guias e usos em `src/babel/` e `src/x402/`, promover somente após gate específico; executar testes determinísticos e roundtrip existentes a cada uma. Se adiar, justificar na matriz final. Outras diretas na faixa atual podem usar candidatos do registry snapshot, com atualização pontual e teste (serde1.0.229, serde_json1.0.154, futures-util0.3.34, env_logger0.11.11, log0.4.35, thiserror2.0.21, num-integer0.1.47, num-traits0.2.19, dotenvy0.15.7).

Em `tests/x402_contract.rs`, testar app Actix real e facilitador loopback, aproveitando tipos v2 de `src/x402/types.rs`: `/` e `/health` grátis, `/search` pago 402 sem assinatura; payload/cabeçalhos x402Version2, assinatura inválida não atinge negócio, verify/settle local e ausência de settle após handler falhar; passthrough configurado mantém comportamento anterior. Não executar chamadas do Rust gateway externo. Testes determinísticos Babel devem manter endereços/roundtrips e normalização.

```bash
cargo fmt --check
cargo clippy --locked --all-targets -- -D warnings
cargo test --locked
cargo build --locked --release --bin standalone
docker build --pull -f deploy/docker/Dockerfile -t dependency-check/oracle:phase5 .
docker run --rm --network none --entrypoint sh dependency-check/oracle:phase5 -c 'ldd /app/oracle-of-babel'
```

Se clippy já falhava no baseline, registrar delta e corrigir somente warnings relacionados; não converter manutenção de deps em refatoração geral. `ldd` pode indicar binário estático ou libs resolvidas; não pode haver `not found`. **Revisão R5:** lock final, MSRV, TLS/compressão, contratos e imagem aprovados juntos.

## Fase 6 — Python: fonte única, lock e migrações controladas

### 6.1 — Unificar requisitos e separar runtime/dev sem ainda presumir upgrades

**Target:** backend/shared. **Diretório:** P. **Responsável:** expertise Python. **Arquivos:** `pyproject.toml`, novo `uv.lock`, `requirements.txt`, nova `.python-version`, `README.md`, `tests/README.md`.

Decisão: `pyproject.toml` é a fonte de requisitos; `uv.lock` contém versões/hashes resolvidos; `requirements.txt` vira export automático **runtime**, não segundo manifesto editável. Manter `[project.optional-dependencies].dev` como extra existente e usar `--extra dev` no dev; não misturar extra e dependency-group de mesmo nome. Adicionar `pytest-cov` ao extra, mover `python-dotenv`/`httpx` para runtime, manter multipart no runtime e alinhar ambos os meios de instalação. Não mudar empacotamento/entrypoint sem demonstrar necessidade.

Script mecânico em P preserva mínimos existentes para a primeira resolução; suas versões **não são promessa de correção**:

```bash
python3 - <<'PY'
from pathlib import Path
import re, tomllib
p=Path('pyproject.toml'); text=p.read_text()
data=tomllib.loads(text)
runtime=list(data['project']['dependencies'])
dev=list(data['project'].get('optional-dependencies',{}).get('dev',[]))
def name(s): return re.split(r'[<>=!~\[; ]',s,maxsplit=1)[0].lower().replace('_','-')
for dep in dev:
 if name(dep) in {'python-dotenv','httpx'} and not any(name(x)==name(dep) for x in runtime):runtime.append(dep)
dev=[x for x in dev if name(x) not in {'python-dotenv','httpx'}]
if not any(name(x)=='pytest-cov' for x in dev):dev.append('pytest-cov>=4.1.0')
def block(items):return '[\n'+''.join('    '+repr(x).replace("'",'"')+',\n' for x in items)+']'
text,n=re.subn(r'(?ms)^dependencies\s*=\s*\[.*?^\]',lambda m:'dependencies = '+block(runtime),text,count=1)
assert n==1
text,n=re.subn(r'(?ms)^(\[project\.optional-dependencies\]\s*\n)dev\s*=\s*\[.*?^\]',lambda m:m.group(1)+'dev = '+block(dev),text,count=1)
assert n==1
tomllib.loads(text)
p.write_text(text)
PY
uv --version
uv lock --python 3.12
uv sync --locked --python 3.12 --extra dev --no-install-project
uv pip check
uv export --locked --no-dev --no-emit-project --format requirements-txt --output-file requirements.txt
```

Usar a versão uv exata aprovada; `--no-install-project` evita que o layout atual de setuptools/entrypoint seja alterado por acidente. `uv export` sem `--extra dev` não inclui extra dev. Validar `uv pip check` contra a venv do projeto (nenhuma `VIRTUAL_ENV` externa ativa). Primeira resolução pode escolher versões recentes pelos `>=`; registrar isso como decisão explícita, não como atualização de algo instalado que não conhecemos. Se os saltos já ocorrerem, tratar os testes/revisões de 6.3 como obrigatórios antes de aceitar o lock; não dizer que 6.1 é semanticamente neutra.

**Esperado:** runtime contém dotenv/httpx/multipart; export com hashes não contém pytest/pytest-asyncio/pytest-cov como dependência direta. Lock novo revisado; não misturar pacotes Python3.15. **Gate R6a:** fonte única e versões efetivamente resolvidas documentadas antes de comparar segurança.

### 6.2 — Eliminar falso positivo dos testes e inspecionar SDKs instalados

**Target:** backend. **Diretório:** P. **Responsável:** QA + expertise Python. **Arquivos:** `tests/conftest.py`, `tests/integration/test_api.py`, novo `tests/integration/test_payment_contract.py`, `tests/unit/test_config.py`, `src/app.py` somente se API verificada exigir ajuste.

```bash
rg -n 'except|FastAPI\(|minimal_app|create_app|skip|supported|register|monkeypatch' tests/conftest.py tests/integration/test_api.py src/app.py
PYTHONPATH=src uv run --no-sync python - <<'PY'
import inspect
from importlib.metadata import version
from x402.http import HTTPFacilitatorClient, FacilitatorConfig, PaymentOption
from x402.http.middleware.fastapi import PaymentMiddlewareASGI
from x402.http.types import RouteConfig
from x402.server import x402ResourceServer
from x402.mechanisms.evm.exact import ExactEvmServerScheme
for package in ['x402','fastapi','starlette','httpx','google-genai','pydantic']:
 print(package,version(package))
for obj in [HTTPFacilitatorClient,FacilitatorConfig,PaymentOption,PaymentMiddlewareASGI,RouteConfig,x402ResourceServer,ExactEvmServerScheme]:
 print(obj.__name__,inspect.signature(obj),inspect.getfile(obj))
PY
```

**Gate:** confirmar imports da versão resolvida e hooks reais; não atualizar nomes do `CLAUDE.md` por suposição. P usa registro customizado de asset via `x402.mechanisms.evm.utils`; verificar API efetiva antes de adaptá-lo.

Retirar fallback de app mínima da fixture: falha de `create_app` deve falhar teste, não gerar outra API. Simular metadata `/supported`, verify/settle e Google no limite HTTP/cliente. Usar TestClient com lifespan correto. `GET /`, `/health`, `/docs`, CORS e 402 de `/restore` devem exercitar app/middleware reais. Novos testes: sem assinatura não chama OpenCV/Gemini; prova inválida não processa; falha de metadata reproduz comportamento existente; chamada de sucesso local mockada entrega formato/metadata corretos e não cobra gateway. Não remover testes nem acrescentar skips para passar.

```bash
PYTHONPATH=src uv run --no-sync pytest --collect-only -q
PYTHONPATH=src uv run --no-sync pytest tests/unit -ra
PYTHONPATH=src uv run --no-sync pytest tests/integration -ra
```

Executar offline com fixture loopback no mesmo container, tal como regra 1.3. **Esperado:** app real em todas as integrações, zero fallback, sem pagamento/AI externa; contagens/skips reportados.

### 6.3 — Atualizações Python em batches com versões explícitas

**Target:** backend. **Diretório:** P. **Responsável:** expertise Python/imagem + QA. **Arquivos:** `pyproject.toml`, `uv.lock`, `requirements.txt`, `src/app.py`, `src/services/gemini_restorer.py`, `src/services/opencv_processor.py`, `tests/unit/{test_config,test_gemini_restorer,test_opencv_processor}.py`, testes de integração da tarefa6.2.

Antes de cada batch, comparar versões resolvidas em 6.1; se já estiver no alvo, não refazer upgrade, apenas validar contrato. Usar requisitos exatos para tornar intenção explícita; uv mantém hashes transitivos. Não atualizar bibliotecas uma a uma ignorando conflitos de extras x402/FastAPI.

**Batch A — servidor + x402 (coupled):**

```bash
uv add --no-sync 'x402[fastapi,evm]==2.27.0' 'fastapi==0.162.4' 'uvicorn[standard]==0.54.0' 'pydantic==2.14.3' 'httpx==0.28.1' 'python-multipart==0.0.33' 'python-dotenv==1.2.4' 'typing-extensions==4.16.0'
uv sync --locked --python 3.12 --extra dev --no-install-project
uv pip check
PYTHONPATH=src uv run --no-sync pytest tests/unit/test_config.py tests/integration -ra
```

**Gate de resolução:** conferir Starlette>=1.3.1/extra FastAPI exigidos pelo x402 novo, API de PaymentMiddlewareASGI/registro EVM e SDK real como 6.2. Se houver conflito upstream com FastAPI/Starlette, **parar**, registrar solver, não `--no-deps`, não downgrade silencioso e não novo middleware manual.

**Batch B — imagem:**

```bash
uv add --no-sync 'Pillow==13.0.0' 'numpy==2.5.4' 'opencv-python==5.0.0.93'
uv sync --locked --python 3.12 --extra dev --no-install-project
uv pip check
PYTHONPATH=src uv run --no-sync pytest tests/unit/test_opencv_processor.py -ra
```

Inspecionar APIs/ABI e mudanças OpenCV4→5/Pillow10→13/NumPy1→2 conforme versões reais anteriores. Garantir JPEG/PNG/grayscale, perspectiva, denoise, dimensões, entrada vazia/inválida e limites. Comparar invariantes de pixels/contraste e fixtures existentes; não exigir igualdade binária de JPEG entre bibliotecas. Não trocar assets históricos nem adicionar resultado AI real. Opção headless só em decisão separada por razão concreta de imagem/deps, não como condição de conclusão.

**Batch C — Google e testes:**

```bash
uv add --no-sync 'google-genai==3.0.0'
uv add --optional dev --no-sync 'pytest==9.2.0' 'pytest-asyncio==1.4.1.post1' 'pytest-cov==7.1.0'
uv sync --locked --python 3.12 --extra dev --no-install-project
PYTHONPATH=src uv run --no-sync python - <<'PY'
import inspect
from google import genai
from google.genai import types
print(inspect.signature(genai.Client))
print(inspect.getfile(genai.Client))
print(inspect.getfile(types.Part))
PY
PYTHONPATH=src uv run --no-sync pytest tests/unit/test_gemini_restorer.py -ra
PYTHONPATH=src uv run --no-sync pytest --cov=src --cov-report=term-missing -ra
uv export --locked --no-dev --no-emit-project --format requirements-txt --output-file requirements.txt
```

**Gate:** inspecionar assinatura/retorno real de `generate_content`, `Part.as_image`, imagens inline e metadata antes de adaptar GeminiRestorer. google-genai3 pode usar httpx2 internamente; não reclassificar/remover httpx utilizado pela app. Ajustar pytest-asyncio/lifespans conforme migração oficial, sem desligar strict markers/erro warnings em bloco. Se warning antigo for inevitável, filtrar somente warning específico justificado, não mascarar regressões novas.

**Esperado:** todos os batches aprovados, lock+export reproduzíveis, OpenCV/Google retornam contratos existentes com mocks locais. Não declarar nenhum mínimo antigo como instalado/resolvido.

### 6.4 — Docker Python somente produção e smoke offline

**Target:** shared. **Diretório:** P. **Responsável:** DevOps + expertise Python. **Arquivos:** `deploy/docker/Dockerfile`, `requirements.txt`, `README.md`, `tests/README.md`, `.python-version`.

Manter Python3.12 e libs OpenCV necessárias. Fixar base por tag+digest aprovado. Builder instala requirements runtime exportado com hashes: `pip install --require-hashes --prefix=/install --no-cache-dir -r requirements.txt`. Se alguma dependência não tiver wheel suportada, investigar build ABI e hashes em gate, não remover `--require-hashes` silenciosamente. Stage final recebe somente runtime, `src/`, `deploy/standalone/`; não copiar `.venv`, `.env`, testes nem ferramental. Não alterar entrypoint/factory por conveniência do uv.

```bash
docker build --pull -f deploy/docker/Dockerfile -t dependency-check/photo:phase6 .
docker run --rm --network none --entrypoint python dependency-check/photo:phase6 -c 'import cv2,numpy,PIL,httpx,dotenv,x402; print("runtime imports OK")'
docker run --rm --network none --entrypoint python dependency-check/photo:phase6 -c 'import importlib.util; assert importlib.util.find_spec("pytest") is None; assert importlib.util.find_spec("pytest_cov") is None; print("dev dependencies absent")'
```

Smoke da aplicação real requer fixture local de supported e chave Google dummy; executá-lo com a harness de 6.2 sem egress. Não iniciar imagem com FACILITATOR_URL default público “só para health”. README passa a ensinar `uv sync --locked --extra dev --no-install-project`, `PYTHONPATH=src uv run --no-sync pytest` e instalação pip de prod via export/hash; remover orientação de atualizar deps soltas para reproduzir ambiente. **Revisão R6:** runtime limpo, processamento/402 reais e sem fallback, lock com resolução e conflitos registrados.

## Fase 7 — Automação opcional e validação de entrega

### 7.1 — Runner explícito de validação offline por projeto

**Target:** shared. **Diretório:** `R`. **Responsável:** general/DevOps + QA. **Arquivo futuro:** `scripts/dependencies/verify.sh`. Não há CI existente em `.github/` no estado inspecionado; não presumir convenções do repositório.

Criar o script completo abaixo após fases anteriores. Ele valida ferramentas já instaladas, não instala, atualiza ou faz pagamentos. Seu uso pressupõe sandbox **sem egress de aplicação**, porque mocks incorretos devem falhar por rede bloqueada, não gerar cobranças. Não faz descoberta recursiva: allowlist literal e casos fechados.

```bash
#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../.." && pwd)"
case "${1:-}" in
  deep-thought)
    cd "$ROOT/examples/nodejs/deep-thought-api"
    npm run typecheck
    npm run build
    npm test
    ;;
  extract-wisdom)
    cd "$ROOT/examples/nodejs/extract-wisdom-api"
    npm run typecheck
    npm run build
    npm test
    ;;
  test-agent)
    cd "$ROOT/tools/007-test-agent"
    npm run typecheck
    npm test
    npm run test:coverage
    ;;
  socratic-mentor)
    cd "$ROOT/examples/bun/socratic-mentor-api"
    bun run typecheck
    for file in ai app history ledger pricing state x402-contract; do
      bun test "test/$file.test.ts"
    done
    bun test
    ;;
  vulcan-logic)
    cd "$ROOT/examples/go/vulcan-logic-api"
    export GOTOOLCHAIN=local
    go mod verify
    go test -race -count=1 ./...
    go vet ./...
    go build -o "${TMPDIR:-/tmp/opencode}/vulcan-logic-dependency-check" deploy/standalone/main.go
    ;;
  oracle-of-babel)
    cd "$ROOT/examples/rust/oracle-of-babel"
    cargo fmt --check
    cargo clippy --locked --all-targets -- -D warnings
    cargo test --locked
    cargo build --locked --release --bin standalone
    ;;
  photo-restoration)
    cd "$ROOT/examples/python/photo-restoration-api"
    uv lock --check
    uv pip check
    PYTHONPATH=src uv run --no-sync pytest --cov=src --cov-report=term-missing -ra
    ;;
  *)
    echo 'Uso: bash scripts/dependencies/verify.sh {deep-thought|extract-wisdom|test-agent|socratic-mentor|vulcan-logic|oracle-of-babel|photo-restoration}' >&2
    exit 2
    ;;
esac
```

Verificação: `bash -n scripts/dependencies/verify.sh`; `bash scripts/dependencies/verify.sh unknown` deve sair2 sem executar projeto. Executar as sete opções individualmente em runners isolados com respectivos diretórios preparados e dependências frozen. O script não é atestado completo: imagens, Workers, scans finais e smoke 402 da app são gates adicionais.

CI opcional: criar `.github/workflows/dependency-validation.yml` **somente após aprovação** de plataforma/custos. Usar matriz com os sete caminhos explícitos, toolchains pinadas, ações por SHA aprovado, install frozen (`npm ci`, `bun install --frozen-lockfile`, Go mod verify, cargo --locked, uv --locked), testes offline e nenhum secret de produção. Não usar `find`, glob de package.json na raiz, workspaces gerais ou matriz que descubra hackathon. Preparação de deps tem rede registry; execução bloqueia egress, permite loopback local. O YAML completo depende do runner/forma de isolamento aprovados: não criar arquivo com passos fictícios ou job verde por `continue-on-error`.

**Gate adicional de Compose/deploy local:** arquivos de leitura exatos D/E/G/P/O `deploy/docker/docker-compose.yml`. Os de E/G fixam gateway público e carregam `.env`; o de P também carrega `.env`; O inicia sem pagamentos por padrão. Não executar `docker compose up` diretamente. Validar estrutura com `docker compose -f deploy/docker/docker-compose.yml config --no-env-resolution --no-interpolate` em cada diretório, conforme suporte do plugin instalado, sem imprimir env resolvido. Se exigir env_file existente ou flag indisponível, usar cópia temporária do Compose e env dummy em `/tmp/opencode/paywall-dependency-execution/`, nunca criar/sobrescrever `.env` real. Para smoke de container, criar harness temporária explícita com rede interna, facilitator fixture no mesmo namespace e valores dummy; não montar Compose padrão como prova de ausência de tráfego. Imagens D/E/G/P/O precisam passar `/` (e `/health` onde existente) e 402 com pagamentos habilitados na configuração local; O passthrough sozinho não valida x402. A harness e seus comandos reais passam por revisão QA antes de serem usados/levados à CI; não há código fictício de fixture neste plano.

**Esperado:** runner fechado recusa projeto desconhecido, sete ambientes verificáveis, documentação do comando real e nenhum pagamento.

### 7.2 — Conferência de dependências, docs e segurança da árvore final

**Target:** shared. **Diretório:** `R` e cada projeto listado. **Responsável:** general + expertise segurança/de linguagem. **Arquivos:** `docs/plans/2026-11-10-dependency-updates-status.md`, READMEs D/E/B/G/P/O/T, `README.md` raiz (somente pré-requisitos dos exemplos principais), `CLAUDE.md` local condicional; manifests/locks pertinentes.

1. Produzir matriz final **para toda dependência direta**: manifesto inicial, lock inicial/ausente, alvo, lock final, major adiada/mantida e motivo. Incluir dev deps, peers obrigatórios, build tools e runtimes, não só pacotes com alertas. TypeScript5, dotenv major atual, Rust/Scure majors opcionais não são “esquecidos”: registrar decisão.
2. Checar locks sem re-resolver: D/E/T `npm ci --no-audit --no-fund`, `npm ls --all`; B `bun install --frozen-lockfile`; G `GOTOOLCHAIN=local go mod verify`; O `cargo metadata --locked --format-version 1`; P `uv lock --check`, `uv sync --locked --python 3.12 --extra dev --no-install-project`. Depois de instalar, rodar testes isolados da 7.1. Sincronização frozen não deve modificar locks; comparar diff antes/depois.
3. Só agora auditar **árvores novas** para verificar correção, sem repetir a auditoria antiga: npm completo e `--omit=dev` por D/E/T; Bun/Go/Rust/Python via lock final e ferramentas aprovadas/pinadas. Não chamar scanner que faz descoberta na raiz; apontar lock/projeto explicitamente. Não usar script antigo da auditoria sem inspecionar se ele inclui hackathon. Se scanners não estiverem provisionados/pinados, este item fica bloqueado, não usar `npx ...@latest`.
4. Npm final por D/E/T, no respectivo diretório:

```bash
mkdir -p "/tmp/opencode/paywall-dependency-execution/$(basename "$PWD")"
set +e
npm audit --json > "/tmp/opencode/paywall-dependency-execution/$(basename "$PWD")/npm-final-all.json"
all_code=$?
npm audit --omit=dev --json > "/tmp/opencode/paywall-dependency-execution/$(basename "$PWD")/npm-final-prod.json"
prod_code=$?
set -e
printf 'audit all exit=%s; audit prod exit=%s\n' "$all_code" "$prod_code"
```

O bloco cria diretório de evidência **separado por projeto** para não sobrescrever. Exit code não zero com JSON válido indica achados, não necessariamente falha de ferramenta; guardar código e relatório sem mascarar. npm faz requisição ao registry para auditoria, não roda a app; executar fora da etapa de testes offline. Não usar relatórios npm para B. Validar indiretas como vite/rollup/postcss/ws/flatted/picomatch/source-map-js; não assumir que Vitest4.1.12 limpa automaticamente tudo.
5. Govulncheck de G em toolchain1.26.11 deve classificar alcance de símbolos e stdlib; RustSec/OSV de O deve distinguir avisos unmaintained/features/targets. P somente auditar versões resolvidas de `uv.lock`, nunca mínimos declarados. Todas as exceções precisam justificativa, evidência de alcance, prazo e aprovação; sem “zero vulnerabilidades” se só houve consulta de pacotes diretos.
6. READMEs mostram ferramentas pinadas/frozen, tipos de smoke, nenhuma orientação de Node18/20, Go1.23 ou Rust1.70 como compatibilidade suportada. `CLAUDE.md` só recebe imports/padrão SDK confirmados nas fases anteriores. Não editar seções/instruções do hackathon. Se não versionado, reportar atualização local e pedir decisão de distribuição separada; não forçar add.

**Esperado:** cobertura de revisão de todos os diretos, segurança pós-migração mensurada corretamente, nenhuma dependência vulnerável conhecida sem tratamento/aprovação. **Gate R7a:** humanos revisam risco residual e documentação antes de chamar atualização concluída.

### 7.3 — Renovate opcional com exclusão dupla do hackathon

**Target:** shared. **Diretório:** `R`. **Responsável:** DevOps/general. **Arquivo opcional novo:** `.github/renovate.json`. Renovate é preferido aqui por permitir allowlist de paths e exclusão explícita; não configurar Renovate e Dependabot simultaneamente.

Somente se usuário aprovar ativação do bot/integração, usar configuração abaixo e validar com versão do validador previamente aprovada. **Não ativar automerge.** O arquivo não dispara instalação por si só, mas ativar app/bot é ação externa que requer autorização.

```json
{
  "$schema": "https://docs.renovatebot.com/renovate-schema.json",
  "extends": ["config:recommended"],
  "includePaths": [
    "examples/nodejs/deep-thought-api/**",
    "examples/nodejs/extract-wisdom-api/**",
    "examples/bun/socratic-mentor-api/**",
    "examples/go/vulcan-logic-api/**",
    "examples/python/photo-restoration-api/**",
    "examples/rust/oracle-of-babel/**",
    "tools/007-test-agent/**"
  ],
  "ignorePaths": ["skale-hackaton/**"],
  "enabledManagers": ["npm", "gomod", "cargo", "pep621", "dockerfile"],
  "automerge": false,
  "lockFileMaintenance": {"enabled": true},
  "packageRules": [
    {
      "matchFileNames": ["skale-hackaton/**"],
      "enabled": false
    },
    {
      "matchPackageNames": ["@x402/*"],
      "groupName": "x402 SDK alinhado"
    },
    {
      "matchPackageNames": ["vitest", "@vitest/ui", "@vitest/coverage-v8"],
      "groupName": "Vitest e plugins alinhados"
    },
    {
      "matchPackageNames": ["ai", "@ai-sdk/google", "zod"],
      "matchFileNames": ["examples/bun/socratic-mentor-api/**"],
      "groupName": "Bun AI SDK provider e schema"
    },
    {
      "matchUpdateTypes": ["major"],
      "dependencyDashboardApproval": true
    }
  ]
}
```

**Gate do validador:** confirmar que a versão escolhida do Renovate trata `bun.lock` pelo manager de package.json e `uv.lock` via pep621, usando executáveis Bun/uv pinados. O nome do manager npm não autoriza usar npm para resolver B; é preciso comprovar no dry-run que mantém Bun como gerenciador e não recria package-lock.json. Ajustar managers somente conforme documentação real do validador, nunca editar automaticamente requirements exportado. Checar em dry-run discovery que só os sete diretórios são detectados; se o bot não suporta Bun/uv na versão escolhida, desativar o projeto correspondente e registrar bloqueio, sem bot concorrente implícito. A configuração é candidata, não alegação de validação já realizada.

Não usar preset/mecanismo externo capaz de ignorar essa exclusão sem revisar o dry-run. Dependabot é alternativa aprovada somente com sete entradas de diretório literal, nenhum `directory: /`, e Bun/uv suportados; não há necessidade de adicionar ambos.

**Esperado:** config validada e dry-run sem pacotes do hackathon, majors em aprovação, zero automerge. Se bot não aprovado, marcar “opcional não ativado”, não bloquear atualização das aplicações por isso.

### 7.4 — Aceite final e prova de ausência de alterações fora do escopo

**Target:** shared. **Diretório:** `R`. **Responsável:** QA/general + revisor humano. **Arquivos de saída:** `docs/plans/2026-11-10-dependency-updates-status.md`.

```bash
git diff --check
git diff --stat
python3 - <<'PY'
import subprocess
prefixes=(
 'examples/nodejs/deep-thought-api/', 'examples/nodejs/extract-wisdom-api/',
 'examples/bun/socratic-mentor-api/', 'examples/go/vulcan-logic-api/',
 'examples/python/photo-restoration-api/', 'examples/rust/oracle-of-babel/',
 'tools/007-test-agent/', 'docs/plans/', 'scripts/dependencies/',
 '.github/workflows/',
)
special={'README.md','CLAUDE.md','.github/renovate.json'}
raw=subprocess.check_output(['git','status','--porcelain=v1','--untracked-files=all','-z']).decode().split('\0')
i=0; bad=[]
while i<len(raw):
 row=raw[i]; i+=1
 if not row:continue
 status=row[:2]; path=row[3:]
 paths=[path]
 if 'R' in status or 'C' in status:
  paths.append(raw[i]); i+=1
 for p in paths:
  if p.startswith('skale-hackaton/') or not(p in special or p.startswith(prefixes)):
   bad.append(p)
assert not bad, f'Alterações fora da allowlist: {bad}'
print('Allowlist de alterações OK; nenhuma alteração versionada/nova no hackathon')
PY
```

Este teste só inspeciona nomes/status Git, não executa nem atualiza o diretório excluído. Comparar com snapshot1.1 para não atribuir trabalho prévio do usuário a esta execução. Arquivos ignorados não aparecem em git status: a política de runner com allowlist é a proteção principal contra tocá-los. Não executar ferramentas recursivas na raiz como prova de exclusão.

Checklist de aceite:

- [ ] Sete projetos revisados; hackathon intocado por atualizações, testes, formatação e bot.
- [ ] Node24, Bun/Go/Rust/Python/uv e imagens com pins/digests efetivos registrados; não há download automático escondendo mismatch Go.
- [ ] D/E/T npm ci; B frozen Bun e somente seu lock npm obsoleto removido; Go sums, Cargo.lock e uv.lock reproduzíveis.
- [ ] SDKs oficiais e frameworks preservados; imports/peers verificados na versão instalada.
- [ ] Sem endpoints novos, preços/modelos/redes alterados. E `/health` continua404; gratuitos reais continuam acessíveis.
- [ ] Smoke 402 real com SDK, fixture local e payload v2 para cada servidor; comportamento de saldo/assinaturas do Bun preservado.
- [ ] 007 testado sem carteira/pagamento/RPC real e mantendo EVM/SVM.
- [ ] Python usa app real sem fallback, processamento de imagem e Google mockados corretamente; runtime sem dev.
- [ ] Rust Babel determinístico, Actix/TLS/h2/compressão verificados; Docker sem erros de libs/MSRV.
- [ ] Docker D/E/G/P/O buildam; B/T não recebem Docker inventado. Smoke usa URL local de facilitator, nunca defaults públicos.
- [ ] Cloudflare D dry-run/local e Go TinyGo/WASM validados ou bloqueio explícito, não escondido como PASS.
- [ ] Auditoria final distingue árvores/aliases/dev/prod/alcance e nenhum risco residual não aprovado.
- [ ] Documentação e matriz de todas as dependências diretas atualizadas; automação opcional validada ou não ativada explicitamente.
- [ ] Nenhum deploy, pagamento, secret, dado de produção, commit ou mudança alheia.
- [ ] Revisão humana final aprova evidências e eventual adiamento; sem bloqueadores não declarados.

## 5. Recuperação não destrutiva e critérios de parada

Aplicar em **todas** as tarefas; backup1.1 não dá permissão de sobrescrever arquivos.

1. Antes de cada batch salvar diff e cópia dos arquivos exatos alterados em diretório novo `/tmp/opencode/paywall-dependency-execution/batch-ID-UTC/`. Registrar arquivos criados/removidos. Guardar manifests e locks **juntos**.
2. Falha de instalação/resolução: não apagar lock; salvar stderr, peers e versões. Executar `git diff --` dos caminhos do batch. Inspecionar API/constraint causadora; pedir decisão após três tentativas. Não suprimir peer/solver/MSRV/segurança.
3. Falha de teste pós-upgrade: reproduzir em runtime pinado, comparar baseline. Não “consertar” reduzindo casos, substituindo SDK real por mock ou usando app mínima Python. Voltar à inspeção do SDK e revisar plano antes de outra versão.
4. Para recuar sem perder trabalho: extrair backup para **novo diretório**, comparar arquivos com `diff -u`, construir patch inverso apenas dos hunks desta tarefa, revisar com humano e aplicar patch específico. Se houver edições concorrentes do usuário no mesmo hunk, parar. Nunca extrair tar sobre a árvore, `git checkout --`, `git restore` amplo, reset ou limpeza recursiva.
5. Para arquivo novo da tarefa, primeiro confirmar autoria/status; só então remover aquele arquivo específico com aprovação se necessário. Não remover bancos SQLite de B, binário Go preexistente, assets de P ou coverage preexistente de T para “limpar repo”.
6. Recuperação do lock npm B: recuperar cópia apenas em sandbox de comparação, não torná-lo fonte de resolução novamente. Se decisão por Bun único for revertida, precisa novo gate arquitetural e lock coerente, não reuso cego do obsoleto.
7. Se surgir alteração acidental no hackathon: **parar imediatamente**, registrar caminhos/comando, não rodar testes/auditorias nele e não reverter trabalho do usuário automaticamente. Propor reparação seletiva apenas das mudanças de autoria comprovada e pedir revisão.
8. Se uma migração exigir endpoint, framework, SDK terceiro, protocolo manual em linguagem com SDK, mudança de persistência ou chamadas externas reais: fora do design validado, interromper e solicitar autorização/replanejamento.
9. Se arquivos da auditoria em `/tmp/opencode` não estiverem disponíveis em outra sessão, recuperar evidências arquivadas da sessão original. Não inventar achados nem apresentar as versões do plano como estado atual de registry; nova coleta exige autorização específica, sem incluir hackathon.

## 6. Critério de conclusão deste planejamento

O plano está salvo e autoavaliado: escopo sete projetos, exclusão explícita, fases pequenas, caminhos/diretórios/responsáveis, scripts mecânicos completos, comandos/expectativas, gates de SDK sem APIs inventadas e recuperação seletiva. **Isso não significa que a atualização está executada ou validada.** A implementação só é concluída após o checklist7.4 com evidências e aprovação humana. O usuário aprovou iniciar somente a fase 1, de uma vez; fases 2–7 aguardam aprovação posterior.
