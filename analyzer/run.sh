#!/bin/sh
# Script para rodar o projeto Julia carregando o módulo principal
julia --project=. -e 'using ExoplanetAnalyzer; Pipeline.run_pipeline()'