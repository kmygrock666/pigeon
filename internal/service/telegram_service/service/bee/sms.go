package bee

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
)

type SMSService struct{}

func NewSMSService() *SMSService {
	return &SMSService{}
}

type SMSRequest struct {
	HallID int    `json:"hallId"`
	UUID   string `json:"uuid"`
	Amount int    `json:"amount"`
	Mark   string `json:"mark"`
}

// AsyncSMSRequest 以非同步方式發送簡訊請求（使用專案 HttpClient）
func (s *SMSService) AsyncSMSRequest(curlClient *httpservice.HttpClientWrapper, hallID string, uuid string, mark string) string {
	uri := "federer/bee/post_sms_v2"
	nowTime := time.Now().Unix()
	// rrn := fmt.Sprintf("A/c *XX4114 credited by Rs 1 from 7002859944-2@axl. RRN: %s. Not You? call 18602677777- IndusInd Bank", mark)
	rrn := fmt.Sprintf("%s", mark)
	payload := map[string]interface{}{
		"hallId": hallID,
		"uuid":   uuid,
		"list": []map[string]interface{}{
			{"time": nowTime, "from": "1234567890", "text": rrn},
		},
	}

	resp := curlClient.PostJSON(context.Background(), uri, nil, payload)
	if resp.Err != nil {
		return fmt.Sprintf("簡訊發送失敗: %v", resp.Err)
	}

	var result map[string]interface{}
	if err := json.Unmarshal(resp.Body, &result); err != nil {
		return fmt.Sprintf("簡訊發送失敗: %v", err)
	}
	return fmt.Sprintf("簡訊發送成功: %v", result)
}

// AsyncSMSRequestByGRPC 以 gRPC 方式發送簡訊請求
func (s *SMSService) AsyncSMSRequestByGRPC(ctx context.Context, hallID, uuid, mark string) string {
	nowTime := int32(time.Now().Unix())
	rrn := fmt.Sprintf("A/c *XX4114 credited by Rs 1 from 7002859944-2@axl. RRN: %s. Not You? call 18602677777- IndusInd Bank", mark)

	sms := &federer.Sms{
		Time: nowTime,
		From: "1234567890",
		Text: rrn,
	}
	hallIDInt, err := strconv.Atoi(hallID)
	if err != nil {
		return fmt.Sprintf("pigeon: %v", err)
	}
	params := &federer.PostSmsV2Params{
		HallId: int32(hallIDInt),
		Uuid:   uuid,
		List:   []*federer.Sms{sms},
	}

	grpcSvc := grpc_service.NewExtenderService()
	resp, err := grpcSvc.FedererClient.PostSmsV2(ctx, params)
	container := di.GetGlobalContainer()
	logger := container.GetLogger()

	if err != nil {
		logger.Error(fmt.Sprintf("發送簡訊失敗: %v", err))
		return fmt.Sprintf("發送簡訊失敗: %v", err)
	}

	if resp.GetCode() != 0 {
		msg := codeToErrMsg(resp.GetCode())
		logger.Error(fmt.Sprintf("發送簡訊失敗: 錯誤碼: %v, 訊息: %v", resp.GetCode(), msg))
		return fmt.Sprintf("發送簡訊失敗: 錯誤碼: %v, 訊息: %v", resp.GetCode(), msg)
	}

	return "簡訊發送成功"
}
