package newcreate

import (
	"github.com/jundaychan/spotlight-mapi/model"
	"github.com/jundaychan/spotlight-mapi/util"
)

// UpdateRequest 新创编编辑 API Request（文档 4752）
//
// 支持产品种草、客资收集、应用唤起（marketing_target=16，2026-12-03 起按广告主分批开放，以账户实际开通为准）。
// 应用唤起编辑沿用原计划的营销诉求、投放载体和微信小程序配置；唤端按钮文案由系统生成；不支持 realtime_feed_flag。
// update_fields 单个对象最多 256 个元素，超限整个 mask 被忽略并回退旧逻辑；简单投链路未接入 update_fields。
type UpdateRequest struct {
	// AdvertiserID 广告主ID
	AdvertiserID uint64 `json:"advertiser_id,omitempty"`
	// ModifyType 编辑类型，1-编辑计划、2-编辑单元、3-编辑创意
	ModifyType int `json:"modify_type,omitempty"`
	// ModCascadeInfoList 新创编数据
	ModCascadeInfoList []ModCascadeInfo `json:"mod_cascade_info_list,omitempty"`
}

// Encode implement PostRequest interface
func (r UpdateRequest) Encode() []byte {
	return util.JSONMarshal(r)
}

// ModCascadeInfo 新创编编辑级联数据
type ModCascadeInfo struct {
	// Campaign 关联的广告计划信息
	Campaign *ModifyCampaign `json:"campaign,omitempty"`
	// UnitWithCreativeList 包含广告单元及创意信息的列表
	UnitWithCreativeList []ModifyUnitWithCreative `json:"unit_with_creative_list,omitempty"`
}

// ModifyCampaign 编辑计划信息
type ModifyCampaign struct {
	// CampaignID 计划ID，当modify_type为1时必传
	CampaignID uint64 `json:"campaign_id,omitempty"`
	// CampaignName 计划名称，最多50个字符
	CampaignName string `json:"campaign_name,omitempty"`
	// TimeType 投放时间类型，0-长期投放，1-设置起止日期
	TimeType *int `json:"time_type,omitempty"`
	// StartTime 投放开始日期，示例 2023-09-20
	StartTime string `json:"start_time,omitempty"`
	// ExpireTime 投放结束日期，示例 2023-09-21
	ExpireTime string `json:"expire_time,omitempty"`
	// TimePeriodType 投放时段类型，0-不限，1-指定时段
	TimePeriodType *int `json:"time_period_type,omitempty"`
	// TimePeriod 投放时段配置
	TimePeriod *TimePeriodDTO `json:"time_period,omitempty"`
	// LimitDayBudget 预算类型，0-不限、1-指定预算
	LimitDayBudget *int `json:"limit_day_budget,omitempty"`
	// OriginCampaignDayBudget 预算金额，单位分
	OriginCampaignDayBudget int64 `json:"origin_campaign_day_budget,omitempty"`
	// SmartSwitch 节假日预算上浮，0-关闭、1-开启
	SmartSwitch *int `json:"smart_switch,omitempty"`
	// ExploreState 一键起量开关，0-关闭、1-开启
	ExploreState *int `json:"explore_state,omitempty"`
	// ExploreConfig 一键起量配置，一键起量关闭时不用传
	ExploreConfig *ExploreConfig `json:"explore_config,omitempty"`
	// SearchFlag 搜索快投开关，0-关闭、1-开启
	SearchFlag *int `json:"search_flag,omitempty"`
	// DeeplinkID Deeplink 直达链接 ID（2026-12-03 补充）。应用唤起的 APP 载体可编辑：
	// 素材中心已审核通过、未删除的 Deeplink ID，链接地址不含中文字符；微信小程序和不挂链场景不传。
	// 只改 Deeplink 时 update_fields 填 ["deeplink_id"]
	DeeplinkID uint64 `json:"deeplink_id,omitempty"`
	// UniversalLinkID Universal Link 直达链接 ID（2026-12-03 补充）。应用唤起的 APP 载体可编辑：
	// 素材中心已审核通过、未删除的 Universal Link ID；仅用 Universal Link 时受账户能力和计划优化目标限制。
	// 微信小程序和不挂链场景不传
	UniversalLinkID uint64 `json:"universal_link_id,omitempty"`
	// DetectURLLink 计划级第三方监测链接（2026-12-03 补充），HTTPS 地址。
	// 非微信小程序且优化目标为 35/36/37/38 时需要配置；43（APP 打开按钮点击量）填写需开通对应权限
	DetectURLLink string `json:"detect_url_link,omitempty"`
	// RealtimeFeedFlag 搜索意图人群追投，1-开启，0-关闭（文档 4752 版本记录 2026-11-04 新增；
	// 字段表未列出，按 4877 同名字段补上）。应用唤起编辑不支持该字段
	RealtimeFeedFlag *int `json:"realtime_feed_flag,omitempty"`
	// UpdateFields Field Mask：本次真正要更新的字段名集合（下划线命名）。2026-08-17 起建议必传：
	// 服务端以它为唯一依据判定更新哪些字段，能表达「改回默认值 / 清空」；不传回退到启发式合并。
	// ⚠️ 字符串/切片字段仍是裸类型 + omitempty，空值不进报文；靠 mask 声明为「要更新」而报文里
	// 又没有的字段，服务端按缺省处理——这正是 mask 的语义，但调用方要清楚自己发的是"清空"。
	// 零值有语义的枚举字段（time_type / limit_day_budget / conversion_type…）已改成指针，
	// 传 &0 就能真正发出 0，不再被 omitempty 吃掉。
	UpdateFields []string `json:"update_fields,omitempty"`
}

