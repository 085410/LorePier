package service

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"strings"

	"github.com/085410/lorepier/internal/application/repository"
	"github.com/085410/lorepier/internal/config"
	"github.com/085410/lorepier/internal/types"
	"github.com/085410/lorepier/internal/types/interfaces"
	"github.com/085410/lorepier/internal/utils"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var ErrLoreHelmProvisionConflict = errors.New("LoreHelm workspace already provisioned")

type LoreHelmProvisioner struct {
	db       *gorm.DB
	config   *config.Config
	settings interfaces.SystemSettingService
}

func NewLoreHelmProvisioner(db *gorm.DB, cfg *config.Config, settings interfaces.SystemSettingService) *LoreHelmProvisioner {
	return &LoreHelmProvisioner{db: db, config: cfg, settings: settings}
}

type LoreHelmProvisionRequest struct {
	ChatTenantID string `json:"chat_tenant_id" binding:"required,max=128"`
	OperationID  string `json:"operation_id" binding:"required,uuid"`
	Slug         string `json:"slug" binding:"required,max=63"`
	Name         string `json:"name" binding:"required,max=128"`
	Password     string `json:"password" binding:"required,max=32"`
}

type LoreHelmProvisionResult struct {
	WorkspaceID   uint64 `json:"workspace_id"`
	WorkspaceName string `json:"workspace_name"`
	OwnerID       string `json:"owner_id"`
	OwnerAccount  string `json:"owner_account"`
	KeyID         uint64 `json:"key_id"`
	APIKey        string `json:"api_key"`
	AssetID       string `json:"asset_id"`
	AssetToken    string `json:"asset_token"`
}

type LoreHelmProvision struct {
	ChatTenantID        string `gorm:"primaryKey"`
	OperationID         string
	WorkspaceID         uint64
	OwnerID             string
	KeyID               uint64
	AssetID             string
	EncryptedAssetToken string
}

func (LoreHelmProvision) TableName() string { return "lorehelm_provisionings" }

// Open commits the workspace, its new owner, and both read credentials in
// one transaction. A repeated operation can recover the connection without
// changing the account password or creating another workspace.
func (p *LoreHelmProvisioner) Open(ctx context.Context, req LoreHelmProvisionRequest) (*LoreHelmProvisionResult, error) {
	if len(req.Password) > 72 {
		return nil, ErrPasswordPolicy
	}
	if err := ValidatePasswordPolicy(req.Password, ResolveComplexPasswordEnabled(ctx, p.config, p.settings)); err != nil {
		return nil, err
	}
	aesKey := utils.GetAESKey()
	if aesKey == nil {
		return nil, utils.ErrEncryptedDataMissingKey
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	quotaGB := int64(10)
	if p.settings != nil {
		if configured := p.settings.GetInt(ctx, "tenant.default_storage_quota_gb", "LOREPIER_TENANT_DEFAULT_STORAGE_QUOTA_GB", 10); configured > 0 {
			quotaGB = configured
		}
	}
	var result *LoreHelmProvisionResult
	err = p.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		row := LoreHelmProvision{ChatTenantID: req.ChatTenantID, OperationID: req.OperationID}
		insert := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&row)
		if insert.Error != nil {
			return insert.Error
		}
		if insert.RowsAffected == 0 {
			if err := tx.First(&row, "chat_tenant_id = ?", req.ChatTenantID).Error; err != nil {
				return err
			}
			if row.OperationID != req.OperationID {
				return ErrLoreHelmProvisionConflict
			}
			var err error
			result, err = p.readResult(tx, row)
			return err
		}

		tenant := NewTenantService(repository.NewTenantRepository(tx), repository.NewStorageBackendRepository(tx))
		workspace, err := tenant.CreateTenant(ctx, &types.Tenant{
			Name: strings.TrimSpace(req.Name), StorageQuota: quotaGB * 1024 * 1024 * 1024,
		})
		if err != nil {
			return err
		}
		owner, err := createLoreHelmOwner(tx, req.Slug, string(hash), workspace.ID)
		if err != nil {
			return err
		}
		members := NewTenantMemberService(repository.NewTenantMemberRepository(tx), nil, nil, nil)
		if _, err := members.EnsureOwner(ctx, owner.ID, workspace.ID); err != nil {
			return err
		}
		keys := NewTenantAPIKeyService(repository.NewTenantAPIKeyRepository(tx))
		key, err := keys.CreateAPIKey(ctx, interfaces.TenantAPIKeyCreateRequest{
			TenantID: workspace.ID, Name: "LoreHelm Wiki",
			Capabilities: []string{string(types.APIKeyCapabilityRetrieve)},
		})
		if err != nil {
			return err
		}
		token, err := generateMCPEndpointToken()
		if err != nil {
			return err
		}
		bridge := &types.MCPEndpoint{
			TenantID: workspace.ID, Name: "LoreHelm Wiki assets", Enabled: true,
			Tools: types.StringArray{"wiki_read_page"}, RateLimitPerMinute: 120,
			TokenHash: HashMCPEndpointToken(token), TokenHint: mcpEndpointTokenHint(token),
		}
		if err := repository.NewMCPEndpointRepository(tx).Create(ctx, bridge); err != nil {
			return err
		}
		encrypted, err := utils.EncryptAESGCM(token, aesKey)
		if err != nil {
			return err
		}
		row.WorkspaceID, row.OwnerID, row.KeyID, row.AssetID = workspace.ID, owner.ID, key.APIKey.ID, bridge.ID
		row.EncryptedAssetToken = encrypted
		if err := tx.Save(&row).Error; err != nil {
			return err
		}
		result = &LoreHelmProvisionResult{
			WorkspaceID: workspace.ID, WorkspaceName: workspace.Name, OwnerID: owner.ID, OwnerAccount: owner.Username,
			KeyID: key.APIKey.ID, APIKey: key.Token, AssetID: bridge.ID, AssetToken: token,
		}
		return nil
	})
	return result, err
}

