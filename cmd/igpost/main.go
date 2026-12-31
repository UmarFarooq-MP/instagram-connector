// Command igpost publishes one post to an Instagram account.
//
// Dry run is the default. Nothing is sent unless -confirm is passed.
//
//	export IG_USER_ID=...        # Instagram account ID (not the username)
//	export IG_ACCESS_TOKEN=...   # from your own Meta developer app
//	igpost -kind image -url https://example.com/post.jpg -caption "Text"
//	igpost -kind image -url https://example.com/post.jpg -caption "Text" -confirm
package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"github.com/UmarFarooq-MP/instagram-connector/internal/instagram"
)

func main() {
	kind := flag.String("kind", "image", "image or video (video is published as a Reel)")
	mediaURL := flag.String("url", "", "public https URL of the media file")
	caption := flag.String("caption", "", "post caption")
	confirm := flag.Bool("confirm", false, "actually publish; without this the command is a dry run")
	flag.Parse()

	userID := os.Getenv("IG_USER_ID")
	token := os.Getenv("IG_ACCESS_TOKEN")
	if userID == "" || token == "" {
		fmt.Fprintln(os.Stderr, "set IG_USER_ID and IG_ACCESS_TOKEN in the environment")
		os.Exit(2)
	}

	post := instagram.Post{
		Kind:    instagram.MediaKind(*kind),
		URL:     *mediaURL,
		Caption: *caption,
	}
	client := instagram.NewClient(userID, token)

	endpoint, form, err := client.Plan(post)
	if err != nil {
		fmt.Fprintln(os.Stderr, "invalid post:", err)
		os.Exit(2)
	}

	if !*confirm {
		fmt.Println("DRY RUN, nothing was sent.")
		fmt.Println("Would POST to:", endpoint)
		for k, v := range form {
			fmt.Printf("  %s = %s\n", k, v[0])
		}
		fmt.Println("Add -confirm to publish this post.")
		return
	}

	id, err := client.Publish(context.Background(), post)
	if err != nil {
		fmt.Fprintln(os.Stderr, "publish failed:", err)
		os.Exit(1)
	}
	fmt.Println("Published. Media ID:", id)
}