// ModifyUnitWithCreative 编辑单元及创意信息
type ModifyUnitWithCreative struct {
	// Unit 单元信息
	Unit *ModifyUnit `json:"unit,omitempty"`
	// CreativityList 创意信息
	CreativityList []ModifyCreativity `json:"creativity_list,omitempty"`
}

// ModifyUnit 编辑单元信息
type ModifyUnit struct {
	// UnitID 单元ID，当modify_type为2时必传
	UnitID uint64 `json:"unit_id,omitempty"`
	// UnitName 单元名称，最多50个字符
	UnitName string `json:"unit_name,omitempty"`
	// KeywordGenType 智能拓词类型，0-手动选词、1-智能拓词、2-手动+智能关键词定向。
	// 应用唤起仅支持已开通智能拓词能力的搜索计划；搜索自动投放固定开启；开启时单元已有关键词用 2，没有用 1
	KeywordGenType *int `json:"keyword_gen_type,omitempty"`
	// CtrConstraint 智能拓词-点击率约束
	CtrConstraint float64 `json:"ctr_constraint,omitempty"`
	// AcpConstraint 智能拓词-点击成本约束
	AcpConstraint int64 `json:"acp_constraint,omitempty"`
	// TargetPosition 目标位次，0-不限位置、1-首位、3-前三位
	TargetPosition *int `json:"target_position,omitempty"`
	// TargetType 定向类型，0-默认值（搜索位置传 0）、2-智能定向、3-高级定向
	TargetType *int `json:"target_type,omitempty"`
	// TargetInfo 定向信息
	TargetInfo *CreateTargetInfo `json:"target_info,omitempty"`
	// SearchBidRatio 搜索出价系数，默认1.0
	SearchBidRatio float64 `json:"search_bid_ratio,omitempty"`
	// UpdateFields Field Mask：本次真正要更新的字段名集合（下划线命名）。2026-08-17 起建议必传：
	// 服务端以它为唯一依据判定更新哪些字段，能表达「改回默认值 / 清空」；不传回退到启发式合并。
	// ⚠️ 字符串/切片字段仍是裸类型 + omitempty，空值不进报文；靠 mask 声明为「要更新」而报文里
	// 又没有的字段，服务端按缺省处理——这正是 mask 的语义，但调用方要清楚自己发的是"清空"。
	// 零值有语义的枚举字段（time_type / limit_day_budget / conversion_type…）已改成指针，
	// 传 &0 就能真正发出 0，不再被 omitempty 吃掉。
	UpdateFields []string `json:"update_fields,omitempty"`
}

