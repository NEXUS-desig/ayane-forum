package handler

import (
	"math"
	"strconv"

	"github.com/gin-gonic/gin"
)

// parsePagination 解析分页参数：page 默认 1，page_size 默认 defaultSize，
// 兼容旧式 size 参数；超出 [1, maxSize] 时收敛到边界。
func parsePagination(c *gin.Context, defaultSize, maxSize int) (int, int) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	if page < 1 {
		page = 1
	}
	raw := c.Query("page_size")
	if raw == "" {
		raw = c.Query("size")
	}
	size := defaultSize
	if raw != "" {
		if v, err := strconv.Atoi(raw); err == nil {
			size = v
		}
	}
	if size < 1 {
		size = defaultSize
	}
	if size > maxSize {
		size = maxSize
	}
	return page, size
}

// totalPages 计算总页数，total=0 时为 0。
func totalPages(total int64, size int) int {
	if total <= 0 || size <= 0 {
		return 0
	}
	return int(math.Ceil(float64(total) / float64(size)))
}
