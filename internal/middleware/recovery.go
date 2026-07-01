package middleware

import (
	"log/slog"
	"net/http"
	"runtime/debug"

	"github.com/gin-gonic/gin"
	"forum/pkg/errors"
)

// Recovery 捕获 panic，返回 500 并记日志。
func Recovery(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				logger.Error("panic recovered",
					"error", r,
					"stack", string(debug.Stack()),
				)
				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
					"code": errors.ErrInternal.Code,
					"msg":  errors.ErrInternal.Msg,
				})
			}
		}()
		c.Next()
	}
}
