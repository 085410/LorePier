package handler

import (
	"errors"
	"net/http"
	"strings"

	"github.com/085410/lorepier/internal/application/service"
	"github.com/085410/lorepier/internal/logger"
	"github.com/085410/lorepier/internal/types"
	"github.com/gin-gonic/gin"
)

func OpenLoreHelmWorkspace(provisioner *service.LoreHelmProvisioner) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := c.Request.Context()
		scope, ok := types.TenantAPIKeyScopeFromContext(ctx)
		if !ok || !scope.IsPlatform() || !scope.HasCapability(types.APIKeyCapabilityLoreHelmProvision) ||
			c.GetHeader("X-Tenant-ID") != "" {
			c.JSON(http.StatusForbidden, gin.H{"code": "lorehelm_provision_forbidden"})
			return
		}
		var req service.LoreHelmProvisionRequest
		if err := c.ShouldBindJSON(&req); err != nil ||
			strings.TrimSpace(req.ChatTenantID) != req.ChatTenantID ||
			strings.TrimSpace(req.Name) == "" {
			c.JSON(http.StatusBadRequest, gin.H{"code": "invalid_input"})
			return
		}
		result, err := provisioner.Open(ctx, req)
		switch {
		case errors.Is(err, service.ErrLoreHelmProvisionConflict):
			c.JSON(http.StatusConflict, gin.H{"code": "workspace_already_linked"})
		case service.IsPasswordPolicyError(err):
			c.JSON(http.StatusBadRequest, gin.H{"code": "account_rejected"})
		case err != nil:
			logger.Errorf(ctx, "LoreHelm provisioning failed for operation %s (%T)", req.OperationID, err)
			c.JSON(http.StatusInternalServerError, gin.H{"code": "upstream_failed"})
		default:
			c.Header("Cache-Control", "no-store")
			c.JSON(http.StatusOK, gin.H{"success": true, "data": result})
		}
	}
}
