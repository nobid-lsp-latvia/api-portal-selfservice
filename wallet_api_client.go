// SPDX-License-Identifier: EUPL-1.2

package api

import (
	"git.zzdats.lv/edim/api-portal-selfservice/routes/response"

	"azugo.io/azugo"
	"azugo.io/core/http"
	"go.uber.org/zap"
)

type WalletAPIClient struct {
	url string
	log *zap.Logger
}

func NewWalletAPIClient(url string, log *zap.Logger) *WalletAPIClient {
	return &WalletAPIClient{
		url: url,
		log: log,
	}
}

func (w *WalletAPIClient) Pid(ctx *azugo.Context) (*response.CredentialOfferResponse, error) {
	requestType := ctx.Params.String("requestType")

	client := ctx.HTTPClient().WithBaseURL(w.url)

	validTypes := map[string]bool{
		"pid": true,
		"rtu": true,
		"mdl": true,
	}

	if !validTypes[requestType] {
		return nil, http.NotFoundError{}
	}

	res := &response.CredentialOfferResponse{}

	err := client.PostJSON("/1.0/internal/"+requestType, nil, res, ctx.Header.InheritAuthorization())
	if err != nil {
		return nil, err
	}

	return res, nil
}
