package merchant

import (
	"context"
	"encoding/json"
	"pigeon/internal/di"
	"pigeon/internal/model"
	"pigeon/internal/service"
)

type MerchantOperatorService struct {
	Uuid    string   `json:"uuid"`    // 商戶UUID
	Account string   `json:"account"` // 商戶號
	HallId  int32    `json:"hall_id"` // 系統商ID
	Md5     string   `json:"md5"`     // MD5
	PayIp   []string `json:"pay_ip"`  // 支付IP
	ApiIp   []string `json:"api_ip"`  // API IP
	Station int32    `json:"station"` // 站點
}

func NewMerchantOperatorService() *MerchantOperatorService {
	return &MerchantOperatorService{}
}

func (s *MerchantOperatorService) BindMerchant(jsonStr string) string {
	if err := json.Unmarshal([]byte(jsonStr), &s); err != nil {
		return "JSON 解析失敗，請檢查格式"
	}

	payIpStr, err := json.Marshal(s.PayIp)
	if err != nil {
		return "pay_ip 轉換失敗: " + err.Error()
	}
	apiIpStr, err := json.Marshal(s.ApiIp)
	if err != nil {
		return "api_ip 轉換失敗: " + err.Error()
	}

	station := model.Station(s.Station)
	if station < model.Station86開發 || station > model.Station印度demo {
		return "站點不合法"
	}

	m := model.Merchant_record{
		Uuid:    s.Uuid,
		Account: s.Account,
		HallId:  s.HallId,
		Md5:     s.Md5,
		PayIp:   string(payIpStr),
		ApiIp:   string(apiIpStr),
		Station: model.Station(s.Station),
	}
	container := di.GetGlobalContainer()
	db := container.GetDB("write").DB
	recordService := service.NewMerchantRecordService(db)
	_, err = recordService.Create(context.Background(), &m)
	if err != nil {
		return "資料庫寫入失敗: " + err.Error()
	}

	return "綁定成功"
}

func (s *MerchantOperatorService) DeleteMerchant(uuid string) error {
	container := di.GetGlobalContainer()
	db := container.GetDB("write").DB
	recordService := service.NewMerchantRecordService(db)
	return recordService.Delete(context.Background(), uuid)
}
