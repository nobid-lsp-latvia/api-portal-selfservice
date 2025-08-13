// SPDX-License-Identifier: EUPL-1.2

package request

import (
	"azugo.io/azugo"
)

// PostPersonPhoneRequest represents the request to save person phone.
type PostPersonPhoneRequest struct {
	// Phone number
	PhoneNumber string `json:"phoneNumber" validate:"required,e164" example:"+37123456789"`
}

func (r *PostPersonPhoneRequest) Validate(ctx *azugo.Context) error {
	return ctx.Validate().Struct(r)
}

// PostPersonPhoneVerifyRequest represents the request to verify person phone.
type PostPersonPhoneVerifyRequest struct {
	// Verification code
	VerificationCode string `json:"verificationCode" validate:"required,len=6,numeric" example:"516791"`
}

func (r *PostPersonPhoneVerifyRequest) Validate(ctx *azugo.Context) error {
	return ctx.Validate().Struct(r)
}

// PostPersonEmailRequest represents the request to save person email.
type PostPersonEmailRequest struct {
	// Email address
	Email string `json:"email" validate:"required,email" example:"example@email.com"`
}

func (r *PostPersonEmailRequest) Validate(ctx *azugo.Context) error {
	return ctx.Validate().Struct(r)
}

// PostPersonEmailVerifyRequest represents the request to verify person email.
type PostPersonEmailVerifyRequest struct {
	// Verification code
	VerificationCode string `json:"verificationCode" validate:"required,len=6,numeric" example:"516791"`
}

func (r *PostPersonEmailVerifyRequest) Validate(ctx *azugo.Context) error {
	return ctx.Validate().Struct(r)
}
