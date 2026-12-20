package middleware

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"testing"
	"testing/quick"
	"time"

	"github.com/gin-gonic/gin"

	"forum/internal/model"
	"forum/pkg/auth"
)

type roleLookup struct{ role int8 }

func (s roleLookup) GetByID(ctx context.Context, id uint64) (*model.User, error) {
	return &model.User{ID: id, Role: s.role}, nil
}

func clampRole(v int8) int8 {
	if v < 0 {
		return 0
	}
	if v > 2 {
		return 2
	}
	return v
}

// 属性：无论 JWT 里的旧角色是什么，实际鉴权都取数据库当前角色；
// 且 mod 权限等价于 dbRole >= 1。降级立即生效。
func TestAuthEffectiveRoleComesFromDB(t *testing.T) {
	gin.SetMode(gin.TestMode)
	issuer := &auth.JWTIssuer{Secret: "property-secret", TTL: time.Hour, Issuer: "test"}

	f := func(tokenRole, dbRole int8) bool {
		tr, dr := clampRole(tokenRole), clampRole(dbRole)
		r := gin.New()
		r.Use(Auth(issuer, nil, roleLookup{role: dr}))
		r.GET("/who", func(c *gin.Context) {
			role, _ := c.Get(ContextRole)
			c.JSON(200, gin.H{"role": role})
		})
		r.GET("/mod", RequireRole(1), func(c *gin.Context) { c.Status(200) })

		token, err := issuer.Issue(42, tr)
		if err != nil {
			return false
		}

		req := httptest.NewRequest("GET", "/who", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		var body struct {
			Role int8 `json:"role"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil || body.Role != dr {
			return false
		}

		req2 := httptest.NewRequest("GET", "/mod", nil)
		req2.Header.Set("Authorization", "Bearer "+token)
		w2 := httptest.NewRecorder()
		r.ServeHTTP(w2, req2)
		return (w2.Code == 200) == (dr >= 1)
	}

	if err := quick.Check(f, &quick.Config{MaxCount: 60}); err != nil {
		t.Fatal(err)
	}
}
