package v1

import (
  "fantasi.local/ai-scraper/api/v1/templates"
  "fantasi.local/ai-scraper/common"
  "github.com/go-chi/chi/v5"
  "net/http"
)

func NewTemplatesRouter(apiContext *common.ApiContext) http.Handler {
  r := chi.NewRouter()
  r.Mount("/videos", templates.NewVideosRouter(apiContext))
  r.Mount("/photos", templates.NewPhotosRouter(apiContext))
  return r
}
