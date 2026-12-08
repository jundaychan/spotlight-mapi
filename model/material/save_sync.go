package material

import (
	"github.com/jundaychan/spotlight-mapi/model"
	"github.com/jundaychan/spotlight-mapi/util"
)

// FileData 已上传资源信息（fileId 来自 Upload）
type FileData struct {
	// FileID 资源ID
	FileID string `json:"fileId,omitempty"`
	// Height 高度
	Height int `json:"height,omitempty"`
	// Width 宽度
	Width int `json:"width,omitempty"`
}

// SaveSyncRequest 发布广告素材【同步】API Request（QPS 5）。
// 与 PublishRequest（/ad_material_note/save，返回临时笔记ID）不同：图片/视频用 Upload 拿到的 fileId，
// 同步返回正式笔记ID。
type SaveSyncRequest struct {
	// Type 笔记类型：1图文，2视频
	Type NoteType `json:"type,omitempty"`
	// AdvertiserID 广告主ID
	AdvertiserID uint64 `json:"advertiserId,omitempty"`
	// ImageList 图文笔记的图片列表（图文笔记必传）
	ImageList []FileData `json:"imageList,omitempty"`
	// CoverImage 视频笔记的封面信息（视频笔记必传）
	CoverImage *FileData `json:"coverImage,omitempty"`
	// Video 视频笔记的视频信息（视频笔记必传）
	Video *FileData `json:"video,omitempty"`
	// Content 笔记的基本信息（标题、正文）
	Content *CommonData `json:"content,omitempty"`
	// TagList 笔记的话题列表
	TagList []string `json:"tagList,omitempty"`
	// UserID 笔记作者UID(注意不是小红书号), 不传默认是品牌账号
	UserID string `json:"userId,omitempty"`
	// UserType 笔记作者类型, 1:品牌账号 2:KOS账号, 默认是品牌账号
	UserType UserType `json:"userType,omitempty"`
	// RefNoteID 被引用的社区笔记id（引用场景必传）
	RefNoteID string `json:"refNoteId,omitempty"`
	// EpisodesID 剧集id（引用短剧必传）
	EpisodesID uint64 `json:"episodesId,omitempty"`
	// SelectedDramaID 分集id（引用短剧必传）
	SelectedDramaID uint64 `json:"selectedDramaId,omitempty"`
}

// Encode implement PostRequest interface
func (r SaveSyncRequest) Encode() []byte {
	return util.JSONMarshal(r)
}

// SaveSyncResponse 发布广告素材【同步】API Response
type SaveSyncResponse struct {
	model.BaseResponse
	// Data 正式笔记信息
	Data *SaveSyncResult `json:"data,omitempty"`
}

// SaveSyncResult 正式笔记信息
type SaveSyncResult struct {
	// NoteID 正式笔记ID
	NoteID string `json:"noteId,omitempty"`
}
