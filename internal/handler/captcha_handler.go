package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"forum/pkg/captcha"
	apperr "forum/pkg/errors"
)

// CaptchaHandler 图形验证码处理器
type CaptchaHandler struct {
	mgr *captcha.Manager
}

func NewCaptchaHandler(mgr *captcha.Manager) *CaptchaHandler {
	return &CaptchaHandler{mgr: mgr}
}

// Generate 生成图形验证码
// GET /api/captcha
func (h *CaptchaHandler) Generate(c *gin.Context) {
	id, b64s, err := h.mgr.Generate()
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"code": 0, "msg": "ok",
		"data": gin.H{"captcha_id": id, "image": b64s},
	})
}

// verifyCaptcha 公共校验函数：供 auth handler 各接口复用。
// 校验失败返回 AppError（业务码 40008），校验成功返回 nil。
// 校验后无论对错都删除验证码（一次性使用，防重放）。
func verifyCaptcha(mgr *captcha.Manager, captchaID, captchaCode string) error {
	if captchaID == "" || captchaCode == "" {
		return apperr.New(40008, http.StatusBadRequest, "请完成人机验证")
	}
	if !mgr.Verify(captchaID, captchaCode, true) {
		return apperr.New(40008, http.StatusBadRequest, "人机验证失败，请重试")
	}
	return nil
}
