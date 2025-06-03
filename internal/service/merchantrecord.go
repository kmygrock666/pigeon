package service

import (
	"context"
	"pigeon/internal/model"

	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// MerchantRecordService 商戶記錄服務介面
type MerchantRecordService interface {
	Create(ctx context.Context, data *model.Merchant_record) (*model.Merchant_record, error)
	List(ctx context.Context) ([]model.Merchant_record, error)
	ListByStation(ctx context.Context, station model.Station) ([]model.Merchant_record, error)
	Get(ctx context.Context, uuid string) (*model.Merchant_record, error)
	Update(ctx context.Context, uuid, account, name string, hallId int32, md5, payIp, apiIp string) (*model.Merchant_record, error)
	Delete(ctx context.Context, uuid string) error
}

// merchantRecordService 商戶記錄服務實作
type merchantRecordService struct {
	db *gorm.DB
}

// NewUserService 創建用戶服務實例
func NewMerchantRecordService(db *gorm.DB) MerchantRecordService {
	return &merchantRecordService{db: db}
}

func (s *merchantRecordService) Create(ctx context.Context, data *model.Merchant_record) (*model.Merchant_record, error) {
	now := time.Now().Unix()
	data.CreatedAt = now
	data.UpdatedAt = now
	err := s.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "uuid"}},
		DoUpdates: clause.AssignmentColumns([]string{"account", "hall_id", "md5", "pay_ip", "api_ip", "updated_at"}),
	}).Create(data).Error

	if err != nil {
		return nil, err
	}

	return data, nil
}

func (s *merchantRecordService) List(ctx context.Context) ([]model.Merchant_record, error) {
	var records []model.Merchant_record
	err := s.db.WithContext(ctx).Find(&records).Error
	if err != nil {
		return nil, err
	}
	return records, nil
}

func (s *merchantRecordService) ListByStation(ctx context.Context, station model.Station) ([]model.Merchant_record, error) {
	var records []model.Merchant_record
	err := s.db.WithContext(ctx).Where("station = ?", station).Find(&records).Error
	if err != nil {
		return nil, err
	}
	return records, nil
}

func (s *merchantRecordService) Get(ctx context.Context, uuid string) (*model.Merchant_record, error) {
	var record model.Merchant_record
	err := s.db.WithContext(ctx).Where("uuid = ?", uuid).First(&record).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &record, nil
}

func (s *merchantRecordService) Update(ctx context.Context, uuid, account, name string, hallId int32, md5, payIp, apiIp string) (*model.Merchant_record, error) {
	var record model.Merchant_record
	err := s.db.WithContext(ctx).Where("uuid = ?", uuid).First(&record).Error
	if err != nil {
		return nil, err
	}

	record.Account = account
	record.HallId = hallId
	record.Md5 = md5
	record.PayIp = payIp
	record.ApiIp = apiIp
	record.UpdatedAt = time.Now().Unix()

	err = s.db.WithContext(ctx).Save(&record).Error
	if err != nil {
		return nil, err
	}
	return &record, nil
}

func (s *merchantRecordService) Delete(ctx context.Context, uuid string) error {
	return s.db.WithContext(ctx).Where("uuid = ?", uuid).Delete(&model.Merchant_record{}).Error
}
