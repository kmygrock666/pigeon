package merchant

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"pigeon/external/grpc/federer"
	"pigeon/internal/di"
	"pigeon/internal/service/grpc_service"
	httpservice "pigeon/internal/service/http_service"

	"google.golang.org/grpc/metadata"
)

type PayService struct{}

func NewPayService() *PayService {
	return &PayService{}
}

type PayRequest struct {
	Account        string  `json:"account"`
	Amount         float64 `json:"amount"`
	ColAccount     string  `json:"colAccount"`
	ColBankBranch  string  `json:"colBankBranch"`
	ColBankId      int     `json:"colBankId"`
	ColName        string  `json:"colName"`
	StoreOrderCode string  `json:"storeOrderCode"`
	Series         int     `json:"series"`
	SignedMsg      string  `json:"signedMsg"`
	StoreUrl       string  `json:"storeUrl"`
	SubmitTime     int64   `json:"submitTime"`
	UserIp         string  `json:"userIp"`
}

type PayResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Result  struct {
		SystemOrderId string  `json:"SystemOrderId"`
		Amount        float64 `json:"amount"`
	} `json:"result"`
}

func (p *PayService) SendPay(curlClient *httpservice.HttpClientWrapper, function, account, salt, amount, shaType, series string) string {
	if curlClient == nil {
		return "curlClient 為 nil"
	}
	amountFloat, err := strconv.ParseFloat(amount, 64)
	if err != nil {
		return fmt.Sprintf("金額轉換失敗: %v", err)
	}
	seriesInt, err := strconv.Atoi(series)
	if err != nil {
		return fmt.Sprintf("系列轉換失敗: %v", err)
	}

	// 構建請求參數
	req := PayRequest{
		Account:        account,
		Amount:         amountFloat,
		ColAccount:     "colAccount",
		ColBankBranch:  "ApiTestPay",
		ColBankId:      0,
		ColName:        "colName",
		StoreOrderCode: "111111",
		Series:         seriesInt,
		StoreUrl:       GetStoreUrl(),
		SubmitTime:     time.Now().Unix(),
		UserIp:         "1.2.3.4",
	}

	// 轉換為 map 用於簽名
	params := map[string]interface{}{
		"account":        req.Account,
		"amount":         req.Amount,
		"colAccount":     req.ColAccount,
		"colBankBranch":  req.ColBankBranch,
		"colBankId":      req.ColBankId,
		"colName":        req.ColName,
		"storeOrderCode": req.StoreOrderCode,
		"series":         req.Series,
		"storeUrl":       req.StoreUrl,
		"submitTime":     req.SubmitTime,
		"userIp":         req.UserIp,
	}

	// 生成簽名
	paramsStr := FormatRequestParams(params)
	req.SignedMsg = GetSHA256ToSHA3String(paramsStr, salt)

	url := ""
	if shaType == "0" { //  0: sha3 1: sha256
		url = "federer/api/Pay"
		req.SignedMsg = GetSHA256ToSHA3String(paramsStr, salt)
	} else {
		url = "federer/api/v2/Pay"
		req.SignedMsg = GetSHA256ToSHA2String(paramsStr, salt)
	}

	ctx := context.Background()
	merchantRecord := GetMerchantRecord()
	headers := map[string]string{}
	if len(merchantRecord.List[account].PayIP) > 0 {
		headers = map[string]string{
			"X-Forwarded-For": merchantRecord.List[account].PayIP[0],
		}
	}
	resp := curlClient.PostJSON(ctx, url, headers, req)
	if resp.Err != nil {
		return fmt.Sprintf("發送請求失敗: %v", resp.Err)
	}

	// 解析響應
	var response PayResponse
	if err := json.Unmarshal(resp.Body, &response); err != nil {
		return fmt.Sprintf("解析響應失敗: %v", err)
	}

	if response.Code == 0 {
		return fmt.Sprintf("[Pay] 已發送代付單：%s, 商戶：%s, 金額：%.2f, 訂單號：%s",
			function, account, response.Result.Amount, response.Result.SystemOrderId)
	}

	return fmt.Sprintf("發送代付單失敗: %s", response.Message)
}

func (p *PayService) SendPayByGRPC(ctx context.Context, function, account, salt, amount, shaType, series string) string {
	amountFloat, err := strconv.ParseFloat(amount, 64)
	if err != nil {
		return fmt.Sprintf("金額轉換失敗: %v", err)
	}

	// 組裝 gRPC 請求
	seriesInt, err := strconv.Atoi(series)
	if err != nil {
		return fmt.Sprintf("系列轉換失敗: %v", err)
	}

	req := &federer.ApiPay{
		Account:        account,
		Amount:         amountFloat,
		ColAccount:     "colAccount",
		ColBankBranch:  "ApiTestPay",
		ColBankId:      0,
		ColName:        "colName",
		StoreOrderCode: "111111",
		Series:         int32(seriesInt),
		StoreUrl:       GetStoreUrl(),
		SubmitTime:     int32(time.Now().Unix()),
		UserIp:         "1.2.3.4",
		SignedMsg:      "",
	}

	params := map[string]interface{}{
		"account":        req.Account,
		"amount":         req.Amount,
		"colAccount":     req.ColAccount,
		"colBankBranch":  req.ColBankBranch,
		"colBankId":      req.ColBankId,
		"colName":        req.ColName,
		"storeOrderCode": req.StoreOrderCode,
		"series":         req.Series,
		"storeUrl":       req.StoreUrl,
		"submitTime":     req.SubmitTime,
		"userIp":         req.UserIp,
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
	if len(merchantRecord.List[account].PayIP) > 0 {
		ip = merchantRecord.List[account].PayIP[0]
	}
	md := metadata.Pairs("x-forwarded-for", ip)
	ctx = metadata.NewOutgoingContext(ctx, md)

	resp, err := grpcSvc.FedererClient.CreatePayOrder(ctx, req)
	container := di.GetGlobalContainer()
	logger := container.GetLogger()
	if resp.GetCode() != 0 || err != nil {
		msg := codeToErrMsg(resp.GetCode())
		logger.Error(fmt.Sprintf("gRPC 發送代付單失敗: 錯誤碼: %v, 訊息: %v", resp.GetCode(), msg))
		return fmt.Sprintf("gRPC 發送代付單失敗: 錯誤碼: %v, 訊息: %v", resp.GetCode(), msg)
	}
	info := resp.GetData()
	return fmt.Sprintf(
		"代付單發送成功\n"+
			"------------------------------\n"+
			"商戶號: %s\n"+
			"訂單號: %s\n"+
			"金額: %.2f\n"+
			"類型: %s\n"+
			"------------------------------",
		info.GetAccount(),
		info.GetSystemOrderId(),
		info.GetAmount(),
		info.GetSeries(),
	)
}
