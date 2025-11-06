package repositories

type SessionData struct {
  Uuid            string `json:"uuid"`
  MerchantAccount string `json:"merchant_account"`
}

type TokenInfo struct {
}

type ApiResponse struct {
  Code    int                    `json:"code"`
  Message string                 `json:"msg"`
  Data    map[string]interface{} `json:"data"`
}
