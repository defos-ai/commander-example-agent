package exampleagent_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"

	exampleagent "github.com/defos-ai/commander-example-agent"
	"github.com/defos-ai/commander-example-agent/actions"
	"github.com/defos-ai/commander/framework/agent"
	"github.com/defos-ai/commander/framework/agent/action"
	fsartifacts "github.com/defos-ai/commander/providers/fs/artifacts"
)

func TestHNFetchReportsEachStory(t *testing.T) {
	store, err := fsartifacts.NewArtifactFileFsStore(t.TempDir())
	mustHN(t, err)
	instance, err := exampleagent.NewAgent(agent.AgentConfig{ArtifactFileStore: store})
	mustHN(t, err)
	fetch, err := actions.NewFetchHNStories(hnTwoStories(t))
	mustHN(t, err)
	discover(t, fetch)
	sent := &hnMessages{}

	result, err := fetch.Run(action.WithOutbound(t.Context(), sent), hnJSON(t, actions.HNFetchInput{Feed: "top", Limit: 2, Topics: []string{}}))
	mustHN(t, err)

	var batch actions.HNStoryBatch
	mustHN(t, json.Unmarshal(result.Output, &batch))
	if len(sent.messages) != 2 || len(batch.Stories) != 2 {
		t.Fatalf("expected one message for each story: %+v", sent.messages)
	}
	for index, message := range sent.messages {
		var story actions.HNStory
		mustHN(t, json.Unmarshal(message.Data, &story))
		if story != batch.Stories[index] || message.ObservedAt.IsZero() {
			t.Fatalf("message lost its story or time: %+v", message)
		}
		if !slices.Contains(instance.Describe().MessageTypes, message.Type) {
			t.Fatalf("agent does not declare %s", message.Type)
		}
	}
}

func TestHNFetchStopsWhenAMessageIsRefused(t *testing.T) {
	fetch, err := actions.NewFetchHNStories(hnTwoStories(t))
	mustHN(t, err)
	discover(t, fetch)
	input := hnJSON(t, actions.HNFetchInput{Feed: "top", Limit: 2, Topics: []string{}})

	refused, refusedErr := fetch.Run(action.WithOutbound(t.Context(), &hnMessages{failure: action.ErrOutboundRejected}), input)
	unavailable, unavailableErr := fetch.Run(action.WithOutbound(t.Context(), &hnMessages{failure: action.ErrOutboundUnavailable}), input)

	if !errors.Is(refusedErr, action.ErrOutboundRejected) || !hnEmpty(refused) {
		t.Fatalf("a refused message was ignored: %v", refusedErr)
	}
	if unavailableErr != nil || len(unavailable.NextActions) != 1 {
		t.Fatalf("a controller without messages stopped the action: %v", unavailableErr)
	}
}

func hnTwoStories(t *testing.T) *http.Client {
	t.Helper()
	return hnHTTP(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "stories.json") {
			_, _ = fmt.Fprint(w, `[1,2]`)
			return
		}
		id := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/v0/item/"), ".json")
		_, _ = fmt.Fprintf(w, `{"id":%s,"type":"story","title":"Story %s","score":%s}`, id, id, id)
	}))
}

type hnMessages struct {
	messages []action.OutboundMessage
	failure  error
}

func (m *hnMessages) SendMessage(_ context.Context, message action.OutboundMessage) error {
	if m.failure != nil {
		return m.failure
	}
	m.messages = append(m.messages, message)
	return nil
}
