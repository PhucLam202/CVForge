package ai

import (
	"context"
	"encoding/json"
)

// MockProvider returns a deterministic review result for local development.
// It lets the backend be built and tested before a real AI API key is available.
type MockProvider struct{}

// NewMockProvider creates the local development AI provider.
func NewMockProvider() MockProvider {
	return MockProvider{}
}

// ReviewCV returns a fixed review payload and respects context cancellation.
func (MockProvider) ReviewCV(ctx context.Context, request ReviewRequest) (ReviewResult, error) {
	select {
	case <-ctx.Done():
		return ReviewResult{}, ctx.Err()
	default:
	}

	// The mock feedback follows the same rough shape expected from the real AI
	// provider, so downstream code can be developed against realistic data.
	feedback := map[string]interface{}{
		"summary":     "Your CV is clear but needs stronger measurable achievements.",
		"strengths":   []string{"Clear technical stack", "Relevant backend experience"},
		"weaknesses":  []string{"Achievements lack measurable impact", "Summary section is too generic"},
		"finalAdvice": "Focus on measurable business impact and role-specific keywords.",
	}
	raw, _ := json.Marshal(feedback)
	return ReviewResult{
		OverallScore:   78,
		ATSScore:       72,
		ClarityScore:   80,
		ImpactScore:    70,
		StructureScore: 85,
		KeywordScore:   68,
		GrammarScore:   90,
		Feedback:       raw,
		RawResponse:    string(raw),
	}, nil
}
