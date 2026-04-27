package polylingo

import (
	"context"
	"net/http"
	"net/url"
	"time"
)

// JobsClient exposes async job endpoints.
type JobsClient struct {
	api *apiClient
}

// Create enqueues a translation job (POST /jobs, 202).
func (j *JobsClient) Create(ctx context.Context, p CreateJobParams) (*Job, error) {
	var out Job
	err := j.api.doJSON(ctx, http.MethodPost, "/jobs", p, http.StatusAccepted, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// Get returns job status (GET /jobs/:id).
func (j *JobsClient) Get(ctx context.Context, jobID string) (*Job, error) {
	var out Job
	path := "/jobs/" + url.PathEscape(jobID)
	err := j.api.doJSON(ctx, http.MethodGet, path, nil, http.StatusOK, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// Translate creates a job and polls until it completes, fails, or times out.
func (j *JobsClient) Translate(ctx context.Context, p JobsTranslateParams) (*TranslateResult, error) {
	poll := p.PollInterval
	if poll <= 0 {
		poll = 5 * time.Second
	}
	deadlineDur := p.Timeout
	if deadlineDur <= 0 {
		deadlineDur = 20 * time.Minute
	}

	job, err := j.Create(ctx, CreateJobParams{
		Content: p.Content,
		Targets: p.Targets,
		Format:  p.Format,
		Source:  p.Source,
		Model:   p.Model,
	})
	if err != nil {
		return nil, err
	}
	if job == nil || job.JobID == "" {
		return nil, &JobFailedError{
			PolyLingoError: PolyLingoError{
				Status:  500,
				Code:    "invalid_response",
				Message: "Job create response missing job_id",
			},
			JobID: "",
		}
	}
	jobID := job.JobID
	deadline := time.Now().Add(deadlineDur)

	for {
		if time.Now().After(deadline) {
			return nil, &JobFailedError{
				PolyLingoError: PolyLingoError{
					Status:  408,
					Code:    "timeout",
					Message: "Job polling exceeded the configured timeout",
				},
				JobID: jobID,
			}
		}

		st, err := j.Get(ctx, jobID)
		if err != nil {
			return nil, err
		}

		switch st.Status {
		case "completed":
			if st.Translations == nil || st.Usage == nil {
				return nil, &JobFailedError{
					PolyLingoError: PolyLingoError{
						Status:  500,
						Code:    "invalid_response",
						Message: "Job completed but translations or usage was missing",
					},
					JobID: jobID,
				}
			}
			return &TranslateResult{
				Translations: st.Translations,
				Usage:        *st.Usage,
			}, nil
		case "failed":
			code := st.Error
			if code == "" {
				code = "job_failed"
			}
			msg := st.Message
			if msg == "" && st.Error != "" {
				msg = st.Error
			}
			if msg == "" {
				msg = "Translation job failed"
			}
			return nil, &JobFailedError{
				PolyLingoError: PolyLingoError{
					Status:  200,
					Code:    code,
					Message: msg,
				},
				JobID: jobID,
			}
		default:
			if (st.Status == "pending" || st.Status == "processing") && p.OnProgress != nil {
				p.OnProgress(st.QueuePosition)
			}
		}

		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(poll):
		}
	}
}
