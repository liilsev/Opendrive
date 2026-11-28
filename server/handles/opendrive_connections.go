package handles

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/OpenListTeam/OpenList/v4/internal/conf"
	"github.com/OpenListTeam/OpenList/v4/internal/model"
	"github.com/OpenListTeam/OpenList/v4/internal/opendrive"
	"github.com/OpenListTeam/OpenList/v4/server/common"
	"github.com/gin-gonic/gin"
)

const maxStorageConnectionRequestBytes = 64 << 10

type createStorageConnectionRequest struct {
	Provider         string          `json:"provider" binding:"required"`
	Label            string          `json:"label" binding:"required"`
	Credentials      json.RawMessage `json:"credentials" binding:"required"`
	CapabilitiesJSON string          `json:"capabilities_json"`
}

type disconnectStorageConnectionRequest struct {
	ID uint `json:"id" binding:"required"`
}

func storageConnectionService() (*opendrive.StorageConnectionService, error) {
	return opendrive.NewStorageConnectionServiceFromEnv(opendrive.DatabaseStorageConnectionStore{})
}

func authenticatedStorageUser(c *gin.Context) (*model.User, bool) {
	value, ok := c.Request.Context().Value(conf.UserKey).(*model.User)
	if !ok || value == nil || value.ID == 0 || value.IsGuest() {
		common.ErrorStrResp(c, "Login required", http.StatusUnauthorized)
		return nil, false
	}
	return value, true
}

// ListMyStorageConnections returns metadata only; credentials and ciphertext
// are never included in the response.
func ListMyStorageConnections(c *gin.Context) {
	user, ok := authenticatedStorageUser(c)
	if !ok { return }
	service, err := storageConnectionService()
	if err != nil {
		common.ErrorStrResp(c, "Storage connection encryption is not configured", http.StatusServiceUnavailable)
		return
	}
	items, err := service.List(user.ID)
	if err != nil {
		common.ErrorStrResp(c, "Unable to list storage connections", http.StatusInternalServerError)
		return
	}
	common.SuccessResp(c, items)
}

// CreateMyStorageConnection encrypts provider credentials before they reach
// persistent storage. The caller's user ID is taken only from Auth middleware.
func CreateMyStorageConnection(c *gin.Context) {
	user, ok := authenticatedStorageUser(c)
	if !ok { return }
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxStorageConnectionRequestBytes)
	var req createStorageConnectionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.ErrorStrResp(c, "Invalid storage connection request", http.StatusBadRequest)
		return
	}
	req.Provider = strings.TrimSpace(req.Provider)
	req.Label = strings.TrimSpace(req.Label)
	var credentials map[string]json.RawMessage
	if len(req.Credentials) == 0 || json.Unmarshal(req.Credentials, &credentials) != nil || len(credentials) == 0 {
		common.ErrorStrResp(c, "Credentials must be a non-empty JSON object", http.StatusBadRequest)
		return
	}
	if req.CapabilitiesJSON != "" && !json.Valid([]byte(req.CapabilitiesJSON)) {
		common.ErrorStrResp(c, "Capabilities metadata must be valid JSON", http.StatusBadRequest)
		return
	}
	service, err := storageConnectionService()
	if err != nil {
		common.ErrorStrResp(c, "Storage connection encryption is not configured", http.StatusServiceUnavailable)
		return
	}
	created, err := service.Create(user.ID, opendrive.StorageConnectionInput{
		Provider: req.Provider, Label: req.Label,
		Credentials: req.Credentials, CapabilitiesJSON: req.CapabilitiesJSON,
	})
	if err != nil {
		// Do not return the underlying error: it may contain provider data.
		common.ErrorStrResp(c, "Unable to create storage connection; check provider, label and credentials", http.StatusBadRequest)
		return
	}
	common.SuccessResp(c, created)
}

// DisconnectMyStorageConnection removes the user's Opendrive connection only;
// it does not delete or modify files in the remote provider account.
func DisconnectMyStorageConnection(c *gin.Context) {
	user, ok := authenticatedStorageUser(c)
	if !ok { return }
	var req disconnectStorageConnectionRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.ID == 0 {
		common.ErrorStrResp(c, "Invalid storage connection ID", http.StatusBadRequest)
		return
	}
	service, err := storageConnectionService()
	if err != nil {
		common.ErrorStrResp(c, "Storage connection encryption is not configured", http.StatusServiceUnavailable)
		return
	}
	if err := service.Disconnect(user.ID, req.ID); err != nil {
		common.ErrorStrResp(c, "Storage connection not found", http.StatusNotFound)
		return
	}
	common.SuccessResp(c)
}
