package middleware

import (
	"net/http"

	"github.com/casbin/casbin/v2"

	"myapp/api/resource/common/err"
)

// CasbinMiddleware creates a middleware that enforces Casbin authorization
func CasbinMiddleware(enforcer *casbin.Enforcer) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Get roles from context (set by AuthMiddleware from JWT)
			roles := GetRolesFromContext(r.Context())
			if len(roles) == 0 {
				err.BadRequest(w, []byte(`{"error":"user has no roles assigned"}`))
				return
			}

			// Get the resource and action
			resource := r.URL.Path
			action := r.Method

			// Check if ANY of the user's roles has permission
			allowed := false
			for _, role := range roles {
				hasPermission, checkErr := enforcer.Enforce(role, resource, action)
				if checkErr != nil {
					err.ServerError(w, []byte(`{"error":"authorization check failed"}`))
					return
				}
				if hasPermission {
					allowed = true
					break
				}
			}

			if !allowed {
				w.WriteHeader(http.StatusForbidden)
				w.Write([]byte(`{"error":"forbidden: insufficient permissions"}`))
				return
			}

			// Permission granted, proceed to next handler
			next.ServeHTTP(w, r)
		})
	}
}
