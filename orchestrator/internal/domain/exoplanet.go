package domain

import "context"

type DatasetPayload struct {
	ID          string `json:"id"`
	StarName    string `json:"star_name"`
	Telescope   string `json:"telescope"`
	StoragePath string `json:"storage_path"`
}

type OrchestratorService interface {
	ProcessNewDataset(ctx context.Context, dataset DatasetPayload) error
}

type QueueRepository interface {
	PublishDatasetEvent(ctx context.Context, dataset DatasetPayload) error
}
