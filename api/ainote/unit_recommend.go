package ainote

import (
	"context"

	"github.com/jundaychan/spotlight-mapi/core"
	"github.com/jundaychan/spotlight-mapi/model/ainote"
)

// UnitRecommend 获取可开启「AI智能笔记」的潜力单元
func UnitRecommend(ctx context.Context, clt *core.SDKClient, req *ainote.UnitRecommendRequest, accessToken string) (*ainote.UnitRecommendResult, error) {
	var resp ainote.UnitRecommendResponse
	if err := clt.Post(ctx, "/jg/aigc/unit/recommend", req, &resp, accessToken); err != nil {
		return nil, err
	}
	return resp.Data, nil
}
