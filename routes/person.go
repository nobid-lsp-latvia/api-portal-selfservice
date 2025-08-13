// SPDX-License-Identifier: EUPL-1.2

package routes

import (
	req "git.zzdats.lv/edim/api-portal-selfservice/routes/request"
	resp "git.zzdats.lv/edim/api-portal-selfservice/routes/response"

	"azugo.io/azugo"
	"github.com/nobid-lsp-latvia/go-audit"
	"github.com/valyala/fasthttp"
)

const (
	typeEmail = "email"
	typePhone = "phone"
)

// @operationId getPerson
// @title Gets person data
// @description Gets autentificated person data if onboarded
// @success 200 PersonResponse resp.Person "Get person response"
// @failure 400 string string "Bad request"
// @failure 401 {empty} "Unauthorized"
// @failure 403 {empty} "Forbidden"
// @failure 404 {empty} "Not found"
// @failure 422 string string "Invalid request"
// @failure 500 string string "Internal server error"
// @resource Person
// @route /1.0/person [post].
func (r *router) getPerson(ctx *azugo.Context) {
	personCodeClaim := ctx.User().Claim("code")
	if len(personCodeClaim) == 0 || personCodeClaim[0] == "" {
		ctx.StatusCode(fasthttp.StatusUnauthorized)

		return
	}

	err := r.auditPerson(ctx, nil, nil, &personCodeClaim[0], nil, audit.ActionSearch)
	if err != nil {
		ctx.Error(err)

		return
	}

	person, err := r.App.PersonAPIClient().GetPersonData(ctx, personCodeClaim[0])
	if err != nil {
		ctx.Error(err)

		return
	}

	ctx.JSON(person)
}

// @operationId postPersonPhone
// @title Post phone
// @description Sends in phone number for verification
// @param PostPersonPhoneRequest body req.PostPersonPhoneRequest true "Post person phone request"
// @success 204 {empty} "No content"
// @failure 400 string string "Bad request"
// @failure 401 {empty} "Unauthorized"
// @failure 403 {empty} "Forbidden"
// @failure 422 string string "Invalid request"
// @failure 500 string string "Internal server error"
// @resource Person
// @route /1.0/person/phone [post].
func (r *router) postPersonPhone(ctx *azugo.Context) {
	req := &req.PostPersonPhoneRequest{}
	if err := ctx.Body.JSON(req); err != nil {
		ctx.Error(err)

		return
	}

	r.generateAndSendVerificationCode(ctx, req.PhoneNumber, typePhone)
}

// @operationId postPersonPhoneVerify
// @title Post phone verify
// @description Sends in phone number verification code
// @param PostPersonPhoneVerifyRequest body req.PostPersonPhoneVerifyRequest true "Post person phone verify request"
// @success 204 {empty} "No content"
// @failure 400 string string "Bad request"
// @failure 401 {empty} "Unauthorized"
// @failure 403 {empty} "Forbidden"
// @failure 422 string string "Invalid request"
// @failure 500 string string "Internal server error"
// @resource Person
// @route /1.0/person/phone/verify [post].
func (r *router) postPersonPhoneVerify(ctx *azugo.Context) {
	req := &req.PostPersonPhoneVerifyRequest{}
	if err := ctx.Body.JSON(req); err != nil {
		ctx.Error(err)

		return
	}

	r.verifyContactInfoAndUpdatePerson(ctx, req.VerificationCode, typePhone)
}

// @operationId postPersonEmail
// @title Post person email
// @description Sends in email address for verification
// @param PostPersonEmailRequest body req.PostPersonEmailRequest true "Post person email request"
// @success 204 {empty} "No content"
// @failure 400 string string "Bad request"
// @failure 401 {empty} "Unauthorized"
// @failure 403 {empty} "Forbidden"
// @failure 422 string string "Invalid request"
// @failure 500 string string "Internal server error"
// @resource Person
// @route /1.0/person/email [post].
func (r *router) postPersonEmail(ctx *azugo.Context) {
	req := &req.PostPersonEmailRequest{}
	if err := ctx.Body.JSON(req); err != nil {
		ctx.Error(err)

		return
	}

	r.generateAndSendVerificationCode(ctx, req.Email, typeEmail)
}

