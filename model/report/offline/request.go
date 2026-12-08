package offline

import (
	"github.com/jundaychan/spotlight-mapi/enum"
	"github.com/jundaychan/spotlight-mapi/util"
)

// Request 离线报表数据 API Request
type Request struct {
	// AdvertiserID 广告主ID
	AdvertiserID uint64 `json:"advertiser_id"`
	// StartDate 开始时间，格式 yyyy-MM-dd
	StartDate string `json:"start_date,omitempty"`
	// EndDate 结束时间，格式 yyyy-MM-dd
	EndDate string `json:"end_date,omitempty"`
	// TimeUnit 时间维度：
	// "DAY"：分天
	// "HOUR"：分时
	// "SUMMARY"：汇总,默认分天
	TimeUnit enum.TimeUnit `json:"time_unit,omitempty"`
	// SortColumn 排序字段见附录column字段
	SortColumn string `json:"sort_column,omitempty"`
	// Sort 升降序asc：升序desc：降序
	Sort enum.SortType `json:"sort,omitempty"`
	// PageNum 页数，默认1
	PageNum int64 `json:"page_num,omitempty"`
	// PageSize 页大小，默认20,最大500
	PageSize int64 `json:"page_size,omitempty"`
	// MarketingStrategy 营销诉求过滤条件：
	// 3：商品销售日常推广
	// 4：产品种草
	// 8：直播推广_日常推广
	// 9：客资收集
	// 10：抢占赛道
	// 14：直播推广_直播预热
	MarketingStrategy []int `json:"marketing_strategy,omitempty"`
	// BiddingStrategy 出价方式过滤条件：2：手动出价3：自动出价
	BiddingStrategy []int `json:"bidding_strategy,omitempty"`
	// OptimizeTarget 推广目标过滤条件：
	// 0：点击量
	// 1：互动量
	// 3：表单提交量
	// 4：商品成单量
	// 5：私信咨询量
	// 6：直播间观看量
	// 11：商品访客量
	// 12：落地页访问量
	// 13：私信开口量
	// 14：有效观看量
	// 18：站外转化量
	// 20：TI人群规模
	// 21：行业商品成单
	// 23：直播预热量
	// 24：直播间成交
	// 25：直播间支付ROI
	// 35:APP打开（唤起）
	// 36:APP进店（唤起）
	// 37:APP互动（唤起）
	// 38:APP成交-订单数（唤起）
	// 43:APP打开按钮点击量
	OptimizeTarget []int `json:"optimize_target,omitempty"`
	// Placement 广告类型过滤条件
	// 1：信息流推广
	// 2：搜索推广
	// 4：全站智投
	// 7：视频内流
	Placement []int `json:"placement,omitempty"`
	// PromotionTarget 推广标的类型过滤条件
	// 1：笔记
	// 2：商品
	// 9：落地页
	// 18：直播间
	// 商品、落地页、直播间笔记只能三选一
	PromotionTarget []int `json:"promotion_target,omitempty"`
	// BuildType 搭建方式过滤条件
	// 0：标准搭建
	// 1：省心智投
	// 单元层文档已标「字段已下线」，改用 DeliveryMode
	BuildType []int `json:"build_type,omitempty"`
	// DeliveryMode 投放模式（文档账户/计划层叫「搭建方式」）过滤条件，账户/计划/单元/创意/关键词层通用
	// 0：手动投放
	// 1：自动投放
	DeliveryMode []int `json:"delivery_mode,omitempty"`
	// DataCaliber 数据指标归因时间类型，0 有语义所以用指针：
	// 0-计费时间（计划/单元/创意/关键词层文档写「点击时间」） 1-转化时间
	DataCaliber *int `json:"data_caliber,omitempty"`
	// NoteUserID 笔记作者ID，仅创意层级离线报表
	NoteUserID string `json:"note_user_id,omitempty"`
	// SplitColumns 细分条件(相当于group by)
	// marketingTarget：营销诉求
	// buildType：搭建方式
	// placement：广告类型
	// optimizeTarget：推广目标
	// biddingStrategy：出价方式
	// promotionTarget：推广标的类型
	// jumpType：创意跳转类型
	// itemId：商品
	// pageId：落地页
	// liveRedId：直播间笔记
	// keyword：关键词
	// deliveryMode：投放模式
	// countryName / province / city：国家 / 省份 / 城市
	// gender / age / device：性别 / 年龄 / 平台
	// targetDetail：精准定向
	// searchFeedType：搜索人群追投
	// aigcType：AI 智能笔记（账户层）
	// 各层支持的取值不同，以对应报表文档为准
	SplitColumns []string `json:"split_columns,omitempty"`
	// Programmatic 创意组合方式过滤条件
	// 0：自定义创意
	// 1：程序化创意
	Programmatic []int `json:"programmatic,omitempty"`
	// MarketingTarget 营销诉求过滤条件
	// 3-商品推广_日常推广
	// 4-产品种草
	// 8-直播推广_日常推广
	// 9-客资收集
	// 10-抢占赛道
	// 14-直播推广_直播预告
	// 15-商品推广_店铺拉新
	// 16-应用推广_应用唤起
	// 17-外溢种草
	// 13-种草直达 20-应用下载 21-应用推广-小程序推广 23-引流电商-种草直达
	MarketingTarget []int `json:"marketing_target,omitempty"`
	// Filters 通用筛选条件(乘风用)。如按投放方式 deliveryMode(自定义:0/托管:1)筛选：
	// {Column:"deliveryMode", Operator:"in", Values:[]int{1}}
	Filters []FilterClause `json:"filters,omitempty"`
	// Columns 查询指标（camelCase，如 fee / msgLeadsNum）。2026-09-20 起按需查询，
	// 10-01 之后不传只回基础指标；各报表口可用的列见 report.Columns(gateway)，
	// 本包 api 函数在它为空时自动补全。
	Columns []string `json:"columns,omitempty"`
	// CreationType 创建方式，仅账户层级离线报表：不传只查标准投；全部 = [0,1,2,4]
	// （实测单独传 [0] / [1] 等会被拒「创建方式参数不正确」）。
	CreationType []int `json:"creation_type,omitempty"`
}

// FilterClause 通用筛选子句，对应 filters:[{column,operator,values}]。
//
// 聚光计划/单元/创意/关键词离线报表文档的 filters：column 可选 campaignId / unitId / fee /
// impression / click / interaction，operator 可选 > / < / in，values 文档类型为 string[]。
// 本字段沿用 []int（乘风按 deliveryMode 筛选在用），按 ID / 金额筛选时数值照样能发。
type FilterClause struct {
	// Column 筛选列，如 deliveryMode / campaignId / unitId / fee / impression / click / interaction
	Column string `json:"column"`
	// Operator 操作符：> 大于 / < 小于 / in 等于
	Operator string `json:"operator,omitempty"`
	// Values 取值
	Values []int `json:"values,omitempty"`
}

// Encode implement PostRequest interface
func (r Request) Encode() []byte {
	return util.JSONMarshal(r)
}
