package clouds

import (
  "fantasi.local/ai-scraper/api/v1/clouds/media"
  "fantasi.local/ai-scraper/common"
  "github.com/go-chi/chi/v5"
  "net/http"
)

func NewMediaRouter(apiContext *common.ApiContext) http.Handler {
  r := chi.NewRouter()
  r.Mount("/photos", media.NewPhotosRouter(apiContext))
  r.Mount("/videos", media.NewVideosRouter(apiContext))
  return r
}
