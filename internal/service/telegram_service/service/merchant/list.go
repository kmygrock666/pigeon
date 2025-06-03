package merchant

import (
	"context"
	"fmt"
	usain "pigeon/external/grpc/usian"
	"pigeon/internal/di"
	"pigeon/internal/model"
	"pigeon/internal/service"
	"pigeon/internal/service/grpc_service"
	"strings"
)

type ListService struct{}

func NewListService() *ListService {
	return &ListService{}
}

// GetMerchantRecordList 透過 gRPC 查詢商戶記錄列表
func (l *ListService) GetMerchantRecordList() (string, error) {
	ctx := context.Background()
	client := grpc_service.NewExtenderService()
	resp, err := client.UsainClient.GetMerchantRecordList(ctx, &usain.EmptyRequest{})
	if err != nil {
		return "", fmt.Errorf("gRPC 調用失敗: %w", err)
	}
	if len(resp.Data) == 0 {
		return "查無商戶記錄", nil
	}
	// 暫存列表資訊
	merchantRecord := GetMerchantRecord()
	var sb strings.Builder
	sb.WriteString("商戶綁定列表：\n")
	sb.WriteString(strings.Repeat("-", 30) + "\n")
	for _, item := range resp.Data {
		merchantRecord.List[item.Account] = MerchantRecordItem{
			Name:  item.Name,
			Md5:   item.Md5,
			PayIP: item.PayIp,
			ApiIP: item.ApiIp,
		}

		sb.WriteString(fmt.Sprintf(
			"商戶號: `%s`\n名稱: %s\nMD5: `%s`\n聽號: `%d`\nUUID: `%s`\n%s\n",
			item.Account, item.Name, item.Md5, item.HallId, item.Uuid, strings.Repeat("-", 30),
		))
	}
	return sb.String(), nil
}

// GetMerchantRecordListFromDB 直接從資料庫撈 merchantrecord 資料
func (l *ListService) GetMerchantRecordListFromDBByStation(station model.Station) (string, error) {
	container := di.GetGlobalContainer()
	db := container.GetDB("write").DB
	recordService := service.NewMerchantRecordService(db)
	records, err := recordService.ListByStation(context.Background(), station)
	if err != nil {
		return "查詢資料庫失敗: " + err.Error(), err
	}
	if len(records) == 0 {
		return "查無商戶記錄", nil
	}
	merchantRecord := GetMerchantRecord()
	var sb strings.Builder
	sb.WriteString("商戶綁定列表(資料庫)：\n")
	sb.WriteString(strings.Repeat("-", 30) + "\n")
	for _, item := range records {
		payIp := strings.Split(item.PayIp, ",")
		apiIp := strings.Split(item.ApiIp, ",")
		merchantRecord.List[item.Account] = MerchantRecordItem{
			Md5:   item.Md5,
			PayIP: payIp,
			ApiIP: apiIp,
		}
		sb.WriteString(fmt.Sprintf(
			"商戶號: `%s`\nMD5: `%s`\n聽號: `%d`\nUUID: `%s`\n%s\n",
			item.Account, item.Md5, item.HallId, item.Uuid, strings.Repeat("-", 30),
		))
	}

	return sb.String(), nil
}

// GetMerchantRecordListFromDB 直接從資料庫撈 merchantrecord 資料
func (l *ListService) GetMerchantRecordListFromDB() (string, error) {
	container := di.GetGlobalContainer()
	db := container.GetDB("write").DB
	recordService := service.NewMerchantRecordService(db)
	records, err := recordService.List(context.Background())
	if err != nil {
		return "查詢資料庫失敗: " + err.Error(), err
	}
	if len(records) == 0 {
		return "查無商戶記錄", nil
	}
	merchantRecord := GetMerchantRecord()
	var sb strings.Builder
	sb.WriteString("商戶綁定列表(資料庫)：\n")
	sb.WriteString(strings.Repeat("-", 30) + "\n")
	for _, item := range records {
		payIp := strings.Split(item.PayIp, ",")
		apiIp := strings.Split(item.ApiIp, ",")
		merchantRecord.List[item.Account] = MerchantRecordItem{
			Md5:   item.Md5,
			PayIP: payIp,
			ApiIP: apiIp,
		}
		sb.WriteString(fmt.Sprintf(
			"商戶號: `%s`\nMD5: `%s`\n聽號: `%d`\nUUID: `%s`\n%s\n",
			item.Account, item.Md5, item.HallId, item.Uuid, strings.Repeat("-", 30),
		))
	}

	return sb.String(), nil
}
