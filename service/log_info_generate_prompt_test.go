package service

import (
	"net/http/httptest"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestAppendUserPromptAdminInfoPersistsCapturedInput(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
	common.SetContextKey(ctx, constant.ContextKeyUserPrompt, "review this employee message")
	common.SetContextKey(ctx, constant.ContextKeyUserPromptTruncated, true)
	adminInfo := map[string]interface{}{}

	AppendUserPromptAdminInfo(ctx, adminInfo)

	assert.Equal(t, "review this employee message", adminInfo["user_prompt"])
	assert.Equal(t, true, adminInfo["user_prompt_truncated"])
}
