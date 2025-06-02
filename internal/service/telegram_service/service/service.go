package service

import (
	"pigeon/internal/service/telegram_service/service/bee"
	"pigeon/internal/service/telegram_service/service/merchant"
	"strconv"
	"strings"
)

type Service struct {
	Collect      *merchant.CollectService
	Pay          *merchant.PayService
	Balance      *merchant.BalanceService
	Order        *merchant.OrderService
	MerchantList *merchant.ListService
	SMS          *bee.SMSService
}

func NewService() *Service {
	return &Service{
		Collect:      merchant.NewCollectService(),
		Pay:          merchant.NewPayService(),
		Balance:      merchant.NewBalanceService(),
		Order:        merchant.NewOrderService(),
		MerchantList: merchant.NewListService(),
		SMS:          bee.NewSMSService(),
	}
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
