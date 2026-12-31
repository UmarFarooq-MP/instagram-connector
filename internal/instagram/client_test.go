package instagram

import (
	"strings"
	"testing"
)

func TestPlanImage(t *testing.T) {
	c := NewClient("123", "secret")
	endpoint, form, err := c.Plan(Post{Kind: Image, URL: "https://example.com/a.jpg", Caption: "Hallo"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(endpoint, "/123/media") {
		t.Errorf("endpoint = %s", endpoint)
	}
	if form.Get("image_url") != "https://example.com/a.jpg" || form.Get("caption") != "Hallo" {
		t.Errorf("form = %v", form)
	}
	if form.Get("access_token") != "" {
		t.Error("Plan must not include the access token")
	}
}

func TestPlanVideoIsReel(t *testing.T) {
	c := NewClient("123", "secret")
	_, form, err := c.Plan(Post{Kind: Video, URL: "https://example.com/v.mp4"})
	if err != nil {
		t.Fatal(err)
	}
	if form.Get("media_type") != "REELS" || form.Get("video_url") == "" {
		t.Errorf("form = %v", form)
	}
}

func TestRejectsHTTP(t *testing.T) {
	c := NewClient("123", "secret")
	if _, _, err := c.Plan(Post{Kind: Image, URL: "http://example.com/a.jpg"}); err == nil {
		t.Error("expected error for non-https URL")
	}
}

func TestRejectsLongCaption(t *testing.T) {
	c := NewClient("123", "secret")
	long := strings.Repeat("a", 2201)
	if _, _, err := c.Plan(Post{Kind: Image, URL: "https://example.com/a.jpg", Caption: long}); err == nil {
		t.Error("expected error for caption over 2200 characters")
	}
}
