// SPDX-License-Identifier: EUPL-1.2

package routes

import (
	"strconv"

	"git.zzdats.lv/edim/api-portal-selfservice"
	"git.zzdats.lv/edim/api-portal-selfservice/routes/response"

	"azugo.io/azugo"
	"github.com/nobid-lsp-latvia/go-audit"
	"github.com/valyala/fasthttp"
)

// @operationId generate qr code
// @title Generate qr code
// @description Generates qr code
// @param requestType path string true "options: `pid`, `rtu`, `mdl`"
// @success 200 CredentialOfferResponse response.CredentialOfferResponse "pid result"
// @failure 400 string string "Bad request"
// @failure 401 {empty} "Unauthorized"
// @failure 403 {empty} "Forbidden"
// @failure 404 string string "Not found"
// @failure 422 string string "Invalid request"
// @failure 500 string string "Internal server error"
// @resource Generate Qr Code
// @route /1.0/{requestType} [post].
func (r *router) pid(ctx *azugo.Context) {
	personCodeClaim := ctx.User().Claim("code")

	if len(personCodeClaim) == 0 || personCodeClaim[0] == "" {
		ctx.StatusCode(fasthttp.StatusUnauthorized)

		return
	}

	// ignore lint here, we need this to have reference in swagger
	res := &response.CredentialOfferResponse{} //nolint:ineffassign,wastedassign

	res, err := r.WalletAPIClient().Pid(ctx)
	if err != nil {
		ctx.Error(err)

		return
	}

	err = r.submitTXCode(ctx, r.PersonAPIClient(), r.SenderAPIClient(), strconv.Itoa(res.TxCode), personCodeClaim[0])
	if err != nil {
		ctx.Error(err)

		return
	}

	ctx.JSON(res)
}

func (r *router) submitTXCode(ctx *azugo.Context, personAPI *api.PersonAPIClient, sender *api.SenderAPIClient, txCode string, personCode string) error {
	// get person
	personData, err := personAPI.GetPersonData(ctx, personCode)
	if err != nil {
		return err
	}

	err = r.auditPerson(ctx, &personData.GivenName, &personData.FamilyName, &personCode, nil, audit.ActionSearch)
	if err != nil {
		return err
	}

	contactInfoValue := getEmailContact(personData.PersonContact).Value
	contactInfoType := "email"

	// send email
	_, err = sender.SendVerificationCode(ctx, txCode, contactInfoValue, contactInfoType)
	if err != nil {
		return err
	}

	return nil
}

func getEmailContact(contacts *[]response.PersonContact) *response.PersonContact {
	if contacts == nil {
		return nil
	}

	for _, contact := range *contacts {
		if contact.ContactType == "email" {
			return &contact
		}
	}

	return nil
}
