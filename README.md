# 🍔 Go WhatsApp Food Ordering Bot

A lightweight, high-performance WhatsApp bot built in **Go (Golang)** and powered by **Neon Serverless Postgres**. Designed to automate order collection, interactive menu browsing, and delivery tracking for local food businesses.

![Go Version](https://img.shields.io/badge/Go-1.26+-00ADD8?style=flat&logo=go)
![Database](https://img.shields.io/badge/Database-Neon%20Postgres-02E19D?style=flat&logo=postgresql)
![Platform](https://img.shields.io/badge/WhatsApp-Cloud%20API-25D366?style=flat&logo=whatsapp)

---

## ⚡ Features

- **Interactive Menus:** Uses WhatsApp native Interactive Button & List Messages for a smooth visual experience.
- **Non-Blocking State Machine:** Concurrent order state handling via Go `goroutines`.
- **Zero Cold-Start Lag:** Optimized Go backend capable of acknowledging WhatsApp webhooks in `< 10ms`.
- **Serverless Storage:** Powered by Neon Postgres using pooled connections (`pgx/v5`).
- **Human Handover:** Ability to pause bot automation for direct customer support intervention.

---

## 🛠️ Tech Stack

- **Language:** [Go (Golang)](https://go.dev/)
- **Database:** [Neon Postgres](https://neon.tech/) (Serverless Driver: `pgx/v5`)
- **API Integration:** [Meta WhatsApp Cloud API](https://developers.facebook.com/docs/whatsapp/cloud-api)
- **Deployment:** Railway / Fly.io / Docker

---

## 🏗️ System Architecture

```
                                  ┌────────────────────────┐
                                  │   WhatsApp Cloud API   │
                                  └───────────┬────────────┘
                                              │
                                  (Webhook POST / GET)
                                              │
                                              ▼
┌───────────────────────────────────────────────────────────────────────────┐
│                              Go Backend                                   │
│                                                                           │
│   ┌─────────────────────┐   ┌───────────────────┐   ┌─────────────────┐   │
│   │  Webhook Handler    ├──►│  Session State    ├──►│ Response Builder│   │
│   │  (Instant Ack 200)  │   │  Machine (Go)     │   │ (Buttons/Lists) │   │
│   └─────────────────────┘   └─────────┬─────────┘   └─────────────────┘   │
└───────────────────────────────────────┼───────────────────────────────────┘
                                        │
                             (Pooled Postgres Query)
                                        │
                                        ▼
                           ┌─────────────────────────┐
                           │ Neon Serverless DB      │
                           └─────────────────────────┘
```

---

## 🗄️ Database Schema

The database uses a clean, relational structure tailored for session-based WhatsApp messaging:

- `customers` — Stores phone numbers, customer names, and saved delivery addresses.
- `user_sessions` — Tracks non-blocking workflow states (`IDLE`, `CHOOSING_ITEMS`, `AWAITING_ADDRESS`, etc.) and active `JSONB` carts.
- `menu_items` — Dynamic catalog for items, descriptions, pricing (in cents), and stock status.
- `orders` — Finalized customer orders with line-item detail and fulfillment status (`PENDING`, `PREPARING`, `DELIVERED`).

---

## 🚀 Getting Started

### 1. Prerequisites

- **Go 1.26+** installed locally.
- A free **[Neon.tech](https://neon.tech/)** Postgres database account.
- A **[Meta Developer Account](https://developers.facebook.com/)** with a WhatsApp Cloud API App configured.

### 2. Environment Variables

Create a `.env` file in the root directory:

```env
PORT=8080
DATABASE_URL="postgres://user:password@ep-cool-pooler.region.aws.neon.tech/neondb?sslmode=require"
WHATSAPP_VERIFY_TOKEN="your_custom_webhook_verify_token"
WHATSAPP_API_TOKEN="your_meta_system_user_permanent_token"
WHATSAPP_PHONE_NUMBER_ID="your_whatsapp_phone_number_id"
```

### 3. Database Migration

Run the migration script against your Neon database branch:

```bash
psql $DATABASE_URL -f schema.sql
```

### 4. Run Locally

```bash
# Install dependencies
go mod download

# Start local server
go run main.go
```

> **Testing Webhooks Locally:** Use [ngrok](https://ngrok.com/) to expose your local server to Meta:
>
> ```bash
> ngrok http 8080
> ```
>
> Use `https://<your-ngrok-id>.ngrok-free.app/webhook` as your Webhook URL in Meta's Developer Dashboard.

---

## 🐳 Docker & Deployment

Build an ultra-lean multi-stage Docker image (~15MB):

```dockerfile
# Build Stage
FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o main .

# Run Stage
FROM alpine:latest
WORKDIR /root/
COPY --from=builder /app/main .
EXPOSE 8080
CMD ["./main"]
```

Deploy seamlessly to **Railway** or **Fly.io** by pointing to this repository.

---

## 📝 License

Distributed under the MIT License. See `LICENSE` for details.
