package scrapers

type MediaInfo struct {
  Photos []*PhotoInfo `json:"photos"`
  Videos []*VideoInfo `json:"videos"`
}

type PhotoInfo struct {
  Url string `json:"url"`
}

type VideoInfo struct {
  Cover          string          `json:"cover"`
  AspectRatio    []int           `json:"aspect_ratio"`
  DurationMillis int             `json:"duration_millis"`
  Variants       []*VideoVariant `json:"variants"`
}

type VideoVariant struct {
  Bitrate     int    `json:"bitrate"`
  ContentType string `json:"content_type"`
  Url         string `json:"url"`
}

type PagenateResponse struct {
  Code    int           `json:"code"`
  Message string        `json:"msg"`
  Data    *PagenateData `json:"data"`
}

type PagenateData struct {
  List     []map[string]interface{} `json:"dataList"`
  Total    int64                    `json:"total"`
  Current  int                      `json:"current"`
  PageSize int                      `json:"size"`
}
