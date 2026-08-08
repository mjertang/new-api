package model

import (
	"testing"

	"github.com/QuantumNous/new-api/common"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFormatUserLogsRemovesCapturedEmployeeMessage(t *testing.T) {
	logs := []*Log{{
		Other: `{"admin_info":{"user_prompt":"private employee input"},"request_path":"/v1/chat/completions"}`,
	}}

	formatUserLogs(logs, 0)

	other, err := common.StrToMap(logs[0].Other)
	require.NoError(t, err)
	assert.NotContains(t, other, "admin_info")
	assert.Equal(t, "/v1/chat/completions", other["request_path"])
}
