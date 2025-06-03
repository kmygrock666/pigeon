package merchant

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/url"
	"pigeon/internal/di"
	"sort"
	"strings"

	httpservice "pigeon/internal/service/http_service"

	"golang.org/x/crypto/sha3"
)

var merchantRecord *MerchantRecord

type MerchantRecord struct {
	List map[string]MerchantRecordItem
}

type MerchantRecordItem struct {
	Name  string
	Md5   string
	PayIP []string
	ApiIP []string
}

func GetMerchantRecord() *MerchantRecord {
	if merchantRecord == nil {
		merchantRecord = &MerchantRecord{
			List: make(map[string]MerchantRecordItem),
		}
	}
	return merchantRecord
}

// FormatRequestParams 格式化請求參數
func FormatRequestParams(params map[string]interface{}) string {
	// 移除空值和簽名相關參數
	filteredParams := make(map[string]interface{})
	for k, v := range params {
		if !strings.HasPrefix(k, "sign") && v != "" {
			filteredParams[k] = v
		}
	}

	// 按鍵排序
	var keys []string
	for k := range filteredParams {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	// 組合參數
	var pairs []string
	for _, k := range keys {
		pairs = append(pairs, fmt.Sprintf("%s=%v", k, filteredParams[k]))
	}

	return strings.Join(pairs, "&")
}

// GetSHA256ToSHA3String 生成 SHA256+SHA3 簽名
func GetSHA256ToSHA3String(val, salt string) string {
	// 第一層 SHA-256
	hash1 := sha256.Sum256([]byte(val + salt))

	// 第二層 SHA3-256
	hash2 := sha3.New256()
	hash2.Write(hash1[:])
	hash2.Write([]byte(salt))

	return hex.EncodeToString(hash2.Sum(nil))
}

// GetSHA256ToSHA2String 生成 SHA256+SHA256 簽名
func GetSHA256ToSHA2String(val, salt string) string {
	// 第一層 SHA-256
	hash1 := sha256.Sum256([]byte(val + salt))
	hash1Str := hex.EncodeToString(hash1[:])

	// 第二層 SHA-256
	hash2 := sha256.Sum256([]byte(hash1Str + salt))
	return hex.EncodeToString(hash2[:])
}

// BuildQueryString 構建 URL 查詢字符串
func BuildQueryString(params map[string]string) string {
	values := url.Values{}
	for k, v := range params {
		values.Add(k, v)
	}
	return values.Encode()
}

// GetBeckhamHttpClient 取得 http client
func GetAppointmentHttpClient(name string) *httpservice.HttpClientWrapper {
	container := di.GetGlobalContainer()
	switch name {
	case "appointment":
		return container.GetHttpClient("appointment")
	case "appointment_dev":
		return container.GetHttpClient("appointment_dev")
	default:
		return container.GetHttpClient("appointment")
	}
}

func GetStoreUrl() string {
	container := di.GetGlobalContainer()
	port := container.GetConfig().Service.HTTPPort
	domain := container.GetConfig().Service.Domain
	return "http://" + domain + ":" + port + "/callback"
}

func codeToErrMsg(code int32) string {
	codeErrMsg := map[int32]string{
		0:    "请求成功",
		1001: "系统失败",
		1002: "请求失败",
		1011: "无此路径",
		1012: "参数错误",
		1013: "IP错误",
		1018: "操作频繁",
		2001: "权限不足",
		2007: "每日收款额度不足",
		2008: "交易渠道关闭",
		2009: "费率错误",
		2010: "无此交易渠道",
		2011: "付款費率错误",
		2015: "餘額不足",
		2016: "建立主订单错误",
		2025: "匹配失败",
		2032: "系统设定错误",
		2038: "快取错误",
		2054: "扣款失败",
		2060: "取得银行错误",
		2061: "銀行狀態錯誤",
		2065: "格式化商戶訂單錯誤",
		2070: "匹配失败",
		2071: "匹配费率失败",
		2078: "签名错误",
		2079: "IP不允许",
		2094: "注册排程失败",
		2095: "出款卡号黑名单",
		2096: "代收卡号黑名单",
		2107: "建立子订单错误",
		2115: "渠道关闭",
		2116: "无法批配码商",
		2118: "提单多笔未打款",
	}
	if msg, ok := codeErrMsg[code]; ok {
		return msg
	}
	return "系统错误"
}
