package service

import (
	"pigeon/internal/di"
	"pigeon/internal/service/telegram_service/service/bee"
	"pigeon/internal/service/telegram_service/service/merchant"
	"strconv"
	"strings"
)

type Service struct {
	Collect          *merchant.CollectService
	Pay              *merchant.PayService
	Balance          *merchant.BalanceService
	Order            *merchant.OrderService
	MerchantList     *merchant.ListService
	SMS              *bee.SMSService
	MerchantOperator *merchant.MerchantOperatorService
}

func NewService() *Service {
	s := &Service{
		Collect:          merchant.NewCollectService(),
		Pay:              merchant.NewPayService(),
		Balance:          merchant.NewBalanceService(),
		Order:            merchant.NewOrderService(),
		MerchantList:     merchant.NewListService(),
		SMS:              bee.NewSMSService(),
		MerchantOperator: merchant.NewMerchantOperatorService(),
	}

	// 初始化取商戶列表
	s.MerchantList.GetMerchantRecordListFromDB()

	return s
}

func (s *Service) IsValidAmount(amount string) bool {
	// TODO: 實作金額格式驗證
	amountInt, err := strconv.Atoi(amount)
	if err != nil {
		return false
	}
	if amountInt <= 0 {
		return false
	}
	return true
}

func (s *Service) IsValidMerchant(merchant string) bool {
	if merchant == "" || len(strings.TrimSpace(merchant)) == 0 {
		return false
	}
	return true
}

func (s *Service) IsValidSalt(salt string) bool {
	if salt == "" || len(strings.TrimSpace(salt)) == 0 {
		return false
	}
	return true
}

func (s *Service) IsValidUUID(uuid string) bool {
	if uuid == "" || len(strings.TrimSpace(uuid)) == 0 {
		return false
	}
	return true
}

func (s *Service) IsValidHallID(hallID string) bool {
	if hallID == "" || len(strings.TrimSpace(hallID)) == 0 {
		return false
	}
	return true
}

func (s *Service) SeriesToInt(series string) string {
	switch series {
	case "銀行卡":
		return "1"
	case "支付寶":
		return "2"
	case "微信":
		return "3"
	case "數字人民幣":
		return "4"
	case "虛擬貨幣":
		return "5"
	case "雲閃付":
		return "6"
	}

	return ""
}

func (s *Service) SetCurrentUseDomain(domain string) {
	container := di.GetGlobalContainer()
	container.GetConfig().Service.Domain = domain
}
