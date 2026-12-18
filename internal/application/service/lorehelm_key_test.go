package service

import (
	"context"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/085410/lorepier/internal/application/repository"
	"github.com/085410/lorepier/internal/types"
	"github.com/085410/lorepier/internal/utils"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestEnsureLoreHelmProvisioningKey(t *testing.T) {
	t.Setenv("SYSTEM_AES_KEY", "0123456789abcdef0123456789abcdef")
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "keys.db")+"?_txlock=immediate&_busy_timeout=5000"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&types.TenantAPIKey{}); err != nil {
		t.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	const pairing = "deployed-chat"
	tokens := make([]string, 4)
	failures := make([]error, len(tokens))
	var workers sync.WaitGroup
	for occurrence := range tokens {
		workers.Add(1)
		go func() {
			defer workers.Done()
			tokens[occurrence], failures[occurrence] = EnsureLoreHelmProvisioningKey(ctx, db, pairing)
		}()
	}
	workers.Wait()
	for occurrence, token := range tokens {
		if failures[occurrence] != nil {
			t.Fatal(failures[occurrence])
		}
		if token == "" || token != tokens[0] {
			t.Fatal("pairing did not consistently return the same key")
		}
	}

	repo := repository.NewTenantAPIKeyRepository(db)
	key, err := repo.GetAPIKeyByHash(ctx, hashTenantAPIKey(tokens[0]))
	if err != nil {
		t.Fatal(err)
	}
	if !key.IsPlatform() || key.TenantID != nil || key.FullAccess || len(key.Capabilities) != 1 ||
		key.Capabilities[0] != string(types.APIKeyCapabilityLoreHelmProvision) {
		t.Fatal("pairing key has the wrong scope")
	}
	var stored []string
	if err := db.Model(&types.TenantAPIKey{}).Pluck("api_key", &stored).Error; err != nil {
		t.Fatal(err)
	}
	if len(stored) != 1 || !strings.HasPrefix(stored[0], utils.EncPrefix) {
		t.Fatal("the database should store one encrypted key")
	}
	if err := repo.RevokePlatformAPIKey(ctx, key.ID); err != nil {
		t.Fatal(err)
	}
	replacement, err := EnsureLoreHelmProvisioningKey(ctx, db, pairing)
	if err != nil || replacement == "" || replacement == tokens[0] {
		t.Fatal("a revoked deployment key should be replaced", err)
	}
}
