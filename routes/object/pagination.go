// SPDX-License-Identifier: EUPL-1.2

package object

// Pagination represents the pagination object.
type Pagination struct {
	// PageSize represents the number of items per page.
	PageSize int `json:"pageSize,omitempty"`
	// Page represents the current page.
	Page int `json:"page,omitempty"`
}
