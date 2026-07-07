# Task Checklist - Keywords Management & Scraping Progress

- [x] 1. Define `SearchKeyword` and `ProductKeyword` in `backend-go/internal/db/models.go` and run migrations.
- [x] 2. Update `ScrapeSearchResults` in `backend-go/internal/scraper/scraper.go` to save keywords and link them to products.
- [x] 3. Create `GetKeywordsHandler` and `TriggerDetailScrapeByKeywordHandler` in `backend-go/internal/api/handlers.go`.
- [x] 4. Update `GetProductsHandler` in `backend-go/internal/api/handlers.go` to support filtering by `keyword_id`.
- [x] 5. Register routes in `backend-go/cmd/api/main.go`.
- [x] 6. Update `usePriceBoost.js` to include keywords state, fetchKeywords method, and products filtering by keyword.
- [x] 7. Update `ScraperControl.vue` to show keywords progress table and quick action buttons.
- [x] 8. Update `ProductDirectory.vue` to include keyword filter select dropdown.
- [x] 9. Verify builds compile successfully.
