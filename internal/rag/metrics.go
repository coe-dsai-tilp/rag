package rag

import "sync/atomic"

// Metrics tracks privacy-safe counters for step 1 -> step 2 -> step 3 usage.
// Questions, lesson text, answers, and user IDs are never recorded.
type Metrics struct {
	Requests          atomic.Uint64
	Step1Located      atomic.Uint64
	Step1Empty        atomic.Uint64
	Step2Explained    atomic.Uint64
	AssessmentBlocked atomic.Uint64
	SearchErrors      atomic.Uint64
	LLMErrors         atomic.Uint64
	RateLimited       atomic.Uint64
}

// Snapshot returns a JSON-serializable copy of current counters.
func (m *Metrics) Snapshot() map[string]uint64 {
	return map[string]uint64{
		"requests":           m.Requests.Load(),
		"step1_located":      m.Step1Located.Load(),
		"step1_empty":        m.Step1Empty.Load(),
		"step2_explained":    m.Step2Explained.Load(),
		"assessment_blocked": m.AssessmentBlocked.Load(),
		"search_errors":      m.SearchErrors.Load(),
		"llm_errors":         m.LLMErrors.Load(),
		"rate_limited":       m.RateLimited.Load(),
	}
}
