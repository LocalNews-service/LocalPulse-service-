package modclient

import (
	"context"
	"net/http"
	"net/url"

	"github.com/localpulse/service/internal/httpx"
	"github.com/localpulse/service/internal/model"
)

type Client struct {
	http *httpx.Client
}

func New(baseURL string) *Client {
	return &Client{http: httpx.NewClient(baseURL)}
}

func (c *Client) Submissions(ctx context.Context, status string) ([]model.Submission, error) {
	path := "/editor/submissions"
	if status != "" {
		path += "?status=" + url.QueryEscape(status)
	}

	var submissions []model.Submission
	if err := c.http.Do(ctx, http.MethodGet, path, httpx.InternalHeaders{}, nil, &submissions); err != nil {
		return nil, err
	}
	return submissions, nil
}

func (c *Client) Submission(ctx context.Context, id string) (model.Submission, error) {
	var submission model.Submission
	if err := c.http.Do(ctx, http.MethodGet, "/editor/submissions/"+url.PathEscape(id), httpx.InternalHeaders{}, nil, &submission); err != nil {
		return model.Submission{}, err
	}
	return submission, nil
}

func (c *Client) PostDraft(ctx context.Context, id string) (model.PostDraftResponse, error) {
	var draft model.PostDraftResponse
	path := "/editor/submissions/" + url.PathEscape(id) + "/post-draft"
	if err := c.http.Do(ctx, http.MethodGet, path, httpx.InternalHeaders{}, nil, &draft); err != nil {
		return model.PostDraftResponse{}, err
	}
	return draft, nil
}

func (c *Client) Users(ctx context.Context) ([]model.EditorUser, error) {
	var users []model.EditorUser
	if err := c.http.Do(ctx, http.MethodGet, "/editor/users", httpx.InternalHeaders{}, nil, &users); err != nil {
		return nil, err
	}
	return users, nil
}

func (c *Client) Overview(ctx context.Context) (model.EditorOverview, error) {
	var overview model.EditorOverview
	if err := c.http.Do(ctx, http.MethodGet, "/editor/overview", httpx.InternalHeaders{}, nil, &overview); err != nil {
		return model.EditorOverview{}, err
	}
	return overview, nil
}

func (c *Client) Settings(ctx context.Context) (model.EditorSettings, error) {
	var settings model.EditorSettings
	if err := c.http.Do(ctx, http.MethodGet, "/editor/settings", httpx.InternalHeaders{}, nil, &settings); err != nil {
		return model.EditorSettings{}, err
	}
	return settings, nil
}

func (c *Client) UpdateSettings(ctx context.Context, payload any) (model.EditorSettings, error) {
	var settings model.EditorSettings
	if err := c.http.Do(ctx, http.MethodPatch, "/editor/settings", httpx.InternalHeaders{}, payload, &settings); err != nil {
		return model.EditorSettings{}, err
	}
	return settings, nil
}

func (c *Client) SubmissionsByUser(ctx context.Context, userID string) ([]model.Submission, error) {
	all, err := c.Submissions(ctx, "")
	if err != nil {
		return nil, err
	}
	owned := make([]model.Submission, 0, 8)
	for _, submission := range all {
		if submission.UserID == userID {
			owned = append(owned, submission)
		}
	}
	return owned, nil
}
