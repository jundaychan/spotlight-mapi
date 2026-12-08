package ainote

import (
	"github.com/jundaychan/spotlight-mapi/model"
	"github.com/jundaychan/spotlight-mapi/util"
)

// UnitRecommendRequest 获取可开启「AI智能笔记」的潜力单元 API Request
type UnitRecommendRequest struct {
	// AdvertiserID 广告主ID
	AdvertiserID uint64 `json:"advertiser_id"`
}

// Encode implement PostRequest interface
func (r UnitRecommendRequest) Encode() []byte {
	return util.JSONMarshal(r)
}

// UnitRecommendResponse 获取可开启「AI智能笔记」的潜力单元 API Response
type UnitRecommendResponse struct {
	model.BaseResponse
	// Data 数据
	Data *UnitRecommendResult `json:"data,omitempty"`
}

// UnitRecommendResult 潜力单元列表
type UnitRecommendResult struct {
	// Units 可开启 AI 智能笔记的潜力单元
	Units []RecommendUnit `json:"units,omitempty"`
}

// RecommendUnit 潜力单元
type RecommendUnit struct {
	// UnitID 单元 id
	UnitID model.Uint64 `json:"unit_id"`
	// UnitName 单元名称
	UnitName string `json:"unit_name,omitempty"`
	// CampaignID 计划 id
	CampaignID model.Uint64 `json:"campaign_id"`
	// CampaignName 计划名称
	CampaignName string `json:"campaign_name,omitempty"`
}
