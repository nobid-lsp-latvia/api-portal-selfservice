// SPDX-License-Identifier: EUPL-1.2

package api

import (
	"strings"

	"git.zzdats.lv/edim/api-portal-selfservice/routes/object"
	resp "git.zzdats.lv/edim/api-portal-selfservice/routes/response"

	"azugo.io/azugo"
	"go.uber.org/zap"
)

type PersonAPIClient struct {
	url string
	log *zap.Logger
}

func NewPersonAPIClient(url string, log *zap.Logger) *PersonAPIClient {
	return &PersonAPIClient{
		url: strings.TrimSuffix(url, "/"),
		log: log,
	}
}

func (c *PersonAPIClient) GetPersonData(ctx *azugo.Context, personCode string) (*resp.Person, error) {
	client := ctx.HTTPClient().WithBaseURL(c.url)

	personReq := &object.PersonIdentifier{
		PersonCode: &personCode,
	}

	response := &resp.Person{}

	err := client.PostJSON("/1.0/", personReq, response, ctx.Header.InheritAuthorization())
	if err != nil {
		c.log.Error(err.Error())

		return nil, err
	}

	return response, nil
}

func (c *PersonAPIClient) PatchPersonData(ctx *azugo.Context, request resp.Person) (*resp.Person, error) {
	client := ctx.HTTPClient().WithBaseURL(c.url)

	response := &resp.Person{}

	err := client.PatchJSON("/1.0/", request, response, ctx.Header.InheritAuthorization())
	if err != nil {
		c.log.Error(err.Error())

		return nil, err
	}

	return response, nil
}
