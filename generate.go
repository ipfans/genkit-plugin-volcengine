package genkitvolcengine

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/firebase/genkit/go/ai"
	"github.com/volcengine/volcengine-go-sdk/service/arkruntime"
	"github.com/volcengine/volcengine-go-sdk/service/arkruntime/model"
)

// ModelGenerator handles VolcEngine generation requests
type ModelGenerator struct {
	client    *arkruntime.Client
	modelName string
	request   *model.CreateChatCompletionRequest
	messages  []*model.ChatCompletionMessage
	tools     []*model.Tool
	// toolChoice model.ToolChoice
	err error
}

// NewModelGenerator creates a new ModelGenerator instance
func NewModelGenerator(client *arkruntime.Client, modelName string) *ModelGenerator {
	return &ModelGenerator{
		client:    client,
		modelName: modelName,
		request: &model.CreateChatCompletionRequest{
			Model: modelName,
		},
	}
}

// mapToStruct unmarshals a map[string]any to the expected config api.
func mapToStruct(m map[string]any, v any) error {
	jsonData, err := json.Marshal(m)
	if err != nil {
		return err
	}
	return json.Unmarshal(jsonData, v)
}

// WithConfig adds configuration parameters from the model request
// see https://www.volcengine.com/docs/82379/1494384
// for more details on openai's request fields
func (g *ModelGenerator) WithConfig(config any) *ModelGenerator {
	// Return early if we already have an error
	if g.err != nil {
		return g
	}

	if config == nil {
		return g
	}

	var requestCfg model.CreateChatCompletionRequest
	switch cfg := config.(type) {
	case model.CreateChatCompletionRequest:
		requestCfg = cfg
	case *model.CreateChatCompletionRequest:
		requestCfg = *cfg
	case map[string]any:
		if err := mapToStruct(cfg, &requestCfg); err != nil {
			g.err = fmt.Errorf("failed to convert config to VolcEngineConfig: %w", err)
			return g
		}
	default:
		g.err = fmt.Errorf("unexpected config type: %T", config)
		return g
	}

	// keep the original model in the updated config structure
	requestCfg.Model = g.request.Model
	g.request = &requestCfg
	return g
}

// WithTools adds tools to the request
func (g *ModelGenerator) WithTools(tools []*ai.ToolDefinition) *ModelGenerator {
	if g.err != nil {
		return g
	}

	if tools == nil {
		return g
	}

	toolParams := make([]*model.Tool, 0, len(tools))
	for _, tool := range tools {
		if tool == nil || tool.Name == "" {
			continue
		}

		toolParams = append(toolParams, ptrValue(model.Tool{
			Type: model.ToolTypeFunction,
			Function: &model.FunctionDefinition{
				Name:        tool.Name,
				Description: tool.Description,
				Parameters:  tool.InputSchema,
			},
		}))
	}

	// Set the tools in the request
	// If no tools are provided, set it to nil
	// This is important to avoid sending an empty array in the request
	// which is not supported by some vendor APIs
	if len(toolParams) > 0 {
		g.tools = toolParams
	}

	return g
}

func ptrValue[T any](v T) *T {
	return &v
}

// concatenateContent concatenates text content into a single string
func concatenateContent(parts []*ai.Part) string {
	content := ""
	for _, part := range parts {
		content += part.Text
	}
	return content
}

// convertToolCall converts a tool call part to the expected format
func convertToolCall(part *ai.Part) *model.ToolCall {
	if part == nil || !part.IsToolRequest() {
		return nil
	}
	return &model.ToolCall{
		ID:   part.ToolResponse.Ref,
		Type: model.ToolTypeFunction,
		Function: model.FunctionCall{
			Name: part.ToolResponse.Name,
			// Arguments: part.ToolResponse.Input,
		},
	}
}

// convertToolCalls converts tool calls part to the expected format
func convertToolCalls(content []*ai.Part) []*model.ToolCall {
	var toolCalls []*model.ToolCall
	for _, p := range content {
		if !p.IsToolRequest() {
			continue
		}
		toolCall := convertToolCall(p)
		toolCalls = append(toolCalls, toolCall)
	}
	return toolCalls
}

