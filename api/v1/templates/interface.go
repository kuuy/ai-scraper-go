package templates

type VideoInfo struct {
  ID           string        `json:"id"`
  Code         string        `json:"code"`
  Name         string        `json:"name"`
  CategoryInfo *CategoryInfo `json:"category"`
  Url          string        `json:"url"`
  CloudUrl     string        `json:"cloud_url"`
  CoverUrl     string        `json:"cover_url"`
  Price        float64       `json:"price"`
  FakeCount    int           `json:"fake_count"`
  UsedCount    int           `json:"used_count"`
  Hot          float64       `json:"hot"`
  Score        float64       `json:"score"`
  Timestamp    int64         `json:"timestamp"`
}

type PhotoInfo struct {
  ID           string        `json:"id"`
  Code         string        `json:"code"`
  Name         string        `json:"name"`
  CategoryInfo *CategoryInfo `json:"category"`
  Url          string        `json:"url"`
  Price        float64       `json:"price"`
  FakeCount    int           `json:"fake_count"`
  UsedCount    int           `json:"used_count"`
  Hot          float64       `json:"hot"`
  Score        float64       `json:"score"`
  Timestamp    int64         `json:"timestamp"`
}

type CategoryInfo struct {
  ID   string `json:"id"`
  Code string `json:"code"`
  Name string `json:"name"`
}
