package campaign

import (
	"context"

	"github.com/jundaychan/spotlight-mapi/core"
	"github.com/jundaychan/spotlight-mapi/model/campaign"
)

// Update 编辑计划（2026-09-01 起不支持产品种草/客资收集，改用 newcreate.Update）
func Update(ctx context.Context, clt *core.SDKClient, req *campaign.UpdateRequest, accessToken string) (uint64, error) {
	var resp campaign.UpdateResponse
	if err := clt.Post(ctx, "/jg/campaign/update", req, &resp, accessToken); err != nil {
		return 0, err
	}
	return resp.Data.CampaignID, nil
}
