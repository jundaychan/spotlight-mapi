package report

import (
	"encoding/json"

	"github.com/jundaychan/spotlight-mapi/model"
)

// DataReportDTO 数据指标
type DataReportDTO struct {
	// Fee 推广消费金额
	Fee model.Float64 `json:"fee"`
	// Impression 推广展现量
	Impression model.Int64 `json:"impression"`
	// Click 推广点击量；视频流中「观看视频5s」记做一次点击
	Click model.Int64 `json:"click"`
	// Ctr 点击率; 推广点击量/推广展现量*100%
	Ctr model.Float64 `json:"ctr"`
	// Acp 平均点击成本; 推广消费/推广点击量
	Acp model.Float64 `json:"acp"`
	// Cpm 平均千次曝光; 推广消费/推广展现量*1000
	Cpm model.Float64 `json:"cpm"`
	// Like 点赞; 用户点击推广后1小时内，对笔记的点赞量
	Like model.Int64 `json:"like"`
	// Comment 评论; 用户点击推广后1小时内，对笔记的评论量
	Comment model.Int64 `json:"comment"`
	// Collect 收藏;用户点击推广后1小时内，对笔记的收藏量
	Collect model.Int64 `json:"collect"`
	// Follow 关注;用户点击推广后，对笔记作者的关注量
	Follow model.Int64 `json:"follow"`
	// Share 分享;用户点击推广后1小时内，对笔记进行站内或站外分享量, 支持2021.07.07之后的数据
	Share model.Int64 `json:"share"`
	// Interaction 互动量; 点赞、收藏、关注、评论、分享5个互动行为指标之和
	Interaction model.Int64 `json:"interaction"`
	// Cpi 平均互动成本; 消费/互动量
	Cpi model.Float64 `json:"cpi"`
	// ActionButtonClick 行动按钮点击量; 不同类型创意包含的组件点击量，包含预告组件点击
	ActionButtonClick model.Int64 `json:"action_button_click"`
	// ActionButtonCtr 行动按钮点击率; 行动按钮点击量/点击量
	ActionButtonCtr model.Float64 `json:"action_button_ctr"`
	// Screenshot 截图; 用户点击推广后1小时内，对笔记进行截图的次数
	Screenshot model.Int64 `json:"screenshot"`
	// PicSave 保存图片; 用户点击推广后1小时内，保存笔记中图片的次数
	PicSave model.Int64 `json:"pic_save"`
	// ReservePv 预告组件点击; 用户点击推广1小时内，在账户内的预约人次。不去重
	ReservePv model.Int64 `json:"reserve_pv"`
	// ClkLiveEntryPv 直播间观看次数; 用户点击推广后24小时内，进入直播间的总次数
	ClkLiveEntryPv model.Int64 `json:"clk_live_entry_pv"`
	// ClkLiveEntryPvCost 直播间观看成本; 推广消费/直播间观看次数
	ClkLiveEntryPvCost model.Float64 `json:"clk_live_entry_pv_cost"`
	// ClkLiveAvgViewTime 直播间人均停留时长; 用户点击推广后24小时内，进入直播间后的平均观看时长（单位：分钟）
	ClkLiveAvgViewTime model.Float64 `json:"clk_live_avg_view_time"`
	// ClkLiveAllFollow 直播间新增粉丝量; 用户点击推广后24小时内，进入直播间后在直播间内关注主播的总次数
	ClkLiveAllFollow model.Int64 `json:"clk_live_all_follow"`
	// ClkLive5sEntryPv 直播间有效观看次数; 用户点击推广后24小时内，进入直播间后停留时长大于等于5秒的总次数
	ClkLive5sEntryPv model.Int64 `json:"clk_live_5s_entry_pv"`
	// ClkLive5sEntryUvCost 直播间有效观看成本; 推广消费/直播间有效观看人次
	ClkLive5sEntryUvCost model.Float64 `json:"clk_live_5s_entry_uv_cost"`
	// ClkLiveComment 直播间评论次数; 用户点击推广后24小时内，进入直播间后在直播间内评论的总次数
	ClkLiveComment model.Int64 `json:"clk_live_comment"`
	// SearchCmtClick 搜索组件点击量; 点击推广搜索组件的次数
	SearchCmtClick model.Int64 `json:"search_cmt_click"`
	// SearchCmtClickCvr 搜索组件点击转化率; 搜索组件点击量/点击量
	SearchCmtClickCvr model.Float64 `json:"search_cmt_click_cvr"`
	// SearchCmtAfterRead 搜后阅读量; 点击组件后的搜索场景阅读量
	SearchCmtAfterRead model.Int64 `json:"search_cmt_after_read"`
	// SearchCmtAfterReadAvg 平均搜后阅读笔记篇数
	SearchCmtAfterReadAvg model.Float64 `json:"search_cmt_after_read_avg"`
	// GoodsVisit 进店访问量; 用户点击推广后的7日内，对客户所绑定小红书店铺首页或商品详情页的访问总次数
	GoodsVisit model.Int64 `json:"goods_visit"`
	// GoodsVisitPrice 进店访问成本; 推广消费/进店访问量
	GoodsVisitPrice model.Float64 `json:"goods_visit_price"`
	// SellerVisit 商品访客量; 用户点击推广后的7日内，对客户所绑定小红书店铺首页或商品详情页的访问总人数
	SellerVisit model.Int64 `json:"seller_visit"`
	// SellerVisitPrice 商品访客成本; 推广消费/商品访客量
	SellerVisitPrice model.Float64 `json:"seller_visit_price"`
	// ShoppingCartAdd 商品加购量; 用户点击推广后的7日内，对客户所绑定小红书店铺全部商品加入购物车的总次数
	ShoppingCartAdd model.Int64 `json:"shopping_cart_add"`
	// AddCartPrice 商品加购成本; 推广消费/商品加购量
	AddCartPrice model.Float64 `json:"add_cart_price"`
	// PresaleOrderNum7d 7日预售订单量; 用户点击推广后的7日内，对客户所绑定小红书店铺和直播间全部预售商品，完成预售定金支付的总订单数
	PresaleOrderNum7d model.Int64 `json:"presale_order_num_7d"`
	// PresaleOrderGmv7d 7日预售订单金额; 用户点击推广后的7日内，对客户所绑定小红书店铺和直播间全部预售商品，完成预售定金支付的订单所对应的商品总金额（含定金与应支付尾款）
	PresaleOrderGmv7d model.Float64 `json:"presale_order_gmv_7d"`
	// GoodsOrder 7日下单订单量; 用户点击广告后，7天内在广告主绑定的店铺，对全部商品的创建订单数之和
	GoodsOrder model.Int64 `json:"goods_order"`
	// GoodsOrderPrice 7日下单订单成本; 推广消费/7日下单订单量
	GoodsOrderPrice model.Float64 `json:"goods_order_price"`
	// Rgmv 7日下单金额; 用户点击广告后，7天内在广告主绑定的店铺，对全部商品的支付金额之和（含退款金额）
	Rgmv model.Float64 `json:"rgmv"`
	// Roi 7日下单ROI; rgmv/消费
	Roi model.Float64 `json:"roi"`
	// SuccessGoodsOrder 7日支付订单量; 用户点击推广后的7日内，对客户所绑定小红书店铺和直播间全部商品的支付总订单数量
	SuccessGoodsOrder model.Int64 `json:"success_goods_order"`
	// ClickOrderCvr 7日支付转化率; 7日支付订单量/推广点击数*100%
	ClickOrderCvr model.Float64 `json:"click_order_cvr"`
	// PurchaseOrderPrice7d 7日支付订单成本; 推广消费/7日支付订单量
	PurchaseOrderPrice7d model.Float64 `json:"purchase_order_price_7d"`
	// PurchaseOrderGmv7d 7日支付金额; 用户点击推广后的7日内，对客户所绑定小红书店铺和直播间全部商品的支付总订单金额
	PurchaseOrderGmv7d model.Float64 `json:"purchase_order_gmv_7d"`
	// PurchaseOrderRoi7d 7日支付ROI; 7日支付金额/推广消费
	PurchaseOrderRoi7d model.Float64 `json:"purchase_order_roi_7d"`
	// ClkLiveRoomOrderNum 直播间支付订单量; 用户点击推广后的24小时内，在直播间内全部商品的支付总订单量
	ClkLiveRoomOrderNum model.Int64 `json:"clk_live_room_order_num"`
	// LiveAverageOrderCost 直播间支付订单成本; 推广消费/直播间支付订单量（旧 tag 拼成 averate，上游键是 average，这列一直是 0）
	LiveAverageOrderCost model.Float64 `json:"live_average_order_cost"`
	// ClkLiveRoomRgmv 直播间支付金额; 用户点击推广后的24小时内，在直播间内全部商品的支付总订单金额
	ClkLiveRoomRgmv model.Float64 `json:"clk_live_room_rgmv"`
	// ClkLiveRoomRoi 直播间支付ROI; 直播间支付金额/推广消费
	ClkLiveRoomRoi model.Float64 `json:"clk_live_room_roi"`
	// Leads 表单提交; 用户点击广告后成功提交表单的次数
	Leads model.Int64 `json:"leads"`
	// LeadsCpl 表单成本; 消费/表单数
	LeadsCpl model.Float64 `json:"leads_cpl"`
	// LandingPageVisit 落地页访问量（行为时间）; 推广落地页访问量，时间记录在行为时间上
	LandingPageVisit model.Int64 `json:"landing_page_visit"`
	// LeadsButtonImpression 表单按钮曝光量（行为时间）; 推广表单按钮曝光量，时间记录在行为时间上
	LeadsButtonImpression model.Int64 `json:"leads_button_impression"`
	// ValidLeads 有效表单; 用户提交表单后7天内，有过进一步的沟通行为（需要您回传此事件）；转化记录在计费时间上
	ValidLeads model.Int64 `json:"valid_leads"`
	// ValidLeadsCpl 有效表单成本; 消费/有效表单
	ValidLeadsCpl model.Float64 `json:"valid_leads_cpl"`
	// LeadsCvr 表单转化率; 表单数/点击数
	LeadsCvr model.Float64 `json:"leads_cvr"`
	// PhoneCallCnt 电话拨打; 用户点击推广后拨打电话的次数（仅支持自研落地页，需要您回传此事件）；转化记录在计费时间上
	PhoneCallCnt model.Int64 `json:"phone_call_cnt"`
	// PhoneCallSuccCnt 电话接通; 用户拨打电话后7天内，能拨通电话的次数（仅支持自研落地页，需要您回传此事件）；转化记录在计费时间上
	PhoneCallSuccCnt model.Int64 `json:"phone_call_succ_cnt"`
	// WechatCopyCnt 微信复制; 用户点击推广后，用户点击推广后成功复制微信号的次数，（仅支持自研落地页，需要您回传此事件）；转化记录在计费时间上
	WechatCopyCnt model.Int64 `json:"wechat_copy_cnt"`
	// WechatCopySuccCnt 微信加为好友; 用户复制微信后7天内，成功复制微信且成功加为好友（仅支持自研落地页，需要您回传此事件）；转化记录在计费时间上
	WechatCopySuccCnt model.Int64 `json:"wechat_copy_succ_cnt"`
	// IdentityCertCnt 身份认证; 用户点击推广后，用户点击推广后成功完成身份认证的次数（仅支持自研落地页，需要您回传此事件）；转化记录在计费时间上
	// （旧 tag 拼成 identity_cert_cnt，上游键是 identity_certi_cnt，这列一直是 0）
	IdentityCertCnt model.Int64 `json:"identity_certi_cnt"`
	// CommodityBuyCnt 商品购买; 用户点击推广后，用户点击推广后成功完成付费的次数（仅支持自研落地页，需要您回传此事件）；转化记录在计费时间上
	CommodityBuyCnt model.Int64 `json:"commodity_buy_cnt"`
	// MessageUser 私信咨询人数; 用户点击推广后24小时内，通过推广产生私信对话的用户数（包括点击私信组件、专业号主页咨询等）
	MessageUser model.Int64 `json:"message_user"`
	// Message 私信咨询条数; 用户点击推广后24小时内，通过推广产生私信对话的条数
	Message model.Int64 `json:"message"`
	// MessageConsult 私信咨询数; 用户点击推广后24小时内，至少产生过一次咨询记一个私信咨询数（包括点击私信组件、专业号主页咨询等）
	MessageConsult model.Int64 `json:"message_consult"`
	// InitiativeMessage 私信开口数; 用户点击推广24小时内，至少产生过一次开口行为记一个私信开口数
	InitiativeMessage model.Int64 `json:"initiative_message"`
	// MessageConsultCpl 私信咨询成本; 消耗/私信咨询数
	MessageConsultCpl model.Float64 `json:"message_consult_cpl"`
	// InitiativeMessageCpl 私信开口成本; 消耗/私信开口数
	InitiativeMessageCpl model.Float64 `json:"initiative_message_cpl"`
	// MsgLeadsNum 私信留资数; 用户点击推广后7日内，成功留资转化的次数（需要在私信回复工具上进行客资标注）
	MsgLeadsNum model.Int64 `json:"msg_leads_num"`
	// MsgLeadsCost 私信留资成本; 消耗/私信留资数
	MsgLeadsCost model.Float64 `json:"msg_leads_cost"`
	// ExternalGoodsVisit24h 行业商品点击量; 用户点击广告组件进行跳转的行为次数
	ExternalGoodsVisit24h model.Int64 `json:"external_goods_visit_24h"`
	// ExternalGoodsVisitRate24h 行业商品点击转化率; 行业商品点击量 / 点击量
	ExternalGoodsVisitRate24h model.Float64 `json:"external_goods_visit_rate_24h"`
	// ExternalGoodsOrder7 行业商品成交订单量（7日); 用户点击广告后，7天内对全部商品的创建且成功支付订单数之和。视频流场景下，用户曝光广告后，7天内对全部商品的创建且成功支付订单数之和。
	ExternalGoodsOrder7 model.Int64 `json:"external_goods_order_7"`
	// ExternalRgmv7 行业商品GMV（7日）; 用户点击广告后，7天内对全部商品的成交金额之和。视频流场景下，用户曝光广告后，7天内对全部商品的成交金额之和。
	ExternalRgmv7 model.Float64 `json:"external_rgmv_7"`
	// ExternalGoodsOrderPrice7 行业商品成交订单成本（7日）; 消费 / 行业商品成交订单量(7日)
	ExternalGoodsOrderPrice7 model.Float64 `json:"external_goods_order_price_7"`
	// ExternalGoodsOrderRate7 行业商品成交订单转化率（7日）; 行业商品成交订单量(7日) / 点击量
	ExternalGoodsOrderRate7 model.Float64 `json:"external_goods_order_rate_7"`
	// ExternalRoi7 行业商品ROI（7日）; 行业商品GMV(7日) / 消费
	ExternalRoi7 model.Float64 `json:"external_roi_7"`
	// ExternalGoodsOrder15 行业商品成交订单量（15日）; 用户点击广告后，15天内对全部商品的创建且成功支付订单数之和。视频流场景下，用户曝光广告后，15天内对全部商品的创建且成功支付订单数之和。
	ExternalGoodsOrder15 model.Int64 `json:"external_goods_order_15"`
	// ExternalRgmv15 行业商品GMV（15日）; 用户点击广告后，15天内对全部商品的成交金额之和。视频流场景下，用户曝光广告后，15天内对全部商品的成交金额之和。
	ExternalRgmv15 model.Float64 `json:"external_rgmv_15"`
	// ExternalGoodsOrderPrice15 行业商品成交订单成本（15日）; 消费 / 行业商品成交订单量(15日)
	ExternalGoodsOrderPrice15 model.Float64 `json:"external_goods_order_price_15"`
	// ExternalGoodsOrderRate15 行业商品成交订单转化率（15日）; 行业商品成交订单量(15日) / 点击量
	ExternalGoodsOrderRate15 model.Float64 `json:"external_goods_order_rate_15"`
	// ExternalRoi15 行业商品ROI（15日）; 行业商品GMV(15日) / 消费
	ExternalRoi15 model.Float64 `json:"external_roi_15"`
	// ExternalGoodsOrder30 行业商品成交订单量（30日）; 用户点击广告后，30天内对全部商品的创建且成功支付订单数之和。视频流场景下，用户曝光广告后，30天内对全部商品的创建且成功支付订单数之和。
	ExternalGoodsOrder30 model.Int64 `json:"external_goods_order_30"`
	// ExternalRgmv30 行业商品GMV（30日）; 用户点击广告后，30天内对全部商品的成交金额之和。视频流场景下，用户曝光广告后，30天内对全部商品的成交金额之和。
	ExternalRgmv30 model.Float64 `json:"external_rgmv_30"`
	// ExternalGoodsOrderPrice30 行业商品成交订单成本（30日）; 消费 / 行业商品成交订单量(30日)
	ExternalGoodsOrderPrice30 model.Float64 `json:"external_goods_order_price_30"`
	// ExternalGoodsOrderRate30 行业商品成交订单转化率（30日）; 行业商品成交订单量(30日) / 点击量
	ExternalGoodsOrderRate30 model.Float64 `json:"external_goods_order_rate_30"`
	// ExternalRoi30 行业商品ROI（30日）; 行业商品GMV(30日) / 消费
	ExternalRoi30 model.Float64 `json:"external_roi_30"`
	// ExternalLeads 外链转化数; 外链回传的转化数据，例如：表单数、下载数、付费数
	ExternalLeads model.Int64 `json:"external_leads"`
	// ExternalLeadsCpl 平均外链转化成本; 消费/转化数
	ExternalLeadsCpl model.Float64 `json:"external_leads_cpl"`
	// WordAvgLocation 平均位次
	WordAvgLocation model.Int `json:"word_avg_location"`
	// WordImpressionRankFirst 首位曝光排名
	WordImpressionRankFirst model.Int `json:"word_impression_rank_first"`
	// WorkImpressionRateFirst 首位曝光占比
	WordImpressionRateFirst model.Float64 `json:"word_impression_rate_first"`
	// WordImpressionRankThird 前三位曝光排名
	WordImpressionRankThird model.Int `json:"word_impression_rank_third"`
	// WorkImpressionRateThird 前三位曝光占比
	WordImpressionRateThird model.Float64 `json:"word_impression_rate_third"`
	// WordClickRankFirst 首位点击排名
	WordClickRankFirst model.Int `json:"word_click_rank_first"`
	// WorkClickRateFirst 首位点击占比
	WordClickRateFirst model.Float64 `json:"word_click_rate_first"`
	// WordClickRankThird 前三位点击排名
	WordClickRankThird model.Int `json:"word_click_rank_third"`
	// WorkClickRateThird 前三位点击占比
	WordClickRateThird model.Float64 `json:"word_click_rate_third"`
	// InvokeAppOpenCnt APP打开量（唤起）
	InvokeAppOpenCnt model.Int64 `json:"invoke_app_open_cnt"`
	// InvokeAppOpenCost APP打开成本（唤起）
	InvokeAppOpenCost model.Float64 `json:"invoke_app_open_cost"`
	// InvokeAppEnterStoreCnt APP进店量（唤起）
	InvokeAppEnterStoreCnt model.Int64 `json:"invoke_app_enter_store_cnt"`
	// InvokeAppEnterStoreCost APP进店成本（唤起）
	InvokeAppEnterStoreCost model.Float64 `json:"invoke_app_enter_store_cost"`
	// InvokeAppEngagementCnt APP互动量（唤起）
	InvokeAppEngagementCnt model.Int64 `json:"invoke_app_engagement_cnt"`
	// InvokeAppEngagementCost APP互动成本（唤起）
	InvokeAppEngagementCost model.Float64 `json:"invoke_app_engagement_cost"`
	// InvokeAppPaymentCnt APP支付次数（唤起）
	InvokeAppPaymentCnt model.Int64 `json:"invoke_app_payment_cnt"`
	// InvokeAppPaymentCost APP支付成本（唤起）
	InvokeAppPaymentCost model.Float64 `json:"invoke_app_payment_cost"`
	// SearchInvokeButtonClickCnt APP打开按钮点击量（唤起）
	SearchInvokeButtonClickCnt model.Int64 `json:"search_invoke_button_click_cnt"`
	// SearchInvokeButtonClickCost APP打开按钮点击成本（唤起）
	SearchInvokeButtonClickCost model.Float64 `json:"search_invoke_button_click_cost"`

	// ---- 以下为 2026-11-27 指标字典 / 各层报表文档新增的指标（2026-12 同步）。----
	// 文档列出 ≠ 该层 columns 一定收：这些列都**没有实测**，没进 reportColumns 的自动补全，
	// 要用请自己放进请求的 columns；平铺键或 data_map 里有就会落到这里。
	// IUserNum 新增种草人群
	IUserNum *model.Int64 `json:"i_user_num,omitempty"`
	// TiUserNum 新增深度种草人群
	TiUserNum *model.Int64 `json:"ti_user_num,omitempty"`
	// IUserPrice 新增种草人群成本
	IUserPrice *model.Float64 `json:"i_user_price,omitempty"`
	// TiUserPrice 新增深度种草人群成本
	TiUserPrice *model.Float64 `json:"ti_user_price,omitempty"`
	// MessageFstReplyTimeAvg 平均响应时长(分); 账户下单次咨询响应时长加和/总咨询次数
	MessageFstReplyTimeAvg *model.Float64 `json:"message_fst_reply_time_avg,omitempty"`
	// MessageReplyIn3minRate 3分钟回复率; 账户下单次咨询响应时长加和/总咨询次数
	MessageReplyIn3minRate *model.Float64 `json:"message_reply_in_3min_rate,omitempty"`
	// FstMessageReplyIn45sRate 45s首响率; 账户下45s内首次的咨询次数/总咨询次数
	FstMessageReplyIn45sRate *model.Float64 `json:"fst_message_reply_in_45s_rate,omitempty"`
	// MessageReplyIn1minRate 1分钟回复率; 用户手动发出消息后，1分钟内有收到商家回复的消息数 / 用户手动发出的消息总数。（用户手动发出消息不包含点击快捷菜单、自动回复按钮，商家回复消息不包含欢迎语、自
	MessageReplyIn1minRate *model.Float64 `json:"message_reply_in_1min_rate,omitempty"`
	// MessageReplyIn30sRate 30秒回复率; 用户手动发出消息后，30s内有收到商家回复的消息数 / 用户手动发出的消息总数。（用户手动发出消息不包含点击快捷菜单、欢迎语下方组件，商家回复消息不包含欢迎语、
	MessageReplyIn30sRate *model.Float64 `json:"message_reply_in_30s_rate,omitempty"`
	// ExternalGoodsVisit7 行业商品点击量; 用户点击广告组件进行跳转的行为次数（字段取值变更，原external_goods_visit_24h字段）
	ExternalGoodsVisit7 *model.Int64 `json:"external_goods_visit_7,omitempty"`
	// ExternalGoodsVisitPrice7 行业商品点击成本; 消费 / 行业和商品点击量（字段取值变更，原 external_goods_visit_price_24h字段）
	ExternalGoodsVisitPrice7 *model.Float64 `json:"external_goods_visit_price_7,omitempty"`
	// ExternalGoodsVisitRate7 行业商品点击转化率; 行业商品点击量 / 点击量（字段取值变更，原external_goods_visit_rate_24h字段）
	ExternalGoodsVisitRate7 *model.Float64 `json:"external_goods_visit_rate_7,omitempty"`
	// WordImpressionRankAll 全坑位曝光排名; 细分选择关键词才有
	WordImpressionRankAll *model.Int `json:"word_impression_rank_all,omitempty"`
	// WordImpressionRateAll 全坑位曝光占比; 细分选择关键词才有
	WordImpressionRateAll *model.Float64 `json:"word_impression_rate_all,omitempty"`
	// WordClickRankAll 全坑位点击排名; 细分选择关键词才有
	WordClickRankAll *model.Int `json:"word_click_rank_all,omitempty"`
	// WordClickRateAll 全坑位点击占比; 细分选择关键词才有
	WordClickRateAll *model.Float64 `json:"word_click_rate_all,omitempty"`
	// JdActiveUserNum 小红盟站外活跃行为UV
	JdActiveUserNum *model.Int64 `json:"jd_active_user_num,omitempty"`
	// JdActiveUserNumCvrNew 小红盟站外活跃率
	JdActiveUserNumCvrNew *model.Float64 `json:"jd_active_user_num_cvr_new,omitempty"`
	// JdActiveUserNumCpl 小红盟站外活跃成本
	JdActiveUserNumCpl *model.Float64 `json:"jd_active_user_num_cpl,omitempty"`
	// JdTaskFee 小红盟任务期消费
	JdTaskFee *model.Float64 `json:"jd_task_fee,omitempty"`
	// JdTaskReadUserCnt 小红盟任务期阅读UV
	JdTaskReadUserCnt *model.Int64 `json:"jd_task_read_user_cnt,omitempty"`
	// AppDownloadButtonClickCnt APP下载按钮点击
	AppDownloadButtonClickCnt *model.Int64 `json:"app_download_button_click_cnt,omitempty"`
	// AppDownloadButtonClickCtr APP下载按钮点击率
	AppDownloadButtonClickCtr *model.Float64 `json:"app_download_button_click_ctr,omitempty"`
	// AppDownloadButtonClickCost APP下载按钮点击成本
	AppDownloadButtonClickCost *model.Float64 `json:"app_download_button_click_cost,omitempty"`
	// AppActivateCnt 激活数
	AppActivateCnt *model.Int64 `json:"app_activate_cnt,omitempty"`
	// AppActivateCost 激活成本
	AppActivateCost *model.Float64 `json:"app_activate_cost,omitempty"`
	// AppActivateCtr 激活率
	AppActivateCtr *model.Float64 `json:"app_activate_ctr,omitempty"`
	// AppRegisterCnt 注册数
	AppRegisterCnt *model.Int64 `json:"app_register_cnt,omitempty"`
	// AppRegisterCost 注册成本
	AppRegisterCost *model.Float64 `json:"app_register_cost,omitempty"`
	// AppRegisterCtr 注册率
	AppRegisterCtr *model.Float64 `json:"app_register_ctr,omitempty"`
	// FirstAppPayCnt 首次付费数
	FirstAppPayCnt *model.Int64 `json:"first_app_pay_cnt,omitempty"`
	// FirstAppPayCost 首次付费成本
	FirstAppPayCost *model.Float64 `json:"first_app_pay_cost,omitempty"`
	// FirstAppPayCtr 首次付费率
	FirstAppPayCtr *model.Float64 `json:"first_app_pay_ctr,omitempty"`
	// CurrentAppPayCnt 当日付费次数
	CurrentAppPayCnt *model.Int64 `json:"current_app_pay_cnt,omitempty"`
	// CurrentAppPayCost 当日付费成本
	CurrentAppPayCost *model.Float64 `json:"current_app_pay_cost,omitempty"`
	// AppKeyActionCnt 关键行为数
	AppKeyActionCnt *model.Int64 `json:"app_key_action_cnt,omitempty"`
	// AppKeyActionCost 关键行为成本
	AppKeyActionCost *model.Float64 `json:"app_key_action_cost,omitempty"`
	// AppKeyActionCtr 关键行为率
	AppKeyActionCtr *model.Float64 `json:"app_key_action_ctr,omitempty"`
	// AppPayCnt7d 7日付费次数
	AppPayCnt7d *model.Int64 `json:"app_pay_cnt_7d,omitempty"`
	// AppPayCost7d 7日付费成本
	AppPayCost7d *model.Float64 `json:"app_pay_cost_7d,omitempty"`
	// AppPayAmount 付费金额
	AppPayAmount *model.Float64 `json:"app_pay_amount,omitempty"`
	// AppPayRoi 付费ROI
	AppPayRoi *model.Float64 `json:"app_pay_roi,omitempty"`
	// AppActivateAmount1d 当日LTV
	AppActivateAmount1d *model.Float64 `json:"app_activate_amount_1d,omitempty"`
	// AppActivateAmount3d 三日LTV
	AppActivateAmount3d *model.Float64 `json:"app_activate_amount_3d,omitempty"`
	// AppActivateAmount7d 七日LTV
	AppActivateAmount7d *model.Float64 `json:"app_activate_amount_7d,omitempty"`
	// AppActivateAmount1dRoi 当日广告付费ROI
	AppActivateAmount1dRoi *model.Float64 `json:"app_activate_amount_1d_roi,omitempty"`
	// AppActivateAmount3dRoi 三日广告付费ROI
	AppActivateAmount3dRoi *model.Float64 `json:"app_activate_amount_3d_roi,omitempty"`
	// AppActivateAmount7dRoi 七日广告付费ROI
	AppActivateAmount7dRoi *model.Float64 `json:"app_activate_amount_7d_roi,omitempty"`
	// Retention1dCnt 次留
	Retention1dCnt *model.Int64 `json:"retention_1d_cnt,omitempty"`
	// Retention3dCnt 3日留存
	Retention3dCnt *model.Int64 `json:"retention_3d_cnt,omitempty"`
	// Retention7dCnt 7日留存
	Retention7dCnt *model.Int64 `json:"retention_7d_cnt,omitempty"`
	// ShopPoiClickNum 组件点击量
	ShopPoiClickNum *model.Int64 `json:"shop_poi_click_num,omitempty"`
	// ShopPoiPagePv 门店页面访问量
	ShopPoiPagePv *model.Int64 `json:"shop_poi_page_pv,omitempty"`
	// ShopPoiPageVisitPrice 门店页面访问成本
	ShopPoiPageVisitPrice *model.Float64 `json:"shop_poi_page_visit_price,omitempty"`
	// ShopPoiPageNavigateClick 门店页面导航栏按钮点击量（地图、电话、咨询）
	ShopPoiPageNavigateClick *model.Int64 `json:"shop_poi_page_navigate_click,omitempty"`
	// AddWechatCount 添加企微量
	AddWechatCount *model.Int64 `json:"add_wechat_count,omitempty"`
	// AddWechatCost 添加企微成本
	AddWechatCost *model.Float64 `json:"add_wechat_cost,omitempty"`
	// AddWechatSucCount 成功添加企微量
	AddWechatSucCount *model.Int64 `json:"add_wechat_suc_count,omitempty"`
	// AddWechatSucCost 成功添加企微成本
	AddWechatSucCost *model.Float64 `json:"add_wechat_suc_cost,omitempty"`
	// WechatTalkCount 企微开口量
	WechatTalkCount *model.Int64 `json:"wechat_talk_count,omitempty"`
	// WechatTalkCost 企微开口成本
	WechatTalkCost *model.Float64 `json:"wechat_talk_cost,omitempty"`
	// WechatAppletsOpenCnt 微信打开按钮点击次数
	WechatAppletsOpenCnt *model.Int64 `json:"wechat_applets_open_cnt,omitempty"`
	// WechatAppletsPayCnt 微信小程序付费次数
	WechatAppletsPayCnt *model.Int64 `json:"wechat_applets_pay_cnt,omitempty"`
	// WechatAppletsActivateCnt 微信小程序激活次数
	WechatAppletsActivateCnt *model.Int64 `json:"wechat_applets_activate_cnt,omitempty"`
	// WechatAppletsPayAmount 微信小程序付费总金额
	WechatAppletsPayAmount *model.Float64 `json:"wechat_applets_pay_amount,omitempty"`
	// WechatAppletsPayAmount3d 微信小程序激活后三日付费总金额
	WechatAppletsPayAmount3d *model.Float64 `json:"wechat_applets_pay_amount_3d,omitempty"`
	// WechatAppletsPayAmount7d 微信小程序激活后七日付费总金额
	WechatAppletsPayAmount7d *model.Float64 `json:"wechat_applets_pay_amount_7d,omitempty"`
	// WechatAppletsPayCnt3d 微信小程序激活后三日付费次数
	WechatAppletsPayCnt3d *model.Int64 `json:"wechat_applets_pay_cnt_3d,omitempty"`
	// WechatAppletsPayCnt7d 微信小程序激活后七日付费次数
	WechatAppletsPayCnt7d *model.Int64 `json:"wechat_applets_pay_cnt_7d,omitempty"`
	// CurrentWechatAppletsFirstPayCnt 微信小程序当日首次付费次数
	CurrentWechatAppletsFirstPayCnt *model.Int64 `json:"current_wechat_applets_first_pay_cnt,omitempty"`
	// CurrentWechatAppletsFirstPayAmount 微信小程序当日首次付费金额
	CurrentWechatAppletsFirstPayAmount *model.Float64 `json:"current_wechat_applets_first_pay_amount,omitempty"`
	// CurrentWechatAppletsPayCnt 微信小程序当日付费次数
	CurrentWechatAppletsPayCnt *model.Int64 `json:"current_wechat_applets_pay_cnt,omitempty"`
	// CurrentWechatAppletsPayAmount 微信小程序当日付费总金额
	CurrentWechatAppletsPayAmount *model.Float64 `json:"current_wechat_applets_pay_amount,omitempty"`
	// CurrentWechatAppletsActivateCnt 微信小程序当日激活次数
	CurrentWechatAppletsActivateCnt *model.Int64 `json:"current_wechat_applets_activate_cnt,omitempty"`
	// VideoPlay5sCnt 5秒播放量; 视频类素材播放时长>=5s的播放次数
	VideoPlay5sCnt *model.Int64 `json:"video_play_5s_cnt,omitempty"`
	// VideoPlay5sRate 5秒完播率; 5s播放量/视频播放量*100%
	VideoPlay5sRate *model.Float64 `json:"video_play_5s_rate,omitempty"`
	// VideoPlayCnt 视频播放量; 视频类素材的播放次数
	VideoPlayCnt *model.Int64 `json:"video_play_cnt,omitempty"`
	// JdIntentionUserNum 小红盟意向行为UV
	JdIntentionUserNum *model.Int64 `json:"jd_intention_user_num,omitempty"`
	// JdIntentionUserNumCvr 小红盟意向行为活跃率
	JdIntentionUserNumCvr *model.Float64 `json:"jd_intention_user_num_cvr,omitempty"`
	// JdIntentionUserNumCost 小红盟意向行为成本
	JdIntentionUserNumCost *model.Float64 `json:"jd_intention_user_num_cost,omitempty"`
	// MsgLeadsFormSubmitNum 线索留资量; 用户点击广告7日内，成功通过私信或者表单转化留资的次数
	MsgLeadsFormSubmitNum *model.Int64 `json:"msg_leads_form_submit_num,omitempty"`
	// MsgLeadsFormSubmitCost 线索留资成本
	MsgLeadsFormSubmitCost *model.Float64 `json:"msg_leads_form_submit_cost,omitempty"`
	// LandingFormImpNum 表单按钮曝光量(行为时间)
	LandingFormImpNum *model.Int64 `json:"landing_form_imp_num,omitempty"`
	// LandingPagePv 落地页访问量(行为时间)
	LandingPagePv *model.Int64 `json:"landing_page_pv,omitempty"`
	// LiveTotalLeadsCnt 直播间留资量; 用户点击广告7日内，在直播间通过表单卡/私信卡进行留资的数量
	LiveTotalLeadsCnt *model.Int64 `json:"live_total_leads_cnt,omitempty"`
	// LiveTotalLeadsCost 直播间留资成本; 消耗/直播间留资量
	LiveTotalLeadsCost *model.Float64 `json:"live_total_leads_cost,omitempty"`
	// MsgChatUserCnt 私信开口人数
	MsgChatUserCnt *model.Int64 `json:"msg_chat_user_cnt,omitempty"`
	// MsgLeadsUserCnt 私信留资人数; 点击创意后24小时内开口，且7日内成功留资转化的用户数
	MsgLeadsUserCnt *model.Int64 `json:"msg_leads_user_cnt,omitempty"`
	// InvokeAppPaymentAmount APP支付金额; 转化时间/计费时间
	InvokeAppPaymentAmount *model.Float64 `json:"invoke_app_payment_amount,omitempty"`
	// InvokeAppPaymentRoi APP支付ROI; 转化时间/计费时间
	InvokeAppPaymentRoi *model.Float64 `json:"invoke_app_payment_roi,omitempty"`
	// InvokeAppPaymentUnitPrice APP支付平均订单单价; 转化时间/计费时间
	InvokeAppPaymentUnitPrice *model.Float64 `json:"invoke_app_payment_unit_price,omitempty"`
	// WechatAppletsOpenCtr 微信打开按钮点击率; 微信打开按钮点击次数/点击量
	WechatAppletsOpenCtr *model.Float64 `json:"wechat_applets_open_ctr,omitempty"`
	// WechatAppletsOpenCost 微信小程序打开成本; 消耗/跳转按钮点击量
	WechatAppletsOpenCost *model.Float64 `json:"wechat_applets_open_cost,omitempty"`
	// WechatAppletsActivateCvr 微信小程序激活转化率; 激活次数/打开按钮点击次数
	WechatAppletsActivateCvr *model.Float64 `json:"wechat_applets_activate_cvr,omitempty"`
	// WechatAppletsActivateCost 微信小程序激活成本; 消耗/激活次数
	WechatAppletsActivateCost *model.Float64 `json:"wechat_applets_activate_cost,omitempty"`
	// WechatAppletsPayCvr 微信小程序付费转化率; 付费次数/点击量
	WechatAppletsPayCvr *model.Float64 `json:"wechat_applets_pay_cvr,omitempty"`
	// WechatAppletsPayCost 微信小程序付费成本; 消耗/付费次数
	WechatAppletsPayCost *model.Float64 `json:"wechat_applets_pay_cost,omitempty"`
	// WechatAppletsPayAmountRoi 微信小程序ROI; 付费总金额/消费
	WechatAppletsPayAmountRoi *model.Float64 `json:"wechat_applets_pay_amount_roi,omitempty"`
	// CurrentWechatAppletsActivateCvr 当日激活次数/微信打开按钮点击次数; 支持转化时间/计费时间
	CurrentWechatAppletsActivateCvr *model.Float64 `json:"current_wechat_applets_activate_cvr,omitempty"`
	// CurrentWechatAppletsActivateCost 消耗/当日激活次数; 支持转化时间/计费时间
	CurrentWechatAppletsActivateCost *model.Float64 `json:"current_wechat_applets_activate_cost,omitempty"`
	// CurrentWechatAppletsPayCvr 当日付费次数/点击量; 支持转化时间/计费时间
	CurrentWechatAppletsPayCvr *model.Float64 `json:"current_wechat_applets_pay_cvr,omitempty"`
	// CurrentWechatAppletsPayCost 消耗/当日付费次数; 支持转化时间/计费时间
	CurrentWechatAppletsPayCost *model.Float64 `json:"current_wechat_applets_pay_cost,omitempty"`
	// CurrentWechatAppletsPayAmountRoi 当日付费总金额/消费; 支持转化时间/计费时间
	CurrentWechatAppletsPayAmountRoi *model.Float64 `json:"current_wechat_applets_pay_amount_roi,omitempty"`
	// CurrentWechatAppletsFirstPayCost 消耗/当日首次付费次数; 支持转化时间/计费时间
	CurrentWechatAppletsFirstPayCost *model.Float64 `json:"current_wechat_applets_first_pay_cost,omitempty"`
	// WechatAppletsPay3dRoi 微信小程序激活后三日ROI
	WechatAppletsPay3dRoi *model.Float64 `json:"wechat_applets_pay_3d_roi,omitempty"`
	// WechatAppletsPay7dRoi 微信小程序激活后七日付费ROI
	WechatAppletsPay7dRoi *model.Float64 `json:"wechat_applets_pay_7d_roi,omitempty"`
	// WechatRetention1dCnt 微信小游戏关键行为数; 用户在微信小程序内关键行为的总次数，多次回传会重复计算
	WechatRetention1dCnt *model.Int64 `json:"wechat_retention_1d_cnt,omitempty"`
	// WechatRetention1dCvr 微信小游戏关键行为转化率; 微信小程序关键行为次数/点击量
	WechatRetention1dCvr *model.Float64 `json:"wechat_retention_1d_cvr,omitempty"`
	// WechatRetention1dPrice 微信小游戏关键行为成本; 消耗/微信小程序关键行为次数
	WechatRetention1dPrice *model.Float64 `json:"wechat_retention_1d_price,omitempty"`
	// WechatRetention3dCnt 微信小游戏3日留存数; 用户在微信小程序内关键行为的总次数，多次回传会重复计算
	WechatRetention3dCnt *model.Int64 `json:"wechat_retention_3d_cnt,omitempty"`
	// WechatRetention3dCvr 微信小游戏3日留存转化率; 微信小程序3日留存次数/点击量
	WechatRetention3dCvr *model.Float64 `json:"wechat_retention_3d_cvr,omitempty"`
	// WechatRetention3dPrice 微信小游戏3日留存成本; 消耗/微信小程序3日留存次数
	WechatRetention3dPrice *model.Float64 `json:"wechat_retention_3d_price,omitempty"`
	// WechatRetention7dCnt 微信小游戏7日留存数; 用户在微信小程序内关键行为的总次数，多次回传会重复计算
	WechatRetention7dCnt *model.Int64 `json:"wechat_retention_7d_cnt,omitempty"`
	// WechatRetention7dCvr 微信小游戏7日留存转化率; 微信小程序7日留存次数/点击量
	WechatRetention7dCvr *model.Float64 `json:"wechat_retention_7d_cvr,omitempty"`
	// WechatRetention7dPrice 微信小游戏7日留存成本; 消耗/微信小程序7日留存次数
	WechatRetention7dPrice *model.Float64 `json:"wechat_retention_7d_price,omitempty"`
	// AppletsOpenCnt 跳转按钮点击量; 用户点击打开小程序的行为次数。同一个广告展现后，跳转多次记为一次。
	AppletsOpenCnt *model.Int64 `json:"applets_open_cnt,omitempty"`
	// AppletsOpenCntRate 跳转按钮点击率; 跳转按钮点击量/点击量
	AppletsOpenCntRate *model.Float64 `json:"applets_open_cnt_rate,omitempty"`
	// AppletsOpenCntCost 小程序打开成本; 消耗/跳转按钮点击量
	AppletsOpenCntCost *model.Float64 `json:"applets_open_cnt_cost,omitempty"`
	// AppletsPayCnt 小程序支付订单次数; 用户在小程序内完成订单支付的总次数，多次付费会重复计算
	AppletsPayCnt *model.Int64 `json:"applets_pay_cnt,omitempty"`
	// AppletsPayCntRate 小程序付费转化率; 小程序付费次数/点击量
	AppletsPayCntRate *model.Float64 `json:"applets_pay_cnt_rate,omitempty"`
	// AppletsPayCntCost 小程序付费成本; 消耗/小程序付费次数
	AppletsPayCntCost *model.Float64 `json:"applets_pay_cnt_cost,omitempty"`
	// AppletsPayAmount 小程序GMV; 用户点击广告后，当日在小程序的成交金额之和。转化数据记录在扣费（消耗产生）时间，例如您的广告在1月1日被点击，用户在1月3日发生了成交行为，成交数据会披露在1月
	AppletsPayAmount *model.Float64 `json:"applets_pay_amount,omitempty"`
	// AppletsPayAmountRoi 小程序ROI; 小程序GMV/消费
	AppletsPayAmountRoi *model.Float64 `json:"applets_pay_amount_roi,omitempty"`
	// CurrentAppActivateCnt 当日激活数; 当日完成应用激活的用户数，披露在计费/激活时间
	CurrentAppActivateCnt *model.Int64 `json:"current_app_activate_cnt,omitempty"`
	// CurrentAppPayCtr 当日付费率; 当日付费次数/当日激活数
	CurrentAppPayCtr *model.Float64 `json:"current_app_pay_ctr,omitempty"`
	// CurrentAppPayAmount 当日付费金额; 当日完成激活的用户，当日付费金额
	CurrentAppPayAmount *model.Float64 `json:"current_app_pay_amount,omitempty"`
	// CurrentAppPayRoi 当日ROI; 当日付费金额/当日消耗
	CurrentAppPayRoi *model.Float64 `json:"current_app_pay_roi,omitempty"`
	// AppPayCtr7d 7日付费率; 7日付费次数/激活数
	AppPayCtr7d *model.Float64 `json:"app_pay_ctr_7d,omitempty"`
	// AppActivateAmount1dLtv 当日LTV; 当日付费金额/当日激活数
	AppActivateAmount1dLtv *model.Float64 `json:"app_activate_amount_1d_ltv,omitempty"`
	// AppActivateAmount3dLtv 三日LTV; 所选时间范围内激活的用户在三日内付费金额/所选时间范围内用户激活数
	AppActivateAmount3dLtv *model.Float64 `json:"app_activate_amount_3d_ltv,omitempty"`
	// AppActivateAmount7dLtv 七日LTV; 所选时间范围内激活的用户在七日内付费金额/所选时间范围内用户激活数
	AppActivateAmount7dLtv *model.Float64 `json:"app_activate_amount_7d_ltv,omitempty"`
	// AppBookDownloadClickCnt APP预约下载按钮点击; 用户点击预约下载按钮的次数。同一个广告展现后，跳转多次记为一次。
	AppBookDownloadClickCnt *model.Int64 `json:"app_book_download_click_cnt,omitempty"`
	// AppBookDownloadClickCtr APP预约下载按钮点击率; APP预约下载按钮点击数/广告点击数*100%
	AppBookDownloadClickCtr *model.Float64 `json:"app_book_download_click_ctr,omitempty"`
	// AppBookDownloadClickCost APP预约下载按钮点击成本; 消费/APP预约下载按钮点击数
	AppBookDownloadClickCost *model.Float64 `json:"app_book_download_click_cost,omitempty"`
	// AppBookFormSubmitCnt 预约表单提交; 用户点击“一键预约”后成功提交预约表单的次数
	AppBookFormSubmitCnt *model.Int64 `json:"app_book_form_submit_cnt,omitempty"`
	// AppBookFormSubmitCost 预约表单成本; 消耗/预约表单提交
	AppBookFormSubmitCost *model.Float64 `json:"app_book_form_submit_cost,omitempty"`
	// AppBookFormSubmitCtr 预约表单转化率; 预约表单提交/预约下载按钮点击数
	AppBookFormSubmitCtr *model.Float64 `json:"app_book_form_submit_ctr,omitempty"`
	// AndroidDownloadStarts 安卓下载开始数; 用户点击下载按钮后，开始下载的次数；仅披露直接下载/落地页下载方式数据。
	AndroidDownloadStarts *model.Int64 `json:"android_download_starts,omitempty"`
	// AndroidDownloadStartsCtr 安卓下载开始率; 安卓下载开始数/app下载按钮点击数
	AndroidDownloadStartsCtr *model.Float64 `json:"android_download_starts_ctr,omitempty"`
	// AndroidDownloadStartsCost 安卓下载开始成本; 消费/安卓下载开始数
	AndroidDownloadStartsCost *model.Float64 `json:"android_download_starts_cost,omitempty"`
	// AndroidDownloadCompletions 安卓下载完成数; 用户点击下载按钮后，下载完成的次数；仅披露直接下载/落地页下载方式数据
	AndroidDownloadCompletions *model.Int64 `json:"android_download_completions,omitempty"`
	// AndroidDownloadCompletionsCtr 安卓下载完成率; 安卓下载完成数/安卓下载开始数
	AndroidDownloadCompletionsCtr *model.Float64 `json:"android_download_completions_ctr,omitempty"`
	// AndroidDownloadCompletionsCost 安卓下载完成成本; 消费/安卓下载完成数
	AndroidDownloadCompletionsCost *model.Float64 `json:"android_download_completions_cost,omitempty"`
	// AndroidInstallCompletions 安卓安装完成数; 安卓安装完成数
	AndroidInstallCompletions *model.Int64 `json:"android_install_completions,omitempty"`
	// AndroidInstallCompletionsCtr 安卓安装完成率; 安卓安装完成数/安卓下载完成数
	AndroidInstallCompletionsCtr *model.Float64 `json:"android_install_completions_ctr,omitempty"`
	// AndroidInstallCompletionsCost 安卓安装完成成本; 消费/安卓安装完成数
	AndroidInstallCompletionsCost *model.Float64 `json:"android_install_completions_cost,omitempty"`
	// ExternalGoodsVisitRate7New 组件点击转化率 (动态); 组件点击量 / 笔记阅读量
	ExternalGoodsVisitRate7New *model.Float64 `json:"external_goods_visit_rate_7_new,omitempty"`
	// ExternalGoodsOrderRate30New 店铺成交订单转化率(30日)
	ExternalGoodsOrderRate30New *model.Float64 `json:"external_goods_order_rate_30_new,omitempty"`
	// ExternalGoodsOrderRate15New 店铺成交订单转化率(15日)
	ExternalGoodsOrderRate15New *model.Float64 `json:"external_goods_order_rate_15_new,omitempty"`
	// ExternalGoodsOrderRate7New 店铺成交订单转化率(7日)
	ExternalGoodsOrderRate7New *model.Float64 `json:"external_goods_order_rate_7_new,omitempty"`
	// OutClickSellerDealOrder30d 店铺退后成交订单量(30日); 用户点击广告后，30日内对店铺内商品的支付订单数之和-30日内对店铺内商品的退款订单数之和
	OutClickSellerDealOrder30d *model.Int64 `json:"out_click_seller_deal_order_30d,omitempty"`
	// OutClickSellerDealOrder15d 店铺退后成交订单量(15日); 用户点击广告后，15日内对店铺内商品的支付订单数之和-15日内对店铺内商品的退款订单数之和
	OutClickSellerDealOrder15d *model.Int64 `json:"out_click_seller_deal_order_15d,omitempty"`
	// OutClickSellerDealOrder7d 店铺退后成交订单量(7日); 用户点击广告后，7日内对店铺内商品的支付订单数之和-7日内对店铺内商品的退款订单数之和
	OutClickSellerDealOrder7d *model.Int64 `json:"out_click_seller_deal_order_7d,omitempty"`
	// OutClickSellerDealOrderCvr30d 店铺退后成交订单转化率(30日); 店铺退后成交订单量（30日）/点击量
	OutClickSellerDealOrderCvr30d *model.Float64 `json:"out_click_seller_deal_order_cvr_30d,omitempty"`
	// OutClickSellerDealOrderCvr15d 店铺退后成交订单转化率(15日); 店铺退后成交订单量（15日）/点击量
	OutClickSellerDealOrderCvr15d *model.Float64 `json:"out_click_seller_deal_order_cvr_15d,omitempty"`
	// OutClickSellerDealOrderCvr7d 店铺退后成交订单转化率(7日); 店铺退后成交订单量（7日）/点击量
	OutClickSellerDealOrderCvr7d *model.Float64 `json:"out_click_seller_deal_order_cvr_7d,omitempty"`
	// OutClickSellerDealRgmv30d 店铺退后成交GMV(30日); 用户点击广告后，30日内对店铺内商品的成交金额之和-30日内对店铺内商品的退款金额之和
	OutClickSellerDealRgmv30d *model.Float64 `json:"out_click_seller_deal_rgmv_30d,omitempty"`
	// OutClickSellerDealRgmv15d 店铺退后成交GMV(15日); 用户点击广告后，15日内对店铺内商品的成交金额之和-15日内对店铺内商品的退款金额之和
	OutClickSellerDealRgmv15d *model.Float64 `json:"out_click_seller_deal_rgmv_15d,omitempty"`
	// OutClickSellerDealRgmv7d 店铺退后成交GMV(7日); 用户点击广告后，7日内对店铺内商品的成交金额之和-7日内对店铺内商品的退款金额之和
	OutClickSellerDealRgmv7d *model.Float64 `json:"out_click_seller_deal_rgmv_7d,omitempty"`
	// OutClickSellerDealOrderCost30d 店铺退后成交订单成本(30日); 消费/店铺退后成交订单量（30日）
	OutClickSellerDealOrderCost30d *model.Float64 `json:"out_click_seller_deal_order_cost_30d,omitempty"`
	// OutClickSellerDealOrderCost15d 店铺退后成交订单成本(15日); 消费/店铺退后成交订单量（15日）
	OutClickSellerDealOrderCost15d *model.Float64 `json:"out_click_seller_deal_order_cost_15d,omitempty"`
	// OutClickSellerDealOrderCost7d 店铺退后成交订单成本(7日); 消费/店铺退后成交订单量（7日）
	OutClickSellerDealOrderCost7d *model.Float64 `json:"out_click_seller_deal_order_cost_7d,omitempty"`
	// OutClickSellerDealRoi30d 店铺退后成交ROI(30日); 店铺退后成交GMV（30日）/消费
	OutClickSellerDealRoi30d *model.Float64 `json:"out_click_seller_deal_roi_30d,omitempty"`
	// OutClickSellerDealRoi15d 店铺退后成交ROI(15日); 店铺退后成交GMV（15日）/消费
	OutClickSellerDealRoi15d *model.Float64 `json:"out_click_seller_deal_roi_15d,omitempty"`
	// OutClickSellerDealRoi7d 店铺退后成交ROI(7日); 店铺退后成交GMV（7日）/消费
	OutClickSellerDealRoi7d *model.Float64 `json:"out_click_seller_deal_roi_7d,omitempty"`
	// OutClickSellerAddCnt30d 店铺加购量(30日); 用户点击广告后，30天内在电商平台发生的加购物车行为之和（仅京东支持该指标）
	OutClickSellerAddCnt30d *model.Int64 `json:"out_click_seller_add_cnt_30d,omitempty"`
	// OutClickSellerAddCnt15d 店铺加购量(15日); 用户点击广告后，15天内在电商平台发生的加购物车行为之和（仅京东支持该指标）
	OutClickSellerAddCnt15d *model.Int64 `json:"out_click_seller_add_cnt_15d,omitempty"`
	// OutClickSellerAddCnt7d 店铺加购量(7日); 用户点击广告后，7天内在电商平台发生的加购物车行为之和（仅京东支持该指标）
	OutClickSellerAddCnt7d *model.Int64 `json:"out_click_seller_add_cnt_7d,omitempty"`
	// OutClickSellerAddCvr30dNew 店铺加购率(30日); 店铺加购量（30日）/笔记阅读量
	OutClickSellerAddCvr30dNew *model.Float64 `json:"out_click_seller_add_cvr_30d_new,omitempty"`
	// OutClickSellerAddCvr15dNew 店铺加购率(15日); 店铺加购量（15日）/笔记阅读量
	OutClickSellerAddCvr15dNew *model.Float64 `json:"out_click_seller_add_cvr_15d_new,omitempty"`
	// OutClickSellerAddCvr7dNew 店铺加购率(7日); 店铺加购量（7日）/笔记阅读量
	OutClickSellerAddCvr7dNew *model.Float64 `json:"out_click_seller_add_cvr_7d_new,omitempty"`
	// OutClickSellerAddCost30d 店铺加购成本(30日); 消耗/店铺加购量（30日）
	OutClickSellerAddCost30d *model.Float64 `json:"out_click_seller_add_cost_30d,omitempty"`
	// OutClickSellerAddCost15d 店铺加购成本(15日); 消耗/店铺加购量（15日）
	OutClickSellerAddCost15d *model.Float64 `json:"out_click_seller_add_cost_15d,omitempty"`
	// OutClickSellerAddCost7d 店铺加购成本(7日); 消耗/店铺加购量（7日）
	OutClickSellerAddCost7d *model.Float64 `json:"out_click_seller_add_cost_7d,omitempty"`
	// PltOrderRoi30d 全量成交ROI(30日); 数据来源于电商平台的直接回传的30日归因全量订单，未在服务商设置任何回传策略（如单品/剔除低价等）
	PltOrderRoi30d *model.Float64 `json:"plt_order_roi_30d,omitempty"`
	// ServerOrderRoi15d 全量成交ROI(15日); 数据来源于电商平台的直接回传的15日归因全量订单，未在服务商设置任何回传策略（如单品/剔除低价等）
	ServerOrderRoi15d *model.Float64 `json:"server_order_roi_15d,omitempty"`
	// OutClickEnterStoreCnt30d 店铺访问量(30日); 淘宝/拼多多：用户点击广告后，30天内在电商平台发生的店铺访问行为之和；京东：用户点击广告后，30天内浏览品牌x三级类目或店铺内商品详情页的行为之和；美团：暂不
	OutClickEnterStoreCnt30d *model.Int64 `json:"out_click_enter_store_cnt_30d,omitempty"`
	// OutClickEnterStoreCnt15d 店铺访问量(15日) (动态); 淘宝/拼多多：用户点击广告后，15天内在电商平台发生的店铺访问行为之和；京东：用户点击广告后，15天内浏览品牌x三级类目或店铺内商品详情页的行为之和；美团：暂不
	OutClickEnterStoreCnt15d *model.Int64 `json:"out_click_enter_store_cnt_15d,omitempty"`
	// OutClickEnterStoreCnt7d 店铺访问量(7日); 淘宝/拼多多：用户点击广告后，7天内在电商平台发生的店铺访问行为之和；京东：用户点击广告后，7天内浏览品牌x三级类目或店铺内商品详情页的行为之和；美团：暂不支持
	OutClickEnterStoreCnt7d *model.Int64 `json:"out_click_enter_store_cnt_7d,omitempty"`
	// OutClickEnterStoreCvr30dNew 店铺访问率(30日)
	OutClickEnterStoreCvr30dNew *model.Float64 `json:"out_click_enter_store_cvr_30d_new,omitempty"`
	// OutClickEnterStoreCvr15dNew 店铺访问率(15日)
	OutClickEnterStoreCvr15dNew *model.Float64 `json:"out_click_enter_store_cvr_15d_new,omitempty"`
	// OutClickEnterStoreCvr7dNew 店铺访问率(7日)
	OutClickEnterStoreCvr7dNew *model.Float64 `json:"out_click_enter_store_cvr_7d_new,omitempty"`
	// OutClickEnterStoreCost30d 店铺访问成本(30日); 消费/店铺访问量(30日)
	OutClickEnterStoreCost30d *model.Float64 `json:"out_click_enter_store_cost_30d,omitempty"`
	// OutClickEnterStoreCost15d 店铺访问成本(15日) (动态); 消费/店铺访问量（15日）
	OutClickEnterStoreCost15d *model.Float64 `json:"out_click_enter_store_cost_15d,omitempty"`
	// OutClickEnterStoreCost7d 店铺访问成本(7日); 消费/店铺访问量(7日)
	OutClickEnterStoreCost7d *model.Float64 `json:"out_click_enter_store_cost_7d,omitempty"`
	// OutClickProductTotalOrder30d 单品成交订单量(30日); 用户点击广告后，30日内对店铺内指定的某个品或者某几个品的支付订单数之和（仅京东、美团支持该指标）
	OutClickProductTotalOrder30d *model.Int64 `json:"out_click_product_total_order_30d,omitempty"`
	// OutClickProductTotalOrder15d 单品成交订单量(15日); 用户点击广告后，15日内对店铺内指定的某个品或者某几个品的支付订单数之和（仅京东、美团支持该指标）
	OutClickProductTotalOrder15d *model.Int64 `json:"out_click_product_total_order_15d,omitempty"`
	// OutClickProductTotalOrder7d 单品成交订单量(7日); 用户点击广告后，7日内对店铺内指定的某个品或者某几个品的支付订单数之和（仅京东、美团支持该指标）
	OutClickProductTotalOrder7d *model.Int64 `json:"out_click_product_total_order_7d,omitempty"`
	// OutClickProductTotalOrderCvr30dNew 单品成交订单转化率(30日); 单品成交订单量（30日）/笔记阅读量
	OutClickProductTotalOrderCvr30dNew *model.Float64 `json:"out_click_product_total_order_cvr_30d_new,omitempty"`
	// OutClickProductTotalOrderCvr15dNew 单品成交订单转化率(15日); 单品成交订单量（15日）/笔记阅读量
	OutClickProductTotalOrderCvr15dNew *model.Float64 `json:"out_click_product_total_order_cvr_15d_new,omitempty"`
	// OutClickProductTotalOrderCvr7dNew 单品成交订单转化率(7日); 单品成交订单量（7日）/笔记阅读量
	OutClickProductTotalOrderCvr7dNew *model.Float64 `json:"out_click_product_total_order_cvr_7d_new,omitempty"`
	// OutClickProductRgmv30d 单品成交GMV(30日); 用户点击广告后，30日内对店铺内指定的某个品或者某几个品的成交金额之和（仅京东、美团支持该指标）
	OutClickProductRgmv30d *model.Float64 `json:"out_click_product_rgmv_30d,omitempty"`
	// OutClickProductRgmv15d 单品成交GMV(15日); 用户点击广告后，15日内对店铺内指定的某个品或者某几个品的成交金额之和（仅京东、美团支持该指标）
	OutClickProductRgmv15d *model.Float64 `json:"out_click_product_rgmv_15d,omitempty"`
	// OutClickProductRgmv7d 单品成交GMV(7日); 用户点击广告后，7日内对店铺内指定的某个品或者某几个品的成交金额之和（仅京东、美团支持该指标）
	OutClickProductRgmv7d *model.Float64 `json:"out_click_product_rgmv_7d,omitempty"`
	// OutClickProductTotalOrderCost30d 单品成交订单成本(30日); 消费/单品成交量（30日）
	OutClickProductTotalOrderCost30d *model.Float64 `json:"out_click_product_total_order_cost_30d,omitempty"`
	// OutClickProductTotalOrderCost15d 单品成交订单成本(15日); 消费/单品成交量（15日）
	OutClickProductTotalOrderCost15d *model.Float64 `json:"out_click_product_total_order_cost_15d,omitempty"`
	// OutClickProductTotalOrderCost7d 单品成交订单成本(7日); 消费/单品成交量（7日）
	OutClickProductTotalOrderCost7d *model.Float64 `json:"out_click_product_total_order_cost_7d,omitempty"`
	// OutClickProductRoi30d 单品成交ROI(30日); 单品成交GMV（30日）/消费
	OutClickProductRoi30d *model.Float64 `json:"out_click_product_roi_30d,omitempty"`
	// OutClickProductRoi15d 单品成交ROI(15日); 单品成交GMV（15日）/消费
	OutClickProductRoi15d *model.Float64 `json:"out_click_product_roi_15d,omitempty"`
	// OutClickProductRoi7d 单品成交ROI(7日); 单品成交GMV（7日）/消费
	OutClickProductRoi7d *model.Float64 `json:"out_click_product_roi_7d,omitempty"`
	// OutClickProductDealOrder30d 单品退后成交订单量(30日); 用户点击广告后，30日内对店铺内指定的某个品或者某几个品的支付订单数之和-30日内对店铺内指定的某个品或者某几个品的退款订单数之和
	OutClickProductDealOrder30d *model.Int64 `json:"out_click_product_deal_order_30d,omitempty"`
	// OutClickProductDealOrder15d 单品退后成交订单量(15日); 用户点击广告后，15日内对店铺内指定的某个品或者某几个品的支付订单数之和-15日内对店铺内指定的某个品或者某几个品的退款订单数之和
	OutClickProductDealOrder15d *model.Int64 `json:"out_click_product_deal_order_15d,omitempty"`
	// OutClickProductDealOrder7d 单品退后成交订单量(7日); 用户点击广告后，7日内对店铺内指定的某个品或者某几个品的支付订单数之和-7日内对店铺内指定的某个品或者某几个品的退款订单数之和
	OutClickProductDealOrder7d *model.Int64 `json:"out_click_product_deal_order_7d,omitempty"`
	// OutClickProductDealOrderCvr30d 单品退后成交订单转化率(30日); 单品退后成交订单量（30日）/点击量
	OutClickProductDealOrderCvr30d *model.Float64 `json:"out_click_product_deal_order_cvr_30d,omitempty"`
	// OutClickProductDealOrderCvr15d 单品退后成交订单转化率(15日); 单品退后成交订单量（15日）/点击量
	OutClickProductDealOrderCvr15d *model.Float64 `json:"out_click_product_deal_order_cvr_15d,omitempty"`
	// OutClickProductDealOrderCvr7d 单品退后成交订单转化率(7日); 单品退后成交订单量（7日）/点击量
	OutClickProductDealOrderCvr7d *model.Float64 `json:"out_click_product_deal_order_cvr_7d,omitempty"`
	// OutClickProductDealRgmv30d 单品退后成交GMV(30日); 用户点击广告后，30日内对店铺内指定的某个品或者某几个品的成交金额之和-30日内对店铺内指定的某个品或者某几个品的退款金额之和
	OutClickProductDealRgmv30d *model.Float64 `json:"out_click_product_deal_rgmv_30d,omitempty"`
	// OutClickProductDealRgmv15d 单品退后成交GMV(15日); 用户点击广告后，15日内对店铺内指定的某个品或者某几个品的成交金额之和-15日内对店铺内指定的某个品或者某几个品的退款金额之和
	OutClickProductDealRgmv15d *model.Float64 `json:"out_click_product_deal_rgmv_15d,omitempty"`
	// OutClickProductDealRgmv7d 单品退后成交GMV(7日); 用户点击广告后，7日内对店铺内指定的某个品或者某几个品的成交金额之和-7日内对店铺内指定的某个品或者某几个品的退款金额之和
	OutClickProductDealRgmv7d *model.Float64 `json:"out_click_product_deal_rgmv_7d,omitempty"`
	// OutClickProductDealOrderCost30d 单品退后成交订单成本(30日); 消费/单品退后成交订单量（30日）
	OutClickProductDealOrderCost30d *model.Float64 `json:"out_click_product_deal_order_cost_30d,omitempty"`
	// OutClickProductDealOrderCost15d 单品退后成交订单成本(15日); 消费/单品退后成交订单量（15日）
	OutClickProductDealOrderCost15d *model.Float64 `json:"out_click_product_deal_order_cost_15d,omitempty"`
	// OutClickProductDealOrderCost7d 单品退后成交订单成本(7日); 消费/单品退后成交订单量（7日）
	OutClickProductDealOrderCost7d *model.Float64 `json:"out_click_product_deal_order_cost_7d,omitempty"`
	// OutClickProductDealRoi30d 单品退后成交ROI(30日); 单品退后成交GMV（30日）/消费
	OutClickProductDealRoi30d *model.Float64 `json:"out_click_product_deal_roi_30d,omitempty"`
	// OutClickProductDealRoi15d 单品退后成交ROI(15日); 单品退后成交GMV（15日）/消费
	OutClickProductDealRoi15d *model.Float64 `json:"out_click_product_deal_roi_15d,omitempty"`
	// OutClickProductDealRoi7d 单品退后成交ROI(7日); 单品退后成交GMV（7日）/消费
	OutClickProductDealRoi7d *model.Float64 `json:"out_click_product_deal_roi_7d,omitempty"`
	// OutClickWechatAddFriendCnt30d 微信加好友; 用户30天内，成功加为（企业）微信好友（仅支持自研落地页，需要您回传此事件）；转化记录在计费时间上
	OutClickWechatAddFriendCnt30d *model.Int64 `json:"out_click_wechat_add_friend_cnt_30d,omitempty"`
	// OutClickWechatAddFriendCvr 微信加好友率; 微信加好友/组件点击量
	OutClickWechatAddFriendCvr *model.Float64 `json:"out_click_wechat_add_friend_cvr,omitempty"`
	// OutClickWechatAddFriendCpl 微信加好友成本; 消耗/微信加好友
	OutClickWechatAddFriendCpl *model.Float64 `json:"out_click_wechat_add_friend_cpl,omitempty"`
	// OutClickWechatAccessCnt30d 微信小程序访问; 用户30天内，成功访问微信小程序的次数（仅支持自研落地页，需要您回传此事件）；转化记录在计费时间上
	OutClickWechatAccessCnt30d *model.Int64 `json:"out_click_wechat_access_cnt_30d,omitempty"`
	// OutClickWechatAccessCntCvr 微信小程序访问率; 微信小程序访问/组件点击量
	OutClickWechatAccessCntCvr *model.Float64 `json:"out_click_wechat_access_cnt_cvr,omitempty"`
	// OutClickWechatAccessCpl 微信小程序访问成本; 消耗/微信小程序访问
	OutClickWechatAccessCpl *model.Float64 `json:"out_click_wechat_access_cpl,omitempty"`
	// OutClickWechatRegisterCnt30d 注册; 用户点击广告后30天内，成功完成微信小程序注册的次数（仅支持自研落地页，需要回传此事件）；转化记录在计费时间上
	OutClickWechatRegisterCnt30d *model.Int64 `json:"out_click_wechat_register_cnt_30d,omitempty"`
	// OutClickWechatRegisterCvr 注册率; 注册/组件点击量
	OutClickWechatRegisterCvr *model.Float64 `json:"out_click_wechat_register_cvr,omitempty"`
	// OutClickWechatRegisterCpl 注册成本; 消耗/注册
	OutClickWechatRegisterCpl *model.Float64 `json:"out_click_wechat_register_cpl,omitempty"`
	// SearchFirstShowFee 首屏消耗; 该单元在搜索首屏的消耗值
	SearchFirstShowFee *model.Float64 `json:"search_first_show_fee,omitempty"`
	// SearchFirstShowFeeRate 首屏消耗占比; 该单元在搜索首屏的消耗/单元的搜索总消耗
	SearchFirstShowFeeRate *model.Float64 `json:"search_first_show_fee_rate,omitempty"`
	// SearchFirstShowImpRate 首屏曝光占比; 该单元首屏曝光数/该单元总曝光数
	SearchFirstShowImpRate *model.Float64 `json:"search_first_show_imp_rate,omitempty"`
	// SearchFirstShowClickRate 首屏点击占比; 该单元首屏点击数/该单元总点击数
	SearchFirstShowClickRate *model.Float64 `json:"search_first_show_click_rate,omitempty"`
	// RelateScoreBusinessWeight 相关性; 相关性分数，1-差、2-中、3-好
	RelateScoreBusinessWeight *model.Int64 `json:"relate_score_business_weight,omitempty"`

	// DataMap 原始 data_map（key 为请求 columns 里的驼峰指标名，value 一般是字符串）。
	// 只在解码时填，不参与序列化——调用方把整行存库时不重复存一份。
	// 上面的类型化字段已从它补齐；结构体里没有的指标（字典里的小红盟/小红星/新客等）从这里取原值。
	DataMap map[string]json.RawMessage `json:"-"`
}
