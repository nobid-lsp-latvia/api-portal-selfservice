// SPDX-License-Identifier: EUPL-1.2

package api

import (
	"fmt"
	"net/url"
	"strings"

	req "git.zzdats.lv/edim/api-portal-selfservice/routes/request"
	resp "git.zzdats.lv/edim/api-portal-selfservice/routes/response"

	"azugo.io/azugo"
	"azugo.io/core/http"
	"github.com/nobid-lsp-latvia/go-idauth"
	"github.com/valyala/fasthttp"
	"go.uber.org/zap"
)

type SenderAPIClient struct {
	url               string
	systemTokenClient *idauth.SystemTokenClient
	log               *zap.Logger
}

func NewSenderAPIClient(url string, systemTokenClient *idauth.SystemTokenClient, log *zap.Logger) *SenderAPIClient {
	return &SenderAPIClient{
		url:               strings.TrimSuffix(url, "/"),
		systemTokenClient: systemTokenClient,
		log:               log,
	}
}

func (c *SenderAPIClient) SendVerificationCode(ctx *azugo.Context, token string, contactInfoValue string, contactInfoType string) (*string, error) {
	client := ctx.HTTPClient().WithBaseURL(c.url)

	var email, phone *string

	if contactInfoType == "email" {
		email = &contactInfoValue
	} else {
		phone = &contactInfoValue
	}

	u, err := url.Parse(ctx.BaseURL())
	if err != nil {
		return nil, err
	}

	sendReq := req.SendRequest{
		To: &[]req.SendToRequest{
			{
				Email:       email,
				PhoneNumber: phone,
			},
		},
		SendContent: req.SendContent{
			Subject: "EDIM verification code",
			Content: &[]req.SendMessageContentRequest{
				{
					MessageType:  "text/html",
					MessageValue: "<p>EDIM verification code: " + token + "</p>",
				},
				{
					MessageType: "text/plain",
					MessageValue: "EDIM verification code: " + token +
						"\n\n@" + u.Hostname() + " #" + token,
				},
			},
		},
	}

	response := &resp.SendResponse{}

	token, err = c.systemTokenClient.GetSystemToken(ctx, "sender")
	if err != nil {
		return nil, fmt.Errorf("error getting system token: %w", err)
	}

	err = client.PostJSON("/1.0/send", sendReq, response, http.WithHeader(fasthttp.HeaderAuthorization, token))
	if err != nil {
		c.log.Error(err.Error())

		return nil, err
	}

	return nil, err
}
