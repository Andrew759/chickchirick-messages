package authhelper

import (
	"net/http"

	model "chickchirick-messages/internal/model/message"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// CurrentUser extracts the authenticated user from gin.Context
// (expects "user_uuid" set by middleware.Auth) and resolves it to UserRelation.
// If the relation does not exist yet, it is created (lazy registration).
// On failure it writes an appropriate HTTP response and returns ok=false.
func CurrentUser(c *gin.Context, db *gorm.DB) (model.UserRelation, bool) {
	raw, ok := c.Get("user_uuid")
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return model.UserRelation{}, false
	}

	userUUID, _ := raw.(string)
	if userUUID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return model.UserRelation{}, false
	}

	ur, err := model.GetUserRelationByUuid(c.Request.Context(), db, userUUID)
	if err != nil || ur.UserId == 0 {
		parsed, perr := uuid.Parse(userUUID)
		if perr != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid user"})
			return model.UserRelation{}, false
		}
		ur = model.UserRelation{UserUuid: parsed}
		if createErr := model.CreateUserRelation(c.Request.Context(), db, &ur); createErr != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to resolve user"})
			return model.UserRelation{}, false
		}
	}

	return ur, true
}
