package rag

import (
	"encoding/json"
	"net/http"
)

const (
	// ModeLocate is step 1: return matched passages and anchors without calling an LLM.
	ModeLocate = "locate"
	// ModeExplain is step 2: generate a short cited answer from verified passages.
	ModeExplain = "explain"

	// MaxQuestionRunes matches search's filter.q cap (500 characters).
	MaxQuestionRunes = 500
	// MaxRequestBytes caps incoming JSON request bodies.
	MaxRequestBytes = 16 << 10
)

// AskRequest is the JSON body for POST /api/v1/rag/ask.
type AskRequest struct {
	Question     string       `json:"question"`
	Run          string       `json:"run,omitempty"`
	ItemID       string       `json:"item_id,omitempty"`
	Mode         string       `json:"mode,omitempty"`
	Limit        int          `json:"limit,omitempty"`
	InAssessment bool         `json:"in_assessment,omitempty"`
	Context      *AskContext  `json:"context,omitempty"`
}

// AskContext holds optional UI placement flags.
type AskContext struct {
	InAssessment bool `json:"in_assessment,omitempty"`
}

// IsInAssessment reports whether either assessment flag is set.
func (r AskRequest) IsInAssessment() bool {
	return r.InAssessment || (r.Context != nil && r.Context.InAssessment)
}

// AskResponse is returned by POST /api/v1/rag/ask.
type AskResponse struct {
	Mode           string         `json:"mode"`
	Status         string         `json:"status"`
	Answer         *string        `json:"answer"`
	Citations      []Citation     `json:"citations"`
	Passages       []Passage      `json:"passages"`
	NextStep       string         `json:"next_step"`
	ExplainAllowed bool           `json:"explain_allowed"`
	Forum          ForumHandoff   `json:"forum"`
	Notice         string         `json:"notice,omitempty"`
}

// Passage is one verified place returned by search.
// Citation index n (1-based) maps to [n] markers in step 2 answers.
type Passage struct {
	Index    int             `json:"index"`
	Course   CourseRef       `json:"course"`
	Run      RunRef          `json:"run"`
	ItemID   string          `json:"item_id"`
	Title    string          `json:"title"`
	Kind     string          `json:"kind"`
	Read     ReadAccess      `json:"read"`
	Anchor   json.RawMessage `json:"anchor"`
	Text     string          `json:"text"`
	SameItem bool            `json:"same_item,omitempty"`
}

// Citation is built server-side from verified Passage metadata.
// The model never supplies URLs, titles, or anchors.
type Citation struct {
	Index  int             `json:"index"`
	Run    RunRef          `json:"run"`
	ItemID string          `json:"item_id"`
	Title  string          `json:"title"`
	Kind   string          `json:"kind"`
	Href   string          `json:"href"`
	Anchor json.RawMessage `json:"anchor"`
}

// ForumHandoff supports step 3 without placing learner doubt text in any URL.
type ForumHandoff struct {
	Available          bool   `json:"available"`
	Run                string `json:"run,omitempty"`
	SubjectItemID      string `json:"subject_item_id,omitempty"`
	NewDiscussionHref  string `json:"new_discussion_href"`
	SimilarThreadsHref string `json:"similar_threads_href"`
	VisibilityNotice   string `json:"visibility_notice"`
}

// CourseRef mirrors search's course summary.
type CourseRef struct {
	ID    string `json:"id"`
	Short string `json:"short"`
	Code  string `json:"code"`
	Title string `json:"title"`
}

// RunRef mirrors search's run summary.
type RunRef struct {
	ID    string `json:"id"`
	Short string `json:"short"`
	Name  string `json:"name"`
}

// ReadAccess mirrors Core's read descriptor returned by search.
type ReadAccess struct {
	Allowed   bool    `json:"allowed"`
	Via       string  `json:"via"`
	Href      string  `json:"href"`
	ExpiresAt *string `json:"expires_at"`
}

// Problem is an RFC 9457 problem response matching commons api.md and search.
type Problem struct {
	Type   string
	Status int
	Title  string
	Detail string
	Extra  map[string]any
}

func (p *Problem) Error() string { return p.Type + ": " + p.Detail }

func malformed(detail string) *Problem {
	return &Problem{Type: "malformed-request", Status: http.StatusBadRequest, Title: "The request could not be read", Detail: detail}
}

func invalid(pointer, message string) *Problem {
	return &Problem{
		Type:   "validation",
		Status: http.StatusUnprocessableEntity,
		Title:  "The request failed validation",
		Detail: message,
		Extra:  map[string]any{"errors": []map[string]string{{"pointer": pointer, "message": message}}},
	}
}

func unauthenticated(detail string) *Problem {
	return &Problem{Type: "unauthenticated", Status: http.StatusUnauthorized, Title: "Authentication is required", Detail: detail}
}

func forbidden(probType, title, detail string) *Problem {
	return &Problem{Type: probType, Status: http.StatusForbidden, Title: title, Detail: detail}
}

func searchUnavailable() *Problem {
	return &Problem{
		Type:   "core-unavailable",
		Status: http.StatusServiceUnavailable,
		Title:  "Answers are not available",
		Detail: "What you may see could not be checked. Try again in a moment.",
	}
}

func llmUnavailable() *Problem {
	return &Problem{
		Type:   "llm-unavailable",
		Status: http.StatusServiceUnavailable,
		Title:  "Explanation is not available",
		Detail: "The explanation service did not answer. You can still open the matched lessons.",
	}
}
