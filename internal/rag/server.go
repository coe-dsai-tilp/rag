package rag

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"unicode/utf8"
)

const (
	forumVisibilityNotice = "A discussion posted in the forum is visible to everyone in the run with your display name. Check similar discussions first."
	insufficientToken     = "INSUFFICIENT_CONTEXT"
	snippetOnlyNotice     = "Explanations currently use the short matched excerpts returned by search until longer-text access is enabled."
)

// Server serves the RAG doubt-box HTTP API.
type Server struct {
	cfg     Config
	search  Searcher
	llm     Generator
	limiter *Limiter
	metrics *Metrics
	log     *slog.Logger
	mux     *http.ServeMux
}

// NewServer constructs a configured Server. llm may be nil for step-1-only deployments.
func NewServer(cfg Config, searcher Searcher, llm Generator, log *slog.Logger) *Server {
	if log == nil {
		log = slog.Default()
	}
	if cfg.ProblemBase == "" {
		cfg.ProblemBase = "https://commons.example/problems/"
	}
	if cfg.ForumBasePath == "" {
		cfg.ForumBasePath = "/forum"
	}
	if cfg.MaxPassages < 1 {
		cfg.MaxPassages = 5
	}
	s := &Server{
		cfg:     cfg,
		search:  searcher,
		llm:     llm,
		limiter: NewLimiter(cfg.RateLimit),
		metrics: &Metrics{},
		log:     log,
		mux:     http.NewServeMux(),
	}
	s.mux.HandleFunc("GET /healthz", s.healthz)
	s.mux.HandleFunc("GET /readyz", s.readyz)
	s.mux.HandleFunc("GET /metrics", s.handleMetrics)
	s.mux.HandleFunc("POST /api/v1/rag/ask", s.ask)
	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}

func (s *Server) healthz(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) readyz(w http.ResponseWriter, _ *http.Request) {
	if s.search == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "not-ready"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ready", "explain_enabled": strconv.FormatBool(s.llm != nil)})
}

func (s *Server) handleMetrics(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, s.metrics.Snapshot())
}

