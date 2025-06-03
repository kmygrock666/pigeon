package merchant

import (
	"context"
	"encoding/json"
	"fmt"
	"pigeon/external/grpc/federer"
	"pigeon/internal/di"
	"pigeon/internal/service/grpc_service"
	httpservice "pigeon/internal/service/http_service"
	"strconv"
	"time"

	"google.golang.org/grpc/metadata"
)

type CollectService struct{}

func NewCollectService() *CollectService {
	return &CollectService{}
}

type CollectRequest struct {
	Account        string `json:"account"`
	Amount         int    `json:"amount"`
	StoreOrderCode string `json:"storeOrderCode"`
	PayName        string `json:"payName"`
	Remark         string `json:"remark"`
	Series         int    `json:"series"`
	SignedMsg      string `json:"signedMsg"`
	StoreUrl       string `json:"storeUrl"`
	SubmitTime     int64  `json:"submitTime"`
	UserIp         string `json:"userIp"`
}

type CollectResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Result  struct {
		SystemOrderId       string `json:"SystemOrderId"`
		Amount              int    `json:"amount"`
		Account             string `json:"account"`
		Series              int    `json:"series"`
		BankName            string `json:"bankName"`
		SubBank             string `json:"subBank"`
		CollectAccount      string `json:"CollectAccount"`
		CollectName         string `json:"CollectName"`
		Url                 string `json:"Url"`
		FullUrl             string `json:"FullUrl"`
		CollectOtherAccount string `json:"CollectOtherAccount"`
		Mark                string `json:"Mark"`
	} `json:"result"`
}

func (c *CollectService) SendOrder(curlClient *httpservice.HttpClientWrapper, function, account, salt, amount, shaType, series string) string {
	if curlClient == nil {
		return "curlClient 為 nil"
	}

	amountInt, err := strconv.Atoi(amount)
	if err != nil {
		return fmt.Sprintf("金額轉換失敗: %v", err)
	}

	seriesInt, err := strconv.Atoi(series)
	if err != nil {
		return fmt.Sprintf("系列轉換失敗: %v", err)
	}

	// 構建請求參數
	req := CollectRequest{
		Account:        account,
		Amount:         amountInt,
		StoreOrderCode: "1234",
		PayName:        "测试",
		Remark:         "TEST",
		Series:         seriesInt,
		StoreUrl:       GetStoreUrl(),
		SubmitTime:     time.Now().Unix(),
		UserIp:         "123.240.20.194",
		SignedMsg:      "",
	}

	// 轉換為 map 用於簽名
	params := map[string]interface{}{
		"account":        req.Account,
		"amount":         req.Amount,
		"storeOrderCode": req.StoreOrderCode,
		"payName":        req.PayName,
		"remark":         req.Remark,
		"series":         req.Series,
		"storeUrl":       req.StoreUrl,
		"submitTime":     req.SubmitTime,
		"userIp":         req.UserIp,
		"signedMsg":      req.SignedMsg,
	}

	// 生成簽名
	paramsStr := FormatRequestParams(params)
	url := ""
	if shaType == "0" { //  0: sha3 1: sha256
		url = "federer/api/Collect"
		req.SignedMsg = GetSHA256ToSHA3String(paramsStr, salt)
	} else {
		url = "federer/api/v2/Collect"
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
	resp := curlClient.PostJSON(ctx, url, headers, req)
	if resp.Err != nil {
		return fmt.Sprintf("發送請求失敗: %v", resp.Err)
	}

	// 解析響應
	var response CollectResponse
	if err := json.Unmarshal(resp.Body, &response); err != nil {
		return fmt.Sprintf("解析響應失敗: %v", err)
	}

	if response.Code == 0 {
		return fmt.Sprintf("[Collect] 已發送訂單：%s, 商戶：%s, 金額：%d, 訂單號：%s",
			function, account, response.Result.Amount, response.Result.SystemOrderId)
	}

	return fmt.Sprintf("發送訂單失敗: %s", response.Message)
}

// 使用 gRPC 方式發送 Collect 訂單
func (c *CollectService) SendOrderByGRPC(ctx context.Context, function, account, salt, amount, shaType, series string) string {
	amountInt, err := strconv.Atoi(amount)
	if err != nil {
		return fmt.Sprintf("金額轉換失敗: %v", err)
	}

	payName := "测试"

	// 組裝 gRPC 請求
	seriesInt, err := strconv.Atoi(series)
	if err != nil {
		return fmt.Sprintf("系列轉換失敗: %v", err)
	}
	req := &federer.ApiCollect{
		Account:        account,
		Amount:         float64(amountInt),
		StoreOrderCode: "1234",
		PayName:        payName,
		Remark:         "TEST",
		Series:         int32(seriesInt),
		StoreUrl:       GetStoreUrl(),
		SubmitTime:     int32(time.Now().Unix()),
		UserIp:         "123.240.114.232",
		SignedMsg:      "",
	}

	// 轉換為 map 用於簽名
	params := map[string]interface{}{
		"account":        req.Account,
		"amount":         req.Amount,
		"storeOrderCode": req.StoreOrderCode,
		"payName":        req.PayName,
		"remark":         req.Remark,
		"series":         req.Series,
		"storeUrl":       req.StoreUrl,
		"submitTime":     req.SubmitTime,
		"userIp":         req.UserIp,
		"signedMsg":      req.SignedMsg,
	}

	// 生成簽名
	paramsStr := FormatRequestParams(params)
	if shaType == "0" { //  0: sha3 1: sha256
		req.SignedMsg = GetSHA256ToSHA3String(paramsStr, salt)
		req.EncodeType = "sha3"
	} else {
		req.SignedMsg = GetSHA256ToSHA2String(paramsStr, salt)
		req.EncodeType = "sha256"
	}

	grpcSvc := grpc_service.NewExtenderService()

	// 假設你有 merchantRecord.List[account].ApiIP[0]
	ip := ""
	merchantRecord := GetMerchantRecord()
	if len(merchantRecord.List[account].ApiIP) > 0 {
		ip = merchantRecord.List[account].ApiIP[0]
	}
	md := metadata.Pairs("x-forwarded-for", ip)
	ctx = metadata.NewOutgoingContext(ctx, md)

	resp, err := grpcSvc.FedererClient.CreateCollectOrder(ctx, req)
	container := di.GetGlobalContainer()
	logger := container.GetLogger()
	fmt.Println(resp, "resp", err)
	if resp.GetCode() != 0 || err != nil {
		msg := codeToErrMsg(resp.GetCode())
		logger.Error(fmt.Sprintf("gRPC 發送訂單失敗: 錯誤碼: %v, 訊息: %v", resp.GetCode(), msg))
		return fmt.Sprintf("gRPC 發送訂單失敗: 錯誤碼: %v, 訊息: %v", resp.GetCode(), msg)
	}
	info := resp.GetData()
	return fmt.Sprintf(
		"訂單發送成功\n"+
			"------------------------------\n"+
			"商戶號: %s\n"+
			"訂單號: %s\n"+
			"金額: %.2f\n"+
			"收款人姓名: %s\n"+
			"附言: %s\n"+
			"跳轉連結: %s\n"+
			"完整連結: %s\n"+
			"------------------------------",
		info.GetAccount(),
		info.GetSystemOrderId(),
		info.GetAmount(),
		info.GetCollectName(),
		info.GetMark(),
		info.GetUrl(),
		info.GetFullUrl(),
	)
}
