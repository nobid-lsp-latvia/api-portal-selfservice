// SPDX-License-Identifier: EUPL-1.2

package routes

import (
	"git.zzdats.lv/edim/api-portal-selfservice/routes/object"
	"git.zzdats.lv/edim/api-portal-selfservice/routes/response"

	"azugo.io/azugo"
	"github.com/nobid-lsp-latvia/go-audit"
	"github.com/valyala/fasthttp"
)

// @operationId instanceList
// @title Get all instances for person
// @description Method gets list of instances
// @success 200 InstanceList []response.Instance "Get instance list
// @failure 400 string string "Bad request"
// @failure 401 {empty} "Unauthorized"
// @failure 403 {empty} "Forbidden"
// @failure 500 string string "Internal server error"
// @resource Instance
// @route /1.0/instances [post].
func (r *router) instanceList(ctx *azugo.Context) {
	personCodeClaim := ctx.User().Claim("code")
	if len(personCodeClaim) == 0 || personCodeClaim[0] == "" {
		ctx.StatusCode(fasthttp.StatusUnauthorized)

		return
	}

	req := &object.PersonIdentifier{
		PersonCode: &personCodeClaim[0],
	}

	err := r.auditPerson(ctx, nil, nil, &personCodeClaim[0], nil, audit.ActionSearch)
	if err != nil {
		ctx.Error(err)

		return
	}

	resp := make([]response.Instance, 0)
	if err := r.DBStore().Exec(ctx, "wallet.get_instance_list", req, &resp); err != nil {
		ctx.Error(err)

		return
	}

	ctx.JSON(resp)
}
