package controller

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/relaykit/dto"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExtractUserPromptReturnsLatestEmployeeInput(t *testing.T) {
	tests := []struct {
		name    string
		request dto.Request
		want    string
	}{
		{
			name: "OpenAI chat excludes history and assistant replies",
			request: &dto.GeneralOpenAIRequest{Messages: []dto.Message{
				{Role: "user", Content: "old question"},
				{Role: "assistant", Content: "old answer"},
				{Role: "user", Content: []any{
					map[string]any{"type": "text", "text": "current question"},
					map[string]any{"type": "image_url", "image_url": "data:image/png;base64,secret"},
				}},
			}},
			want: "current question",
		},
		{
			name: "Responses API selects latest user message",
			request: &dto.OpenAIResponsesRequest{Input: json.RawMessage(`[
				{"role":"user","content":[{"type":"input_text","text":"old question"}]},
				{"role":"assistant","content":[{"type":"output_text","text":"old answer"}]},
				{"role":"user","content":[{"type":"input_text","text":"current response input"}]}
			]`)},
			want: "current response input",
		},
		{
			name: "Claude selects latest user message",
			request: &dto.ClaudeRequest{Messages: []dto.ClaudeMessage{
				{Role: "user", Content: "old question"},
				{Role: "assistant", Content: "old answer"},
				{Role: "user", Content: "current Claude question"},
			}},
			want: "current Claude question",
		},
		{
			name: "Gemini selects latest user content",
			request: &dto.GeminiChatRequest{Contents: []dto.GeminiChatContent{
				{Role: "user", Parts: []dto.GeminiPart{{Text: "old question"}}},
				{Role: "model", Parts: []dto.GeminiPart{{Text: "old answer"}}},
				{Role: "user", Parts: []dto.GeminiPart{{Text: "current Gemini question"}}},
			}},
			want: "current Gemini question",
		},
		{
			name:    "image generation records prompt only",
			request: &dto.ImageRequest{Prompt: "create a company diagram"},
			want:    "create a company diagram",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assert.Equal(t, test.want, extractUserPrompt(test.request))
		})
	}
}

func TestCaptureUserPromptHonorsSettingAndUTF8Limit(t *testing.T) {
	originalSetting := common.RecordUserPromptEnabled
	originalLogConsumeEnabled := common.LogConsumeEnabled
	defer func() {
		common.RecordUserPromptEnabled = originalSetting
		common.LogConsumeEnabled = originalLogConsumeEnabled
	}()

	gin.SetMode(gin.TestMode)
	request := &dto.GeneralOpenAIRequest{Messages: []dto.Message{{
		Role:    "user",
		Content: strings.Repeat("你", maxLoggedUserPromptBytes),
	}}}

	common.LogConsumeEnabled = true
	common.RecordUserPromptEnabled = false
	disabledContext, _ := gin.CreateTestContext(httptest.NewRecorder())
	captureUserPrompt(disabledContext, request)
	assert.Empty(t, common.GetContextKeyString(disabledContext, constant.ContextKeyUserPrompt))

	common.RecordUserPromptEnabled = true
	common.LogConsumeEnabled = false
	logsDisabledContext, _ := gin.CreateTestContext(httptest.NewRecorder())
	captureUserPrompt(logsDisabledContext, request)
	assert.Empty(t, common.GetContextKeyString(logsDisabledContext, constant.ContextKeyUserPrompt))

	common.LogConsumeEnabled = true
	enabledContext, _ := gin.CreateTestContext(httptest.NewRecorder())
	captureUserPrompt(enabledContext, request)
	captured := common.GetContextKeyString(enabledContext, constant.ContextKeyUserPrompt)
	require.NotEmpty(t, captured)
	assert.LessOrEqual(t, len(captured), maxLoggedUserPromptBytes)
	assert.True(t, utf8.ValidString(captured))
	assert.True(t, common.GetContextKeyBool(enabledContext, constant.ContextKeyUserPromptTruncated))
}
