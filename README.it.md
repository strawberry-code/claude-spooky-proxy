[🇺🇸 English](README.md) | 🇮🇹 Italiano

<br>

![claude-spooky-proxy banner](assets/banner-spooky.gif)

<h1 align="center">claude-spooky-proxy</h1>

<p align="center">
  Un budget guardian locale per Claude Code — traccia i token, blocca la spesa eccessiva.
</p>

<p align="center">
  <a href="https://go.dev/"><img src="https://img.shields.io/badge/Go-1.21+-00ADD8?logo=go&logoColor=white" alt="Go 1.21+"></a>
  <img src="https://img.shields.io/badge/platform-macOS%20%7C%20Linux-lightgrey" alt="macOS | Linux">
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-blue" alt="MIT License"></a>
</p>

<br>

Se condividi un abbonamento **Claude Max** su più macchine, una sessione può esaurire silenziosamente la quota settimanale prima che tu passi all'altra macchina. spooky-proxy si frappone tra Claude Code e le API, legge l'utilizzo dei token direttamente dai file locali, e interrompe la connessione nel momento in cui superi il limite che ti sei imposto.

**Nessuna chiamata API. Nessuna credenziale di account. Tutto è già su disco.**

---

## Funzionalità

- **Tracking token a overhead zero** — legge `~/.claude/projects/**/*.jsonl`, nessuna richiesta upstream
- **3 finestre di budget rolling** — sessione (24h), weekly tutti i modelli (7d), weekly Sonnet (7d) — specchia `/usage` in Claude Code
- **Blocco automatico** — restituisce HTTP 429 quando una finestra supera la soglia configurata
- **Calibrazione** — inferisce i limiti assoluti della subscription dalle percentuali di `/usage` in un comando solo
- **Calibrazione congiunta a due macchine** — tiene conto correttamente dei token usati su una seconda macchina
- **Dashboard web** — barre di utilizzo live, slider budget, form di calibrazione su `http://localhost:8990`
- **Fail-open** — qualsiasi errore di scansione o configurazione lascia passare le richieste; non blocca mai permanentemente
- **Proxy trasparente** — compatibilità API completa: streaming, thinking, immagini, tutti i modelli

---

## Quick Start

```bash
# 1. Clona e compila
git clone https://github.com/ccavo001/claude-spooky-proxy
cd claude-spooky-proxy && make build

# 2. Punta Claude Code al proxy (aggiungi a ~/.zshrc)
export ANTHROPIC_BASE_URL=http://localhost:8990
export MACHINE_NAME=laptop

# 3. Avvia
source ~/.zshrc && MACHINE_NAME=laptop make run

# 4. Calibra — lancia /usage in Claude Code, poi:
curl -X POST "http://localhost:8990/calibrate?session_pct=22&weekly_pct=55&weekly_sonnet_pct=6"
```

Apri `http://localhost:8990` per la dashboard. Fatto — il budget enforcement è ora attivo.

---

## Indice

