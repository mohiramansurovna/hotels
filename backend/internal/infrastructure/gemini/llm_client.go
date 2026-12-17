package gemini

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/mohiramansurovna/hotels/backend/internal/application/ports"
	"github.com/mohiramansurovna/hotels/backend/internal/core/chats"
	"google.golang.org/genai"
)

type Client struct {
	sdk   *genai.Client
	model string
	tools []*genai.Tool
}

// NewClient initializes the Gemini LLM adapter.
// Pass tools if your assistant supports function calling, or nil for text-only.
func NewClient(ctx context.Context, apiKey, model string, tools []*genai.Tool) (*Client, error) {
	if model == "" {
		model = "gemini-3.5-flash-lite"
	}

	sdk, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  apiKey,
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		return nil, fmt.Errorf("create genai client: %w", err)
	}

	return &Client{
		sdk:   sdk,
		model: model,
		tools: tools,
	}, nil
}

func (c *Client) Chat(ctx context.Context, system string, msgs []ports.LLMMessage) (ports.LLMResponse, error) {
	contents, err := toGenAIContents(msgs)
	if err != nil {
		return ports.LLMResponse{}, err
	}

	cfg := &genai.GenerateContentConfig{
		Tools: c.tools,
	}
	if system != "" {
		cfg.SystemInstruction = genai.NewContentFromText(system, genai.RoleUser)
	}

	resp, err := c.sdk.Models.GenerateContent(ctx, c.model, contents, cfg)
	if err != nil {
		return ports.LLMResponse{}, fmt.Errorf("gemini generate content: %w", err)
	}

	return fromGenAIResponse(resp)
}

func toGenAIContents(msgs []ports.LLMMessage) ([]*genai.Content, error) {
	var contents []*genai.Content

	for _, m := range msgs {
		switch m.Role {
		case chats.RoleUser:
			var parts []*genai.Part
			if m.Content != "" {
				parts = append(parts, genai.NewPartFromText(m.Content))
			}
			contents = append(contents, &genai.Content{
				Role:  genai.RoleUser,
				Parts: parts,
			})

		case chats.RoleAssistant:
			var parts []*genai.Part
			if m.Content != "" {
				parts = append(parts, genai.NewPartFromText(m.Content))
			}
			for _, tc := range m.ToolCalls {
				args, err := unmarshalArgs(tc.Args)
				if err != nil {
					return nil, fmt.Errorf("unmarshal tool args for %s: %w", tc.Name, err)
				}
				parts = append(parts, &genai.Part{
					FunctionCall: &genai.FunctionCall{
						ID:   tc.ID,
						Name: tc.Name,
						Args: args,
					},
				})
			}
			contents = append(contents, &genai.Content{
				Role:  genai.RoleModel,
				Parts: parts,
			})

		case chats.RoleTool:
			part := &genai.Part{
				FunctionResponse: &genai.FunctionResponse{
					ID:       m.ToolCallID,
					Name:     m.ToolName,
					Response: parseResponsePayload(m.Content),
				},
			}

			// Group consecutive tool responses into a single User turn for Gemini
			if n := len(contents); n > 0 && contents[n-1].Role == genai.RoleUser && len(contents[n-1].Parts) > 0 && contents[n-1].Parts[0].FunctionResponse != nil {
				contents[n-1].Parts = append(contents[n-1].Parts, part)
			} else {
				contents = append(contents, &genai.Content{
					Role:  genai.RoleUser,
					Parts: []*genai.Part{part},
				})
			}

		default:
			return nil, fmt.Errorf("unsupported chat role: %q", m.Role)
		}
	}

	return contents, nil
}

func fromGenAIResponse(resp *genai.GenerateContentResponse) (ports.LLMResponse, error) {
	if resp == nil || len(resp.Candidates) == 0 || resp.Candidates[0].Content == nil {
		return ports.LLMResponse{}, fmt.Errorf("empty response from gemini")
	}

	var out ports.LLMResponse
	out.Text = resp.Text()

	for i, fc := range resp.FunctionCalls() {
		id := fc.ID
		if id == "" {
			id = fmt.Sprintf("call_%s_%d", fc.Name, i)
		}

		argsBytes, err := json.Marshal(fc.Args)
		if err != nil {
			return ports.LLMResponse{}, fmt.Errorf("marshal tool args: %w", err)
		}

		out.ToolCalls = append(out.ToolCalls, chats.ToolCall{
			ID:   id,
			Name: fc.Name,
			Args: json.RawMessage(argsBytes),
		})
	}

	return out, nil
}

func unmarshalArgs(raw json.RawMessage) (map[string]any, error) {
	if len(raw) == 0 {
		return map[string]any{}, nil
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, err
	}
	return m, nil
}

func parseResponsePayload(content string) map[string]any {
	var m map[string]any
	if err := json.Unmarshal([]byte(content), &m); err == nil && m != nil {
		return m
	}
	return map[string]any{"result": content}
}
