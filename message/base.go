// Package message provides types and utilities for handling AI model messages and content.
//
// This package defines the core message structures used across all AI providers,
// including support for text, images, tool calls, and multimodal content. It provides
// a unified interface for creating and manipulating messages regardless of the
// underlying AI provider.
//
// Key types include Message for representing conversations, various ContentPart
// implementations for different content types, and utility functions for message
// creation and manipulation.
package message

import (
	"encoding/base64"
	"encoding/json"
	"time"
)

// Role describes who produced a message in a conversation (user, assistant, system, tool, or summary).
type Role string

const (
	// Assistant represents messages from the AI assistant.
	Assistant Role = "assistant"
	// User represents messages from the human user.
	User Role = "user"
	// System represents system-level instructions or context.
	System Role = "system"
	// Tool represents responses from tool executions.
	Tool Role = "tool"
	// Summary represents a summarized conversation history.
	// Stored in session, converted to User when sending to LLM.
	Summary Role = "summary"
)

// Attachment represents a file attachment with its MIME type and binary data.
type Attachment struct {
	// MIMEType specifies the media type of the attachment (e.g., "image/png", "text/plain").
	MIMEType string
	// Data contains the raw binary data of the attachment.
	Data []byte
}

// FinishReason indicates why a model stopped generating tokens.
type FinishReason string

const (
	// FinishReasonEndTurn indicates the model naturally completed its response.
	FinishReasonEndTurn FinishReason = "end_turn"
	// FinishReasonMaxTokens indicates the response was truncated due to token limits.
	FinishReasonMaxTokens FinishReason = "max_tokens"
	// FinishReasonToolUse indicates the model wants to use a tool.
	FinishReasonToolUse FinishReason = "tool_use"
	// FinishReasonCanceled indicates the request was canceled by the user.
	FinishReasonCanceled FinishReason = "canceled"
	// FinishReasonError indicates an error occurred during generation.
	FinishReasonError FinishReason = "error"
	// FinishReasonUnknown indicates an unknown finish reason.
	FinishReasonUnknown FinishReason = "unknown"
	// FinishReasonMaxIterations indicates the agent loop hit the maximum iterations limit.
	FinishReasonMaxIterations FinishReason = "max_iterations"
)

// ToolCall represents a request to execute a tool with specific parameters.
type ToolCall struct {
	// ID is a unique identifier for this tool call.
	ID string `json:"id"`
	// Name is the name of the tool to execute.
	Name string `json:"name"`
	// Input contains the JSON-encoded parameters for the tool.
	Input string `json:"input"`
	// Type specifies the type of tool call (usually "function").
	Type string `json:"type"`
	// Finished indicates whether the tool call has completed execution.
	Finished bool `json:"finished"`
	// ThoughtSignature carries the provider's opaque signature for the reasoning
	// that produced this tool call (Gemini 3 thinking models). It must be captured
	// from the response and replayed on the next request's matching function-call
	// part, or Gemini rejects the follow-up turn. Empty for providers/models that
	// don't emit one.
	ThoughtSignature []byte `json:"thought_signature,omitempty"`
}

func (ToolCall) isPart() {}

// ToolResult represents the result of a tool execution.
type ToolResult struct {
	// ToolCallID links this result to the corresponding tool call.
	ToolCallID string `json:"tool_call_id"`
	// Name is the name of the tool that was executed.
	Name string `json:"name"`
	// Content contains the result content from the tool execution.
	Content string `json:"content"`
	// Metadata contains additional JSON-encoded metadata about the result.
	Metadata string `json:"metadata"`
	// IsError indicates whether the tool execution resulted in an error.
	IsError bool `json:"is_error"`
}

func (ToolResult) isPart() {}

// ContentPart represents a piece of content within a message.
// It can be text, images, tool calls, or tool results.
type ContentPart interface {
	isPart()
}

// TextContent represents plain text content within a message.
type TextContent struct {
	// Text contains the actual text content.
	Text string `json:"text"`
}

// String returns the text content as a string.
func (tc TextContent) String() string {
	return tc.Text
}

func (TextContent) isPart() {}

// ReasoningContent represents reasoning/thinking content within a message.
type ReasoningContent struct {
	// Text contains the actual reasoning content.
	Text string `json:"text"`
	// ID is the provider-assigned reasoning item identifier.
	ID string `json:"id,omitempty"`
	// EncryptedContent preserves opaque reasoning for stateless replay.
	EncryptedContent string `json:"encrypted_content,omitempty"`
	// Summary contains the provider's reasoning summary text blocks.
	Summary []string `json:"summary,omitempty"`
	// Field names the Chat Completions assistant field the text arrived in,
	// such as "reasoning" or "reasoning_content", so replay uses the same key.
	Field string `json:"field,omitempty"`
	// Details preserves a provider's structured reasoning array verbatim,
	// such as OpenRouter's reasoning_details, including signatures and
	// encrypted data in their original order.
	Details json.RawMessage `json:"details,omitempty"`
}

