package templates

import (
  "crypto/sha1"
  "encoding/hex"
  "fmt"
  "hash/crc32"
  "net/http"
  "strconv"

  "github.com/go-chi/chi/v5"

  "fantasi.local/ai-scraper/api"
  "fantasi.local/ai-scraper/common"
  "fantasi.local/ai-scraper/repositories"
  mediaRepositories "fantasi.local/ai-scraper/repositories/media"
  templatesRepositories "fantasi.local/ai-scraper/repositories/templates"
)

type VideosHandler struct {
  ApiContext            *common.ApiContext
  Response              *api.ResponseHandler
  Repository            *templatesRepositories.VideosRepository
  CategoriesRepository  *repositories.CategoriesRepository
  MediaPhotosRepository *mediaRepositories.PhotosRepository
  MediaVideosRepository *mediaRepositories.VideosRepository
}

func NewVideosRouter(apiContext *common.ApiContext) http.Handler {
  h := VideosHandler{
    ApiContext: apiContext,
  }
  h.Repository = &templatesRepositories.VideosRepository{
    Db: h.ApiContext.Db,
  }
  h.CategoriesRepository = &repositories.CategoriesRepository{
    Db: h.ApiContext.Db,
  }
  h.MediaPhotosRepository = &mediaRepositories.PhotosRepository{
    Db: h.ApiContext.Db,
  }
  h.MediaVideosRepository = &mediaRepositories.VideosRepository{
    Db: h.ApiContext.Db,
  }

  r := chi.NewRouter()
  r.Get("/", h.Listings)
  return r
}

func (h *VideosHandler) Listings(
  w http.ResponseWriter,
  r *http.Request,
) {
  h.ApiContext.Mux.Lock()
  defer h.ApiContext.Mux.Unlock()

  h.Response = &api.ResponseHandler{
    Writer: w,
  }

  status, _ := strconv.Atoi(r.URL.Query().Get("status"))

  var current int
  if !r.URL.Query().Has("current") {
    current = 1
  }
  current, _ = strconv.Atoi(r.URL.Query().Get("current"))
  if current < 1 {
    h.Response.Error(http.StatusForbidden, 1004, "current not valid")
    return
  }

  var pageSize int
  if !r.URL.Query().Has("page_size") {
    pageSize = 50
  } else {
    pageSize, _ = strconv.Atoi(r.URL.Query().Get("page_size"))
  }
  if pageSize < 1 || pageSize > 100 {
    h.Response.Error(http.StatusForbidden, 1004, "page size not valid")
    return
  }

  conditions := make(map[string]interface{})

  if r.URL.Query().Get("category_code") != "" {
    conditions["category_code"] = r.URL.Query().Get("category_code")
  }

  if r.URL.Query().Get("status") != "" {
    conditions["status"] = status
  }

  total := h.Repository.Count(conditions)
  videos := h.Repository.Listings(conditions, current, pageSize)
  data := make([]*VideoInfo, len(videos))
  for i, video := range videos {
    cloudUrl := ""
    if video.Url != "" {
      hash := sha1.Sum([]byte(video.Url))
      urlSha1 := hex.EncodeToString(hash[:])
      if media, err := h.MediaVideosRepository.Get(video.Url, urlSha1); err == nil && media.Status == 1 {
        crc32q := crc32.MakeTable(0xD5828281)
        i := crc32.Checksum([]byte(media.Filehash), crc32q)
        video.Url = fmt.Sprintf(
          "%s/videos/%d/%d/%s.%s",
          common.GetEnvString(fmt.Sprintf("SCRAPER_STORAGE_URL_%v", media.Node)),
          i/233%50,
          i/89%50,
          media.Filehash,
          media.Extension,
        )
        if media.IsSynced {
          cloudUrl = media.CloudUrl
        }
      } else {
        video.Url = fmt.Sprintf("%s%s", common.GetEnvString("AI_CDN_LINE"), video.Url)
      }
    }
    if video.CoverUrl != "" {
      hash := sha1.Sum([]byte(video.CoverUrl))
      urlSha1 := hex.EncodeToString(hash[:])
      if media, err := h.MediaPhotosRepository.Get(video.CoverUrl, urlSha1); err == nil && media.Status == 1 {
        crc32q := crc32.MakeTable(0xD5828281)
        i := crc32.Checksum([]byte(media.Filehash), crc32q)
        video.CoverUrl = fmt.Sprintf(
          "%s/photos/%d/%d/%s.%s",
          common.GetEnvString(fmt.Sprintf("SCRAPER_STORAGE_URL_%v", media.Node)),
          i/233%50,
          i/89%50,
          media.Filehash,
          media.Extension,
        )
        if media.IsSynced {
          video.CoverUrl = media.CloudUrl
        }
      } else {
        video.CoverUrl = fmt.Sprintf("%s%s", common.GetEnvString("AI_CDN_LINE"), video.CoverUrl)
      }
    }

    data[i] = &VideoInfo{
      ID:        video.ID,
      Code:      fmt.Sprint(video.Code),
      Name:      video.Name,
      Url:       video.Url,
      CloudUrl:  cloudUrl,
      CoverUrl:  video.CoverUrl,
      Price:     video.Price,
      FakeCount: video.FakeCount,
      UsedCount: video.UsedCount,
      Hot:       video.Hot,
      Score:     video.Score,
      Timestamp: video.Timestamp,
    }

    if category, err := h.CategoriesRepository.Find(video.CategoryID); err == nil {
      data[i].CategoryInfo = &CategoryInfo{
        ID:   category.ID,
        Code: fmt.Sprint(category.Code),
        Name: category.Name,
      }
    }
  }

  h.Response.Pagenate(data, total, current, pageSize)
}
