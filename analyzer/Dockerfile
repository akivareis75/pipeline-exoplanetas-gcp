FROM julia:1.10-alpine AS builder

WORKDIR /app

# Copia dependências e pré-compila os pacotes
COPY Project.toml .
RUN julia -e 'using Pkg; Pkg.activate("."); Pkg.instantiate(); Pkg.precompile()'

# Copia o código fonte dos módulos
COPY src/ ./src/
COPY run.sh .

RUN chmod +x run.sh

# Executa o pipeline de análise
CMD ["./run.sh"]