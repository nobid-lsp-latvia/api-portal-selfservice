// SPDX-License-Identifier: EUPL-1.2

package ott

import (
	"encoding/json"
	"sync"
	"time"

	"git.zzdats.lv/edim/api-portal-selfservice/util"

	"azugo.io/azugo"
	"azugo.io/core/cache"
	"go.uber.org/zap"
)

const ottCache = "edim-portal-api-ott"

// Store manages the generation and exchange of one-time tokens.
type Store struct {
	ch            cache.Instance[string]
	verifyRetries int
	mu            sync.Mutex
}

type CacheProvider interface {
	Cache() *cache.Cache
}

type CacheItems struct {
	CacheItems []CacheItem `json:"cacheItems"`
}

type CacheItem struct {
	ContactInfoValue   string    `json:"contactInfoValue"`
	ContactInfoType    string    `json:"contactInfoType"`
	VerificationCode   string    `json:"verificationCode"`
	VerifyTries        int       `json:"verifyTries"`
	VerificationExpiry time.Time `json:"verificationExpiry"`
	IsVerified         bool      `json:"isVerified"`
}

// NewOTTStore creates a new One Time Token store in order to generate and exchange one time tokens.
func NewOTTStore(app CacheProvider, verifyRetries int, verifyTTL time.Duration) (*Store, error) {
	sid := &Store{}

	var err error

	sid.ch, err = cache.Create[string](app.Cache(), ottCache, cache.DefaultTTL(verifyTTL))
	if err != nil {
		return nil, err
	}

	sid.verifyRetries = verifyRetries

	return sid, nil
}

// GenerateToken creates a new verification code and associates it with the given contact info value.
func (st *Store) GenerateToken(ctx *azugo.Context, personCode string, contactInfoValue string, contactInfoType string, sessionID string) (string, error) {
	st.mu.Lock()
	defer st.mu.Unlock()

	cacheKey := personCode + ":" + contactInfoType + ":" + sessionID

	ott, err := util.GenerateVerificationCode(6)
	if err != nil {
		return "", err
	}

	chItem := CacheItem{
		ContactInfoValue:   contactInfoValue,
		ContactInfoType:    contactInfoType,
		VerificationCode:   ott,
		VerifyTries:        0,
		VerificationExpiry: time.Now().Add(time.Minute * 5),
		IsVerified:         false,
	}

	chItemJSON, err := json.Marshal(chItem)
	if err != nil {
		return "", err
	}

	if err := st.ch.Set(ctx, cacheKey, string(chItemJSON)); err != nil {
		return "", err
	}

	return ott, nil
}

// VerifyToken verifies the contact info verification code for person.
func (st *Store) VerifyToken(ctx *azugo.Context, personCode string, verificationCode string, contactInfoType string, sessionID string) (*CacheItem, error) {
	st.mu.Lock()
	defer st.mu.Unlock()

	cacheKey := personCode + ":" + contactInfoType + ":" + sessionID

	value, err := st.ch.Get(ctx, cacheKey)
	if err != nil {
		return nil, err
	}

	chItem := &CacheItem{}
	if err := json.Unmarshal([]byte(value), chItem); err != nil {
		return nil, err
	}

	// Check if verification code expired
	if time.Now().After(chItem.VerificationExpiry) {
		if err = st.ch.Delete(ctx, personCode); err != nil {
			ctx.Log().Error("failed to delete token", zap.Error(err))
		}

		return nil, azugo.ParamInvalidError{Name: "verificationcode", Tag: "expired"}
	}

	// Check if verification codes match
	if chItem.VerificationCode == verificationCode {
		chItem.IsVerified = true

		// Save updated cache item
		chItemsJSON, err := json.Marshal(chItem)
		if err != nil {
			return nil, err
		}

		if err := st.ch.Set(ctx, cacheKey, string(chItemsJSON)); err != nil {
			return nil, err
		}

		return chItem, nil
	}

	chItem.VerifyTries++
	if chItem.VerifyTries >= st.verifyRetries {
		if err = st.ch.Delete(ctx, personCode); err != nil {
			ctx.Log().Error("failed to delete token", zap.Error(err))
		}

		return nil, azugo.ParamInvalidError{Name: "verificationcode", Tag: "toomanyattempts"}
	}

	chItemJSON, err := json.Marshal(chItem)
	if err != nil {
		return nil, err
	}

	if err := st.ch.Set(ctx, cacheKey, string(chItemJSON)); err != nil {
		return nil, err
	}

	return nil, azugo.ParamInvalidError{Name: "verificationcode", Tag: "invalid"}
}

func (st *Store) GetCacheItem(ctx *azugo.Context, personCode string, contactInfoType string, sessionID string) (*CacheItem, error) {
	st.mu.Lock()
	defer st.mu.Unlock()

	cacheKey := personCode + ":" + contactInfoType + ":" + sessionID

	value, err := st.ch.Get(ctx, cacheKey)
	if err != nil {
		return nil, err
	}

	chItem := &CacheItem{}
	if value == "" {
		return chItem, nil
	}

	if err := json.Unmarshal([]byte(value), chItem); err != nil {
		return nil, err
	}

	return chItem, nil
}

func (st *Store) DeletePersonCacheItems(ctx *azugo.Context, personCode string, sessionID string) error {
	err := st.ch.Delete(ctx, personCode+":email:"+sessionID)
	if err != nil {
		return err
	}

	err = st.ch.Delete(ctx, personCode+":phone:"+sessionID)
	if err != nil {
		return err
	}

	return nil
}
