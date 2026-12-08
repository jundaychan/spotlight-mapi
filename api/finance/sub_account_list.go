package finance

import (
	"context"

	"github.com/jundaychan/spotlight-mapi/core"
	"github.com/jundaychan/spotlight-mapi/model/finance"
)

// SubAccountList 查询全部子账户信息（品牌方视角；代理商视角见 AgentSubAccountList）
func SubAccountList(ctx context.Context, clt *core.SDKClient, req *finance.SubAccountListRequest, accessToken string) (*finance.SubAccountListResult, error) {
	var resp finance.SubAccountListResponse
	if err := clt.Post(ctx, "/jg/account/sub/list", req, &resp, accessToken); err != nil {
		return nil, err
	}
	return resp.Data, nil
}