func (g *ModelGenerator) WithMessages(messages []*ai.Message) *ModelGenerator {
	if g.err != nil {
		return g
	}
	if messages == nil {
		return g
	}

	chatMessages := make([]*model.ChatCompletionMessage, 0, len(messages))
	for i := range messages {
		if messages[i] == nil {
			continue
		}
		textMsg := concatenateContent(messages[i].Content)
		switch messages[i].Role {
		case ai.RoleSystem:
			chatMessages = append(chatMessages, &model.ChatCompletionMessage{
				Role:    model.ChatMessageRoleSystem,
				Content: &model.ChatCompletionMessageContent{StringValue: ptrValue(textMsg)},
			})
		case ai.RoleTool:
			for j := range messages[i].Content {
				if messages[i].Content[j] == nil {
					continue
				}
				if !messages[i].Content[j].IsToolResponse() {
					continue
				}

				// Use the captured tool call ID (Ref) if available, otherwise fall back to tool name
				toolCallID := messages[i].Content[j].ToolResponse.Ref
				if toolCallID == "" {
					toolCallID = messages[i].Content[j].ToolResponse.Name
				}
				tm := &model.ChatCompletionMessage{
					Role:       model.ChatMessageRoleTool,
					ToolCallID: toolCallID,
					Content: &model.ChatCompletionMessageContent{
						StringValue: ptrValue(textMsg),
					},
				}
				chatMessages = append(chatMessages, tm)
			}
		case ai.RoleModel:
			chatMessages = append(chatMessages, &model.ChatCompletionMessage{
				Role:    model.ChatMessageRoleAssistant,
				Content: ptrValue(model.ChatCompletionMessageContent{StringValue: ptrValue(textMsg)}),
			})
			am := model.ChatCompletionMessage{
				Role: model.ChatMessageRoleAssistant,
			}
			if messages[i].Content[0].Text != "" {
				am.Content = &model.ChatCompletionMessageContent{ListValue: []*model.ChatCompletionMessageContentPart{
					{Type: model.ChatCompletionMessageContentPartTypeText, Text: messages[i].Content[0].Text},
				}}
			}
			toolCalls := convertToolCalls(messages[i].Content)
			if len(toolCalls) > 0 {
				am.ToolCalls = (toolCalls)
			}
			chatMessages = append(chatMessages, ptrValue(am))
		case ai.RoleUser:
			chatMessages = append(chatMessages, ptrValue(model.ChatCompletionMessage{
				Role:    model.ChatMessageRoleUser,
				Content: &model.ChatCompletionMessageContent{StringValue: ptrValue(textMsg)},
			}))

			// Handle media parts if any
			parts := []*model.ChatCompletionMessageContentPart{}
			for j := range messages[i].Content {
				if messages[i].Content[j].IsImage() {
					part := model.ChatCompletionMessageContentPart{
						Type: model.ChatCompletionMessageContentPartTypeImageURL,
						ImageURL: &model.ChatMessageImageURL{
							URL: messages[i].Content[j].Text,
						},
					}
					parts = append(parts, ptrValue(part))
					continue
				} else if messages[i].Content[j].IsAudio() {
					part := model.ChatCompletionMessageContentPart{
						Type: model.ChatCompletionMessageContentPartTypeVideoURL,
						VideoURL: &model.ChatMessageVideoURL{
							URL: messages[i].Content[j].Text,
						},
					}
					parts = append(parts, ptrValue(part))
					continue
				} else if messages[i].Content[j].IsVideo() {
					part := model.ChatCompletionMessageContentPart{
						Type: model.ChatCompletionMessageContentPartTypeVideoURL,
						VideoURL: &model.ChatMessageVideoURL{
							URL: messages[i].Content[j].Text,
						},
					}
					parts = append(parts, ptrValue(part))
					continue
				}
			}
			if len(parts) > 0 {
				chatMessages = append(chatMessages, &model.ChatCompletionMessage{
					Role: model.ChatMessageRoleUser,
					Content: &model.ChatCompletionMessageContent{
						ListValue: parts,
					},
				})
			}
		default:
			// ignore parts from not supported roles
			continue
		}
	}
	g.messages = chatMessages
	return g
}

func stopReasonFromVolcEngine(reason model.FinishReason) ai.FinishReason {
	switch reason {
	case model.FinishReasonStop:
		return ai.FinishReasonStop
	case model.FinishReasonLength:
		return ai.FinishReasonLength
	case model.FinishReasonContentFilter:
		return ai.FinishReasonBlocked
	case model.FinishReasonToolCalls:
		return ai.FinishReasonOther
	default:
		return ai.FinishReasonUnknown
	}
}

func toGenkitUsage(usage model.Usage) *ai.GenerationUsage {
	return &ai.GenerationUsage{
		CachedContentTokens: usage.PromptTokensDetails.CachedTokens,
		ThoughtsTokens:      usage.CompletionTokensDetails.ReasoningTokens,
		InputTokens:         usage.PromptTokens,
		OutputTokens:        usage.CompletionTokens,
		TotalTokens:         usage.TotalTokens,
	}
}