func (s *Server) ask(w http.ResponseWriter, r *http.Request) {
	reqID := newRequestID()
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Request-Id", reqID)
	s.metrics.Requests.Add(1)

	// No anonymous visitors in v1.
	token, ok := bearerToken(r.Header.Get("Authorization"))
	if !ok {
		s.writeProblem(w, r, reqID, unauthenticated("Sign in to ask questions about lessons."))
		return
	}

	if allowed, retry := s.limiter.Allow(s.clientIP(r)); !allowed {
		s.metrics.RateLimited.Add(1)
		w.Header().Set("Retry-After", strconv.Itoa(retry))
		s.writeProblem(w, r, reqID, &Problem{
			Type:   "rate-limited",
			Status: http.StatusTooManyRequests,
			Title:  "Too many requests",
			Detail: "Try again in a moment.",
		})
		return
	}

	if ct := r.Header.Get("Content-Type"); !strings.HasPrefix(strings.ToLower(ct), "application/json") {
		s.writeProblem(w, r, reqID, &Problem{
			Type:   "unsupported-media-type",
			Status: http.StatusUnsupportedMediaType,
			Title:  "Content-Type must be application/json",
		})
		return
	}

	req, prob := decodeAskRequest(r)
	if prob != nil {
		s.writeProblem(w, r, reqID, prob)
		return
	}

	// Never serve RAG during a graded quiz or exam.
	if req.IsInAssessment() {
		s.metrics.AssessmentBlocked.Add(1)
		s.writeProblem(w, r, reqID, forbidden(
			"rag-disabled-in-assessment",
			"Questions are disabled during assessments",
			"You can use the doubt box again after leaving this assessment.",
		))
		return
	}

	limit := req.Limit
	if limit == 0 {
		limit = 5
	}
	items, err := s.search.Search(r.Context(), token, req.Question, req.Run, limit)
	if err != nil {
		s.metrics.SearchErrors.Add(1)
		var p *Problem
		if errors.As(err, &p) {
			s.writeProblem(w, r, reqID, p)
			return
		}
		// Never log question text, lesson text, or bearer token.
		s.log.Warn("search request failed", "request_id", reqID, "err", err.Error())
		s.writeProblem(w, r, reqID, searchUnavailable())
		return
	}

	passages := collectPassages(items, req.ItemID, s.cfg.MaxPassages)
	forum := s.buildForumHandoff(req.Run, req.ItemID, passages)

	if len(passages) == 0 {
		s.metrics.Step1Empty.Add(1)
		writeJSON(w, http.StatusOK, AskResponse{
			Mode:           req.Mode,
			Status:         "not_found",
			Answer:         nil,
			Citations:      []Citation{},
			Passages:       []Passage{},
			NextStep:       "forum",
			ExplainAllowed: false,
			Forum:          forum,
		})
		return
	}

	if req.Mode == ModeLocate {
		s.metrics.Step1Located.Add(1)
		nextStep := "forum"
		if s.llm != nil {
			nextStep = "explain"
		}
		writeJSON(w, http.StatusOK, AskResponse{
			Mode:           ModeLocate,
			Status:         "located",
			Answer:         nil,
			Citations:      []Citation{},
			Passages:       passages,
			NextStep:       nextStep,
			ExplainAllowed: s.llm != nil,
			Forum:          forum,
		})
		return
	}

	// Step 2: explain only when requested and a generator is configured.
	if s.llm == nil {
		s.writeProblem(w, r, reqID, llmUnavailable())
		return
	}
	rawAnswer, err := s.llm.Generate(r.Context(), req.Question, passages)
	if err != nil {
		s.metrics.LLMErrors.Add(1)
		s.log.Warn("llm request failed", "request_id", reqID, "err", err.Error())
		s.writeProblem(w, r, reqID, llmUnavailable())
		return
	}
	if strings.TrimSpace(rawAnswer) == "" || strings.EqualFold(strings.TrimSpace(rawAnswer), insufficientToken) {
		s.metrics.Step1Empty.Add(1)
		writeJSON(w, http.StatusOK, AskResponse{
			Mode:           ModeExplain,
			Status:         "insufficient_context",
			Answer:         nil,
			Citations:      []Citation{},
			Passages:       passages,
			NextStep:       "forum",
			ExplainAllowed: false,
			Forum:          forum,
			Notice:         snippetOnlyNotice,
		})
		return
	}

	answer, citations := resolveCitations(rawAnswer, passages)
	if len(citations) == 0 {
		// Fail safe if the model did not ground its answer in any provided passage.
		s.metrics.Step1Empty.Add(1)
		writeJSON(w, http.StatusOK, AskResponse{
			Mode:           ModeExplain,
			Status:         "insufficient_context",
			Answer:         nil,
			Citations:      []Citation{},
			Passages:       passages,
			NextStep:       "forum",
			ExplainAllowed: false,
			Forum:          forum,
			Notice:         snippetOnlyNotice,
		})
		return
	}

	s.metrics.Step2Explained.Add(1)
	writeJSON(w, http.StatusOK, AskResponse{
		Mode:           ModeExplain,
		Status:         "answered",
		Answer:         &answer,
		Citations:      citations,
		Passages:       passages,
		NextStep:       "forum",
		ExplainAllowed: true,
		Forum:          forum,
		Notice:         snippetOnlyNotice,
	})
}

