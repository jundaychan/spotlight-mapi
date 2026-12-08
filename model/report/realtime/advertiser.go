package realtime

import (
	"github.com/jundaychan/spotlight-mapi/model"
	"github.com/jundaychan/spotlight-mapi/model/report"
	"github.com/jundaychan/spotlight-mapi/util"
)

// AdvertiserRequest 账户层级实时数据 API Request
type AdvertiserRequest struct {
	// AdvertiserID 广告主ID
	AdvertiserID uint64 `json:"advertiser_id"`
	// StartDate 开始时间，格式 yyyy-MM-dd
	StartDate string `json:"start_date,omitempty"`
	// EndDate 结束时间，格式 yyyy-MM-dd
	EndDate string `json:"end_date,omitempty"`
	// DataCaliber 数据指标归因时间类型 0-计费时间（计划/单元/创意层文档写「点击时间」） 1-转化时间，默认 0
	DataCaliber *int `json:"data_caliber,omitempty"`
	// NeedHourlyData 是否拉取小时数据，默认 false；只支持拉取今日数据
	NeedHourlyData bool `json:"need_hourly_data,omitempty"`
	// Columns 查询指标（camelCase），为空时本包 api 函数按 report.Columns(gateway) 补全
	Columns []string `json:"columns,omitempty"`
}

// Encode implement PostRequest interface
func (r AdvertiserRequest) Encode() []byte {
	return util.JSONMarshal(r)
}

// AdvertiserResponse 账户层级实时数据 API Response
type AdvertiserResponse struct {
	model.BaseResponse
	// Data 时间范围内广告主维度汇总的一条数据
	Data *report.DataReportDTO `json:"data,omitempty"`
	// HourlyData 小时数据（请求 need_hourly_data=true 时返回，只支持今日）
	HourlyData []report.DataReportDTO `json:"hourly_data,omitempty"`
}
