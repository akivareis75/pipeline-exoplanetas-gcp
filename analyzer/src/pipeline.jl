module Pipeline

using JSON
using HTTP
using ..MathCore

"""
Executa a lógica de análise matemática pesada.
"""
function run_analysis(storage_path::String)
    println("[Julia Engine] Processando arquivo: ", storage_path)
    estimated_params = MathCore.fit_transit_curve()
    println("[Julia Engine] Ajuste concluído. Parâmetros: ", estimated_params)
    return estimated_params
end

"""
Servidor HTTP para escutar o Push Subscription do GCP Pub/Sub.
"""
function start_listener(port=8080)
    println("[Julia Engine] Servidor escutando na porta $port...")
    
    HTTP.serve(port) do request::HTTP.Request
        try
            # O GCP envia o dado codificado em Base64 dentro de uma estrutura JSON
            body = JSON.parse(String(request.body))
            # Extraindo o payload enviado pelo Rust (via tópico Pub/Sub)
            message_data = body["message"]["data"]
            
            # Aqui você decodificaria o Base64 se necessário
            println("[Julia Engine] Gatilho recebido via Pub/Sub.")
            
            # Executa a análise
            run_analysis("path_from_pubsub_event")
            
            return HTTP.Response(200, "Análise concluída com sucesso")
        catch e
            println("[Julia Engine] Erro ao processar gatilho: ", e)
            return HTTP.Response(400, "Erro ao processar request")
        end
    end
end

end # module Pipeline