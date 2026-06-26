package farm

import (
	"context"
	"net/http"
	"strings"

	"cloud-platform/backend/internal/shared/redis"
	"github.com/gin-gonic/gin"
)

// AppTokenAuth validates the app token used by CloudMiner to call MineFarm
func AppTokenAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.GetHeader("Authorization")
		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"code": 2401, "message": "missing authorization"})
			c.Abort()
			return
		}

		key := "APP_" + token
		_, err := redis.Get(context.Background(), key)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"code": 2401, "message": "invalid app token"})
			c.Abort()
			return
		}

		c.Next()
	}
}

// AgentTokenAuth validates the agent token from the Authorization header.
// The agent sends "Bearer agt_xxxx" and the middleware looks up the agent by token.
func AgentTokenAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		auth := c.GetHeader("Authorization")
		if auth == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "missing authorization"})
			c.Abort()
			return
		}

		token := strings.TrimPrefix(auth, "Bearer ")
		if token == auth || token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid authorization format, use: Bearer <token>"})
			c.Abort()
			return
		}

		agent, err := GetAgentByToken(token)
		if err != nil || agent == nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid agent token"})
			c.Abort()
			return
		}

		if agent.Status == string(AgentStatusDisabled) {
			c.JSON(http.StatusForbidden, gin.H{"error": "agent is disabled"})
			c.Abort()
			return
		}

		c.Set("agent_id", agent.AgentID)
		c.Set("agent_db_id", agent.ID)
		c.Set("agent", agent)
		c.Next()
	}
}
