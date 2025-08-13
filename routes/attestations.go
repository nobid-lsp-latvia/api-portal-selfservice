// SPDX-License-Identifier: EUPL-1.2

package routes

import (
	"errors"

	"git.zzdats.lv/edim/api-portal-selfservice/routes/object"
	"git.zzdats.lv/edim/api-portal-selfservice/routes/request"
	"git.zzdats.lv/edim/api-portal-selfservice/routes/response"

	"azugo.io/azugo"
	"azugo.io/core/paginator"
	"github.com/nobid-lsp-latvia/lx-go-jsondb"
	"github.com/valyala/fasthttp"
)

// @operationId attestationList
// @title Get all attestations for instance
// @description Method gets list of attestations
// @param id path string true "Instance identifier"
// @param page query int true "Page number"
// @param per_page query int true "Items per page"
// @param Statuses body object.Statuses true "Which statuses to get"
// @success 200 AttestationList []response.Attestation "Get attestation list
// @failure 400 string string "Bad request"
// @failure 401 {empty} "Unauthorized"
// @failure 403 {empty} "Forbidden"
// @failure 500 string string "Internal server error"
// @resource Attestation
// @route /1.0/instance/{id}/attestations [post].
func (r *router) attestationList(ctx *azugo.Context) {
	p := ctx.Paging()

	personCodeClaim := ctx.User().Claim("code")
	if len(personCodeClaim) == 0 || personCodeClaim[0] == "" {
		ctx.StatusCode(fasthttp.StatusUnauthorized)

		return
	}

	statusesReq := &object.Statuses{}
	if err := ctx.Body.JSON(statusesReq); err != nil {
		ctx.Error(err)

		return
	}

	req := &request.InstanceAttestationListRequest{
		InstanceID: object.InstanceID{
			ID: ctx.Params.String("id"),
		},
		PersonIdentifier: object.PersonIdentifier{
			PersonCode: &personCodeClaim[0],
		},
		Paging:   jsondb.NewPaging(p),
		Statuses: *statusesReq,
	}

	resp := &struct {
		Data  []response.Attestation `json:"data"`
		Count int                    `json:"count"`
	}{
		Data:  make([]response.Attestation, 0),
		Count: 0,
	}

	if err := r.DBStore().Exec(ctx, "wallet.public_get_attestation_list", req, &resp); err != nil {
		ctx.Error(err)

		return
	}

	ctx.SetPaging(nil, paginator.New(resp.Count, p.PageSize(), p.Current()))
	ctx.JSON(resp.Data)
}

// @operationId attestationSuspend
// @title Suspend attestation
// @description Method changes attestation status to suspended.
// @param id path string true "Instance identifier"
// @param aid path string true "Attestation identifier"
// @success 200 Attestation response.Attestation "Get updated attestation"
// @failure 400 string string "Bad request"
// @failure 401 {empty} "Unauthorized"
// @failure 403 {empty} "Forbidden"
// @failure 500 string string "Internal server error"
// @resource Attestation
// @route /1.0/instance/{id}/attestation/{aid}/suspend [post].
func (r *router) attestationSuspend(ctx *azugo.Context) {
	id := ctx.Params.String("id")
	aid := ctx.Params.String("aid")
	action := "suspend"

	var (
		resp *response.Attestation
		err  error
	)

	if resp, err = updateAttestation(r, ctx, id, aid, action); err != nil {
		ctx.Error(err)

		return
	}

	ctx.JSON(resp)
}

// @operationId attestationUnsuspend
// @title Unsuspend attestation
// @description Method changes attestation status to unsuspended.
// @param id path string true "Instance identifier"
// @param aid path string true "Attestation identifier"
// @success 200 Attestation response.Attestation "Get updated attestation"
// @failure 400 string string "Bad request"
// @failure 401 {empty} "Unauthorized"
// @failure 403 {empty} "Forbidden"
// @failure 500 string string "Internal server error"
// @resource Attestation
// @route /1.0/instance/{id}/attestation/{aid}/unsuspend [post].
func (r *router) attestationUnsuspend(ctx *azugo.Context) {
	id := ctx.Params.String("id")
	aid := ctx.Params.String("aid")
	action := "unsuspend"

	var (
		resp *response.Attestation
		err  error
	)

	if resp, err = updateAttestation(r, ctx, id, aid, action); err != nil {
		ctx.Error(err)

		return
	}

	ctx.JSON(resp)
}

// @operationId attestationRevoke
// @title Revokes attestation
// @description Method changes attestation status to unsuspended.
// @param id path string true "Instance identifier"
// @param aid path string true "Attestation identifier"
// @success 200 Attestation response.Attestation "Get updated attestation"
// @failure 400 string string "Bad request"
// @failure 401 {empty} "Unauthorized"
// @failure 403 {empty} "Forbidden"
// @failure 500 string string "Internal server error"
// @resource Attestation
// @route /1.0/instance/{id}/attestation/{aid}/revoke [post].
func (r *router) attestationRevoke(ctx *azugo.Context) {
	id := ctx.Params.String("id")
	aid := ctx.Params.String("aid")
	action := "revoke"

	var (
		resp *response.Attestation
		err  error
	)

	if resp, err = updateAttestation(r, ctx, id, aid, action); err != nil {
		if err.Error() == "unauthorized" {
			ctx.StatusCode(fasthttp.StatusUnauthorized)

			return
		}

		ctx.Error(err)

		return
	}

	ctx.JSON(resp)
}

func updateAttestation(r *router, ctx *azugo.Context, id string, aid string, action string) (*response.Attestation, error) {
	personCodeClaim := ctx.User().Claim("code")
	if len(personCodeClaim) == 0 || personCodeClaim[0] == "" {
		return nil, errors.New("unauthorized")
	}

	req := &object.AttestationAction{
		ID:         aid,
		InstanceID: id,
		Action:     object.Action{ActionName: action},
		PersonIdentifier: object.PersonIdentifier{
			PersonCode: &personCodeClaim[0],
		},
	}

	resp := &response.Attestation{}
	if err := r.DBStore().Exec(ctx, "wallet.public_update_attestation_status", req, &resp); err != nil {
		return nil, err
	}

	return resp, nil
}
