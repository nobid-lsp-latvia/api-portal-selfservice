// SPDX-License-Identifier: EUPL-1.2

//nolint:tagliatelle
package response

// CredentialOfferResponse represents generated qr code response.
type CredentialOfferResponse struct {
	// TxCode represents the tx confirmation code.
	TxCode int `json:"tx_code" example:"12345"`
	// URLData represents the url data.
	URLData string `json:"urlData" example:"openid-credential-offer://credential_offer?credential_offer=%7B%22credential_issuer%22:%20%22https://..."`
}
