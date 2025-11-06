package v1

import (
  "fantasi.local/ai-scraper/common"
  "github.com/go-chi/chi/v5"
  "net/http"
)

func NewScrapersRouter(apiContext *common.ApiContext) http.Handler {
  r := chi.NewRouter()
  return r
}
