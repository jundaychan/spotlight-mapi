package reportrealtime2

import (
	"github.com/jundaychan/spotlight-mapi/model"
	"github.com/jundaychan/spotlight-mapi/model/report"
	"github.com/jundaychan/spotlight-mapi/util"
)

// CampaignGroupRequest 广告组层级实时数据 API Request
//
// 文档请求示例写的是 start_time / end_time / page_index，与参数表（start_date / end_date / page_num）
// 不一致，这里按参数表。
type CampaignGroupRequest struct {
	// AdvertiserID 广告主ID
	AdvertiserID uint64 `json:"advertiser_id"`
	// PageNum 页数，默认1
	PageNum int64 `json:"page_num,omitempty"`
	// PageSize 页大小，默认20,最大100
	PageSize int64 `json:"page_size,omitempty"`
	// StartDate 开始时间，格式 yyyy-MM-dd
	StartDate string `json:"start_date,omitempty"`
	// EndDate 结束时间，格式 yyyy-MM-dd
	EndDate string `json:"end_date,omitempty"`
	// DataCaliber 数据指标归因时间类型 0-点击时间 1-转化时间
	DataCaliber *int `json:"data_caliber,omitempty"`
	// Columns 数据指标展示列（必填，驼峰式指标名，如 fee / outClickWechatAddFriendCvr）。
	// 本口没有实测过的列清单（report.Columns 对它返回 nil），不传只回基础指标。
	Columns []string `json:"columns,omitempty"`
	// Filter 筛选项
	Filter *GroupQueryFilter `json:"filter,omitempty"`
}

// GroupQueryFilter 广告组层级实时数据筛选项
type GroupQueryFilter struct {
	// Name 广告组名称
	Name string `json:"name,omitempty"`
	// CampaignGroupID 广告组id
	CampaignGroupID uint64 `json:"campaign_group_id,omitempty"`
	// GroupCreateBeginTime 广告组创建开始日期，格式 yyyy-MM-dd
	GroupCreateBeginTime string `json:"group_create_begin_time,omitempty"`
	// GroupCreateEndTime 广告组创建结束日期，格式 yyyy-MM-dd
	GroupCreateEndTime string `json:"group_create_end_time,omitempty"`
	// GroupFilterState 广告组状态：0-所有未删除状态 1-有效 2-暂停 3-广告组预算不足 4-账户预算不足 5-现金余额不足 6-已删除
	// （0 有意义，故用指针）
	GroupFilterState *int `json:"group_filter_state,omitempty"`
}

// Encode implement PostRequest interface
func (r CampaignGroupRequest) Encode() []byte {
	return util.JSONMarshal(r)
}

// CampaignGroupResponse 广告组层级实时数据 API Response
type CampaignGroupResponse struct {
	model.BaseResponse
	// Data 分页数据
	Data *CampaignGroupResult `json:"data,omitempty"`
}

// CampaignGroupResult 广告组层级实时数据
type CampaignGroupResult struct {
	// PageNum 页码
	PageNum int64 `json:"page_num"`
	// PageSize 页大小
	PageSize int64 `json:"page_size"`
	// TotalPage 总页数
	TotalPage int64 `json:"total_page"`
	// TotalCount 总记录数
	TotalCount int64 `json:"total_count"`
	// TotalData 总计数据
	TotalData *report.DataReportDTO `json:"total_data,omitempty"`
	// List 当前页数据
	List []CampaignGroupDTO `json:"data_list,omitempty"`
}

// CampaignGroupDTO 广告组数据
type CampaignGroupDTO struct {
	// GroupParadigm 广告组实体对象
	GroupParadigm *GroupParadigm `json:"group_paradigm,omitempty"`
	// Data 数据报表
	Data *report.DataReportDTO `json:"data,omitempty"`
}

// GroupParadigm 广告组实体对象
type GroupParadigm struct {
	// CampaignGroupID 广告组ID
	CampaignGroupID uint64 `json:"campaign_group_id"`
	// CampaignGroupName 广告组名称
	CampaignGroupName string `json:"campaign_group_name,omitempty"`
	// AdvertiserID 广告主ID（参数表未列，响应示例里有）
	AdvertiserID uint64 `json:"advertiser_id"`
	// Enable 上线状态：0-下线、1-上线
	Enable int `json:"enable"`
	// LimitDayBudget 是否限制预算：0-不限预算、1-限制预算
	LimitDayBudget int `json:"limit_day_budget"`
	// OriginGroupDayBudget 广告组日预算，单位分
	OriginGroupDayBudget int64 `json:"origin_group_day_budget"`
	// GroupFilterState 广告组状态：0-所有未删除状态 1-有效 2-暂停 3-广告组预算不足 4-账户预算不足 5-现金余额不足 6-已删除
	GroupFilterState int `json:"group_filter_state"`
	// CreateTime 创建时间（参数表写 yyyy-MM-dd，示例实际是 yyyy-MM-dd HH:mm:ss）
	CreateTime string `json:"create_time,omitempty"`
}
