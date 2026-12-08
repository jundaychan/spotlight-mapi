package realtime

import (
	"github.com/jundaychan/spotlight-mapi/enum"
	"github.com/jundaychan/spotlight-mapi/model"
	"github.com/jundaychan/spotlight-mapi/model/report"
	"github.com/jundaychan/spotlight-mapi/util"
)

// CampaignRequest 计划层级实时数据 API Request
type CampaignRequest struct {
	// AdvertiserID 广告主ID
	AdvertiserID uint64 `json:"advertiser_id"`
	// StartDate 开始时间，格式 yyyy-MM-dd
	StartDate string `json:"start_date,omitempty"`
	// EndDate 结束时间，格式 yyyy-MM-dd
	EndDate string `json:"end_date,omitempty"`
	// SortColumn 排序字段见附录column字段
	SortColumn string `json:"sort_column,omitempty"`
	// Sort 升降序asc：升序desc：降序
	Sort enum.SortType `json:"sort,omitempty"`
	// PageNum 页数，默认1
	PageNum int64 `json:"page_num,omitempty"`
	// PageSize 页大小，默认20,最大100
	PageSize int64 `json:"page_size,omitempty"`
	// MarketingTargetList 营销目标过滤条件：3：商品推广_日常推广，4：产品种草，8：直播推广_日常推广，9：客资收集，10：抢占赛道，13：种草直达，14：直播推广_直播预告，15：商品推广_店铺拉新，16：应用推广_应用唤起，17：外溢种草，20：应用下载，21：应用推广-小程序推广，23：引流电商-种草直达
	// （旧 tag 拼成 market_targeting_list，上游不认，这个筛选从未生效）
	MarketingTargetList []int `json:"marketing_target_list,omitempty"`
	// CampaignFilterState 计划状态过滤，1：有效，2：暂停，4：计划预算不足，7：账户日预算不足，5：现金余额不足，8：处于暂停时段，3：已删除，6：所有未删除状态
	CampaignFilterState int `json:"campaign_filter_state,omitempty"`
	// CampaignCreateBeginTime 计划创建时间范围的开始
	CampaignCreateBeginTime string `json:"campaign_create_begin_time,omitempty"`
	// CampaignCreateEndTime 计划创建时间范围的结束
	CampaignCreateEndTime string `json:"campaign_create_end_time,omitempty"`
	// PlacementLit 广告类型：1：信息流广告，2：搜索广告，4：全站智投，7：视频流广告
	PlacementList []int `json:"placement_list,omitempty"`
	// LimitDayBudgetList 预算类型：0：不限预算，1：指定预算
	LimitDayBudgetList []int `json:"limit_day_budget_list,omitempty"`
	// OptimizeTargetList 推广目标：0：点击量，1：互动量，16：种草值，11：商品访客量，12：落地页访问量，3：表单提交量，4：商品成单量，5：私信咨询量，6：观看量，13：私信开口量，14：有效观看量，17：ROI，站外转化量，20：TI人群规模
	OptimizeTargetList []int `json:"optimize_target_list,omitempty"`
	// BuildTypeList 搭建方式：0：标准投放，1：省心智投
	BuildTypeList []int `json:"build_type_list,omitempty"`
	// BiddingStrategyList 出价方式：2：手动出价，101: 自动出价
	BiddingStrategyList []int `json:"bidding_strategy_list,omitempty"`
	// ConstraintTypeList 成本控制方式：-1: 无，101: 自动控制，0: 点击成本控制，1: 互动成本控制，3: 表单提交成本控制，5: 私信咨询成本控制，11: 访客成本控制，13: 私信开口成本控制，14: 有效观播成本控制，17: ROI控制，23: 预热成本控制，50: 私信留资成本控制
	ConstraintTypeList []int `json:"constraint_type_list,omitempty"`
	// PromotionTargetList 投放标的类型：1: 笔记，2: 商品，7: 外链落地页，9: 落地页，18: 直播间
	PromotionTargetList []int `json:"promotion_target_list,omitempty"`
	// CombineAuditStatus 创意审核状态，1：审核拒绝，2：审核中，3：审核通过，4：审核通过（私密）
	CombineAuditStatus int `json:"combine_audit_status,omitempty"`
	// MigrationStatusList 计划迁移状态，0：非迁移计划，2：迁移计划（专业号平台的计划迁移至聚光）
	// （旧 tag 拼成 migrate_status_list，上游不认）
	MigrationStatusList []int `json:"migration_status_list,omitempty"`
	// Name 搜索计划名称
	Name string `json:"name,omitempty"`
	// ID 搜索计划id
	ID uint64 `json:"id,omitempty"`
	// DataCaliber 数据指标归因时间类型 0-计费时间（计划/单元/创意层文档写「点击时间」） 1-转化时间，默认 0
	DataCaliber *int `json:"data_caliber,omitempty"`
	// NeedHourlyData 是否拉取小时数据，默认 false；只支持拉取今日数据
	NeedHourlyData bool `json:"need_hourly_data,omitempty"`
	// Columns 查询指标（camelCase），为空时本包 api 函数按 report.Columns(gateway) 补全
	Columns []string `json:"columns,omitempty"`
}

// Encode implement PostRequest interface
func (r CampaignRequest) Encode() []byte {
	return util.JSONMarshal(r)
}