- [Come funziona](#come-funziona)
- [Installazione](#installazione)
- [Dashboard](#dashboard)
- [Calibrazione](#calibrazione)
  - [Macchina singola](#macchina-singola)
  - [Due macchine](#due-macchine-laptop--desktop)
- [Soglia budget](#soglia-budget)
- [Esecuzione come daemon](#esecuzione-come-daemon)
- [Quando ricalibrare](#quando-ricalibrare)
- [Troubleshooting](#troubleshooting)
- [Riferimento API](#riferimento-api)
- [Contributing](#contributing)
- [Licenza](#licenza)

---

## Come funziona

```
Claude Code ──► proxy :8990 ──────────────► api.anthropic.com
                    │
                    ▼
      ~/.claude/projects/**/*.jsonl
                    │
         (parsato ad ogni richiesta)
                    │
                    ▼
        ┌───────────────────────┐
        │  session  rolling 24h │
        │  weekly   rolling  7d │
        │  sonnet   rolling  7d │
        └───────────────────────┘
                    │
          se una finestra ≥ budget%
                    │
                    ▼
               HTTP 429
```

Il proxy legge i record JSONL scritti da Claude Code dopo ogni risposta — la stessa fonte dati che alimenta `/usage`. Nessuna API di subscription coinvolta.

Le finestre di budget corrispondono all'output di `/usage` in Claude Code:

| Finestra proxy | Label in `/usage` |
|---|---|
| `current_session` | Current session (rolling 24h) |
| `this_week` | Current week — all models (rolling 7d) |
| `this_week_sonnet` | Current week — Sonnet only (rolling 7d) |

---

## Installazione

**Prerequisiti:** Go 1.21+, Claude Code installato.

```bash
git clone https://github.com/ccavo001/claude-spooky-proxy
cd claude-spooky-proxy
make build          # binario nativo → builds/
make build-all      # macOS arm64 + amd64, Linux amd64
```

### Configurazione shell

Aggiungi a `~/.zshrc` o `~/.bashrc`:

```bash
export ANTHROPIC_BASE_URL=http://localhost:8990
export MACHINE_NAME=laptop        # un'etichetta descrittiva
```

```bash
source ~/.zshrc
```

### Avvio

```bash
MACHINE_NAME=laptop make run
```

```
spooky-proxy ready on :8990  machine=laptop
```

```bash
curl http://localhost:8990/health
# {"status":"ok"}
```

Claude Code funzionerà esattamente come prima — il proxy è completamente trasparente finché non viene raggiunto un limite di budget.

---

## Dashboard

Apri **`http://localhost:8990`** nel browser.

```
┌──────────────────────────────────────────┐
│  🕸 spooky-proxy [laptop]      ● online  │
├──────────────────────────────────────────┤
│  USAGE                                   │
│  Session (24h)      ████░░░░  42.1%      │
│  Week — all models  ██░░░░░░  18.3%      │
│  Week — Sonnet      █░░░░░░░   6.2%      │
├──────────────────────────────────────────┤
│  TOTALS   Today: 12M     All time: 340M  │
├──────────────────────────────────────────┤
│  TOKEN LOCALI (per calibrazione congiunta)│
│  Session 6.1M · Weekly 91M · Sonnet 18M  │
│  [Copia params]  [Copia curl]            │
├──────────────────────────────────────────┤
│  SOGLIA BUDGET  ────●──── 50%   [Salva]  │
├──────────────────────────────────────────┤
│  CALIBRATE  [form]           [Calibrate] │
└──────────────────────────────────────────┘
```

Le barre diventano **arancioni** all'80% della soglia, **rosse** quando il blocco è attivo. Aggiornamento automatico ogni 10 secondi.

La card **Token locali** è lo strumento chiave per la calibrazione congiunta:
- **Copia params** — copia `remote_session=X&remote_weekly=Y&remote_sonnet=Z` pronto da appendere a un curl sull'altra macchina
- **Copia curl** — copia un comando calibrate completo con i token di questa macchina già inseriti; sostituire solo i `__` con le percentuali di `/usage`

---

## Calibrazione

La calibrazione dice al proxy come appare il 100% della tua subscription in token assoluti. Va eseguita una sola volta per finestra di subscription, o quando `/stats` deriva significativamente da `/usage`.

> [!IMPORTANT]
> Calibra **immediatamente** dopo aver letto `/usage`. I token cambiano ad ogni richiesta — le due letture devono essere quasi simultanee.

### Macchina singola

Usala quando solo una macchina ha consumato token nel periodo corrente.

**Via dashboard** (consigliato): apri `http://localhost:8990`, lancia `/usage` in Claude Code, inserisci le tre percentuali nella card Calibrate.

**Via curl:**

```bash
# 1. In Claude Code:
#    /usage → annota le tre percentuali

# 2. Esegui subito:
curl -X POST "http://localhost:8990/calibrate?session_pct=22&weekly_pct=55&weekly_sonnet_pct=6"
```

```json
{
  "weekly_all": 513000000,
  "weekly_sonnet": 794000000,
  "session": 29000000,
  "budget_pct": 50,
  "calibrated_at": "2026-04-14T09:00:00Z"
}
```

I limiti vengono salvati in `~/.claude/spooky-proxy-limits.json`.

```bash
# Verifica
curl http://localhost:8990/stats | jq .usage_pct
```

### Due macchine (laptop + desktop)

`/usage` mostra l'utilizzo **combinato** della subscription su tutte le macchine, ma i file JSONL di ciascuna sono locali. Calibrare da una sola macchina sottostima il limite.

**Prerequisiti:** entrambi i proxy in esecuzione; l'altra macchina raggiungibile via rete locale o SSH.

> [!WARNING]
> Esegui i passi seguenti in sequenza senza interruzioni. I token cambiano ad ogni richiesta API.

#### Metodo A — dashboard (consigliato)

1. Sul **desktop**: apri `http://desktop:8990`, clicca **Copia curl** nella card Token locali
2. Sul **laptop**: incolla il comando, sostituisci `__` con le percentuali di `/usage`, premi invio
3. Copia i limiti sul desktop:
   ```bash
   scp ~/.claude/spooky-proxy-limits.json user@desktop:~/.claude/spooky-proxy-limits.json
   ```
4. Verifica su entrambe le macchine aprendo `http://localhost:8990`

#### Metodo B — curl manuale

```bash
# Step 1 — leggi i token del desktop
ssh user@desktop "curl -s http://localhost:8990/stats" | jq '{
  remote_session: .stats.current_session.total_tokens,
  remote_weekly:  .stats.this_week.total_tokens,
  remote_sonnet:  .stats.this_week_sonnet.total_tokens
}'
# → {"remote_session":5200000,"remote_weekly":98000000,"remote_sonnet":18000000}

# Step 2 — in Claude Code su qualsiasi macchina: /usage → annota le percentuali

# Step 3 — calibra sul laptop (somma entrambe le macchine)
curl -X POST "http://localhost:8990/calibrate?\
session_pct=22&weekly_pct=55&weekly_sonnet_pct=6&\
remote_session=5200000&remote_weekly=98000000&remote_sonnet=18000000"

# Step 4 — copia i limiti sul desktop
scp ~/.claude/spooky-proxy-limits.json user@desktop:~/.claude/spooky-proxy-limits.json

# Step 5 — verifica su entrambe
curl http://localhost:8990/stats | jq .usage_pct
```

Il proxy calcola: `limite_assoluto = (token_locali + token_remoti) / percentuale`

---

## Soglia budget

La soglia di default è **50%** — il proxy blocca a metà della subscription, lasciando l'altra metà alle altre macchine o come margine di sicurezza.

**Dashboard:** trascina lo slider nella card Soglia budget → Salva.

**curl:**
```bash
curl -X POST "http://localhost:8990/budget?pct=70"
```

Il valore è persistito in `~/.claude/spooky-proxy-limits.json` e sopravvive ai restart.

---

## Esecuzione come daemon

### macOS (launchd)

```bash
make build-darwin && make install-darwin
```

Imposta il tuo `MACHINE_NAME` nel plist installato:
```bash
nano ~/Library/LaunchAgents/com.claudeproxy.spooky.plist
```

```bash
launchctl load ~/Library/LaunchAgents/com.claudeproxy.spooky.plist

# Log live
tail -f ~/Library/Logs/claude-spooky-proxy/proxy.log
tail -f ~/Library/Logs/claude-spooky-proxy/error.log

# Riavvio
launchctl unload ~/Library/LaunchAgents/com.claudeproxy.spooky.plist
launchctl load   ~/Library/LaunchAgents/com.claudeproxy.spooky.plist
```

### Linux (systemd)

```bash
make build-linux && sudo make install-linux
```

Modifica il service file per impostare il tuo username (il proxy deve leggere `~/.claude/`):
```bash
sudo nano /etc/systemd/system/claude-spooky-proxy.service
# → imposta User=tuousername

sudo nano /etc/claude-spooky-proxy/config.env
# → imposta MACHINE_NAME e CLAUDE_CONFIG_DIR=/home/tuousername/.claude
```

```bash
sudo systemctl start claude-spooky-proxy
sudo journalctl -u claude-spooky-proxy -f
```

---

## Quando ricalibrare

| Situazione | Azione |
|---|---|
| Primo avvio | Calibrazione singola o congiunta |
| Proxy aggiornato (nuovo build) | Riavvia → ricalibrare |
| `/stats` deriva molto da `/usage` | Ricalibrare |
| Reset finestra settimanale, una sola macchina | Calibrazione singola |
| Reset finestra settimanale, entrambe le macchine attive | Calibrazione congiunta |
| Anthropic modifica i limiti del piano | Ricalibrare |

> [!NOTE]
> È normale una discrepanza di 1–3 punti percentuali tra `/stats` e `/usage`. spooky-proxy usa finestre rolling strette, Claude Code usa finestre ancorate alla data di attivazione della subscription. Non impatta il budget enforcement.

---

## Troubleshooting

<details>
<summary><strong>Claude Code restituisce 429</strong></summary>

Il budget è stato superato su almeno una finestra. Controlla quale:

```bash
curl http://localhost:8990/stats | jq '{
  session:  .usage_pct.session,
  weekly:   .usage_pct.weekly_all,
  sonnet:   .usage_pct.weekly_sonnet
}'
```

Opzioni:
1. **Aspetta** — le finestre si azzerano automaticamente (session: ~24h, weekly: ~7d)
2. **Ricalibrare** se i limiti inferiti sembrano errati
3. **Bypass temporaneo** — ferma il proxy e `unset ANTHROPIC_BASE_URL`

</details>

<details>
<summary><strong>Il proxy blocca tutto con uso apparentemente basso</strong></summary>

La calibrazione potrebbe aver prodotto un limite sottostimato (es. calibrata quando solo una macchina aveva token, ma l'altra ne aveva usati molti). Ricalibrare con calibrazione congiunta.

```bash
curl http://localhost:8990/stats | jq '{token: .stats.this_week.total_tokens, limite: .limits.weekly_all}'
```

</details>

<details>
<summary><strong>Il proxy non risponde</strong></summary>

```bash
curl http://localhost:8990/health
lsof -i :8990
```

macOS: `launchctl unload/load ~/Library/LaunchAgents/com.claudeproxy.spooky.plist`
Linux: `sudo systemctl restart claude-spooky-proxy`

</details>

<details>
<summary><strong>Calibrazione corrotta — reset completo</strong></summary>

```bash
rm ~/.claude/spooky-proxy-limits.json
# il proxy è ora fail-open; ricalibrare da capo
```

</details>

<details>
<summary><strong>Usare Claude Code senza passare dal proxy</strong></summary>

```bash
unset ANTHROPIC_BASE_URL
claude   # si connette direttamente ad api.anthropic.com
```

Il proxy rimane in esecuzione. I token vengono comunque scritti nei JSONL e conteggiati al prossimo `/stats`.

</details>

---

## Riferimento API

### Endpoint

| Endpoint | Metodo | Descrizione |
|---|---|---|
| `/` | GET | Dashboard web |
| `/health` | GET | Liveness check → `{"status":"ok"}` |
| `/stats` | GET | Token usati + percentuali + limiti calibrati |
| `/calibrate` | POST | Inferisce limiti assoluti dalle percentuali di `/usage` |
| `/budget` | POST | Aggiorna soglia budget |
| `/v1/*` | ANY | Proxy trasparente verso `api.anthropic.com` |

### Parametri `/calibrate`

| Parametro | Tipo | Descrizione |
|---|---|---|
| `session_pct` | float | "Current session" % da `/usage` |
| `weekly_pct` | float | "Current week all models" % da `/usage` |
| `weekly_sonnet_pct` | float | "Current week Sonnet only" % da `/usage` |
| `remote_session` | int | Token session dell'altra macchina |
| `remote_weekly` | int | Token weekly dell'altra macchina |
| `remote_sonnet` | int | Token Sonnet weekly dell'altra macchina |

Tutti opzionali. `remote_*` si usano solo per la calibrazione congiunta.

### Parametri `/budget`

| Parametro | Tipo | Descrizione |
|---|---|---|
| `pct` | int (1–100) | Nuova soglia budget in percentuale |

### Variabili d'ambiente

| Variabile | Default | Descrizione |
|---|---|---|
| `MACHINE_NAME` | hostname | Etichetta di questa macchina nell'output stats |
| `PROXY_PORT` | `8990` | Porta di ascolto |
| `UPSTREAM_URL` | `https://api.anthropic.com` | Endpoint Anthropic API |
| `ANTHROPIC_API_KEY` | *(vuoto)* | Sostituisce l'auth header — non necessario per Claude Max |
| `CLAUDE_CONFIG_DIR` | `~/.claude` | Path alla directory dati di Claude Code |

---

## Contributing

Bug report e pull request sono benvenuti. Per cambiamenti significativi, apri prima una issue per discutere cosa vorresti modificare.

```bash
make ci            # fmt + vet + test + validazione LOC
make validate-loc  # verifica che tutti i file Go siano ≤100 righe
```

---

## Licenza

[MIT](LICENSE)
