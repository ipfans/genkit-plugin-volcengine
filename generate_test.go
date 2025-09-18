package genkitvolcengine

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/firebase/genkit/go/ai"
	"github.com/volcengine/volcengine-go-sdk/service/arkruntime"
	"github.com/volcengine/volcengine-go-sdk/service/arkruntime/model"
)

func TestNewModelGenerator(t *testing.T) {
	tests := []struct {
		name      string
		client    *arkruntime.Client
		modelName string
	}{
		{
			name:      "creates new model generator",
			client:    nil,
			modelName: "test-model",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NewModelGenerator(tt.client, tt.modelName)
			if got.client != tt.client {
				t.Errorf("NewModelGenerator().client = %v, want %v", got.client, tt.client)
			}
			if got.modelName != tt.modelName {
				t.Errorf("NewModelGenerator().modelName = %v, want %v", got.modelName, tt.modelName)
			}
			if got.request.Model != tt.modelName {
				t.Errorf("NewModelGenerator().request.Model = %v, want %v", got.request.Model, tt.modelName)
			}
		})
	}
}

func TestMapToStruct(t *testing.T) {
	type testStruct struct {
		Name  string `json:"name"`
		Value int    `json:"value"`
	}

	tests := []struct {
		name    string
		input   map[string]any
		target  interface{}
		want    interface{}
		wantErr bool
	}{
		{
			name: "successful conversion",
			input: map[string]any{
				"name":  "test",
				"value": 42,
			},
			target: &testStruct{},
			want: &testStruct{
				Name:  "test",
				Value: 42,
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := mapToStruct(tt.input, tt.target)
			if (err != nil) != tt.wantErr {
				t.Errorf("mapToStruct() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(tt.target, tt.want) {
				t.Errorf("mapToStruct() = %v, want %v", tt.target, tt.want)
			}
		})
	}
}

func TestModelGenerator_WithConfig(t *testing.T) {
	tests := []struct {
		name      string
		generator *ModelGenerator
		config    interface{}
		wantErr   bool
	}{
		{
			name:      "nil config",
			generator: NewModelGenerator(nil, "test-model"),
			config:    nil,
			wantErr:   false,
		},
		{
			name:      "map config",
			generator: NewModelGenerator(nil, "test-model"),
			config: map[string]any{
				"temperature": 0.9,
			},
			wantErr: false,
		},
		{
			name:      "invalid config type",
			generator: NewModelGenerator(nil, "test-model"),
			config:    "invalid",
			wantErr:   true,
		},
		{
			name: "generator with existing error",
			generator: &ModelGenerator{
				err: errors.New("existing error"),
			},
			config:  nil,
			wantErr: true, // generator already has an error
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.generator.WithConfig(tt.config)
			if (result.err != nil) != tt.wantErr {
				t.Errorf("WithConfig() error = %v, wantErr %v", result.err, tt.wantErr)
			}
		})
	}
}

func TestModelGenerator_WithTools(t *testing.T) {
	tests := []struct {
		name      string
		generator *ModelGenerator
		tools     []*ai.ToolDefinition
		wantLen   int
	}{
		{
			name:      "nil tools",
			generator: NewModelGenerator(nil, "test-model"),
			tools:     nil,
			wantLen:   0,
		},
		{
			name:      "empty tools",
			generator: NewModelGenerator(nil, "test-model"),
			tools:     []*ai.ToolDefinition{},
			wantLen:   0,
		},
		{
			name:      "valid tools",
			generator: NewModelGenerator(nil, "test-model"),
			tools: []*ai.ToolDefinition{
				{
					Name:        "test_tool",
					Description: "A test tool",
					InputSchema: map[string]any{"type": "object"},
				},
			},
			wantLen: 1,
		},
		{
			name:      "tools with nil entries",
			generator: NewModelGenerator(nil, "test-model"),
			tools: []*ai.ToolDefinition{
				nil,
				{
					Name:        "test_tool",
					Description: "A test tool",
					InputSchema: map[string]any{"type": "object"},
				},
				{
					Name: "",
				},
			},
			wantLen: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.generator.WithTools(tt.tools)
			if len(result.tools) != tt.wantLen {
				t.Errorf("WithTools() tools length = %v, want %v", len(result.tools), tt.wantLen)
			}
		})
	}
}

