mod models;
mod physics;
mod pipeline;

use google_cloud_default::WithAuthExt;
use google_cloud_pubsub::client::{Client, ClientConfig};
use google_cloud_pubsub::subscription::Subscription;
use futures::StreamExt;
use std::env;

#[tokio::main]
async fn main() -> Result<(), Box<dyn std::error::Error>> {
    env_logger::init();

    let project_id = env::var("GCP_PROJECT_ID").expect("GCP_PROJECT_ID não definido");
    let sub_id = env::var("GCP_PUBSUB_SUBSCRIPTION").expect("GCP_PUBSUB_SUBSCRIPTION não definido");

    log::info!("Iniciando worker Rust de Astroinformática no projeto {}", project_id);

    // Autenticação automática via Application Default Credentials (ADC) do GCP
    let config = ClientConfig::default().with_auth().await?;
    let client = Client::new(config).await?;

    let subscription = client.subscription(&sub_id);
    
    // Configura um pull stream contínuo
    let mut stream = subscription.subscribe(None).await?;
    log::info!("Escutando mensagens na assinatura: {}...", sub_id);

    while let Some(message) = stream.next().await {
        let msg = message.message.clone();
        let data_str = String::from_utf8_lossy(&msg.data);

        match serde_json::from_str::<models::DatasetPayload>(&data_str) {
            Ok(payload) => {
                // Inicia o processamento pesado de forma assíncrona, sem bloquear a fila
                match pipeline::process_dataset(payload).await {
                    Ok(_) => {
                        let _ = message.ack().await; // Confirma sucesso ao GCP
                        log::info!("Mensagem ACKed com sucesso.");
                    }
                    Err(e) => {
                        log::error!("Falha no pipeline: {}", e);
                        let _ = message.nack().await; // Devolve para a fila em caso de erro
                    }
                }
            }
            Err(e) => {
                log::error!("Erro ao fazer parse da mensagem JSON: {}", e);
                let _ = message.ack().await; // Descarta mensagens malformadas
            }
        }
    }

    Ok(())
}