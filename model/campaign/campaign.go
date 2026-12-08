package campaign

// Campaign 计划
type Campaign struct {
	// CampaignID 	计划id
	CampaignID uint64 `json:"campaign_id"`
	// CampaignName 	计划名称
	CampaignName string `json:"campaign_name,omitempty"`
	// CampaignFilterState 计划状态	1-有效，2-暂停，3-已删除，4-计划预算不足，5-现金余额不足，6-所有未删除状态，7-账户日预算不足，8-计划处于暂停阶段
	CampaignFilterState int `json:"campaign_filter_state"`
	// CreationType 创建方式：0-标准投 1-简单投全自动 2-留资快投 4-简单投半自动
	CreationType int `json:"creation_type"`
	// CampaignCreateTime 计划创建时间
	CampaignCreateTime string `json:"campaign_create_time,omitempty"`
	// CampaignUpdateTime 计划更新时间
	CampaignUpdateTime string `json:"campaign_update_time,omitempty"`
	// CampaignEnable 计划是否可用
	CampaignEnable int `json:"campaign_enable"`
	// MarketingTarget 营销目标	3-商品销量4-产品种草8-直播推广9-客资收集10-抢占关键词13-种草直达14-直播预热15-店铺拉新 16-应用推广
	MarketingTarget int `json:"marketing_target"`
	// Placement 广告类型	1-信息流2-搜索推广4-全站智投7-视频内流
	Placement int `json:"placement"`
	// OptimizeTarget 优化目标
	OptimizeTarget int `json:"optimize_target"`
	// PromotionTarget 投放标的
	PromotionTarget int `json:"promotion_target"`
	// BiddingStrategy 出价策略
	BiddingStrategy int `json:"bidding_strategy"`
	// ConstraintType 成本控制类型
	ConstraintType int `json:"constraint_type"`
	// ConstraintValue 成本值
	ConstraintValue int `json:"constraint_value"`
	// LimitDayBudget 预算类型	0-不限预算，1-指定预算
	LimitDayBudget int `json:"limit_day_budget"`
	// CampaignDayBudget 计划日预算，单位分
	CampaignDayBudget int64 `json:"campaign_day_budget"`
	// BudgetState 推广计划日预算是否充足，	0-不足，1-充足
	BudgetState int `json:"budget_state"`
	// SmartSwitch 智能开关
	SmartSwitch int `json:"smart_switch"`
	// Platform 创建来源
	Platform int `json:"platform"`
	// PacingMode 投放速率	1-匀速2-加速
	PacingMode int `json:"pacing_mode"`
	// StartTime 推广开始时间
	StartTime string `json:"start_time,omitempty"`
	// ExpireTime 推广结束时间
	ExpireTime string `json:"expire_time,omitempty"`
	// TimePeriod 推广时间的bitmap
	TimePeriod string `json:"time_period,omitempty"`
	// TimePeriodType 推广时间段类型	0-全时段1-自定义时间段
	TimePeriodType int `json:"time_period_type"`
	// FeedFlag 是否开启搜索追投,	0-关1-开
	FeedFlag int `json:"feed_flag"`
	// BuildType 构建类型
	BuildType int `json:"build_type"`
	// CreativityState 总预算达成时间	创意聚合状态，ark电商推广场景使用
	CreativityState int `json:"creativity_state"`
	// EventAssetID 事件资产
	EventAssetID uint64 `json:"event_asset_id"`
	// AssetEvent 资产事件
	AssetEvent int `json:"asset_event"`
	// AssetEventID 资产事件ID
	AssetEventID uint64 `json:"asset_event_id"`
	// PageCategory 落地页类型
	PageCategory int `json:"page_category"`
	// SearchFlag 搜索快投开关，-1-未使用过、0-关闭、1-开启
	SearchFlag int `json:"search_flag"`
	// SearchBidRatio 定向拓展
	SearchBidRatio float64 `json:"search_bid_ratio"`
	// DeeplinkID 唤端场景下的deeplink id
	DeeplinkID uint64 `json:"deeplink_id"`
	// UniversalLinkID 唤端场景下的universalLink id
	UniversalLinkID uint64 `json:"universal_link_id"`
	// DetectURLLink 唤端场景下的监测链接
	DetectURLLink string `json:"detect_url_link,omitempty"`
	// NotAvailableStatus 不可用状态，0-计划下单元创意均不为空，1-计划下单元为空，2-计划下创意为空
	NotAvailableStatus int `json:"not_available_status"`
	// OptimizeObjective 优化目标
	// 【产品种草】0-点击量、1-互动量、18-站外转化量、30-种草人群规模、31-深度种草人群规模、51-点击份额（SOC）
	// 【客资收集】3-表单提交量、5-私信进线量、13-私信开口量、50-私信留资量、78-线索流资量
	// 【应用唤起】0-点击量、35-APP打开、36-APP进店、37-APP互动、38-APP支付、39-APP支付ROI、43-笔记唤端组件点击
	// 【应用下载】60-APP下载按钮点击、61-APP激活、62-APP注册、63-APP关键行为、64-APP付费、69-APP预约下载按钮点击、72-APP预约下载
	// 【小程序推广】65-小程序打开、67-小程序支付订单数、68-小程序ROI、73-微信小游戏打开、74-微信小游戏激活、75-微信小游戏订单支付数
	// 【种草直达】19-组件点击（点击归因）、21-店铺成交（点击归因）、44-店铺访问（阅读归因）、45-店铺成交（阅读归因）
	OptimizeObjective int `json:"optimize_objective"`
	// DeepOptimizeObjective 深度优化目标，枚举同优化目标，-1-未启用深度优化目标
	DeepOptimizeObjective int `json:"deep_optimize_objective"`
	// ExploreConfig 一键起量配置
	ExploreConfig *ExploreConfig `json:"explore_config,omitempty"`
	// MarketingIndustry 行业类型，0-未赋值（无行业类型）、1-电商及交易平台推广、2-游戏推广、3-网服工具推广、4-短剧小说推广、5-金融行业推广
	MarketingIndustry int `json:"marketing_industry"`
}

// ExploreConfig 一键起量配置
type ExploreConfig struct {
	// CampaignDayBudget 起量预算，单位分
	CampaignDayBudget int64 `json:"campaign_day_budget"`
	// TimePeriod 起量时段配置
	TimePeriod *TimePeriod `json:"time_period,omitempty"`
	// TimePeriodType 起量时段类型，0-全时段，1-自定义
	TimePeriodType int `json:"time_period_type"`
	// StartTime 起量开始时间，毫秒时间戳
	StartTime int64 `json:"start_time"`
	// ExpireHour 起量持续时间，单位小时，1-6
	ExpireHour int64 `json:"expire_hour"`
}
