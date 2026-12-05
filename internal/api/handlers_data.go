package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/kirillshkro/gophkeeper/internal/auth"
	"github.com/kirillshkro/gophkeeper/internal/authz"
	"github.com/kirillshkro/gophkeeper/internal/protocol"
	"github.com/kirillshkro/gophkeeper/internal/user"
)

// HandleData dispatches the data CRUD endpoints by HTTP method: GET lists the
// owner's items, POST creates one, PUT updates one and DELETE removes one. It
// reads the authenticated user from the request context.
func (s *Server) HandleData(c *gin.Context) {
	u, ok := userFromContext(c.Request.Context())
	if !ok {
		c.JSON(http.StatusUnauthorized, errorJSON(auth.ErrAuthRequired))
		return
	}
	switch c.Request.Method {
	case http.MethodGet:
		s.handleList(c, u)
	case http.MethodPost:
		s.handleCreate(c, u)
	case http.MethodPut:
		s.handleUpdate(c, u)
	case http.MethodDelete:
		s.handleDelete(c, u)
	default:
		c.JSON(http.StatusMethodNotAllowed, errorJSON(auth.ErrAuthRequired))
	}
}

// handleList handles GET /data: it returns the items of the authenticated
// user's storage as a list of protocol.DataResponse values.
func (s *Server) handleList(c *gin.Context, u user.User) {
	if err := s.authz.CanAccess(u.ID, u.ID, authz.ActionRead); err != nil {
		c.JSON(http.StatusForbidden, errorJSON(err))
		return
	}
	st, err := s.newStorage(u.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, errorJSON(err))
		return
	}
	items, err := st.List(u.ID)
	if err != nil {
		c.JSON(statusFor(err), errorJSON(err))
		return
	}
	resp := make([]protocol.DataResponse, len(items))
	for i, it := range items {
		resp[i] = protocol.DataResponse{Item: it}
	}
	c.JSON(http.StatusOK, resp)
}

// handleCreate handles POST /data: it validates the request, checks that the
// caller owns the item, stores it and returns the created item.
func (s *Server) handleCreate(c *gin.Context, u user.User) {
	var req protocol.DataRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorJSON(err))
		return
	}
	if err := protocol.ValidateData(&req); err != nil {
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
	if err := st.Save(req.Item); err != nil {
		c.JSON(statusFor(err), errorJSON(err))
		return
	}
	c.JSON(http.StatusCreated, protocol.DataResponse{Item: req.Item})
}

// handleUpdate handles PUT /data/:id: it validates the request, checks that the
// caller owns the item, replaces the stored item (bumping its version) and
// returns the updated item.
func (s *Server) handleUpdate(c *gin.Context, u user.User) {
	id := c.Param("id")
	var req protocol.DataRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorJSON(err))
		return
	}
	if err := protocol.ValidateData(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorJSON(err))
		return
	}
	if req.ID != id {
		c.JSON(http.StatusBadRequest, errorJSON(&protocol.FieldError{Field: "id", Reason: "does not match the path"}))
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
	if err := st.Update(id, req.Item); err != nil {
		c.JSON(statusFor(err), errorJSON(err))
		return
	}
	c.JSON(http.StatusOK, protocol.DataResponse{Item: req.Item})
}

// handleDelete handles DELETE /data/:id: it removes the item with the given id
// from the owner's storage. It responds with 204 on success.
func (s *Server) handleDelete(c *gin.Context, u user.User) {
	id := c.Param("id")
	if err := s.authz.CanAccess(u.ID, u.ID, authz.ActionDelete); err != nil {
		c.JSON(http.StatusForbidden, errorJSON(err))
		return
	}
	st, err := s.newStorage(u.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, errorJSON(err))
		return
	}
	if err := st.Delete(id); err != nil {
		c.JSON(statusFor(err), errorJSON(err))
		return
	}
	c.Status(http.StatusNoContent)
}

// HandleFetch handles GET /data/:id: it returns the item with the given id from
// the owner's storage, or 404 when the item is absent.
func (s *Server) HandleFetch(c *gin.Context) {
	u, ok := userFromContext(c.Request.Context())
	if !ok {
		c.JSON(http.StatusUnauthorized, errorJSON(auth.ErrAuthRequired))
		return
	}
	id := c.Param("id")
	if err := s.authz.CanAccess(u.ID, u.ID, authz.ActionRead); err != nil {
		c.JSON(http.StatusForbidden, errorJSON(err))
		return
	}
	st, err := s.newStorage(u.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, errorJSON(err))
		return
	}
	item, err := st.Get(id)
	if err != nil {
		c.JSON(statusFor(err), errorJSON(err))
		return
	}
	c.JSON(http.StatusOK, protocol.DataResponse{Item: item})
}
