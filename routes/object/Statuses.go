// SPDX-License-Identifier: EUPL-1.2

package object

// Statuses represents list of required statuses.
type Statuses struct {
	// Statuses represents objects status e.g. suspended, active, revoked.
	Statuses []string `json:"statuses,omitempty"`
}
