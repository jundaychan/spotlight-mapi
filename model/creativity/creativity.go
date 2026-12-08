package creativity

// Creativity 创意
type Creativity struct {
	// AdvertiserID 广告主ID
	AdvertiserID uint64 `json:"advertiser_id"`
	// CampaignID 计划ID
	CampaignID uint64 `json:"campaign_id"`
	// UnitID 单元ID
	UnitID uint64 `json:"unit_id"`
	// CreativityID 创意ID
	CreativityID uint64 `json:"creativity_id"`
	// CreativityName 创意名称
	CreativityName string `json:"creativity_name,omitempty"`
	// CreativityEnable 创意开启状态
	CreativityEnable int `json:"creativity_enable"`
	// CreativityFilterState 创意状态
	// 1 已删除 2 所有未删除状态 3 暂停 4 已被单元暂停 5 已被计划暂停 6-审核拒绝 7-审核中 8 有效 9 商品状态异常
	// 10 单元未开始 11 单元已结束 12 单元处于暂停时段 13-计划预算不足 14-现金余额不足 16-账户日预算不足
	CreativityFilterState int `json:"creativity_filter_state"`
	// CreativityCreateTime 创意创建时间 yyyy-MM-dd HH:mm:ss
	CreativityCreateTime string `json:"creativity_create_time,omitempty"`
	// CreativityUpdateTime 创意更新时间 yyyy-MM-dd HH:mm:ss
	CreativityUpdateTime string `json:"creativity_update_time,omitempty"`
	// MaterialType 物料载体类型 1 笔记 2 h5 3 商品 13 直播间
	MaterialType int `json:"material_type"`
	// ConversionType 组件类型，
	// 0: 无组件，1：商品组件2: 落地页组件，3: 私信组件，4: 直播组件5: poi门店组件6: 外链商品7: 直播间8: 搜索组件9: 小程序组件10：留资组件11：唤端组件（新功能，后续支持）
	ConversionType int `json:"conversion_type"`
	// NoteID 笔记id
	NoteID string `json:"note_id,omitempty"`
	// NoteType 笔记类型 1 图文笔记 2 视频笔记
	NoteType int `json:"note_type"`
	// CustomMask 自选封面，仅固定首图为封面传2，笔记全部图片均可作为封面传1，（默认0）
	// 智能创意相关字段，支持控制原笔记的图片是否可参与创意优选
	CustomMask int `json:"custom_mask"`
	// CustomTitle 是否自提标题 是传1，否传2，（默认0）
	// 智能创意相关字段，支持自定义更多的标题来参与创意优选
	CustomTitle int `json:"custom_title"`
	// TitleFills 自提标题，和笔记原标题共计上限10条。是否自提标题为“2”时，传了无效
	TitleFills []string `json:"title_fills,omitempty"`
	// MaskGen 是否开启自动优化封面 是传1，否传2，（默认0）
	MaskGen int `json:"mask_gen"`
	// TitleGen 是否开启自动优化标题 是传1，否传2，（默认0）
	TitleGen int `json:"title_gen"`
	// MaskPrefer 是否开启封面优选
	// 注意：文档写的是 mask_prefer，上游实际返回的字段名是 mask_prfer（实测全部创意均如此）
	MaskPrefer bool `json:"mask_prfer"`
	// TitleMaskPrefer 是否开启标题优选
	TitleMaskPrefer bool `json:"title_mask_prefer"`
	// AuditStatus 审核状态 0-创建待审核; 1-审核通过; 2-审核拒绝; 3-修改待审核; 7-审核通过(私密笔记);
	AuditStatus int `json:"audit_status"`
	// CreativityAuditState 创意审核状态
	// 1-审核拒绝 2-审核中 3-审核通过 4-审核通过（私密） 99-不满足审核条件（创意审核中且无效时）
	CreativityAuditState int `json:"creativity_audit_state"`
	// AuditComment 审核备注（驳回原因），key可忽略，value为具体审核原因文字表述
	AuditComment map[string]string `json:"audit_comment,omitempty"`
	// PageID 落地页id
	PageID string `json:"page_id,omitempty"`
	// ClickURLs 点击URL
	ClickURLs []string `json:"click_urls,omitempty"`
	// ExpoURLs 曝光URL
	ExpoURLs []string `json:"expo_urls,omitempty"`
	// JumpURL 落地页/跳转URL
	JumpURL string `json:"jump_url,omitempty"`
	// BarContent 按钮文案内容
	// 落地页组件类型：立即参与、立即购买、立即领取、立即预约；私信组件类型：立即咨询、立即参与、立即领取、立即预约；
	BarContent string `json:"bar_content,omitempty"`
	// H5ItemInfo 商品信息
	H5ItemInfo interface{} `json:"h5_item_info,omitempty"`
	// H5PageInfo 落地页信息
	H5PageInfo interface{} `json:"h5_page_info,omitempty"`
	// H5MaterialInfo 程序化创意素材
	H5MaterialInfo interface{} `json:"h5_material_info,omitempty"`
	// Image 创意图片
	Image string `json:"image,omitempty"`
	// ItemInvalidReason 商品状态异常原因
	ItemInvalidReason int `json:"item_invalid_reason"`
	// ConversionComponentTypes 组件位置，0：默认位置，1：置顶评论
	ConversionComponentTypes []int `json:"conversion_component_types,omitempty"`
	// Comment 置顶评论文案，当conversion_component_types包含置顶评论时，评论文案
	Comment string `json:"comment,omitempty"`
	// Programmatic 是否是程序化创意	0-非程序化创意1-程序化创意
	Programmatic int `json:"programmatic"`
	// CreativityExtraInfo 创意extrainfo
	CreativityExtraInfo string `json:"creativity_extra_info,omitempty"`
	// IntoShopParam 店铺小程序转化组件填写参数
	IntoShopParam string `json:"into_shop_param,omitempty"`
	// BootScreenInfo 开屏创意
	BootScreenInfo interface{} `json:"boot_screen_info,omitempty"`
	// PoiID poiId
	PoiID string `json:"poi_id,omitempty"`
	// PoiJumpType poi组件跳转类型
	PoiJumpType string `json:"poi_jump_type,omitempty"`
	// MonitorCompany 监测公司
	MonitorCompany string `json:"monitor_company,omitempty"`
	// MonitorParams 监测参数配置
	MonitorParams string `json:"monitor_params,omitempty"`
	// AdBizItemID 广告业务ID
	AdBizItemID string `json:"ad_biz_item_id,omitempty"`
	// ItemID 商品id
	ItemID string `json:"item_id,omitempty"`
	// Title 直播标题	直播推广-标的为直播间时 推广标的为直播时选
	Title string `json:"title,omitempty"`
	// GoodsSellingPoint 商品卖点
	GoodsSellingPoint string `json:"goods_selling_point,omitempty"`
	// DataPostURL 数据回传url
	DataPostURL string `json:"data_post_url,omitempty"`
	// KosMsgType kos私信承接方	0-私信tok1-私信tob
	KosMsgType int `json:"kos_msg_type"`
	// QualInfo 资质信息
	QualInfo *QualInfo `json:"qual_info,omitempty"`
	// MiniProgramPath 小程序组件path
	MiniProgramPath string `json:"mini_program_path,omitempty"`
	// PrimaryTitle 主标题
	PrimaryTitle string `json:"primary_title,omitempty"`
	// ActionButtonContent 跳转文案
	ActionButtonContent string `json:"action_button_content,omitempty"`
	// HorseRacingResult 赛马结果，枚举，【优胜】或者为【-】
	HorseRacingResult string `json:"horse_racing_result,omitempty"`
	// NoteUserID 笔记作者id
	NoteUserID string `json:"note_user_id,omitempty"`
	// CreationType 创建类型 0-标准投，1-简单投，2-留资快投，4-简单投半自动
	CreationType int `json:"creation_type"`
}
