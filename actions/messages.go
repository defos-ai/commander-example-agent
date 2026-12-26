package actions

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/defos-ai/commander/framework/agent/action"
)

// StoryObservedType reports one Hacker News story as soon as it was fetched.
const StoryObservedType = "story.observed/v1"

// MessageTypes lists every message that this package's actions send to systems
// outside Commander.
func MessageTypes() []string { return []string{StoryObservedType} }

// reportStories sends one message for each story. Without a task or a controller
// that accepts messages there is nothing to report to, and the action goes on.
func reportStories(ctx context.Context, stories []HNStory, observedAt time.Time) error {
	for _, story := range stories {
		data, err := json.Marshal(story)
		if err != nil {
			return err
		}
		err = action.SendMessage(ctx, action.OutboundMessage{Type: StoryObservedType, ObservedAt: observedAt, Data: data})
		if errors.Is(err, action.ErrOutboundUnavailable) {
			return nil
		}
		if err != nil {
			return err
		}
	}
	return nil
}
