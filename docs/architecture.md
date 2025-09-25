# Architecture

ASCII diagram (local-first):

[simulator] -> [ingestion (HTTP)] -> NATS -> [processor] -> [store (Postgres/DynamoDB)]
                                                   -> [api (SSE/REST)]
                                                   -> [analytics (batch)]
Observability: Prometheus, Jaeger, Grafana
Security: Auth service issues JWTs for demo flows

