package ai

import (
	"context"
	"encoding/json"
)

// ReviewRequest is the structured payload sent to an AI provider. The CV is
// kept as RawMessage so services can pass a full CV snapshot without losing JSON
// shape.
type ReviewRequest struct {
	TargetRole    string          `json:"targetRole"`
	TargetLevel   string          `json:"targetLevel"`
	TargetCountry string          `json:"targetCountry"`
	Language      string          `json:"language"`
	CV            json.RawMessage `json:"cv"`
}

// ReviewResult is the normalized result expected from any AI provider.
type ReviewResult struct {
	OverallScore   int             `json:"overallScore"`
	ATSScore       int             `json:"atsScore"`
	ClarityScore   int             `json:"clarityScore"`
	ImpactScore    int             `json:"impactScore"`
	StructureScore int             `json:"structureScore"`
	KeywordScore   int             `json:"keywordScore"`
	GrammarScore   int             `json:"grammarScore"`
	Feedback       json.RawMessage `json:"feedback"`
	RawResponse    string          `json:"rawResponse"`
}

// Provider is the boundary between business code and the actual AI service.
// Implement this interface for OpenAI, Anthropic, or any other provider.
type Provider interface {
	ReviewCV(ctx context.Context, request ReviewRequest) (ReviewResult, error)
}
