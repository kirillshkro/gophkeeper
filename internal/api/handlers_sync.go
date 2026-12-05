package api

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/kirillshkro/gophkeeper/internal/auth"
	"github.com/kirillshkro/gophkeeper/internal/authz"
	"github.com/kirillshkro/gophkeeper/internal/data"
	"github.com/kirillshkro/gophkeeper/internal/protocol"
	"github.com/kirillshkro/gophkeeper/internal/storage"
)

// HandleSync handles POST /sync: it applies the incoming changes to the owner's
// storage and returns the server-side delta — every item whose version is
// higher than the base version — together with the next base version.
//
// The client advances the item versions locally before publishing, so an
// update is applied by replacing the stored item with the client's version
// rather than by bumping it (which the storage's strict version check would
// reject).
func (s *Server) HandleSync(c *gin.Context) {
	u, ok := userFromContext(c.Request.Context())
	if !ok {
		c.JSON(http.StatusUnauthorized, errorJSON(auth.ErrAuthRequired))
		return
	}
	var req protocol.SyncRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorJSON(err))
		return
	}
	if err := protocol.ValidateSync(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorJSON(err))
		return
	}
	if err := s.authz.CanAccess(req.OwnerID, u.ID, authz.ActionWrite); err != nil {
		c.JSON(http.StatusForbidden, errorJSON(err))
		return
	}
	st, err := s.newStorage(req.OwnerID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, errorJSON(err))
		return
	}
	if err := applyChanges(st, req.Changes); err != nil {
		c.JSON(statusFor(err), errorJSON(err))
		return
	}
	resp, err := buildSyncResponse(st, req.OwnerID, req.BaseVersion)
	if err != nil {
		c.JSON(statusFor(err), errorJSON(err))
		return
	}
	c.JSON(http.StatusOK, resp)
}

// applyChanges applies the changes of a sync request to the storage in order:
// a create stores the item, an update replaces the stored item with the
// client's (already advanced) version, and a delete removes the item.
//
// Creating an item that is already stored, deleting an absent item, and a
// stale update (the client version is lower than the stored one) are no-ops so
// that the server's newer version is returned in the delta instead. Any other
// storage error aborts the synchronization.
func applyChanges(st storage.Storage, changes []protocol.Change) error {
	for _, ch := range changes {
		switch ch.Action {
		case protocol.ActionCreate:
			if err := st.Save(ch.Item); err != nil && !errors.Is(err, storage.ErrConflict) {
				return err
			}
		case protocol.ActionUpdate:
			if err := updateItem(st, ch.Item); err != nil {
				return err
			}
		case protocol.ActionDelete:
			if err := st.Delete(ch.Item.ID()); err != nil && !errors.Is(err, storage.ErrNotFound) {
				return err
			}
		default:
			return errors.New("unknown sync action")
		}
	}
	return nil
}

// updateItem replaces the stored item with the client's version. When the item
// is not stored it is created; when the client version is stale (lower than the
// stored one) the item is left untouched so the server's version is returned in
// the delta.
func updateItem(st storage.Storage, item data.Item) error {
	stored, err := st.Get(item.ID())
	if err != nil {
		if !errors.Is(err, storage.ErrNotFound) {
			return err
		}
		return st.Save(item)
	}
	if item.Version() < stored.Version() {
		return nil
	}
	if err := st.Delete(item.ID()); err != nil {
		return err
	}
	return st.Save(item)
}

// buildSyncResponse computes the server-side delta after baseVersion: every
// item whose version is higher than the base version is returned as an update
// change, and NextBaseVersion is the highest version across all items (zero
// when the owner has no items).
func buildSyncResponse(st storage.Storage, ownerID string, baseVersion int) (*protocol.SyncResponse, error) {
	items, err := st.List(ownerID)
	if err != nil {
		return nil, err
	}
	resp := &protocol.SyncResponse{OwnerID: ownerID}
	changes := make([]protocol.Change, 0, len(items))
	nextBaseVersion := 0
	for _, item := range items {
		if item.Version() > baseVersion {
			changes = append(changes, protocol.Change{
				Item:      item,
				Action:    protocol.ActionUpdate,
				Version:   item.Version(),
				Timestamp: item.UpdatedAt(),
			})
		}
		if item.Version() > nextBaseVersion {
			nextBaseVersion = item.Version()
		}
	}
	resp.Changes = changes
	resp.NextBaseVersion = nextBaseVersion
	return resp, nil
}
