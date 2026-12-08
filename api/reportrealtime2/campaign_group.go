package reportrealtime2

import (
	"context"

	"github.com/jundaychan/spotlight-mapi/core"
	"github.com/jundaychan/spotlight-mapi/model/reportrealtime2"
)

// CampaignGroup 广告组层级实时数据
func CampaignGroup(ctx context.Context, clt *core.SDKClient, req *reportrealtime2.CampaignGroupRequest, accessToken string) (*reportrealtime2.CampaignGroupResult, error) {
	var resp reportrealtime2.CampaignGroupResponse
	if err := clt.Post(ctx, "/jg/data/report/realtime/campaign/group", req, &resp, accessToken); err != nil {
		return nil, err
	}
	return resp.Data, nil
}
