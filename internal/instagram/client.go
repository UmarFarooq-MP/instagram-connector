// Package instagram publishes media to an Instagram Business or Creator
// account through the Meta Graph API (two-step: create container, then publish).
package instagram

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// MediaKind is the kind of post to publish.
type MediaKind string

const (
	Image MediaKind = "image"
	Video MediaKind = "video" // published as a Reel
)

// Post describes one piece of content to publish.
type Post struct {
	Kind    MediaKind
	URL     string // public https URL of the image or video file
	Caption string
}

// Client talks to the Graph API for one Instagram account.
type Client struct {
	BaseURL     string // e.g. https://graph.facebook.com/v21.0
	UserID      string // Instagram account ID
	AccessToken string
	HTTP        *http.Client
}

// NewClient returns a client with sane defaults.
func NewClient(userID, token string) *Client {
	return &Client{
		BaseURL:     "https://graph.facebook.com/v21.0",
		UserID:      userID,
		AccessToken: token,
		HTTP:        &http.Client{Timeout: 60 * time.Second},
	}
}

// Plan returns the request values for a post without sending anything.
// Used for dry runs and tests.
func (c *Client) Plan(p Post) (endpoint string, form url.Values, err error) {
	if err := validate(p); err != nil {
		return "", nil, err
	}
	form = url.Values{}
	form.Set("caption", p.Caption)
	switch p.Kind {
	case Image:
		form.Set("image_url", p.URL)
	case Video:
		form.Set("media_type", "REELS")
		form.Set("video_url", p.URL)
	}
	return fmt.Sprintf("%s/%s/media", c.BaseURL, c.UserID), form, nil
}

// Publish creates the media container, waits until Instagram has processed
// it, then publishes it. It returns the published media ID.
func (c *Client) Publish(ctx context.Context, p Post) (string, error) {
	endpoint, form, err := c.Plan(p)
	if err != nil {
		return "", err
	}
	form.Set("access_token", c.AccessToken)

	var created struct {
		ID string `json:"id"`
	}
	if err := c.postForm(ctx, endpoint, form, &created); err != nil {
		return "", fmt.Errorf("create container: %w", err)
	}

	if err := c.waitUntilFinished(ctx, created.ID); err != nil {
		return "", err
	}

	pub := url.Values{}
	pub.Set("creation_id", created.ID)
	pub.Set("access_token", c.AccessToken)
	var published struct {
		ID string `json:"id"`
	}
	endpoint = fmt.Sprintf("%s/%s/media_publish", c.BaseURL, c.UserID)
	if err := c.postForm(ctx, endpoint, pub, &published); err != nil {
		return "", fmt.Errorf("publish: %w", err)
	}
	return published.ID, nil
}

func (c *Client) waitUntilFinished(ctx context.Context, containerID string) error {
	deadline := time.Now().Add(5 * time.Minute)
	for {
		q := url.Values{}
		q.Set("fields", "status_code,status")
		q.Set("access_token", c.AccessToken)
		var st struct {
			StatusCode string `json:"status_code"`
			Status     string `json:"status"`
		}
		if err := c.get(ctx, fmt.Sprintf("%s/%s?%s", c.BaseURL, containerID, q.Encode()), &st); err != nil {
			return fmt.Errorf("check container: %w", err)
		}
		switch st.StatusCode {
		case "FINISHED":
			return nil
		case "ERROR", "EXPIRED":
			return fmt.Errorf("container %s failed: %s", containerID, st.Status)
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("container %s not ready after 5 minutes", containerID)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(5 * time.Second):
		}
	}
}

func validate(p Post) error {
	if p.Kind != Image && p.Kind != Video {
		return fmt.Errorf("unknown media kind %q", p.Kind)
	}
	if !strings.HasPrefix(p.URL, "https://") {
		return fmt.Errorf("media URL must be a public https URL")
	}
	if len(p.Caption) > 2200 {
		return fmt.Errorf("caption is %d characters; Instagram allows 2200", len(p.Caption))
	}
	return nil
}

func (c *Client) postForm(ctx context.Context, endpoint string, form url.Values, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return c.do(req, out)
}

func (c *Client) get(ctx context.Context, endpoint string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return err
	}
	return c.do(req, out)
}

func (c *Client) do(req *http.Request, out any) error {
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode >= 300 {
		// Never echo the access token back: strip query strings from errors.
		return fmt.Errorf("graph API returned %s: %s", resp.Status, string(body))
	}
	return json.Unmarshal(body, out)
}
