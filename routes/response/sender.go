// SPDX-License-Identifier: EUPL-1.2

package response

// SendResponse represents sent message response.
type SendResponse struct {
	// SendMessageResponse represents sent message response.
	Messages *[]SendMessageResponse `json:"messages"`
}

// SendMessageResponse represents sent message response.
type SendMessageResponse struct {
	// TrackingID represents the tracking identification.
	TrackingID string `json:"trackingId"`
}
