package polylingo

import "time"

// TranslateParams is the body for POST /translate.
type TranslateParams struct {
	Content string   `json:"content"`
	Targets []string `json:"targets"`
	Format  string   `json:"format,omitempty"`
	Source  string   `json:"source,omitempty"`
	Model   string   `json:"model,omitempty"`
}

// TranslateUsage is token usage returned by translate and completed jobs.
type TranslateUsage struct {
	TotalTokens         int      `json:"total_tokens"`
	InputTokens         int      `json:"input_tokens"`
	OutputTokens        int      `json:"output_tokens"`
	Model               string   `json:"model,omitempty"`
	DetectedFormat      string   `json:"detected_format,omitempty"`
	DetectionConfidence *float64 `json:"detection_confidence,omitempty"`
}

// TranslateResult is the response from POST /translate.
type TranslateResult struct {
	Translations map[string]string `json:"translations"`
	Usage        TranslateUsage    `json:"usage"`
}

// BatchItem is one entry in a batch request.
type BatchItem struct {
	ID      string `json:"id"`
	Content string `json:"content"`
	Format  string `json:"format,omitempty"`
	Source  string `json:"source,omitempty"`
}

// BatchItemResult is one result row from POST /translate/batch.
type BatchItemResult struct {
	ID           string            `json:"id"`
	Translations map[string]string `json:"translations"`
}

// BatchUsage is aggregate usage for a batch call.
type BatchUsage struct {
	TotalTokens  int    `json:"total_tokens"`
	InputTokens  int    `json:"input_tokens"`
	OutputTokens int    `json:"output_tokens"`
	Model        string `json:"model,omitempty"`
}

// BatchResult is the response from POST /translate/batch.
type BatchResult struct {
	Results []BatchItemResult `json:"results"`
	Usage   BatchUsage        `json:"usage"`
}

// BatchParams is the body for POST /translate/batch.
type BatchParams struct {
	Items   []BatchItem `json:"items"`
	Targets []string    `json:"targets"`
	Source  string      `json:"source,omitempty"`
	Model   string      `json:"model,omitempty"`
}

// Job is returned by POST /jobs and GET /jobs/:id.
type Job struct {
	JobID         string            `json:"job_id"`
	Status        string            `json:"status"`
	QueuePosition *int              `json:"queue_position,omitempty"`
	Translations  map[string]string `json:"translations,omitempty"`
	Usage         *TranslateUsage   `json:"usage,omitempty"`
	Error         string            `json:"error,omitempty"`
	Message       string            `json:"message,omitempty"`
	CreatedAt     string            `json:"created_at,omitempty"`
	UpdatedAt     string            `json:"updated_at,omitempty"`
	CompletedAt   *string           `json:"completed_at,omitempty"`
}

// CreateJobParams is the body for POST /jobs.
type CreateJobParams struct {
	Content string   `json:"content"`
	Targets []string `json:"targets"`
	Format  string   `json:"format,omitempty"`
	Source  string   `json:"source,omitempty"`
	Model   string   `json:"model,omitempty"`
}

// JobsTranslateParams submits a job and polls until completion.
type JobsTranslateParams struct {
	TranslateParams
	// PollInterval is the delay between polls. Zero means 5s.
	PollInterval time.Duration `json:"-"`
	// Timeout is the total wall-clock budget for polling. Zero means 20m.
	Timeout time.Duration `json:"-"`
	// OnProgress is called with queue position while pending/processing when the API returns a position.
	OnProgress func(queuePosition *int) `json:"-"`
}

// HealthResponse is returned by GET /health.
type HealthResponse struct {
	Status    string `json:"status"`
	Timestamp string `json:"timestamp"`
}

// LanguageEntry is one language in GET /languages.
type LanguageEntry struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

// LanguagesResponse is returned by GET /languages.
type LanguagesResponse struct {
	Languages []LanguageEntry `json:"languages"`
}

// UsageResponse is returned by GET /usage.
type UsageResponse struct {
	Usage struct {
		PeriodStart       string `json:"period_start"`
		PeriodEnd         string `json:"period_end"`
		TranslationsUsed  int    `json:"translations_used"`
		TranslationsLimit *int   `json:"translations_limit"`
		TokensUsed        int    `json:"tokens_used"`
		TokensLimit       *int   `json:"tokens_limit"`
	} `json:"usage"`
}
