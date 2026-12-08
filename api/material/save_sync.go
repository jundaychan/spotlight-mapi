package material

import (
	"context"

	"github.com/jundaychan/spotlight-mapi/core"
	"github.com/jundaychan/spotlight-mapi/model/material"
)

// Upload 上传图片/视频链接换取 fileId（发布广告素材【同步】第一步）。
// 整体成功时单条仍可能失败，调用方需检查每条的 Code。
func Upload(ctx context.Context, clt *core.SDKClient, req *material.UploadRequest, accessToken string) (*material.UploadResult, error) {
	var resp material.UploadResponse
	if err := clt.Post(ctx, "/ad_material_note/upload", req, &resp, accessToken); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// SaveSync 发布广告素材【同步】，用 Upload 拿到的 fileId 发布并同步返回正式笔记ID
func SaveSync(ctx context.Context, clt *core.SDKClient, req *material.SaveSyncRequest, accessToken string) (*material.SaveSyncResult, error) {
	var resp material.SaveSyncResponse
	if err := clt.Post(ctx, "/ad_material_note/save_sync", req, &resp, accessToken); err != nil {
		return nil, err
	}
	return resp.Data, nil
}
