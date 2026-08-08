package controller

import (
	"encoding/json"
	"strings"
	"unicode/utf8"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/relaykit/dto"

	"github.com/gin-gonic/gin"
)

const maxLoggedUserPromptBytes = 16 * 1024

type responsesAuditInput struct {
	Type    string          `json:"type,omitempty"`
	Role    string          `json:"role,omitempty"`
	Text    string          `json:"text,omitempty"`
	Content json.RawMessage `json:"content,omitempty"`
}

func captureUserPrompt(c *gin.Context, request dto.Request) {
	if !common.LogConsumeEnabled || !common.RecordUserPromptEnabled || c == nil || request == nil {
		return
	}

	prompt := strings.TrimSpace(extractUserPrompt(request))
	if prompt == "" {
		return
	}

	prompt, truncated := truncateUserPrompt(prompt)
	common.SetContextKey(c, constant.ContextKeyUserPrompt, prompt)
	if truncated {
		common.SetContextKey(c, constant.ContextKeyUserPromptTruncated, true)
	}
}

func extractUserPrompt(request dto.Request) string {
	switch typedRequest := request.(type) {
	case *dto.GeneralOpenAIRequest:
		for i := len(typedRequest.Messages) - 1; i >= 0; i-- {
			message := &typedRequest.Messages[i]
			if !strings.EqualFold(message.Role, "user") {
				continue
			}
			texts := make([]string, 0)
			for _, content := range message.ParseContent() {
				if content.Type == dto.ContentTypeText && content.Text != "" {
					texts = append(texts, content.Text)
				}
			}
			return strings.Join(texts, "\n")
		}
		if prompt := textFromPromptValue(typedRequest.Prompt); prompt != "" {
			return prompt
		}
		return textFromPromptValue(typedRequest.Input)
	case *dto.OpenAIResponsesRequest:
		return extractResponsesUserPrompt(typedRequest.Input)
	case *dto.ClaudeRequest:
		for i := len(typedRequest.Messages) - 1; i >= 0; i-- {
			if strings.EqualFold(typedRequest.Messages[i].Role, "user") {
				return typedRequest.Messages[i].GetStringContent()
			}
		}
		return typedRequest.Prompt
	case *dto.GeminiChatRequest:
		for i := len(typedRequest.Contents) - 1; i >= 0; i-- {
			content := typedRequest.Contents[i]
			if content.Role != "" && !strings.EqualFold(content.Role, "user") {
				continue
			}
			texts := make([]string, 0)
			for _, part := range content.Parts {
				if part.Text != "" {
					texts = append(texts, part.Text)
				}
			}
			return strings.Join(texts, "\n")
		}
	case *dto.ImageRequest:
		return typedRequest.Prompt
	case *dto.AudioRequest:
		return typedRequest.Input
	case *dto.RerankRequest:
		return typedRequest.Query
	case *dto.EmbeddingRequest:
		return strings.Join(typedRequest.ParseInput(), "\n")
	}
	return ""
}

func extractResponsesUserPrompt(input json.RawMessage) string {
	if len(input) == 0 {
		return ""
	}
	if common.GetJsonType(input) == "string" {
		var text string
		if err := common.Unmarshal(input, &text); err == nil {
			return text
		}
		return ""
	}

	var items []responsesAuditInput
	if err := common.Unmarshal(input, &items); err != nil {
		return ""
	}
	for i := len(items) - 1; i >= 0; i-- {
		item := items[i]
		if item.Role != "" && !strings.EqualFold(item.Role, "user") {
			continue
		}
		if item.Type == "input_text" && item.Text != "" {
			return item.Text
		}
		if text := extractResponsesContentText(item.Content); text != "" {
			return text
		}
	}
	return ""
}

func extractResponsesContentText(content json.RawMessage) string {
	if len(content) == 0 {
		return ""
	}
	if common.GetJsonType(content) == "string" {
		var text string
		if err := common.Unmarshal(content, &text); err == nil {
			return text
		}
		return ""
	}

	var parts []responsesAuditInput
	if err := common.Unmarshal(content, &parts); err != nil {
		return ""
	}
	texts := make([]string, 0, len(parts))
	for _, part := range parts {
		if (part.Type == "input_text" || part.Type == "text") && part.Text != "" {
			texts = append(texts, part.Text)
		}
	}
	return strings.Join(texts, "\n")
}

func textFromPromptValue(value any) string {
	switch typedValue := value.(type) {
	case string:
		return typedValue
	case []string:
		return strings.Join(typedValue, "\n")
	case []any:
		texts := make([]string, 0, len(typedValue))
		for _, item := range typedValue {
			if text, ok := item.(string); ok && text != "" {
				texts = append(texts, text)
			}
		}
		return strings.Join(texts, "\n")
	default:
		return ""
	}
}

func truncateUserPrompt(prompt string) (string, bool) {
	if len(prompt) <= maxLoggedUserPromptBytes {
		return prompt, false
	}

	truncated := prompt[:maxLoggedUserPromptBytes]
	for !utf8.ValidString(truncated) {
		truncated = truncated[:len(truncated)-1]
	}
	return truncated, true
}
