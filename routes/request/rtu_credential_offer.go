// SPDX-License-Identifier: EUPL-1.2

package request

import (
	"git.zzdats.lv/edim/api-portal-selfservice/routes/object"
	"git.zzdats.lv/edim/api-portal-selfservice/routes/response"
)

type RTUCredentialOfferRequest struct {
	object.GenericCredentialOffer
	Form *response.RTUResponse `json:"form"`
}