func (p *LoreHelmProvisioner) readResult(tx *gorm.DB, row LoreHelmProvision) (*LoreHelmProvisionResult, error) {
	var workspace types.Tenant
	var owner types.User
	var key types.TenantAPIKey
	var bridge types.MCPEndpoint
	if err := tx.First(&workspace, "id = ? AND status = ?", row.WorkspaceID, "active").Error; err != nil {
		return nil, err
	}
	if err := tx.First(&owner, "id = ? AND is_active = ?", row.OwnerID, true).Error; err != nil {
		return nil, err
	}
	if err := tx.First(&key, "id = ? AND tenant_id = ? AND revoked_at IS NULL", row.KeyID, row.WorkspaceID).Error; err != nil {
		return nil, err
	}
	if err := tx.First(&bridge, "id = ? AND tenant_id = ? AND enabled = ?", row.AssetID, row.WorkspaceID, true).Error; err != nil {
		return nil, err
	}
	token, err := utils.DecryptStoredSecret(row.EncryptedAssetToken)
	if err != nil {
		return nil, err
	}
	if HashMCPEndpointToken(token) != bridge.TokenHash {
		return nil, ErrLoreHelmProvisionConflict
	}
	return &LoreHelmProvisionResult{
		WorkspaceID: workspace.ID, WorkspaceName: workspace.Name, OwnerID: owner.ID, OwnerAccount: owner.Username,
		KeyID: key.ID, APIKey: key.APIKey, AssetID: bridge.ID, AssetToken: token,
	}, nil
}

func createLoreHelmOwner(tx *gorm.DB, slug, passwordHash string, workspaceID uint64) (*types.User, error) {
	prefix := strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			return r
		}
		return '_'
	}, strings.ToLower(slug))
	prefix = strings.Trim(prefix, "_")
	if prefix == "" {
		prefix = "tenant"
	}
	if len(prefix) > 9 {
		prefix = prefix[:9]
	}
	for attempt := 0; attempt < 32; attempt++ {
		suffix, err := rand.Int(rand.Reader, big.NewInt(10000))
		if err != nil {
			return nil, err
		}
		name := fmt.Sprintf("%s_owner_%04d", prefix, suffix.Int64())
		var count int64
		if err := tx.Unscoped().Model(&types.User{}).Where("LOWER(username) = ?", name).Count(&count).Error; err != nil {
			return nil, err
		}
		if count != 0 {
			continue
		}
		owner := &types.User{ID: uuid.NewString(), Username: name, PasswordHash: passwordHash, TenantID: workspaceID, IsActive: true}
		insert := tx.Omit("email").Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "username"}}, DoNothing: true}).Create(owner)
		if insert.Error != nil {
			return nil, insert.Error
		}
		if insert.RowsAffected == 1 {
			return owner, nil
		}
	}
	return nil, ErrLoreHelmProvisionConflict
}
