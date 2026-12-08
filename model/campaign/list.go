package campaign

import (
	"github.com/jundaychan/spotlight-mapi/model"
	"github.com/jundaychan/spotlight-mapi/util"
)

// ListRequest 查询计划列表 API Request
type ListRequest struct {
	// AdvertiserID 广告主ID
	AdvertiserID uint64 `json:"advertiser_id,omitempty"`
	// CampaignIDs 计划ID列表
	// 至少传一个限制单次查询计划数量，最多传20
	CampaignIDs []uint64 `json:"campaign_ids,omitempty"`
	// StartTime 开始时间
	// 示例：2023-09-20，和expire_time配套填写，创建时间查询范围-开始时间
	StartTime string `json:"start_time,omitempty"`
	// ExpireTime 结束时间
	// 示例：2023-09-21，start_time配套填写，创建时间查询范围-结束时间
	ExpireTime string `json:"expire_time,omitempty"`
	// Status 创意状态
	// 1-有效 2-暂停 3-已删除 4-计划预算不足，5-现金余额不足，6-所有未删除状态，7-账户日预算不足 8-处于暂停阶段
	// 9-广告组预算不足 10-已被广告组暂停 11-直播间关闭
	Status int `json:"status,omitempty"`
	// UpdateStartDate 计划更新开始日期
	// 示例：2023-09-21，和update_end_date配套填写，更新时间查询范围-开始日期
	UpdateStartDate string `json:"update_start_date,omitempty"`
	// UpdateEndDate 计划更新结束日期
	// 示例：2023-09-21，和update_start_date配套填写，更新时间查询范围-结束日期
	UpdateEndDate string `json:"update_end_date,omitempty"`
	// CreationType 创建方式过滤：0-标准投 1-简单投全自动 2-留资快投 4-简单投半自动；
	// 不传默认查全部（2026-08-19 起，此前只回标准投）
	CreationType []int `json:"creation_type,omitempty"`
	// Page
	Page *model.PageDTO `json:"page,omitempty"`
}

// Encode implements PostRequest interface
func (r ListRequest) Encode() []byte {
	return util.JSONMarshal(r)
}

// ListResponse 查询计划列表 API Response
type ListResponse struct {
	model.BaseResponse
	Data *ListResult `json:"data,omitempty"`
}

type ListResult struct {
	// Page 页面和总数
	Page *model.PageRespDTO `json:"page,omitempty"`
	// Campaigns 计划查询结果
	Campaigns []Campaign `json:"base_campaign_dtos,omitempty"`
}
