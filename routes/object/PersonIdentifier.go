// SPDX-License-Identifier: EUPL-1.2

package object

// PersonIdentifier represents the request to obtain person data.
type PersonIdentifier struct {
	// ID represents the person identifier in the database
	ID *string `json:"id,omitempty"`
	// Code represents the person code
	PersonCode *string `json:"code,omitempty"`
}
