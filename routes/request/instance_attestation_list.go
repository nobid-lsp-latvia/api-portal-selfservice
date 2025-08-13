// SPDX-License-Identifier: EUPL-1.2

package request

import (
	"git.zzdats.lv/edim/api-portal-selfservice/routes/object"

	"github.com/nobid-lsp-latvia/lx-go-jsondb"
)

type InstanceAttestationListRequest struct {
	object.InstanceID
	object.PersonIdentifier
	*jsondb.Paging
	object.Statuses
}
