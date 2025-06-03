package model

type Merchant_record struct {
	Uuid      string  `gorm:"column:uuid" json:"uuid"`             // 商戶UUID
	Account   string  `gorm:"column:account" json:"account"`       // 商戶號
	HallId    int32   `gorm:"column:hall_id" json:"hall_id"`       // 系統商ID
	Md5       string  `gorm:"column:md5" json:"md5"`               // MD5
	PayIp     string  `gorm:"column:pay_ip" json:"pay_ip"`         // 支付IP
	ApiIp     string  `gorm:"column:api_ip" json:"api_ip"`         // API IP
	Station   Station `gorm:"column:station" json:"station"`       // 站點
	CreatedAt int64   `gorm:"column:created_at" json:"created_at"` // 創建時間
	UpdatedAt int64   `gorm:"column:updated_at" json:"updated_at"` // 更新時間
}

func (Merchant_record) TableName() string {
	return "merchant_record"
}

type Station int32

const (
	Station86開發   Station = iota + 1 // 1. 86開發
	Station印度開發                      // 2. 印度開發
	Station86測試                      // 3. 86測試
	Station86正式                      // 4. 86正式
	Station印度正式                      // 5. 印度正式
	Station86demo                    // 6. 86demo
	Station印度demo                    // 7. 印度demo
)
