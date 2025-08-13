// SPDX-License-Identifier: EUPL-1.2

package response

type Person struct {
	// ID represents the person identifier in the database
	ID string `json:"id"`
	// Code represents the person code
	PersonCode string `json:"code"`
	// GivenName represents the person given name
	GivenName string `json:"givenName"`
	// FamilyName represents the person family name
	FamilyName string `json:"familyName"`
	// Contacts represents the contact information of the person
	PersonContact *[]PersonContact `json:"contacts"`
}

// PersonContact represents person contact information.
type PersonContact struct {
	// ContactType represents the contact type
	ContactType string `json:"type"`
	// Value represents the contact value
	Value string `json:"value"`
}
