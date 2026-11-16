package httpapi

import (
	"encoding/json"
	"net/http"

	"agentflow/internal/domain"

	"github.com/gin-gonic/gin"
)

// 平台管理 → 界面语言. A platform administrator can lock every page to one
// language, which also hides the language switch.
type platformLanguageView struct {
	Language  string `json:"language"`
	UpdatedBy string `json:"updatedBy,omitempty"`
	UpdatedAt string `json:"updatedAt,omitempty"`
}

func (h *platformSettingsHandlers) languageView() platformLanguageView {
	settings := h.repo.PlatformSettings()
	out := platformLanguageView{Language: settings.LockedInterfaceLanguage(), UpdatedBy: settings.UpdatedBy}
	if !settings.UpdatedAt.IsZero() {
		out.UpdatedAt = settings.UpdatedAt.UTC().Format("2006-01-02T15:04:05Z")
	}
	return out
}

// platformLanguage shows (administrators only) or saves the interface language.
func (h *platformSettingsHandlers) platformLanguage(c *gin.Context) {
	switch c.Request.Method {
	case http.MethodGet:
		if !h.isPlatformAdmin(c.Request) {
			c.JSON(http.StatusForbidden, gin.H{"error": "只有平台管理员可以查看界面语言设置"})
			return
		}
	case http.MethodPut:
		if !h.platformAdminWrite(c) {
			return
		}
		var input struct {
			Language *string `json:"language"`
		}
		if !decodeLimit(c, &input, 1<<10) {
			return
		}
		lang, ok := "", false
		if input.Language != nil {
			lang, ok = domain.NormalizeInterfaceLanguage(*input.Language)
		}
		if !ok {
			c.JSON(http.StatusBadRequest, gin.H{"error": "界面语言只能是由用户切换（留空）、英文（en）或中文（zh）"})
			return
		}
		// Read-modify-write so the other platform settings are kept.
		settings := h.repo.PlatformSettings()
		settings.InterfaceLanguage = lang
		settings.UpdatedBy = ""
		if user, ok := h.requestUser(c.Request, true); ok {
			settings.UpdatedBy = user.LoginName
		}
		if err := h.repo.PutPlatformSettings(settings); err != nil {
			respond(c, err)
			return
		}
	default:
		c.JSON(http.StatusMethodNotAllowed, gin.H{"error": "method not allowed"})
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, h.languageView())
}

// platformLanguageScript tells every page, signed in or not, which language
// the platform locks the interface to before it paints. It carries only the
// language value ("", "en" or "zh").
func (h *platformSettingsHandlers) platformLanguageScript(c *gin.Context) {
	value, _ := json.Marshal(h.repo.PlatformSettings().LockedInterfaceLanguage())
	c.Header("Content-Type", "text/javascript; charset=utf-8")
	c.Header("Cache-Control", "no-store")
	c.String(http.StatusOK, "window.LF_LANG_POLICY="+string(value)+";\n")
}