func decodeAskRequest(r *http.Request) (AskRequest, *Problem) {
	body, err := io.ReadAll(io.LimitReader(r.Body, MaxRequestBytes+1))
	if err != nil || len(body) > MaxRequestBytes {
		return AskRequest{}, malformed("The body could not be read or is over 16 KB.")
	}
	dec := json.NewDecoder(strings.NewReader(string(body)))
	dec.DisallowUnknownFields()

	var req AskRequest
	if err := dec.Decode(&req); err != nil {
		return AskRequest{}, malformed("The body must be valid JSON with known fields.")
	}
	if _, err := dec.Token(); err != io.EOF {
		return AskRequest{}, malformed("Unexpected data after JSON body.")
	}
	req.Question = strings.TrimSpace(req.Question)
	req.Run = strings.TrimSpace(req.Run)
	req.ItemID = strings.TrimSpace(req.ItemID)
	req.Mode = strings.ToLower(strings.TrimSpace(req.Mode))
	if req.Mode == "" {
		req.Mode = ModeLocate
	}

	if req.Question == "" {
		return AskRequest{}, invalid("/question", "A question is required.")
	}
	if utf8.RuneCountInString(req.Question) > MaxQuestionRunes {
		return AskRequest{}, invalid("/question", "The question must be at most 500 characters.")
	}
	if req.Mode != ModeLocate && req.Mode != ModeExplain {
		return AskRequest{}, invalid("/mode", "Mode must be locate or explain.")
	}
	if req.Limit < 0 || req.Limit > 20 {
		return AskRequest{}, invalid("/limit", "Limit must be between 1 and 20.")
	}
	return req, nil
}

// buildForumHandoff constructs forum links using only run and lesson identifiers.
// Learner doubt text is never placed in URL query strings.
func (s *Server) buildForumHandoff(run, itemID string, passages []Passage) ForumHandoff {
	if run == "" && len(passages) > 0 {
		run = passages[0].Run.Short
		if run == "" {
			run = passages[0].Run.ID
		}
	}
	subject := itemID
	if subject == "" && len(passages) > 0 {
		subject = passages[0].ItemID
	}
	q := url.Values{}
	if run != "" {
		q.Set("run", run)
	}
	if subject != "" {
		q.Set("subject", subject)
	}
	qs := ""
	if len(q) > 0 {
		qs = "?" + q.Encode()
	}
	newHref := s.cfg.ForumBasePath + "/new" + qs
	similarHref := s.cfg.ForumBasePath + "/threads" + qs
	if run != "" {
		listQ := url.Values{"run": {run}}
		similarHref = s.cfg.ForumBasePath + "/threads?" + listQ.Encode()
	}
	return ForumHandoff{
		Available:          true,
		Run:                run,
		SubjectItemID:      subject,
		NewDiscussionHref:  newHref,
		SimilarThreadsHref: similarHref,
		VisibilityNotice:   forumVisibilityNotice,
	}
}

func (s *Server) clientIP(r *http.Request) string {
	if s.cfg.ClientIPHeader != "" {
		if ip := strings.TrimSpace(r.Header.Get(s.cfg.ClientIPHeader)); ip != "" {
			if first, _, ok := strings.Cut(ip, ","); ok {
				return strings.TrimSpace(first)
			}
			return ip
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func (s *Server) writeProblem(w http.ResponseWriter, r *http.Request, reqID string, p *Problem) {
	body := map[string]any{
		"type":       s.cfg.ProblemBase + p.Type,
		"title":      p.Title,
		"status":     p.Status,
		"instance":   r.URL.Path,
		"request_id": reqID,
	}
	if p.Detail != "" {
		body["detail"] = p.Detail
	}
	for k, v := range p.Extra {
		body[k] = v
	}
	if p.Status == http.StatusUnauthorized {
		w.Header().Set("WWW-Authenticate", `Bearer error="invalid_token"`)
	}
	if p.Status == http.StatusServiceUnavailable && w.Header().Get("Retry-After") == "" {
		w.Header().Set("Retry-After", "5")
	}
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(p.Status)
	_ = json.NewEncoder(w).Encode(body)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func bearerToken(header string) (string, bool) {
	scheme, token, ok := strings.Cut(strings.TrimSpace(header), " ")
	if !ok || !strings.EqualFold(scheme, "bearer") {
		return "", false
	}
	token = strings.TrimSpace(token)
	if token == "" {
		return "", false
	}
	return token, true
}

func newRequestID() string {
	var b [12]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}
