# Deployment runbook — Oracle Cloud VM + Neon + Cloudflare Tunnel

This deploys the bot as a Docker container on an Oracle Cloud (OCI) compute
instance. Postgres is hosted on **Neon**, and **Cloudflare Tunnel** provides the
HTTPS endpoint that the WhatsApp Cloud API requires for its webhook — no open
ports or TLS certificates to manage on the VM.

```
WhatsApp Cloud API ──HTTPS──▶ Cloudflare edge ──tunnel──▶ cloudflared ──▶ app:8080
                                                                            │
                                                                            ▼
                                                                     Neon Postgres
```

---

## 1. Provision the database (Neon)

1. Create a project at <https://neon.tech>.
2. Open **Connection Details** and copy the **pooled** connection string. It
   looks like `postgres://user:pass@ep-xxx-pooler.<region>.aws.neon.tech/neondb?sslmode=require`.
   Keep `sslmode=require`.
3. Apply the schema from your machine (needs the `psql` client):
   ```bash
   DATABASE_URL="<neon-pooled-url>" ./scripts/migrate.sh
   ```
   The migrations are plain `CREATE` statements and are **not** idempotent — run
   this once against the fresh database. (Container fallback if you lack `psql`
   is documented in the header of `scripts/migrate.sh`.)

## 2. Provision the VM (Oracle Cloud)

1. Create a Compute instance (the Always-Free **Ampere A1 / ARM** shape works;
   the image built here is cross-arch since it's a static Go binary).
2. SSH in and install Docker + the compose plugin:
   ```bash
   sudo dnf install -y docker || sudo apt-get update && sudo apt-get install -y docker.io
   sudo systemctl enable --now docker
   sudo usermod -aG docker "$USER"   # log out/in for this to take effect
   ```
   Install the compose plugin if `docker compose version` fails (see Docker docs
   for your distro).
3. **No inbound ports are required.** The tunnel makes only outbound
   connections, so you do not need to touch the OCI Security List or the VM
   firewall for the webhook. (If you ever expose the app directly instead, you'd
   have to open the port in *both* the OCI Security List and `iptables`/`firewalld`
   — OCI images ship with a restrictive local firewall.)

## 3. Set up the Cloudflare Tunnel

You need a stable hostname for the WhatsApp webhook, which means a **named
tunnel** — and that requires a domain added to Cloudflare (a cheap/free one is
fine). If you just want a quick throwaway test, see the quick-tunnel note below.

**Named tunnel (recommended):**
1. Add your domain to Cloudflare (Dashboard → Add a site) and switch its
   nameservers as instructed.
2. Go to **Zero Trust → Networks → Tunnels → Create a tunnel** (type: *Cloudflared*).
3. Copy the tunnel **token** — you'll put it in `.env` as `TUNNEL_TOKEN`.
4. Under the tunnel's **Public Hostname**, add a route:
   - Subdomain/hostname: e.g. `bot.yourdomain.com`
   - Service: `HTTP` → `app:8080`  (the compose service name and port)
5. Your webhook URL will be `https://bot.yourdomain.com/webhook`.

**Quick tunnel (test only, ephemeral URL):**
```bash
docker run --rm --network host cloudflare/cloudflared:latest \
  tunnel --url http://localhost:8080
```
This prints a random `https://<random>.trycloudflare.com` URL that changes on
every restart — usable for a one-off webhook verification test, not production.

## 4. Configure and start the app

On the VM, in the repo directory:
```bash
cp .env.example .env
# edit .env: DATABASE_URL (Neon), WHATSAPP_TOKEN, WHATSAPP_PHONE_NUMBER_ID,
#            WEBHOOK_VERIFY_TOKEN (a token you invent), TUNNEL_TOKEN (from CF)
make deploy        # docker compose -f compose.prod.yml up -d --build
docker compose -f compose.prod.yml logs -f
```
You should see `listening on :8080` from `app` and the `cloudflared` connector
reporting registered connections.

## 5. Register the WhatsApp webhook (Meta)

In the Meta app dashboard → **WhatsApp → Configuration → Webhook**:
- **Callback URL:** `https://bot.yourdomain.com/webhook`
- **Verify token:** the exact value of `WEBHOOK_VERIFY_TOKEN` in `.env`
- Click **Verify and save** (Meta calls `GET /webhook` with a challenge).
- Subscribe to the **`messages`** field.

Send a WhatsApp message to your business number and watch the `app` logs.

---

## Updating

**On the VM directly:**
```bash
git pull
make deploy        # rebuilds and restarts
```

**Or from GitHub (manual, no auto-deploy):** run the **Deploy** workflow from
the Actions tab (`Actions → Deploy → Run workflow`), choosing the ref to ship.
It builds/vets as a gate, then SSHes into the VM and runs `make deploy` for you.

Configure these repository secrets first
(`Settings → Secrets and variables → Actions`):

| Secret | Value |
| --- | --- |
| `SSH_HOST` | VM public IP / hostname |
| `SSH_USER` | SSH user (e.g. `opc` or `ubuntu`) |
| `SSH_PRIVATE_KEY` | private key authorized on the VM |
| `DEPLOY_PATH` | absolute path to the repo checkout on the VM |
| `SSH_PORT` | optional, defaults to `22` |

## Notes / gotchas

- **Env var names must match the code:** `WHATSAPP_TOKEN`,
  `WHATSAPP_PHONE_NUMBER_ID`, `WEBHOOK_VERIFY_TOKEN`, `DATABASE_URL`, `PORT`.
  The app has no dotenv loader — `compose.prod.yml` injects `.env` via
  `env_file`.
- **Secrets:** `.env` is git-ignored and excluded from the image via
  `.dockerignore`. Never commit real tokens.
- **New migrations later:** add the `.sql` file, then re-run
  `./scripts/migrate.sh` — but note it re-applies *all* files, so make new
  migrations idempotent (`IF NOT EXISTS`) or apply them individually with
  `psql "$DATABASE_URL" -f migrations/00X_....sql`.
