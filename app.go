// SPDX-License-Identifier: EUPL-1.2

package api

import (
	"git.zzdats.lv/edim/api-portal-selfservice/ott"

	"azugo.io/azugo"
	"azugo.io/azugo/server"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nobid-lsp-latvia/go-audit"
	"github.com/nobid-lsp-latvia/go-idauth"
	"github.com/nobid-lsp-latvia/lx-go-jsondb"
	"github.com/spf13/cobra"
)

// App is the application instance.
type App struct {
	*azugo.App
	config            *Configuration
	ottStore          *ott.Store
	personAPIClient   *PersonAPIClient
	senderAPIClient   *SenderAPIClient
	walletAPIClient   *WalletAPIClient
	systemTokenClient *idauth.SystemTokenClient
	audit             audit.Audit
	dbStore           jsondb.Store
	db                *pgxpool.Pool
}

// New returns a new application instance.
func New(cmd *cobra.Command, version string) (*App, error) {
	config := NewConfiguration()

	a, err := server.New(cmd, server.Options{
		AppName:       "Self-service portal API",
		AppVer:        version,
		Configuration: config,
	})
	if err != nil {
		return nil, err
	}

	store, db, err := jsondb.New(a.App, config.Postgres)
	if err != nil {
		return nil, err
	}

	instance := &App{
		App:     a,
		config:  config,
		audit:   audit.New(config.Audit, nil),
		dbStore: store,
		db:      db,
	}

	err = instance.InitServices()
	if err != nil {
		return nil, err
	}

	return instance, nil
}

// InitServices initializes global services.
func (a *App) InitServices() error {
	var err error

	a.systemTokenClient, err = idauth.NewSystemTokenClient(a.Config().IDAuthSystem)
	if err != nil {
		return err
	}

	a.personAPIClient = NewPersonAPIClient(a.Config().PersonAPIURL, a.Log())

	a.senderAPIClient = NewSenderAPIClient(a.Config().SenderAPIURL, a.systemTokenClient, a.Log())

	a.walletAPIClient = NewWalletAPIClient(a.Config().WalletAPIURL, a.Log())

	a.ottStore, err = ott.NewOTTStore(a, a.Config().VerifyRetries, a.Config().VerifyCacheTTL)
	if err != nil {
		return err
	}

	return nil
}

// Start starts the application.
func (a *App) Start() error {
	if err := a.DBStore().Start(a.BackgroundContext()); err != nil {
		return err
	}

	return a.App.Start()
}

// Config returns application configuration.
//
// Panics if configuration is not loaded.
func (a *App) Config() *Configuration {
	if a.config == nil || !a.config.Ready() {
		panic("configuration is not loaded")
	}

	return a.config
}

// PersonAPIClient returns Person API client.
func (a *App) PersonAPIClient() *PersonAPIClient {
	return a.personAPIClient
}

// SenderAPIClient returns Sender API client.
func (a *App) SenderAPIClient() *SenderAPIClient {
	return a.senderAPIClient
}

func (a *App) WalletAPIClient() *WalletAPIClient {
	return a.walletAPIClient
}

func (a *App) SystemTokenClient() *idauth.SystemTokenClient {
	return a.systemTokenClient
}

// Store returns the ott store.
func (a *App) Store() *ott.Store {
	return a.ottStore
}

// Audit returns audit service interface.
func (a *App) Audit() audit.Audit {
	return a.audit
}

func (a *App) DBStore() jsondb.Store {
	return a.dbStore
}
