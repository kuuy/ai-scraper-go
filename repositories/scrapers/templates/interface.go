package templates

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