// ModifyCreativity 编辑创意信息
type ModifyCreativity struct {
	// CreativityID 创意ID，当modify_type为3时必传
	CreativityID uint64 `json:"creativity_id,omitempty"`
	// CreativityName 创意名称，最多50个字符
	CreativityName string `json:"creativity_name,omitempty"`
	// ConversionType 组件类型，见枚举说明。0-无组件 是合法值，必须显式传。应用唤起沿用原组件类型（11-唤端组件）
	ConversionType *int `json:"conversion_type,omitempty"`
	// ConversionComponentTypes 组件位置，0-默认位置、1-置顶评论。应用唤起保留位置 0，添加置顶评论时传 [0,1]
	ConversionComponentTypes []int `json:"conversion_component_types,omitempty"`
	// ComponentConvNumIsShow 组件展示已转换人数，false-不展示是合法值，必须显式传
	ComponentConvNumIsShow *bool `json:"component_conv_num_is_show,omitempty"`
	// BarContent 搜索组件搜索词，最多6个字符
	BarContent string `json:"bar_content,omitempty"`
	// BarContentUserList 引导文案。应用唤起填写互动栏胶囊引导文案，单条不可为空且最多 6 个字符
	BarContentUserList []string `json:"bar_content_user_list,omitempty"`
	// Comment 单选评论区组件评论内容，红书小程序组件选择置顶评论时必传。应用唤起的置顶评论用 CommentUserList
	Comment string `json:"comment,omitempty"`
	// CommentUserList 自提置顶评论文案，设置或修改时填 1~5 条，每条最多 30 个字符。
	// 应用唤起须包含位置 1；已有置顶评论、只改文案时 update_fields 仅列 comment_user_list
	CommentUserList []string `json:"comment_user_list,omitempty"`
	// ClickURLs 点击监测链接
	ClickURLs []string `json:"click_urls,omitempty"`
	// ExpoURLs 曝光监测链接
	ExpoURLs []string `json:"expo_urls,omitempty"`
	// MaskGen 自动优化封面，1-开启、2-不开启
	MaskGen int `json:"mask_gen,omitempty"`
	// TitleGen 自动优化标题，1-开启、2-不开启
	TitleGen int `json:"title_gen,omitempty"`
	// TitleFills 标题信息
	TitleFills []TitleFill `json:"title_fills,omitempty"`
	// MaskFills 图片信息
	MaskFills []MaskFill `json:"mask_fills,omitempty"`
	// LandingPageType 落地页组件类型，1-表单、2-外跳链接
	LandingPageType int `json:"landing_page_type,omitempty"`
	// JumpURL 外跳链接，产品种草使用聚光或自研落地页组件时可填。
	// 应用唤起的唤端组件（conversion_type=11）由系统根据计划直达链接生成，创意层不支持填写或修改
	JumpURL string `json:"jump_url,omitempty"`
	// PoiJumpType poi组件-跳转类型，poi-门店详情、poi_list-门店列表
	PoiJumpType string `json:"poi_jump_type,omitempty"`
	// PoiID poi组件-id
	PoiID string `json:"poi_id,omitempty"`
	// PrimaryTitle 唤端组件主标题（2026-12-03 补充），仅唤端组件（conversion_type=11）。
	// 修改时不得为空，最多 11 个计数单位（中文计 1，数字/字母/符号通常计 0.5）；只改主标题时 update_fields 填 ["primary_title"]
	PrimaryTitle string `json:"primary_title,omitempty"`
	// AppCompIcon 唤端组件主图（2026-12-03 补充），仅应用唤起的唤端组件，修改时不得清空。
	// 支持 PNG 图片的 Base64 或可访问的图片 URL（已有小红书 CDN 地址可直接提交），尺寸 78×78
	AppCompIcon string `json:"app_comp_icon,omitempty"`
	// IOSDownloadLink iOS 兜底下载链接（2026-12-03 补充），仅唤端组件，唤起失败后的 iOS 下载；
	// 金融行业的微信小程序载体不支持填写
	IOSDownloadLink string `json:"ios_download_link,omitempty"`
	// AndroidDownloadLink Android 兜底下载链接（2026-12-03 补充），仅唤端组件，唤起失败后的 Android 下载；
	// 金融行业的微信小程序载体不支持填写
	AndroidDownloadLink string `json:"android_download_link,omitempty"`
	// FallBackJumpURL 唤端失败后的兜底跳转链接（2026-12-03 补充），仅唤端组件。
	// 修改时不得清空，须以 https:// 开头、不含中文字符，域名须在允许范围内
	FallBackJumpURL string `json:"fall_back_jump_url,omitempty"`
	// UpdateFields Field Mask：本次真正要更新的字段名集合（下划线命名）。2026-08-17 起建议必传：
	// 服务端以它为唯一依据判定更新哪些字段，能表达「改回默认值 / 清空」；不传回退到启发式合并。
	// ⚠️ 字符串/切片字段仍是裸类型 + omitempty，空值不进报文；靠 mask 声明为「要更新」而报文里
	// 又没有的字段，服务端按缺省处理——这正是 mask 的语义，但调用方要清楚自己发的是"清空"。
	// 零值有语义的枚举字段（time_type / limit_day_budget / conversion_type…）已改成指针，
	// 传 &0 就能真正发出 0，不再被 omitempty 吃掉。
	UpdateFields []string `json:"update_fields,omitempty"`
}

// UpdateResponse 新创编编辑 API Response（data为null）
type UpdateResponse struct {
	model.BaseResponse
}