func TestPtrValue(t *testing.T) {
	t.Run("string value", func(t *testing.T) {
		input := "test"
		got := ptrValue(input)
		if *got != input {
			t.Errorf("ptrValue() = %v, want %v", *got, input)
		}
	})

	t.Run("int value", func(t *testing.T) {
		input := 42
		got := ptrValue(input)
		if *got != input {
			t.Errorf("ptrValue() = %v, want %v", *got, input)
		}
	})

	t.Run("bool value", func(t *testing.T) {
		input := true
		got := ptrValue(input)
		if *got != input {
			t.Errorf("ptrValue() = %v, want %v", *got, input)
		}
	})
}

func TestConcatenateContent(t *testing.T) {
	tests := []struct {
		name  string
		parts []*ai.Part
		want  string
	}{
		{
			name:  "nil parts",
			parts: nil,
			want:  "",
		},
		{
			name:  "empty parts",
			parts: []*ai.Part{},
			want:  "",
		},
		{
			name: "single part",
			parts: []*ai.Part{
				{Text: "hello"},
			},
			want: "hello",
		},
		{
			name: "multiple parts",
			parts: []*ai.Part{
				{Text: "hello"},
				{Text: " "},
				{Text: "world"},
			},
			want: "hello world",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := concatenateContent(tt.parts)
			if got != tt.want {
				t.Errorf("concatenateContent() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestConvertToolCall(t *testing.T) {
	tests := []struct {
		name string
		part *ai.Part
		want *model.ToolCall
	}{
		{
			name: "nil part",
			part: nil,
			want: nil,
		},
		{
			name: "non-tool request part",
			part: &ai.Part{
				Text: "regular text",
			},
			want: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := convertToolCall(tt.part)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("convertToolCall() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestStopReasonFromVolcEngine(t *testing.T) {
	tests := []struct {
		name   string
		reason model.FinishReason
		want   ai.FinishReason
	}{
		{
			name:   "stop reason",
			reason: model.FinishReasonStop,
			want:   ai.FinishReasonStop,
		},
		{
			name:   "length reason",
			reason: model.FinishReasonLength,
			want:   ai.FinishReasonLength,
		},
		{
			name:   "content filter reason",
			reason: model.FinishReasonContentFilter,
			want:   ai.FinishReasonBlocked,
		},
		{
			name:   "tool calls reason",
			reason: model.FinishReasonToolCalls,
			want:   ai.FinishReasonOther,
		},
		{
			name:   "unknown reason",
			reason: model.FinishReason("unknown"),
			want:   ai.FinishReasonUnknown,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := stopReasonFromVolcEngine(tt.reason)
			if got != tt.want {
				t.Errorf("stopReasonFromVolcEngine() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestToGenkitUsage(t *testing.T) {
	t.Run("basic usage", func(t *testing.T) {
		usage := model.Usage{
			PromptTokens:     100,
			CompletionTokens: 50,
			TotalTokens:      150,
		}
		got := toGenkitUsage(usage)

		if got.InputTokens != 100 {
			t.Errorf("toGenkitUsage() InputTokens = %v, want 100", got.InputTokens)
		}
		if got.OutputTokens != 50 {
			t.Errorf("toGenkitUsage() OutputTokens = %v, want 50", got.OutputTokens)
		}
		if got.TotalTokens != 150 {
			t.Errorf("toGenkitUsage() TotalTokens = %v, want 150", got.TotalTokens)
		}
	})
}

func TestJsonStringToMap(t *testing.T) {
	tests := []struct {
		name        string
		jsonString  string
		want        map[string]any
		shouldPanic bool
	}{
		{
			name:       "valid json",
			jsonString: `{"key": "value", "number": 42}`,
			want: map[string]any{
				"key":    "value",
				"number": float64(42),
			},
			shouldPanic: false,
		},
		{
			name:        "invalid json",
			jsonString:  `{invalid json}`,
			want:        nil,
			shouldPanic: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.shouldPanic {
				defer func() {
					if r := recover(); r == nil {
						t.Errorf("jsonStringToMap() should have panicked")
					}
				}()
			}
			got := jsonStringToMap(tt.jsonString)
			if !tt.shouldPanic && !reflect.DeepEqual(got, tt.want) {
				t.Errorf("jsonStringToMap() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestAnyToJSONString(t *testing.T) {
	tests := []struct {
		name string
		data interface{}
		want string
	}{
		{
			name: "string data",
			data: "test",
			want: `"test"`,
		},
		{
			name: "map data",
			data: map[string]any{"key": "value"},
			want: `{"key":"value"}`,
		},
		{
			name: "number data",
			data: 42,
			want: `42`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := anyToJSONString(tt.data)
			if got != tt.want {
				t.Errorf("anyToJSONString() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestModelGenerator_WithMessages(t *testing.T) {
	tests := []struct {
		name     string
		messages []*ai.Message
		wantLen  int
	}{
		{
			name:     "nil messages",
			messages: nil,
			wantLen:  0,
		},
		{
			name: "system message",
			messages: []*ai.Message{
				{
					Role: ai.RoleSystem,
					Content: []*ai.Part{
						{Text: "You are a helpful assistant"},
					},
				},
			},
			wantLen: 1,
		},
		{
			name: "user message",
			messages: []*ai.Message{
				{
					Role: ai.RoleUser,
					Content: []*ai.Part{
						{Text: "Hello"},
					},
				},
			},
			wantLen: 1,
		},
		{
			name: "model message",
			messages: []*ai.Message{
				{
					Role: ai.RoleModel,
					Content: []*ai.Part{
						{Text: "Hello! How can I help you?"},
					},
				},
			},
			wantLen: 2,
		},
		{
			name: "tool message",
			messages: []*ai.Message{
				{
					Role: ai.RoleTool,
					Content: []*ai.Part{
						ai.NewToolResponsePart(&ai.ToolResponse{
							Name:   "test_tool",
							Output: "result",
							Ref:    "tool_123",
						}),
					},
				},
			},
			wantLen: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			generator := NewModelGenerator(nil, "test-model")
			result := generator.WithMessages(tt.messages)
			if len(result.messages) != tt.wantLen {
				t.Errorf("WithMessages() messages length = %v, want %v", len(result.messages), tt.wantLen)
			}
		})
	}
}

func TestModelGenerator_Generate_NoMessages(t *testing.T) {
	generator := NewModelGenerator(nil, "test-model")

	_, err := generator.Generate(context.Background(), nil)
	if err == nil {
		t.Error("Generate() should return error when no messages provided")
	}
	if err.Error() != "no messages provided" {
		t.Errorf("Generate() error = %v, want 'no messages provided'", err)
	}
}

func TestModelGenerator_Generate_WithError(t *testing.T) {
	generator := &ModelGenerator{
		err: errors.New("test error"),
	}

	_, err := generator.Generate(context.Background(), nil)
	if err == nil {
		t.Error("Generate() should return error when generator has error")
	}
	if err.Error() != "test error" {
		t.Errorf("Generate() error = %v, want 'test error'", err)
	}
}

func TestConvertToolCalls(t *testing.T) {
	tests := []struct {
		name    string
		content []*ai.Part
		wantLen int
	}{
		{
			name:    "nil content",
			content: nil,
			wantLen: 0,
		},
		{
			name:    "empty content",
			content: []*ai.Part{},
			wantLen: 0,
		},
		{
			name: "non-tool parts",
			content: []*ai.Part{
				{Text: "regular text"},
			},
			wantLen: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := convertToolCalls(tt.content)
			if len(got) != tt.wantLen {
				t.Errorf("convertToolCalls() length = %v, want %v", len(got), tt.wantLen)
			}
		})
	}
}