// @operationId postPersonEmailVerify
// @title Post person email verify
// @description Sends in email address verification code
// @param PostPersonEmailVerifyRequest body req.PostPersonEmailVerifyRequest true "Post person email verify request"
// @success 204 {empty} "No content"
// @failure 400 string string "Bad request"
// @failure 401 {empty} "Unauthorized"
// @failure 403 {empty} "Forbidden"
// @failure 422 string string "Invalid request"
// @failure 500 string string "Internal server error"
// @resource Person
// @route /1.0/person/email/verify [post].
func (r *router) postPersonEmailVerify(ctx *azugo.Context) {
	req := &req.PostPersonEmailVerifyRequest{}
	if err := ctx.Body.JSON(req); err != nil {
		ctx.Error(err)

		return
	}

	r.verifyContactInfoAndUpdatePerson(ctx, req.VerificationCode, typeEmail)
}

func (r *router) generateAndSendVerificationCode(ctx *azugo.Context, contactInfoValue string, contactInfoType string) {
	personCodeClaim := ctx.User().Claim("code")
	if len(personCodeClaim) == 0 || personCodeClaim[0] == "" {
		ctx.StatusCode(fasthttp.StatusUnauthorized)

		return
	}

	// Generate verification code in cache
	verificationCode, err := r.App.Store().GenerateToken(ctx, personCodeClaim[0], contactInfoValue, contactInfoType, ctx.User().Claim("sid")[0])
	if err != nil {
		ctx.Error(err)

		return
	}

	// Send verification code
	_, err = r.App.SenderAPIClient().SendVerificationCode(ctx, verificationCode, contactInfoValue, contactInfoType)
	if err != nil {
		ctx.Error(err)

		return
	}

	ctx.StatusCode(fasthttp.StatusNoContent)
}

func (r *router) verifyContactInfoAndUpdatePerson(ctx *azugo.Context, verificationCode string, contactInfoType string) {
	personCodeClaim := ctx.User().Claim("code")
	if len(personCodeClaim) == 0 || personCodeClaim[0] == "" {
		ctx.StatusCode(fasthttp.StatusUnauthorized)

		return
	}

	ott1, err := r.App.Store().VerifyToken(ctx, personCodeClaim[0], verificationCode, contactInfoType, ctx.User().Claim("sid")[0])
	if err != nil {
		ctx.Error(err)

		return
	}

	// Fetch the cache item for the opposite contact info type
	oppositeType := typePhone
	if ott1.ContactInfoType == typePhone {
		oppositeType = typeEmail
	}

	ott2, err := r.App.Store().GetCacheItem(ctx, personCodeClaim[0], oppositeType, ctx.User().Claim("sid")[0])
	if err != nil {
		ctx.Error(err)

		return
	}

	// If both email and phone are verified, save person
	if ott1.IsVerified && ott2.IsVerified {
		personContacts := []resp.PersonContact{
			{
				ContactType: ott1.ContactInfoType,
				Value:       ott1.ContactInfoValue,
			},
			{
				ContactType: ott2.ContactInfoType,
				Value:       ott2.ContactInfoValue,
			},
		}

		personSaveReq := resp.Person{
			PersonCode:    personCodeClaim[0],
			GivenName:     ctx.User().Claim("given_name")[0],
			FamilyName:    ctx.User().Claim("family_name")[0],
			PersonContact: &personContacts,
		}

		err := r.auditPerson(ctx, &personSaveReq.GivenName, &personSaveReq.FamilyName, &personSaveReq.PersonCode, nil, audit.ActionModify)
		if err != nil {
			ctx.Error(err)

			return
		}

		_, err = r.App.PersonAPIClient().PatchPersonData(ctx, personSaveReq)
		if err != nil {
			ctx.Error(err)

			return
		}

		err = r.App.Store().DeletePersonCacheItems(ctx, personCodeClaim[0], ctx.User().Claim("sid")[0])
		if err != nil {
			ctx.Error(err)

			return
		}
	}

	ctx.StatusCode(fasthttp.StatusNoContent)
}

func (r *router) auditPerson(ctx *azugo.Context, givenName *string, familyName *string, personCode *string, identifierType *string, action audit.Action) error { //nolint:unparam
	request := audit.AuditRequest{
		ClientID: "api-portal-selfservice",
		Action:   string(action),
		Person: &audit.Person{
			GivenName:      givenName,
			FamilyName:     familyName,
			Identifier:     personCode,
			IdentifierType: identifierType,
		},
	}

	err := r.App.Audit().PersonRequest(ctx, request)
	if err != nil {
		return err
	}

	return nil
}
