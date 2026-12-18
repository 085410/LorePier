package service

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"time"

	"github.com/085410/lorepier/internal/application/repository"
	"github.com/085410/lorepier/internal/types"
	"github.com/085410/lorepier/internal/types/interfaces"
	"github.com/085410/lorepier/internal/utils"
	"gorm.io/gorm"
)

var LoreHelmPairingID = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,62}$`)

// EnsureLoreHelmProvisioningKey is for the deployment command. It is not
// exposed over HTTP and returns only the key owned by the given pairing.
func EnsureLoreHelmProvisioningKey(ctx context.Context, db *gorm.DB, pairingID string) (string, error) {
	if !LoreHelmPairingID.MatchString(pairingID) {
		return "", errors.New("invalid LoreHelm pairing ID")
	}
	if utils.GetAESKey() == nil {
		return "", errors.New("LoreHelm pairing requires a persistent SYSTEM_AES_KEY of 32 bytes")
	}

	name := "LoreHelm provisioning (" + pairingID + ")"
	capability := string(types.APIKeyCapabilityLoreHelmProvision)
	var token string
	err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// SQLite obtains its write lock at BEGIN IMMEDIATE, as configured by
		// the deployment connection. PostgreSQL locks this pairing only.
		if tx.Dialector.Name() == "postgres" {
			if err := tx.Exec("SELECT pg_advisory_xact_lock(hashtextextended(?, 0))", name).Error; err != nil {
				return errors.New("could not lock the LoreHelm pairing")
			}
		}
		var keys []types.TenantAPIKey
		if err := tx.Where("scope_type = ? AND name = ? AND revoked_at IS NULL AND (expires_at IS NULL OR expires_at > ?)",
			types.APIKeyScopePlatform, name, time.Now().UTC()).Limit(2).Find(&keys).Error; err != nil {
			return errors.New("could not read the LoreHelm pairing key; check database migrations and SYSTEM_AES_KEY")
		}
		switch len(keys) {
		case 0:
			keys := NewTenantAPIKeyService(repository.NewTenantAPIKeyRepository(tx))
			result, err := keys.CreateAPIKey(ctx, interfaces.TenantAPIKeyCreateRequest{
				ScopeType:    types.APIKeyScopePlatform,
				Name:         name,
				Capabilities: []string{capability},
			})
			if err != nil {
				return errors.New("could not persist the LoreHelm pairing key")
			}
			token = result.Token
		case 1:
			key := keys[0]
			if key.TenantID != nil || key.FullAccess || len(key.Capabilities) != 1 ||
				key.Capabilities[0] != capability || key.APIKey == "" || hashTenantAPIKey(key.APIKey) != key.KeyHash {
				return errors.New("existing entry for this LoreHelm pairing is not a valid scoped key")
			}
			token = key.APIKey
		default:
			return errors.New("multiple active keys exist for this LoreHelm pairing")
		}
		return nil
	})
	if err != nil {
		return "", fmt.Errorf("LoreHelm pairing: %w", err)
	}
	return token, nil
}
