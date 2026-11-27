# PriceBoost

Tokopedia product price monitoring and price recommendation system using XGBoost.

## Overview

PriceBoost collects marketplace product data and recommends three price tiers based on market projections:
- **Economic (P25):** 25th percentile projection for faster market entry.
- **Optimal (P50):** median projection balancing margin and sales volume.
- **Premium (P75):** 75th percentile projection for stores with stronger ratings.

## Structure

- `backend-go/` — REST API server, JWT auth, PostgreSQL (GORM), Colly scraper, and ML orchestrator (`Go`, `Gin`).
- `frontend-vue/` — Dashboard UI (`Vue 3`, `Vite`, `Pinia`, `Axios`, `ApexCharts`).
- `db/` — Database schema/setup files.
- `dataset-sample/` — Sample product datasets.
- `documentation.md` — Full architecture, database, and ML pipeline notes.

## Running Locally

### Backend (`backend-go/`)
```bash
cd backend-go
go mod download
go run .
```

### Frontend (`frontend-vue/`)
```bash
cd frontend-vue
npm install
npm run dev
```

See [documentation.md](./documentation.md) for environment variables and ML setup details.
