package handler

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

const (
	authorizationHeader = "Authorization"
	idName              = "id"
	roleName            = "role"
)

func (h *Handler) userIdentity(c *gin.Context) {
	header := c.GetHeader(authorizationHeader)
	if header == "" {
		newErrorResponse(c, http.StatusUnauthorized, "Unauthorized")
		return
	}

	if !strings.HasPrefix(header, "Bearer ") {
		newErrorResponse(c, http.StatusUnauthorized, "invalid auth header")
		return
	}

	token := header[7:]

	user, err := h.services.ParseToken(token)

	if err != nil {
		newErrorResponse(c, http.StatusUnauthorized, "invalid auth token")
		return
	}

	c.Set(idName, user.Id)
	c.Set(roleName, user.Role)
}

func getUserId(c *gin.Context) (int, string, error) {
	id, ok := c.Get(idName)
	if !ok {
		newErrorResponse(c, http.StatusUnauthorized, "Unauthorized")
		return 0, "", errors.New("Unauthorized")
	}

	role, ok := c.Get(roleName)
	if !ok {
		newErrorResponse(c, http.StatusUnauthorized, "Unauthorized")
		return 0, "", errors.New("Unauthorized")
	}

	idCon, ok := id.(int)
	if !ok {
		newErrorResponse(c, http.StatusUnauthorized, "Unauthorized")
		return 0, "", errors.New("Unauthorized")
	}

	roleCon, ok := role.(string)
	if !ok {
		newErrorResponse(c, http.StatusUnauthorized, "Unauthorized")
		return 0, "", errors.New("Unauthorized")
	}

	return idCon, roleCon, nil
}

func (h *Handler) roleMiddleware(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		role, ok := c.Get(roleName)
		if !ok {
			newErrorResponse(c, http.StatusUnauthorized, "Unauthorized")
			return
		}

		role, ok = role.(string)
		if !ok {
			newErrorResponse(c, http.StatusUnauthorized, "Unauthorized")
			return
		}

		for _, r := range roles {
			if r == role {
				return
			}
		}
		newErrorResponse(c, http.StatusForbidden, "Forbidden")
	}
}
