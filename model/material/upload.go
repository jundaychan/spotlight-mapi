package material

import (
	"github.com/jundaychan/spotlight-mapi/model"
	"github.com/jundaychan/spotlight-mapi/util"
)

// MaterialURLType 上传资源类型
type MaterialURLType int

const (
	// MaterialURLTypeImage 图片
	MaterialURLTypeImage MaterialURLType = 1
	// MaterialURLTypeVideo 视频
	MaterialURLTypeVideo MaterialURLType = 2
)

// MaterialURL 待上传的图片/视频信息
type MaterialURL struct {
	// URL 图片/视频链接
	URL string `json:"url,omitempty"`
	// Type 1 图片 2 视频
	Type MaterialURLType `json:"type,omitempty"`
	// Width 宽度
	Width int `json:"width,omitempty"`
	// Height 高度
	Height int `json:"height,omitempty"`
}

// UploadRequest 上传资源获取 fileId API Request（发布广告素材【同步】第一步，QPS 5）
type UploadRequest struct {
	// AdvertiserID 广告主ID
	AdvertiserID uint64 `json:"advertiserId,omitempty"`
	// URLs 图片/视频信息列表；视频只支持1个资源，图片最多5个
	URLs []MaterialURL `json:"urls,omitempty"`
}

// Encode implement PostRequest interface
func (r UploadRequest) Encode() []byte {
	return util.JSONMarshal(r)
}

// UploadResponse 上传资源 API Response
type UploadResponse struct {
	model.BaseResponse
	// Data 上传结果
	Data *UploadResult `json:"data,omitempty"`
}

// UploadResult 上传结果
type UploadResult struct {
	// List 图片/视频列表
	List []UploadedMaterial `json:"uploadedMaterialDtoList,omitempty"`
}

// UploadedMaterial 单条上传结果
type UploadedMaterial struct {
	// URL 原图片/视频链接
	URL string `json:"url,omitempty"`
	// FileID 资源ID，发布素材（SaveSync）时使用
	FileID string `json:"fileId,omitempty"`
	// Width 宽
	Width int `json:"width"`
	// Height 高
	Height int `json:"height"`
	// Code 单条结果码：0=成功 非0=失败（整体 code=0 时单条仍可能失败）
	Code int `json:"code"`
	// Message 单条失败原因描述；成功时为空（文档表格拼成 meaasge，示例是 message）
	Message string `json:"message,omitempty"`
}
