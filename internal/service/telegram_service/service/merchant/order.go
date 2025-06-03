package merchant

import (
	"context"
	"encoding/json"
	"fmt"
	"pigeon/external/grpc/federer"
	"pigeon/internal/di"
	"pigeon/internal/service/grpc_service"
	httpservice "pigeon/internal/service/http_service"

	"google.golang.org/grpc/metadata"
)

type OrderService struct{}

func NewOrderService() *OrderService {
	return &OrderService{}
}

type OrderRequest struct {
	Account        string `json:"account"`
	StoreOrderCode string `json:"storeOrderCode"`
	SignedMsg      string `json:"signedMsg"`
}

type OrderResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Result  struct {
		SystemOrderId string  `json:"SystemOrderId"`
		Amount        float64 `json:"amount"`
		Status        string  `json:"status"`
	} `json:"result"`
}

func (o *OrderService) QueryOrder(curlClient *httpservice.HttpClientWrapper, account, salt, shaType string) string {
	if curlClient == nil {
		return "curlClient 為 nil"
	}
	req := OrderRequest{
		Account:        account,
		StoreOrderCode: "11111",
	}

	// 構建請求參數
	params := map[string]interface{}{
		"account":        req.Account,
		"storeOrderCode": req.StoreOrderCode,
	}

	// 格式化參數並生成簽名
	paramsStr := FormatRequestParams(params)
	url := ""
	if shaType == "0" { //  0: sha3 1: sha256
		url = "federer/api/Order"
		req.SignedMsg = GetSHA256ToSHA3String(paramsStr, salt)
	} else {
		url = "federer/api/v2/Order"
		req.SignedMsg = GetSHA256ToSHA2String(paramsStr, salt)
	}

	// 發送請求
	ctx := context.Background()
	merchantRecord := GetMerchantRecord()
	headers := map[string]string{}
	if len(merchantRecord.List[account].ApiIP) > 0 {
		headers = map[string]string{
			"X-Forwarded-For": merchantRecord.List[account].ApiIP[0],
		}
	}
	queryParams := map[string][]string{
		"account":        {req.Account},
		"storeOrderCode": {req.StoreOrderCode},
		"signedMsg":      {req.SignedMsg},
	}
	resp := curlClient.Get(ctx, url, headers, queryParams)
	if resp.Err != nil {
		return fmt.Sprintf("發送請求失敗: %v", resp.Err)
	}

	// 解析響應
	var response OrderResponse
	if err := json.Unmarshal(resp.Body, &response); err != nil {
		return fmt.Sprintf("解析響應失敗: %v", err)
	}

	if response.Code == 0 {
		return fmt.Sprintf("[Order] 商戶 %s 訂單 %s 狀態：%s, 金額：%.2f",
			account, response.Result.SystemOrderId, response.Result.Status, response.Result.Amount)
	}

	return fmt.Sprintf("查詢訂單失敗: %s", response.Message)
}

func (o *OrderService) QueryOrderByGRPC(ctx context.Context, account, salt, shaType string) string {
	// 組裝 gRPC 請求
	req := &federer.OrderInfoRequest{
		Account: account,
		// StoreOrderCode: storeOrderCode,
		SignedMsg: "",
	}

	params := map[string]interface{}{
		"account": req.Account,
		// "storeOrderCode": req.StoreOrderCode,
	}
	paramsStr := FormatRequestParams(params)
	if shaType == "0" {
		req.SignedMsg = GetSHA256ToSHA3String(paramsStr, salt)
		req.EncodeType = "sha3"
	} else {
		req.SignedMsg = GetSHA256ToSHA2String(paramsStr, salt)
		req.EncodeType = "sha256"
	}

	grpcSvc := grpc_service.NewExtenderService()

	// 攜帶 x-forwarded-for
	ip := ""
	merchantRecord := GetMerchantRecord()
	if len(merchantRecord.List[account].ApiIP) > 0 {
		ip = merchantRecord.List[account].ApiIP[0]
	}
	md := metadata.Pairs("x-forwarded-for", ip)
	ctx = metadata.NewOutgoingContext(ctx, md)

	resp, err := grpcSvc.FedererClient.GetOrderInfo(ctx, req)
	container := di.GetGlobalContainer()
	logger := container.GetLogger()
	if resp.GetCode() != 0 || err != nil {
		msg := codeToErrMsg(resp.GetCode())
		logger.Error(fmt.Sprintf("gRPC 查詢訂單失敗: 錯誤碼: %v, 訊息: %v", resp.GetCode(), msg))
		return fmt.Sprintf("gRPC 查詢訂單失敗: 錯誤碼: %v, 訊息: %v", resp.GetCode(), msg)
	}
	info := resp.GetData()
	return fmt.Sprintf(
		"查詢成功\n"+
			"------------------------------\n"+
			"商戶號: %s\n"+
			"訂單號: %s\n"+
			"金額: %.2f\n"+
			"狀態: %s\n"+
			"------------------------------",
		info.GetAccount(),
		info.GetSystemOrderId(),
		info.GetAmount(),
		info.GetStatus(),
	)
}
