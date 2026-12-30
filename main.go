package main

import (
	"context"

	"github.com/aws/aws-lambda-go/lambda"
)

func handler(ctx context.Context) error {
	// Get all the channels I'm subscribed to
	// Divide them into music, podcast, and watchlist
	// For each channel, get all the video titles produced in the last 24 hours
	// Add them to their corresponding playlist
	// Handle special case: Second Wind
	
	return nil
}

func main() {
	lambda.Start(handler)
}