// String returns the reasoning content as a string.
func (rc ReasoningContent) String() string {
	return rc.Text
}

func (ReasoningContent) isPart() {}

// ImageURLContent represents an image referenced by URL within a message.
type ImageURLContent struct {
	// URL is the location of the image resource.
	URL string `json:"url"`
	// Detail specifies the level of detail for image processing (e.g., "low", "high").
	Detail string `json:"detail,omitempty"`
}

// String returns the image URL as a string.
func (iuc ImageURLContent) String() string {
	return iuc.URL
}

func (ImageURLContent) isPart() {}

// BinaryContent represents binary data (like images) embedded directly in a message.
type BinaryContent struct {
	// Path is an optional file path identifier for the binary content.
	Path string
	// MIMEType specifies the media type of the binary data.
	MIMEType string
	// Data contains the raw binary content.
	Data []byte
}

// String returns the binary content as a base64-encoded string,
// formatted according to the specified provider's requirements.
func (bc BinaryContent) String(provider string) string {
	base64Encoded := base64.StdEncoding.EncodeToString(bc.Data)
	if provider == "openai" {
		return "data:" + bc.MIMEType + ";base64," + base64Encoded
	}
	return base64Encoded
}

func (BinaryContent) isPart() {}

// Message represents a single message in a conversation with an AI model.
// It can contain multiple content parts including text, images, tool calls, and tool results.
type Message struct {
	// Role indicates who sent the message (user, assistant, system, or tool).
	Role Role
	// Parts contains the various content components of the message.
	Parts []ContentPart
	// Model identifies which AI model this message is associated with.
	Model string
	// CreatedAt is a Unix timestamp (nanoseconds) indicating when the message was created.
	CreatedAt int64
}

// NewMessage creates a new message with the specified role and content parts.
func NewMessage(role Role, parts []ContentPart) Message {
	return Message{
		Role:      role,
		Parts:     parts,
		CreatedAt: time.Now().UnixNano(),
	}
}

// NewUserMessage creates a new user message with the given text content.
func NewUserMessage(text string) Message {
	return NewMessage(User, []ContentPart{TextContent{Text: text}})
}

// NewSystemMessage creates a new system message with the given text content.
func NewSystemMessage(text string) Message {
	return NewMessage(System, []ContentPart{TextContent{Text: text}})
}

// NewAssistantMessage creates a new empty assistant message.
func NewAssistantMessage() Message {
	return NewMessage(Assistant, []ContentPart{})
}

// NewSummaryMessage creates a new summary message with the given text content.
func NewSummaryMessage(text string) Message {
	return NewMessage(Summary, []ContentPart{TextContent{Text: text}})
}

// Content returns the first text content part from the message.
func (m *Message) Content() TextContent {
	for _, part := range m.Parts {
		if c, ok := part.(TextContent); ok {
			return c
		}
	}
	return TextContent{}
}

// ReasoningContent returns all reasoning content parts from the message.
func (m *Message) ReasoningContent() []ReasoningContent {
	var reasoningContents []ReasoningContent
	for _, part := range m.Parts {
		if c, ok := part.(ReasoningContent); ok {
			reasoningContents = append(reasoningContents, c)
		}
	}
	return reasoningContents
}

// AppendReasoningContent adds reasoning text content to the message.
func (m *Message) AppendReasoningContent(delta string) {
	found := false
	for i, part := range m.Parts {
		if c, ok := part.(ReasoningContent); ok {
			c.Text += delta
			m.Parts[i] = c
			found = true
			break
		}
	}
	if !found {
		m.Parts = append(m.Parts, ReasoningContent{Text: delta})
	}
}

// BinaryContent returns all binary content parts from the message.
func (m *Message) BinaryContent() []BinaryContent {
	binaryContents := make([]BinaryContent, 0)
	for _, part := range m.Parts {
		if c, ok := part.(BinaryContent); ok {
			binaryContents = append(binaryContents, c)
		}
	}
	return binaryContents
}

// ImageURLContent returns all image URL content parts from the message.
func (m *Message) ImageURLContent() []ImageURLContent {
	imageURLContents := make([]ImageURLContent, 0)
	for _, part := range m.Parts {
		if c, ok := part.(ImageURLContent); ok {
			imageURLContents = append(imageURLContents, c)
		}
	}
	return imageURLContents
}

// ToolCalls returns all tool call parts from the message.
func (m *Message) ToolCalls() []ToolCall {
	var toolCalls []ToolCall
	for _, part := range m.Parts {
		if tc, ok := part.(ToolCall); ok {
			toolCalls = append(toolCalls, tc)
		}
	}
	return toolCalls
}

// ToolResults returns all tool result parts from the message.
func (m *Message) ToolResults() []ToolResult {
	var toolResults []ToolResult
	for _, part := range m.Parts {
		if tr, ok := part.(ToolResult); ok {
			toolResults = append(toolResults, tr)
		}
	}
	return toolResults
}

