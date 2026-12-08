package creativity

import (
	"context"

	"github.com/jundaychan/spotlight-mapi/core"
	"github.com/jundaychan/spotlight-mapi/model/creativity"
)

// StatusUpdate 修改创意状态
// 路径以文档 3157 为准：/jg/creativitystatus/update（中间无斜杠），/jg/creativity/status/update 在上游是 404
func StatusUpdate(ctx context.Context, clt *core.SDKClient, req *creativity.StatusUpdateRequest, accessToken string) ([]uint64, error) {
	var resp creativity.StatusUpdateResponse
	if err := clt.Post(ctx, "/jg/creativitystatus/update", req, &resp, accessToken); err != nil {
		return nil, err
	}
	return resp.Data.CreativityIDs, nil
}
