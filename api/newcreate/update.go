package newcreate

import (
	"context"

	"github.com/jundaychan/spotlight-mapi/core"
	"github.com/jundaychan/spotlight-mapi/model/newcreate"
)

// Update 新创编编辑（支持产品种草、客资收集、应用唤起；应用唤起按广告主分批开放）
func Update(ctx context.Context, clt *core.SDKClient, req *newcreate.UpdateRequest, accessToken string) error {
	return clt.Post(ctx, "/jg/cascade/modify", req, nil, accessToken)
}