// AppendContent adds text to the existing text content or creates new text content.
func (m *Message) AppendContent(delta string) {
	found := false
	for i, part := range m.Parts {
		if c, ok := part.(TextContent); ok {
			m.Parts[i] = TextContent{Text: c.Text + delta}
			found = true
			break
		}
	}
	if !found {
		m.Parts = append(m.Parts, TextContent{Text: delta})
	}
}

// SetToolCalls replaces all message parts with the provided tool calls.
func (m *Message) SetToolCalls(tc []ToolCall) {
	m.Parts = []ContentPart{}
	for _, call := range tc {
		m.Parts = append(m.Parts, call)
	}
}

// AppendToolCalls adds tool calls to the message without clearing existing content.
func (m *Message) AppendToolCalls(tc []ToolCall) {
	for _, call := range tc {
		m.Parts = append(m.Parts, call)
	}
}

// AddToolResult appends a tool result to the message parts.
func (m *Message) AddToolResult(tr ToolResult) {
	m.Parts = append(m.Parts, tr)
}

// SetToolResults replaces all message parts with the provided tool results.
func (m *Message) SetToolResults(tr []ToolResult) {
	m.Parts = []ContentPart{}
	for _, result := range tr {
		m.Parts = append(m.Parts, result)
	}
}

// AddImageURL adds an image URL content part to the message.
func (m *Message) AddImageURL(url, detail string) {
	m.Parts = append(m.Parts, ImageURLContent{URL: url, Detail: detail})
}

// AddBinary adds binary content to the message with the specified MIME type.
func (m *Message) AddBinary(mimeType string, data []byte) {
	m.Parts = append(m.Parts, BinaryContent{MIMEType: mimeType, Data: data})
}

type contentPartWrapper struct {
	Type string          `json:"type"`
	Data json.RawMessage `json:"data"`
}

type messageJSON struct {
	Role      Role                 `json:"role"`
	Parts     []contentPartWrapper `json:"parts"`
	Model     string               `json:"model,omitempty"`
	CreatedAt int64                `json:"created_at"`
}

// MarshalJSON encodes the message and its typed content parts for JSON storage.
func (m Message) MarshalJSON() ([]byte, error) {
	parts := make([]contentPartWrapper, 0, len(m.Parts))
	for _, part := range m.Parts {
		var typeName string
		switch part.(type) {
		case TextContent, *TextContent:
			typeName = "text"
		case ImageURLContent, *ImageURLContent:
			typeName = "image_url"
		case BinaryContent, *BinaryContent:
			typeName = "binary"
		case ToolCall, *ToolCall:
			typeName = "tool_call"
		case ToolResult, *ToolResult:
			typeName = "tool_result"
		case ReasoningContent, *ReasoningContent:
			typeName = "reasoning"
		default:
			typeName = "unknown"
		}

		data, err := json.Marshal(part)
		if err != nil {
			return nil, err
		}
		if string(data) == "null" {
			typeName = "unknown"
		}
		parts = append(parts, contentPartWrapper{Type: typeName, Data: data})
	}

	return json.Marshal(messageJSON{
		Role:      m.Role,
		Parts:     parts,
		Model:     m.Model,
		CreatedAt: m.CreatedAt,
	})
}

// UnmarshalJSON decodes JSON into a message, dispatching on each wrapped part's type tag.
func (m *Message) UnmarshalJSON(data []byte) error {
	var mj messageJSON
	if err := json.Unmarshal(data, &mj); err != nil {
		return err
	}

	m.Role = mj.Role
	m.Model = mj.Model
	m.CreatedAt = mj.CreatedAt
	m.Parts = make([]ContentPart, 0, len(mj.Parts))

	for _, wrapper := range mj.Parts {
		var part ContentPart
		switch wrapper.Type {
		case "text":
			var tc TextContent
			if err := json.Unmarshal(wrapper.Data, &tc); err != nil {
				return err
			}
			part = tc
		case "image_url":
			var iuc ImageURLContent
			if err := json.Unmarshal(wrapper.Data, &iuc); err != nil {
				return err
			}
			part = iuc
		case "binary":
			var bc BinaryContent
			if err := json.Unmarshal(wrapper.Data, &bc); err != nil {
				return err
			}
			part = bc
		case "tool_call":
			var tc ToolCall
			if err := json.Unmarshal(wrapper.Data, &tc); err != nil {
				return err
			}
			part = tc
		case "tool_result":
			var tr ToolResult
			if err := json.Unmarshal(wrapper.Data, &tr); err != nil {
				return err
			}
			part = tr
		case "reasoning":
			var rc ReasoningContent
			if err := json.Unmarshal(wrapper.Data, &rc); err != nil {
				return err
			}
			part = rc
		default:
			continue
		}
		m.Parts = append(m.Parts, part)
	}

	return nil
}
