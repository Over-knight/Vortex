package middleware

import (
	"encoding/json"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// RequireProjectAccess asks the auth service whether the caller may use the
// project in the URL. It forwards the caller's Authorization header, so JWTs and
// API keys both work and the JWT secret stays in the auth service.
// If the auth service can't give a clear answer, the request is refused.
func RequireProjectAccess(authServiceURL string) gin.HandlerFunc {
	baseURL := strings.TrimRight(authServiceURL, "/")
	client := &http.Client{
		Timeout: 5 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if header == "" {
			c.AbortWithStatusJSON(401, gin.H{"error": "authorization header required"})
			return
		}

		projectID := c.Param("project_id")
		req, err := http.NewRequestWithContext(c.Request.Context(), http.MethodGet,
			baseURL+"/v1/projects/"+url.PathEscape(projectID), nil)
		if err != nil {
			log.Printf("Failed to build auth service request: %v", err)
			c.AbortWithStatusJSON(500, gin.H{"error": "failed to verify access"})
			return
		}
		req.Header.Set("Authorization", header)

		resp, err := client.Do(req)
		if err != nil {
			log.Printf("Auth service unreachable: %v", err)
			c.AbortWithStatusJSON(503, gin.H{"error": "auth service unavailable"})
			return
		}
		defer resp.Body.Close()

		switch resp.StatusCode {
		case http.StatusOK:
			var project struct {
				ID string `json:"id"`
			}
			// The namespace is derived from projectID, so it must match exactly.
			if err := json.NewDecoder(resp.Body).Decode(&project); err != nil || project.ID != projectID {
				log.Printf("Auth service returned an unexpected project response (decode error: %v)", err)
				c.AbortWithStatusJSON(503, gin.H{"error": "auth service unavailable"})
				return
			}
			c.Next()
		case http.StatusUnauthorized:
			c.AbortWithStatusJSON(401, gin.H{"error": "invalid or expired credentials"})
		case http.StatusForbidden, http.StatusNotFound:
			// Same answer for both, so callers can't discover other orgs' projects.
			c.AbortWithStatusJSON(404, gin.H{"error": "project not found"})
		default:
			log.Printf("Auth service returned status %d", resp.StatusCode)
			c.AbortWithStatusJSON(503, gin.H{"error": "auth service unavailable"})
		}
	}
}
