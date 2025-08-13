// SPDX-License-Identifier: EUPL-1.2

package routes

import (
	app "git.zzdats.lv/edim/api-portal-selfservice"
	"git.zzdats.lv/edim/api-portal-selfservice/openapi"

	"azugo.io/azugo"
	"github.com/nobid-lsp-latvia/go-idauth"
	"github.com/nobid-lsp-latvia/go-idauth/authorization"
	oa "github.com/nobid-lsp-latvia/go-openapi"
)

type router struct {
	*app.App
	openapi *oa.OpenAPI
}

func Init(a *app.App) error {
	r := &router{
		App: a,
	}
	r.openapi = oa.NewDefaultOpenAPIHandler(openapi.OpenAPIDefinition, a.App)

	a.Get("/healthz", r.healthz)

	if err := authorization.Bind(r, a.Config().IDAuth); err != nil {
		return err
	}

	v1 := a.Group("/1.0")
	v1.Use(idauth.Authentication(a.App, a.Config().IDAuth))

	registerMethodsPerson(v1, r)
	registerMethodsWallet(v1, r)

	v1.Post("/{requestType}", idauth.UserHasScope("citizen", r.pid))

	return nil
}

func registerMethodsPerson(v1 azugo.Router, r *router) {
	g := v1.Group("/person")

	g.Post("", idauth.UserHasScope("citizen", r.getPerson))

	g.Post("/phone", idauth.UserHasScope("citizen", r.postPersonPhone))
	g.Post("/phone/verify", idauth.UserHasScope("citizen", r.postPersonPhoneVerify))

	g.Post("/email", idauth.UserHasScope("citizen", r.postPersonEmail))
	g.Post("/email/verify", idauth.UserHasScope("citizen", r.postPersonEmailVerify))
}

func registerMethodsWallet(v1 azugo.Router, r *router) {
	v1.Post("/instances", idauth.UserHasScope("citizen", r.instanceList))

	inst := v1.Group("/instance/{id}")
	{
		inst.Post("/attestations", idauth.UserHasScope("citizen", r.attestationList))

		attest := inst.Group("/attestation/{aid}")
		{
			attest.Post("/suspend", idauth.UserHasScope("citizen", r.attestationSuspend))
			attest.Post("/unsuspend", idauth.UserHasScope("citizen", r.attestationUnsuspend))
			attest.Post("/revoke", idauth.UserHasScope("citizen", r.attestationRevoke))
		}
	}
}
