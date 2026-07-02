package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"cloud.google.com/go/pubsub"
	"orchestrator/internal/handler"
	"orchestrator/internal/repository"
	"orchestrator/internal/service"
)

func main() {
	ctx := context.Background()

	gcpProjectID := os.Getenv("GCP_PROJECT_ID")
	pubSubTopic := os.Getenv("GCP_PUBSUB_TOPIC")
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	if gcpProjectID == "" || pubSubTopic == "" {
		log.Fatal("Variáveis GCP_PROJECT_ID e GCP_PUBSUB_TOPIC devem estar configuradas")
	}

	pubsubClient, err := pubsub.NewClient(ctx, gcpProjectID)
	if err != nil {
		log.Fatalf("Falha ao criar cliente do Pub/Sub: %v", err)
	}
	defer pubsubClient.Close()

	queueRepo := repository.NewPubSubRepository(pubsubClient, pubSubTopic)
	orchestratorService := service.NewOrchestrator(queueRepo)
	httpHandler := handler.NewHTTPHandler(orchestratorService)

	mux := http.NewServeMux()
	mux.HandleFunc("/v1/datasets/ingest", httpHandler.HandleIngest)

	log.Printf("Serviço Orquestrador Go rodando com sucesso na porta %s...", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatalf("Erro crítico ao rodar servidor HTTP: %v", err)
	}
}
