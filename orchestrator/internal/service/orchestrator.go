package service

import (
	"context"
	"errors"
	"log"

	"orchestrator/internal/domain"
)

type Orchestrator struct {
	queueRepo domain.QueueRepository
}

func NewOrchestrator(qr domain.QueueRepository) *Orchestrator {
	return &Orchestrator{queueRepo: qr}
}

func (s *Orchestrator) ProcessNewDataset(ctx context.Context, dataset domain.DatasetPayload) error {
	if dataset.StoragePath == "" || dataset.StarName == "" {
		return errors.New("metadados obrigatórios ausentes")
	}

	log.Printf("[Orquestrador] Iniciando pipeline para estrela: %s via arquivo %s", dataset.StarName, dataset.StoragePath)

	err := s.queueRepo.PublishDatasetEvent(ctx, dataset)
	if err != nil {
		return err
	}

	log.Printf("[Orquestrador] Evento de processamento enviado com sucesso para o Pub/Sub")
	return nil
}
