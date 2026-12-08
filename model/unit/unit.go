package unit

import (
	"github.com/jundaychan/spotlight-mapi/enum"
)

// Unit 广告单元
type Unit struct {
	// ID 单元id
	ID uint64 `json:"id"`
	// CampaignID 计划id
	CampaignID uint64 `json:"campaign_id"`
	// Name 单元名称
	Name string `json:"name,omitempty"`
	// Enable 投放状态：0：暂停1：投放中
	Enable int `json:"enable"`
	// UnitFilterState 单元状态
	// 1-已删除 2-未开始 3-已结束 4-暂停 5-处于暂停时段 6-已被计划暂停 7-现金余额不足 8-计划预算不足
	// 9-所有未删除状态 10-有效 11-账户日预算不足 12-广告组预算不足 13-广告组暂停
	UnitFilterState int `json:"unit_filter_state"`
	// EventBid 出价,单位(分)
	EventBid int64 `json:"event_bid"`
	// TargetType 定向类型1-通投,2-智能定向,3-高级定向
	TargetType enum.UnitTargetType `json:"target_type"`
	// ItemIDs 商品ID
	ItemIDs []string `json:"item_ids,omitempty"`
	// NoteIDs 笔记ID
	NoteIDs []string `json:"note_ids,omitempty"`
	// LiveUserID 直播用户ID
	LiveUserID string `json:"live_user_id,omitempty"`
	// PageID 落地页ID
	PageID string `json:"page_id,omitempty"`
	// LandingPageURL 	落地页Url
	LandingPageURL string `json:"landing_page_url,omitempty"`
	// UnitExternalPageURL 外链Url
	UnitExternalPageURL string `json:"unit_external_page_url,omitempty"`
	// LandingPageType 落地页链接类型:1-表单,2-外跳链接，0-默认值，无实际意义
	LandingPageType enum.LandingPageType `json:"landing_page_type"`
	// TargetPosition 抢占资源1-首位,3-第三位，0-不限位置
	TargetPosition int `json:"target_position"`
	// TargetGoal 抢占目标1-点击抢占市场份额，0-默认值，无实际意义
	TargetGoal int `json:"target_goal"`
	// WordTagName 词包名称
	WordTagName string `json:"word_tag_name,omitempty"`
	// ProportionGoal 占比目标
	ProportionGoal float64 `json:"proportion_goal"`
	// BusinessTreeName 推广业务信息示例：生活服务>婚纱摄影;美妆个护;母婴>母婴食品>奶粉
	BusinessTreeName string `json:"business_tree_name,omitempty"`
	// UnitLandingPageDesc 落地页表单描述
	UnitLandingPageDesc []string `json:"unit_landing_page_desc,omitempty"`
	// KeywordTargetPeriod 关键词定向行为周期，单位天，枚举包括 3，7，15，30
	KeywordTargetPeriod int `json:"keyword_target_period"`
	// KeywordTargetAction 关键词定向行为1:搜索,2:互动,3:阅读
	KeywordTargetAction []enum.KeywordTargetAction `json:"keyword_target_action,omitempty"`
	// SubstitutedUserID 代投账号b的userId
	SubstitutedUserID string `json:"substituted_user_id,omitempty"`
	// CreateTime 单元创建时间
	CreateTime string `json:"create_time,omitempty"`
	// UpdateTime 单元修改时间
	UpdateTime string `json:"update_time,omitempty"`
	// ItemNoteInfo 单元标的信息
	ItemNoteInfo []ItemNoteConfig `json:"item_note_info,omitempty"`
	// SpuNoteInfo spu&笔记标的信息
	SpuNoteInfo []SpuNoteConfig `json:"spu_note_info,omitempty"`
	// TargetConfig 定向信息
	TargetConfig *TargetConfig `json:"target_config,omitempty"`
	// KeywordGenType 单元选词方式： -1:无意义默认值 0:手动选词 1:智能拓词 2:手动+智能
	KeywordGenType enum.KeywordGenType `json:"keyword_gen_type"`
	// KeywordWithBid 关键词出价
	// 注意：响应字段名是复数 keyword_with_bids，编辑/创建单元请求里是单数 keyword_with_bid
	KeywordWithBid []KeywordWithBid `json:"keyword_with_bids,omitempty"`
	// NotAvailableStatus 不可用状态： 0:单元下创意不为空 1:单元下创意为空
	NotAvailableStatus int `json:"not_available_status"`
	// AigcNoteBlackRec aigc 智能笔记 0-关闭、1-开启
	AigcNoteBlackRec int `json:"aigc_note_black_rec"`
	// CreationType 创建类型 0-标准投，1-简单投，2-留资快投，3-R2，4-简单投半自动
	CreationType int `json:"creation_type"`
	// SearchBidRatio 搜索出价系数(应用推广全站智投)，范围为1.0-10.0，最多保留1位小数
	SearchBidRatio float64 `json:"search_bid_ratio"`
}

// ItemNoteConfig 单元标的信息
type ItemNoteConfig struct {
	// ItemID 商品id
	ItemID string `json:"item_id,omitempty"`
	// NoteIDs 绑定的笔记id
	NoteIDs []string `json:"note_ids,omitempty"`
}

// SpuNoteConfig spu&笔记标的信息
type SpuNoteConfig struct {
	// SpuID spuid
	SpuID string `json:"spu_id,omitempty"`
	// NoteIDs 绑定的笔记id
	NoteIDs []string `json:"note_ids,omitempty"`
}

// KeywordWithBid 选词出价
type KeywordWithBid struct {
	// KeywordID 关键词ID（仅单元列表响应返回）
	KeywordID uint64 `json:"keyword_id,omitempty"`
	// Keyword 关键词
	Keyword string `json:"keyword,omitempty"`
	// Bid 关键词出价，单位分；编辑单元时手动出价在0.3-10元之间，自动出价时为0
	Bid int64 `json:"bid,omitempty"`
	// KeywordSource 关键词来源
	// 2：旧通道来源
	// 11：笔记id通道
	// 14：笔记行业通道
	// 15：笔记类目通道
	// 16：笔记图模型通道
	// 18：笔记id-v2通道
	// 20：以词推词核心term通道
	// 21：以词推词queryRewrite通道
	// 25：以词推词ES通道
	// 31：商品id通道
	// 32：商品spu类目通道
	// 35：商品类目通道
	// 36：商品行业通道
	// 50：表单默认通道
	// 51：表单行业通道
	// 57：表单pageId通道
	// 102：在线向量召回通道
	// 103：高相关性通道
	// 110：智投话题通道
	// 113：基础词包通道
	// 120：智投默认通道
	// 131：智投swing通道
	// 211：抢赛道通道
	KeywordSource int `json:"keyword_source,omitempty"`
	// PhraseMatchType 匹配方式
	// 0:精确匹配
	// 1:短语匹配
	// 2:智能匹配
	// 3:精确包含（仅单元列表响应可能出现）
	// 编辑单元时只能传 0 精确匹配 / 1 短语匹配，其它值会报错
	PhraseMatchType *enum.PhraseMatchType `json:"phrase_match_type,omitempty"`
	// FeedBid 搜索追投出价，单位分；开启搜索追投时必填，0.3-10元
	FeedBid int64 `json:"feed_bid,omitempty"`
}
