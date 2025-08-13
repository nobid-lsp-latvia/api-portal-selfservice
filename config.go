// SPDX-License-Identifier: EUPL-1.2

package api

import (
	"time"

	"azugo.io/azugo/config"
	"azugo.io/core/validation"
	"github.com/nobid-lsp-latvia/go-audit"
	"github.com/nobid-lsp-latvia/go-idauth"
	"github.com/nobid-lsp-latvia/lx-go-jsondb"
	"github.com/spf13/viper"
)

// Configuration represents the configuration for the application.
type Configuration struct {
	*config.Configuration `mapstructure:",squash"`
	PersonAPIURL          string                           `mapstructure:"person_api_url" validate:"required,url"`
	SenderAPIURL          string                           `mapstructure:"sender_api_url" validate:"required,url"`
	WalletAPIURL          string                           `mapstructure:"wallet_api_url" validate:"required,url"`
	VerifyRetries         int                              `mapstructure:"verify_retries" validate:"required,gt=0"`
	VerifyCacheTTL        time.Duration                    `mapstructure:"verify_cache_ttl" validate:"required,gt=0"`
	IDAuth                *idauth.Configuration            `mapstruct:"idauth"`
	IDAuthSystem          *idauth.SystemTokenConfiguration `mapstructure:"system_token"`
	Audit                 *audit.Configuration             `mapstructure:"audit" validate:"omitempty"`
	Postgres              *jsondb.Configuration            `mapstructure:"postgres"`
}

// NewConfiguration returns a new configuration.
func NewConfiguration() *Configuration {
	return &Configuration{
		Configuration: config.New(),
	}
}

// Core returns the core configuration.
func (c *Configuration) ServerCore() *config.Configuration {
	return c.Configuration
}

// Bind configuration to viper.
func (c *Configuration) Bind(_ string, v *viper.Viper) {
	c.Configuration.Bind("", v)

	v.SetDefault("qr_api_deep_link", "eudi-wallet")
	v.SetDefault("verify_cache_ttl", time.Hour)

	_ = v.BindEnv("person_api_url", "PERSON_API_URL")
	_ = v.BindEnv("sender_api_url", "SENDER_API_URL")
	_ = v.BindEnv("qr_api_url", "QR_API_URL")
	_ = v.BindEnv("wallet_api_url", "WALLET_API_URL")
	_ = v.BindEnv("qr_api_deep_link", "QR_API_DEEP_LINK")
	_ = v.BindEnv("verify_retries", "VERIFY_RETRIES")
	_ = v.BindEnv("verify_cache_ttl", "VERIFY_CACHE_TTL")
	c.IDAuth = config.Bind(c.IDAuth, "idauth", v)
	c.IDAuthSystem = config.Bind(c.IDAuthSystem, "system_token", v)
	c.Audit = config.Bind(c.Audit, "audit", v)
	c.Postgres = config.Bind(c.Postgres, "postgres", v)
}

// Validate application configuration.
func (c *Configuration) Validate(validate *validation.Validate) error {
	if err := validate.Struct(c); err != nil {
		return err
	}

	if err := c.IDAuth.Validate(validate); err != nil {
		return err
	}

	if err := c.IDAuthSystem.Validate(validate); err != nil {
		return err
	}

	if err := c.Audit.Validate(validate); err != nil {
		return err
	}

	if err := c.Postgres.Validate(validate); err != nil {
		return err
	}

	return nil
}
