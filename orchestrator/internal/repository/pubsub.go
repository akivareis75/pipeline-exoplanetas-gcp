package repository

import (
	"context"
	"encoding/json"
	"fmt"

	"cloud.google.com/go/pubsub"
	"orchestrator/internal/domain"
)

type PubSubRepository struct {
	client  *pubsub.Client
	topicID string
}

func NewPubSubRepository(client *pubsub.Client, topicID string) *PubSubRepository {
	return &PubSubRepository{
		client:  client,
		topicID: topicID,
	}
}

func (r *PubSubRepository) PublishDatasetEvent(ctx context.Context, dataset domain.DatasetPayload) error {
	topic := r.client.Topic(r.topicID)

	data, err := json.Marshal(dataset)
	if err != nil {
		return fmt.Errorf("falha ao serializar payload: %w", err)
	}

	result := topic.Publish(ctx, &pubsub.Message{
		Data: data,
		Attributes: map[string]string{
			"source":    "go-orchestrator",
			"telescope": dataset.Telescope,
		},
	})

	_, err = result.Get(ctx)
	if err != nil {
		return fmt.Errorf("falha ao publicar mensagem no Pub/Sub: %w", err)
	}

	return nil
}
