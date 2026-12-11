# Xpedisi

Self-hosted web application for Indonesian expedition, freight, and cargo businesses. Combines a public company profile, shipping rate & volumetric calculator, and resi tracking with an admin portal for order management, corporate invoicing, operational expenses, financial reporting, and dedicated PDF exports.

The repository keeps `backend/` (Laravel for Go) and `frontend/` (Svelte 5) cleanly separated during development, and compiles them into **one self-contained binary** for production using `//go:embed`.

[![Go](https://img.shields.io/badge/Go-1.27+-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![Laravel Go](https://img.shields.io/badge/Laravel_Go-v0.3.0-FF2D20?logo=laravel&logoColor=white)](https://github.com/laravel/go)
[![Svelte](https://img.shields.io/badge/Svelte-5-FF3E00?logo=svelte&logoColor=white)](https://svelte.dev)
[![Tailwind CSS](https://img.shields.io/badge/Tailwind_CSS-4-06B6D4?logo=tailwindcss&logoColor=white)](https://tailwindcss.com)
[![SQLite](https://img.shields.io/badge/SQLite-Pure_Go-003B57?logo=sqlite&logoColor=white)](https://sqlite.org)
[![CI](https://github.com/Solusi-Koding/xpedisi/actions/workflows/ci.yml/badge.svg)](https://github.com/Solusi-Koding/xpedisi/actions/workflows/ci.yml)
[![License: AGPL v3](https://img.shields.io/badge/License-AGPL_v3-blue.svg)](./LICENSE)

**Demo:** [https://xpedisi.solusikoding.com](https://xpedisi.solusikoding.com)

| Public Landing & Route Map | Resi Tracking |
|---|---|
| ![Public landing page with interactive Nusantara route map, resi lookup, and rate calculator](./docs/media/landing.png) | ![Public resi tracking ticket with barcode, 6-stage progress, and branch history](./docs/media/tracking.png) |

| Admin Dashboard | Financial Reports |
|---|---|
| ![Admin dashboard with monthly revenue, net profit, receivables, and daily cashflow chart](./docs/media/dashboard.png) | ![Financial report with profit and loss, cash flow, receivables, and PDF/CSV export](./docs/media/finance.png) |

Screenshots show the seeded demo dataset (`make setup`).

---

## Features

- **Public Portal**:
  - **Company Profile** (`/`): interactive Nusantara route map, shipping workflow, fleet & service tiers, and branch directory.
  - **Rate Calculator** (`/cek-tarif`): route-based rate quotes comparing actual weight vs volumetric weight (`L × W × H / divisor`) with SLA estimates.
  - **Resi Tracking** (`/tracking`): barcode airwaybill lookup, 6-stage progress rail, Proof of Delivery (POD), and branch-by-branch milestone history.
- **Order & Dispatch Operations** (`/admin/orders`):
  - Create shipments with automatic tariff calculation, resi generation, and optional upfront cash/transfer/QRIS settlement.
  - Edit unbilled orders, update individual or bulk branch tracking milestones, record COD/partial payments, and search/filter with server-side pagination.
- **Billing, Expenses & Finance** (`/admin/invoices`, `/admin/expenses`, `/admin/finance`):
  - Generate corporate invoices from unbilled `invoice`-method shipments, track due dates/overdue status, record partial or full payments (auto-syncing shipment payment status), and void unpaid invoices.
  - Record operational expenses (fuel, tolls, courier commission, fleet maintenance, warehouse rent, etc.).
  - **Financial Reports**: Profit & Loss (by service and branch), Daily Cash Flow, Cash-In Ledger, Open & Overdue Accounts Receivable, plus UTF-8 BOM CSV export.
- **Dedicated PDF Engine** (server-side via `go-pdf/fpdf` with vector Code128 barcodes & QR codes):
  - **100×150 mm Thermal Courier Label** (single or batch multi-page PDF) with origin/destination codes, COD highlight box, barcode, and tracking QR code.
  - **A5 Landscape Waybill / Surat Jalan** with cost breakdown and signature boxes.
  - **A4 Corporate Invoice PDF** with status stamp and bank transfer instructions.
  - **A4 Executive Financial Report PDF** with KPI summary, P&L, cash flow, and receivables tables.
- **Master Data & RBAC**:
  - Manage branches/hubs, service types, route tariffs, corporate/retail customers (with credit limits & payment terms), company profile settings, and staff accounts (`admin`, `finance`, `operator`).

## Architecture & Stack

- **Backend (`backend/`)**: [Laravel for Go](https://github.com/laravel/go) (`go.laravel.com v0.3.0`), pure-Go SQLite (`go.laravel.com/db/sqlite`), session cookie authentication, declarative validation, and PDF/CSV generation.
- **Frontend (`frontend/`)**: Svelte 5 + Vite + Tailwind CSS v4 + `@lucide/svelte`.
- **Single-Binary Build**: `npm run build` outputs static assets into `backend/webdist/dist/`, which `backend/webdist/embed.go` embeds into the Go executable via `//go:embed all:dist` with SPA fallback routing.

```text
xpedisi/
├── backend/       # Laravel for Go API, migrations, seeders, PDF engine, embedded SPA server
├── frontend/      # Svelte 5 + Vite + Tailwind CSS v4 SPA
├── docs/media/    # README screenshots
└── Makefile       # Setup, dev, test, and single-binary build commands
```

## Quick Start (Single Binary)

Requires Go 1.27+ and Node.js 22+ to build from source:

```bash
git clone https://github.com/Solusi-Koding/xpedisi.git && cd xpedisi
cd frontend && npm ci && cd ..
make setup
make build
```

Run the compiled single binary (`dist/xpedisi`) from `backend/` (or any directory containing `.env`):

```bash
cd backend
cp .env.example .env
go run . key:generate   # or set a 32-byte base64 APP_KEY in .env
../dist/xpedisi migrate --force
../dist/xpedisi db:seed --force
../dist/xpedisi serve --host 0.0.0.0 --port 8000
```

Open `http://localhost:8000`.

## Local Development

Run backend and frontend in separate terminals with hot-module reload:

```bash
# Setup .env, run migrations, and seed sample data
make setup

# Terminal 1: Laravel Go API server (http://localhost:8000)
make dev-backend

# Terminal 2: Svelte 5 Vite dev server (http://localhost:5173, proxies /api to :8000)
make dev-frontend
```

### Seeded Demo Accounts

| Role | Email | Password | Access |
|---|---|---|---|
| Admin | `admin@xpedisi.id` | `password` | Full access (operations, finance, master data, users, settings) |
| Finance | `finance@xpedisi.id` | `password` | Operations, invoices, expenses, financial reports, PDF/CSV |
| Operator | `ops.sby@xpedisi.id` | `password` | Orders, resi tracking, customers |

### Checks before a pull request

```bash
make test && make build
```

## Security

Please report security issues privately following [SECURITY.md](./SECURITY.md).

## Contributing

Contributions are welcome! See [CONTRIBUTING.md](./CONTRIBUTING.md) for guidelines.

## License

[AGPL-3.0-or-later](./LICENSE). If you run a modified version as a service for others, you must offer them its source code.