// CampaignResponse 计划层级实时数据 API Response
type CampaignResponse struct {
	model.BaseResponse
	// Page 分页信息
	Page *model.PageRespDTO `json:"page,omitempty"`
	// CampaignDTOs 计划数据list
	CampaignDTOs []CampaignDTO `json:"campaign_dtos,omitempty"`
	// TotalData 汇总数据
	TotalData *report.DataReportDTO `json:"total_data,omitempty"`
}

// CampaignDTO 计划数据
type CampaignDTO struct {
	// Data 数据指标
	Data *report.DataReportDTO `json:"data,omitempty"`
	// BaseCampaignDTO 计划属性信息
	BaseCampaignDTO *BaseCampaignDTO `json:"base_campaign_dto,omitempty"`
	// HourlyData 小时数据（请求 need_hourly_data=true 时返回，只支持今日）
	HourlyData []report.DataReportDTO `json:"hourly_data,omitempty"`
}

// BaseCampaignDTO 计划属性信息
type BaseCampaignDTO struct {
	// CampaignID 计划id
	CampaignID uint64 `json:"campaign_id"`
	// CampaignName 计划名称
	CampaignName string `json:"campaign_name,omitempty"`
	// CampaignFilterState 计划状态;
	CampaignFilterState int `json:"campaign_filter_state"`
	// CampaignCreateTime 计划创建时间: 格式yyyy-MM-dd HH:mm:ss
	CampaignCreateTime string `json:"campaign_create_time,omitempty"`
	// CampaignEnable 计划启停状态：0：暂停，1：开启（旧 tag 拼成 campaign_enabled，这列一直是 0）
	CampaignEnable int `json:"campaign_enable"`
	// MarketingTarget 营销诉求:3：商品销量_日常推广，4：产品种草，8：直播推广_日常推广，9：客资收集，10：抢占赛道，14：直播推广_直播预热，15：商品销量_店铺拉新
	MarketingTarget int `json:"marketing_target"`
	// Placement 广告类型:1：信息流，2：搜索，4：全站智投，7：视频内流
	Placement int `json:"placement"`
	// OptimizeTarget 推广目标：0：点击量1：互动量3：表单提交量4：商品成单量5：私信咨询量6：直播间观看量11：商品访客量12：落地页访问量13：私信开口量14：有效观看量18：站外转化量20：TI人群规模21：行业商品成单23：直播预热量24：直播间成交25：直播间支付ROI
	OptimizeTarget int `json:"optimize_target"`
	// PromotionTarget 投放标的:1：笔记，2：商品，7：外链落地页，9：落地页，18：直播间
	PromotionTarget int `json:"promotion_target"`
	// BiddingStrategy 出价方式：2：手动出价3：自动出价
	BiddingStrategy int `json:"bidding_strategy"`
	// ConstraintType 成本控制方式: -1: 无，101: 自动控制，0: 点击成本控制，1: 互动成本控制，3: 表单提交成本控制，5: 私信咨询成本控制，11: 访客成本控制，13: 私信开口成本控制，14: 有效观播成本控制，17: ROI控制，23: 预热成本控制，50: 私信留资成本控制
	// （旧 tag 拼成 constrait_type，这列一直是 0）
	ConstraintType int `json:"constraint_type"`
	// ConstraintValue 成本控制值
	ConstraintValue int64 `json:"constraint_value"`
	// LimitDayBudget 预算类型: 预算类型：0：不限预算，1：指定预算
	LimitDayBudget int `json:"limit_day_budget"`
	// OriginCampaignDayBudget 计划日预算
	OriginCampaignDayBudget int `json:"origin_campaign_day_budget"`
	// BudgetState 预算状态，0: 计划预算不足，1 计划预算充足
	BudgetState int `json:"budget_state"`
	// SmartSwitch 是否节假日预算上调，0: 关闭，1: 开启
	SmartSwitch int `json:"smart_switch"`
	// PacingMode 投放速率，1: 匀速投放，2: 加速投放
	PacingMode int `json:"pacing_mode"`
	// StartTime 计划开始时间：格式yyyy-MM-dd
	StartTime string `json:"start_time,omitempty"`
	// ExpireTime 计划结束时间：格式yyyy-MM-dd
	ExpireTime string `json:"expire_time,omitempty"`
	// TimePeriod 时段: 默认168个1：表示一周每个小时用0和1表示，0表示不投，1表示投放，示例中表示1点不投，其他时间投
	TimePeriod string `json:"time_period,omitempty"`
	// TimePeriodType 推广时段类型, 0: 全时段，1:自定义时间段（旧 tag 拼成 time_peroid_type，这列一直是 0）
	TimePeriodType int `json:"time_period_type"`
	// BuildType 搭建方式，0：标准搭建，1：省心智投
	BuildType int `json:"build_type"`
	// FeedFlag 是否搜索追投信息流：0: 否，1：是
	FeedFlag int `json:"feed_flag"`
	// SearchFlag 是否信息流快投搜索：0: 否，1：是
	SearchFlag int `json:"search_flag"`
	// MigrationStatus 专业号平台计划迁移状态: 0：非迁移计划，2：迁移计划
	MigrationStatus int `json:"migration_status"`
}
