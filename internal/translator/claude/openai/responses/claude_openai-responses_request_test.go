package responses

import (
	"testing"

	"github.com/tidwall/gjson"
)

func TestConvertOpenAIResponsesRequestToClaude_SkipsCustomTools(t *testing.T) {
	input := []byte(`{
		"model": "claude-opus-4-7",
		"input": [{"role": "user", "content": "hello"}],
		"tools": [
			{"type": "function", "name": "read_file", "parameters": {"type": "object"}},
			{"type": "custom", "name": "ApplyPatch", "parameters": {"type": "object"}},
			{"type": "function", "name": "write_file", "parameters": {"type": "object"}}
		]
	}`)

	output := ConvertOpenAIResponsesRequestToClaude("claude-opus-4-7", input, false)

	tools := gjson.GetBytes(output, "tools")
	if !tools.IsArray() {
		t.Fatalf("expected tools to be an array, got %s", tools.Type)
	}

	arr := tools.Array()
	if len(arr) != 2 {
		t.Fatalf("expected 2 tools after filtering custom, got %d", len(arr))
	}

	for _, tool := range arr {
		if tool.Get("name").String() == "ApplyPatch" {
			t.Fatal("custom tool ApplyPatch should have been filtered out")
		}
	}
}

func TestConvertOpenAIResponsesRequestToClaude_SkipsCustomToolChoice(t *testing.T) {
	input := []byte(`{
		"model": "claude-opus-4-7",
		"input": [{"role": "user", "content": "hello"}],
		"tools": [
			{"type": "function", "name": "read_file", "parameters": {"type": "object"}}
		],
		"tool_choice": {"type": "custom", "custom": {"name": "ApplyPatch"}}
	}`)

	output := ConvertOpenAIResponsesRequestToClaude("claude-opus-4-7", input, false)

	if toolChoice := gjson.GetBytes(output, "tool_choice"); toolChoice.Exists() {
		t.Fatalf("expected unsupported custom tool_choice to be omitted, got %s", toolChoice.Raw)
	}
}

func TestConvertOpenAIResponsesRequestToClaude_KeepsFunctionToolChoice(t *testing.T) {
	input := []byte(`{
		"model": "claude-opus-4-7",
		"input": [{"role": "user", "content": "hello"}],
		"tools": [
			{"type": "function", "name": "read_file", "parameters": {"type": "object"}}
		],
		"tool_choice": {"type": "function", "function": {"name": "read_file"}}
	}`)

	output := ConvertOpenAIResponsesRequestToClaude("claude-opus-4-7", input, false)

	toolChoice := gjson.GetBytes(output, "tool_choice")
	if !toolChoice.Exists() {
		t.Fatal("expected function tool_choice to be preserved")
	}
	if toolChoice.Get("type").String() != "tool" {
		t.Fatalf("expected tool_choice.type to be 'tool', got %s", toolChoice.Get("type").String())
	}
	if toolChoice.Get("name").String() != "read_file" {
		t.Fatalf("expected tool_choice.name to be 'read_file', got %s", toolChoice.Get("name").String())
	}
}

func TestConvertOpenAIResponsesRequestToClaude_AllCustomToolsResultsInNoTools(t *testing.T) {
	input := []byte(`{
		"model": "claude-opus-4-7",
		"input": [{"role": "user", "content": "hello"}],
		"tools": [
			{"type": "custom", "name": "ApplyPatch", "parameters": {"type": "object"}},
			{"type": "custom", "name": "EditFile", "parameters": {"type": "object"}}
		]
	}`)

	output := ConvertOpenAIResponsesRequestToClaude("claude-opus-4-7", input, false)

	if tools := gjson.GetBytes(output, "tools"); tools.Exists() {
		t.Fatalf("expected no tools when all are custom, got %s", tools.Raw)
	}
}
