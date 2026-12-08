package finance

import (
	"github.com/jundaychan/spotlight-mapi/model"
	"github.com/jundaychan/spotlight-mapi/util"
)

// SubAccountListRequest 查询全部子账户信息（品牌方）API Request
type SubAccountListRequest struct {
	// UserID 广告主账号ID
	UserID string `json:"user_id,omitempty"`
	// Page 第几页
	Page int `json:"page,omitempty"`
	// PageSize 页大小，上限500
	PageSize int `json:"page_size,omitempty"`
}

// Encode implement PostRequest interface
func (r SubAccountListRequest) Encode() []byte {
	return util.JSONMarshal(r)
}

// SubAccountListResponse 查询全部子账户信息 API Response
type SubAccountListResponse struct {
	model.BaseResponse
	Data *SubAccountListResult `json:"data,omitempty"`
}

// SubAccountListResult 子账户列表数据
type SubAccountListResult struct {
	// Total 总记录数
	Total int64 `json:"total"`
	// SubAccounts 子账号列表
	SubAccounts []SubAccount `json:"sub_accounts,omitempty"`
}

// SubAccount 子账户信息
type SubAccount struct {
	// VirtualSellerID 子账户ID
	VirtualSellerID string `json:"virtual_seller_id,omitempty"`
	// VirtualSellerName 子账户名称
	VirtualSellerName string `json:"virtual_seller_name,omitempty"`
	// VirtualSellerStatus 子账号状态（如「冻结」）
	VirtualSellerStatus string `json:"virtual_seller_status,omitempty"`
	// AgencyName 子账号归属代理商主体名称；无主体归属的返回空字符串
	AgencyName string `json:"agency_name,omitempty"`
}