// generateComplete generates a complete model response
func (g *ModelGenerator) generateComplete(ctx context.Context) (*ai.ModelResponse, error) {
	startTime := time.Now()
	resp, err := g.client.CreateChatCompletion(ctx, g.request)
	duration := time.Since(startTime)
	if err != nil {
		return nil, err
	}

	if len(resp.Choices) == 0 {
		return nil, fmt.Errorf("no choices returned from model")
	}

	choice := resp.Choices[0]
	var messageParts []*ai.Part
	if choice.Message.Content != nil {
		if choice.Message.Content.StringValue != nil {
			messageParts = append(messageParts, &ai.Part{
				Kind: ai.PartText,
				Text: *choice.Message.Content.StringValue,
			})
		} else if choice.Message.Content.ListValue != nil {
			// Only handle text parts for now
			for _, p := range choice.Message.Content.ListValue {
				switch p.Type {
				case model.ChatCompletionMessageContentPartTypeText:
					messageParts = append(messageParts, &ai.Part{
						Kind: ai.PartText,
						Text: p.Text,
					})
				}
			}
		}
	}
	if choice.Message.ToolCalls != nil {
		for _, tc := range choice.Message.ToolCalls {
			messageParts = append(messageParts, &ai.Part{
				ToolResponse: &ai.ToolResponse{
					Name:   tc.Function.Name,
					Output: tc.Function.Arguments,
					Ref:    tc.ID,
				},
			})
		}
	}

	message := &ai.Message{
		Role:    ai.RoleModel,
		Content: messageParts,
	}

	return &ai.ModelResponse{
		FinishReason: stopReasonFromVolcEngine(choice.FinishReason),
		Message:      message,
		LatencyMs:    float64(duration.Microseconds()) / 1000,
		Usage:        toGenkitUsage(resp.Usage),
	}, nil
}

// Generate executes the generation request
func (g *ModelGenerator) Generate(ctx context.Context, handleChunk func(context.Context, *ai.ModelResponseChunk) error) (*ai.ModelResponse, error) {
	// Check for any errors that occurred during building
	if g.err != nil {
		return nil, g.err
	}

	if len(g.messages) == 0 {
		return nil, fmt.Errorf("no messages provided")
	}
	g.request.Messages = (g.messages)

	if len(g.tools) > 0 {
		g.request.Tools = (g.tools)
	}

	if handleChunk != nil {
		return g.generateStream(ctx, handleChunk)
	}
	return g.generateComplete(ctx)
}

func (g *ModelGenerator) generateStream(ctx context.Context, handleChunk func(context.Context, *ai.ModelResponseChunk) error) (*ai.ModelResponse, error) {
	startTime := time.Now()
	g.request.Stream = ptrValue(true)
	stream, err := g.client.CreateChatCompletionStream(ctx, g.request)
	duration := time.Since(startTime)
	if err != nil {
		return nil, err
	}
	defer stream.Close()

	var fullResponse ai.ModelResponse
	fullResponse.Message = &ai.Message{
		Role:    ai.RoleModel,
		Content: make([]*ai.Part, 0),
	}

	// Initialize request and usage
	fullResponse.Request = &ai.ModelRequest{}
	fullResponse.Usage = &ai.GenerationUsage{
		InputTokens:  0,
		OutputTokens: 0,
		TotalTokens:  0,
	}

	var (
		currentToolCall  *ai.ToolRequest
		currentArguments string
		chunk            model.ChatCompletionStreamResponse
	)

	for {
		if stream.IsFinished {
			break
		}
		chunk, err = stream.Recv()
		if err != nil {
			fmt.Errorf("stream recv error: %w", err)
			break
		}
		if len(chunk.Choices) > 0 {
			choice := chunk.Choices[0]

			fullResponse.FinishReason = stopReasonFromVolcEngine(choice.FinishReason)

			// handle tool calls
			for _, toolCall := range choice.Delta.ToolCalls {
				// first tool call (= current tool call is nil) contains the tool call name
				if currentToolCall == nil {
					currentToolCall = &ai.ToolRequest{
						Name: toolCall.Function.Name,
					}
				}

				if toolCall.Function.Arguments != "" {
					currentArguments += toolCall.Function.Arguments
				}
			}

			// when tool call is complete
			if choice.FinishReason == "tool_calls" && currentToolCall != nil {
				// parse accumulated arguments string
				if currentArguments != "" {
					currentToolCall.Input = jsonStringToMap(currentArguments)
				}

				fullResponse.Message.Content = []*ai.Part{ai.NewToolRequestPart(currentToolCall)}
				return &fullResponse, nil
			}

			content := chunk.Choices[0].Delta.Content
			modelChunk := &ai.ModelResponseChunk{
				Content: []*ai.Part{ai.NewTextPart(content)},
			}

			if err := handleChunk(ctx, modelChunk); err != nil {
				return nil, fmt.Errorf("callback error: %w", err)
			}

			fullResponse.Message.Content = append(fullResponse.Message.Content, modelChunk.Content...)
			fullResponse.LatencyMs = float64(duration.Microseconds()) / 1000
			fullResponse.Usage.InputTokens += chunk.Usage.PromptTokens
			fullResponse.Usage.OutputTokens += chunk.Usage.CompletionTokens
			fullResponse.Usage.TotalTokens += chunk.Usage.TotalTokens
		}
	}

	if err != nil {
		return nil, err
	}

	return &fullResponse, nil
}

func jsonStringToMap(jsonString string) map[string]any {
	var result map[string]any
	if err := json.Unmarshal([]byte(jsonString), &result); err != nil {
		panic(fmt.Errorf("unmarshal failed to parse json string %s: %w", jsonString, err))
	}
	return result
}

func anyToJSONString(data any) string {
	jsonBytes, err := json.Marshal(data)
	if err != nil {
		panic(fmt.Errorf("failed to marshal any to JSON string: data, %#v %w", data, err))
	}
	return string(jsonBytes)
}
