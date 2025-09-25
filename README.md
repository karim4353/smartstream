# 🌩️ Smart Cloud-Native Microservice Platform — Starter

<div align="center">

![Go Version](https://img.shields.io/badge/Go-1.20+-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![Docker](https://img.shields.io/badge/Docker-2496ED?style=for-the-badge&logo=docker&logoColor=white)
![React](https://img.shields.io/badge/React-20232A?style=for-the-badge&logo=react&logoColor=61DAFB)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-316192?style=for-the-badge&logo=postgresql&logoColor=white)
![Prometheus](https://img.shields.io/badge/Prometheus-E6522C?style=for-the-badge&logo=prometheus&logoColor=white)
![License](https://img.shields.io/badge/License-MIT-yellow.svg?style=for-the-badge)

**A production-ready, cloud-native microservice platform starter for real-time data analytics** 🚀

[🏠 Repository](https://github.com/karim4353/smartstream) • [📖 Documentation](#documentation) • [🚀 Quick Start](#quickstart) • [🏗️ Architecture](#architecture)

</div>

---

## 🔒 Privacy & Data Notice

> **⚠️ IMPORTANT:** This repository uses **only synthetic sample data** (see `data/`). No real user data or PII is included. Do **not** put real credentials in the repo. Use `$[PLACEHOLDER]` tokens for secrets, API keys, and cloud account IDs. See `docs/security.md` for guidance and production hardening recommendations.

---

## 🎯 Elevator Pitch

A compact, **local-first** microservice demo built with **Go + Docker Compose + React** that demonstrates:

- 📡 **Real-time ingestion** with message brokers
- ⚡ **Stream processing** with enrichment & aggregation
- 🗄️ **Multi-storage** (Postgres + DynamoDB patterns)
- 📊 **Live dashboard** with WebSocket streaming
- 🔍 **Full observability** (metrics, tracing, logging)

Perfect as a **starter/MVP** for building real-time analytics platforms that can scale to cloud-managed services (Kinesis, DynamoDB, Aurora, ECS/EKS).

---

## 📦 What's Inside

<table>
<tr>
<td width="50%">

### 🛠️ **Core Services (Go)**
- 📥 **ingestion** - HTTP event collector
- ⚙️ **processor** - Stream processing engine  
- 💾 **store** - Storage abstraction layer
- 🔌 **api** - REST & SSE endpoints
- 🔐 **auth** - JWT authentication
- 📈 **analytics** - Batch analytics jobs
- 👷 **worker** - Async task processor

</td>
<td width="50%">

### 🏗️ **Infrastructure**
- 🐳 **Docker Compose** local stack
- 📨 **NATS** message broker
- 🐘 **PostgreSQL** analytics store
- 🗃️ **DynamoDB Local** fast lookups
- 🔍 **Jaeger** distributed tracing
- 📊 **Prometheus + Grafana** monitoring

</td>
</tr>
</table>

### 🎨 **Frontend & Tools**
- ⚛️ **React + TypeScript** live dashboard
- 🎲 **Event simulator** with configurable load
- 🧪 **Load testing** with performance metrics
- 🔄 **CI/CD** GitHub Actions workflows
- ☁️ **Terraform** cloud deployment examples

---

## 🚀 Quickstart

### 📋 Prerequisites

```bash
# Required
Docker & Docker Compose (v2 recommended)
Go 1.20+ (for local builds)
Node 18+ (for frontend dev server)
```

### ⚡ 5-Minute Demo

```bash
# 1️⃣ Download and extract
unzip smart-cloud-analytics-starter.zip -d smart-cloud-analytics-starter
cd smart-cloud-analytics-starter

# 2️⃣ Launch the demo
chmod +x tools/run_demo.sh
./tools/run_demo.sh

# 3️⃣ Open your browser
open http://localhost:3000  # Dashboard
open http://localhost:8080  # API
```

### 🌐 Access Points

| Service | URL | Description |
|---------|-----|-------------|
| 📊 **Dashboard** | http://localhost:3000 | Live event streaming UI |
| 🔌 **API** | http://localhost:8080 | REST & SSE endpoints |
| 🔍 **Jaeger** | http://localhost:16686 | Distributed tracing |
| 📈 **Prometheus** | http://localhost:9090 | Metrics & monitoring |
| 📊 **Grafana** | http://localhost:3001 | Dashboards & alerts |

### ✅ Verify Installation

```bash
# 🧪 Run unit tests
go test ./...

# 🔄 Integration tests
./tests/integration/run_smoke.sh

# 🚀 Load testing
./tools/load_test.sh --rps 100 --duration 60

# 🛑 Shutdown
docker-compose down
```

---

## 🏗️ Architecture

```
┌─────────────┐    ┌──────────────┐    ┌─────────────┐
│  📱 Clients │    │  🎲 Simulator │    │  📊 Dashboard│
│   (Mobile)  │    │   (Events)   │    │   (React)   │
└─────┬───────┘    └──────┬───────┘    └─────┬───────┘
      │                   │                  │
      │            HTTP POST /ingest         │  SSE /api/stream
      │                   │                  │
      └───────────────────▼──────────────────┘
                   ┌──────────────┐
                   │ 📥 ingestion │
                   │   service    │
                   └──────┬───────┘
                          │ NATS publish
                          ▼
              ┌──────────────────────────┐
              │     📨 NATS Broker      │
              │    (Message Queue)      │
              └──────┬───────────────────┘
                     │ subscribe
                     ▼
              ┌──────────────┐     ┌─────────────┐
              │ ⚙️ processor │────▶│ 💾 store   │
              │   service    │     │  service   │
              └──────────────┘     └─────┬───────┘
                     │                   │
                     │ enrich &          │ write
                     │ aggregate         ▼
                     ▼            ┌─────────────────┐
              ┌──────────────┐    │  🗄️ Storage    │
              │ 🔌 api       │    │ ├─🐘 Postgres  │
              │   service    │◀───│ └─🗃️ DynamoDB │
              └──────┬───────┘    └─────────────────┘
                     │
                     ▼
              ┌──────────────┐
              │ 🔐 auth      │
              │   service    │
              └──────────────┘

         Observability Layer 🔍
    ┌─────────────────────────────────┐
    │  📊 Prometheus  📈 Grafana     │
    │  🔍 Jaeger     📝 Logs        │
    └─────────────────────────────────┘
```

### 🎯 Service Responsibilities

| Service | Icon | Purpose | Endpoints |
|---------|------|---------|-----------|
| **ingestion** | 📥 | HTTP event collector & broker publisher | `POST /ingest`, `GET /health` |
| **processor** | ⚙️ | Stream processing, enrichment, aggregation | Background consumer |
| **store** | 💾 | Storage abstraction (Postgres/DynamoDB) | `POST /write`, `GET /read` |
| **api** | 🔌 | REST API & SSE streaming for dashboard | `GET /api/metrics`, `/api/stream` |
| **auth** | 🔐 | JWT token issuer (dev-mode) | `POST /token`, `GET /validate` |
| **analytics** | 📈 | Batch analytics & reporting | Background jobs |
| **worker** | 👷 | Async tasks & dead letter processing | Background processing |

---

## 🔐 Security & Secrets

> **🛡️ Security First**: This repository contains NO real secrets!

### 🚨 Development Mode
- 🔧 Simple JWT signing (dev-only)
- 🔑 `$[PLACEHOLDER]` tokens for all secrets
- 📝 Clear security TODO markers in code

### 🏭 Production Requirements
- 🔒 **AWS Secrets Manager** for credential management
- 🔄 **Key rotation** policies
- 🔐 **mTLS** between services
- 🛡️ **VPC** private subnets
- 📋 **IAM** least-privilege roles

📖 **See** `docs/security.md` for complete hardening checklist

---

## 📊 Observability

### 📈 Metrics & Monitoring
```bash
# Each service exposes:
GET /metrics     # 📊 Prometheus format
GET /health      # ✅ Health check
GET /ready       # 🚀 Readiness probe
```

### 🔍 Distributed Tracing
- 🎯 **OpenTelemetry** SDK integration
- 🔗 **Trace propagation** across services
- 🎨 **Jaeger UI** for visualization

### 📝 Structured Logging
- 📋 **JSON format** to stdout
- 🏷️ **Correlation IDs** for request tracking
- 📊 **Log levels** with contextual metadata

---

## 🔄 CI/CD Pipeline

### 🧪 Continuous Integration (`.github/workflows/ci.yml`)
```yaml
✅ go fmt & go vet
✅ golangci-lint
✅ Unit tests (go test ./...)
✅ Docker image builds
✅ Integration smoke tests
```

### 🚀 Continuous Deployment (`.github/workflows/cd.yml`)
```yaml
📦 Build & push Docker images
☁️ Optional Terraform deploy
🔧 Environment promotion
```

---

## ☁️ Cloud Deployment

### 🏗️ Infrastructure as Code
```bash
cd infra/terraform/
terraform init
terraform plan -var 'aws_account=$[PLACEHOLDER]'
terraform apply
```

### 🗺️ AWS Service Mapping
| Local Component | AWS Service | Purpose |
|----------------|-------------|---------|
| 📨 NATS | 🌊 Kinesis / SQS | Message streaming |
| 🐘 Postgres | 🗄️ Aurora Serverless | Analytics storage |
| 🗃️ DynamoDB Local | ⚡ DynamoDB | Fast key-value lookups |
| 🐳 Docker Compose | 🚀 ECS Fargate / EKS | Container orchestration |
| 🔍 Jaeger | ☁️ X-Ray | Distributed tracing |

> **💰 COST WARNING**: Cloud resources may incur charges. Review `docs/cost_estimate.md` before deployment.

---

## 🧪 Testing Strategy

### 🎯 Test Types
```bash
# 🔬 Unit Tests (Fast)
go test ./... -short

# 🔄 Integration Tests (Medium)  
./tests/integration/run_smoke.sh

# 🚀 Load Tests (Heavy)
./tools/load_test.sh --rps 500 --duration 120
```

### 📊 Test Coverage
- ✅ **Unit tests** for business logic
- 🔄 **Integration tests** for service communication  
- 🚀 **Load tests** for performance validation
- 💨 **Smoke tests** for deployment verification

---

## 🛠️ Development Setup

### 🚀 Local Development
```bash
# 1️⃣ Start dependencies only
docker-compose up -d postgres nats jaeger prometheus grafana

# 2️⃣ Run services locally (hot reload)
cd services/ingestion && go run cmd/main.go
cd services/processor && go run cmd/main.go
# ... repeat for other services

# 3️⃣ Start frontend dev server
cd frontend && npm install && npm start
```

### 🔧 Configuration
All services use environment variables:
```bash
# Copy and customize
cp .env.example .env
# Edit with your $[PLACEHOLDER] values
```

---

## 📁 Key Files & Directories

```
📂 smart-cloud-analytics-starter/
├── 📄 README.md                    # This file
├── 📄 LICENSE                      # MIT License (Skander A.)
├── 🐳 docker-compose.yml           # Local stack definition
├── 📂 services/                    # Go microservices
│   ├── 📥 ingestion/               # Event collection service
│   ├── ⚙️ processor/               # Stream processing service
│   ├── 💾 store/                   # Storage abstraction service
│   ├── 🔌 api/                     # REST API service
│   ├── 🔐 auth/                    # Authentication service
│   ├── 📈 analytics/               # Batch analytics service
│   └── 👷 worker/                  # Background worker service
├── 📂 frontend/                    # React dashboard
├── 📂 simulator/                   # Event generator
├── 📂 tools/                       # Demo & testing scripts
├── 📂 observability/               # Monitoring configurations
├── 📂 infra/terraform/             # Cloud infrastructure (example)
├── 📂 tests/                       # Test suites
├── 📂 docs/                        # Documentation
└── 📂 data/                        # Sample datasets
```

---

## 🎓 Learning Resources

### 📚 Architecture Patterns
- 🏗️ **Microservices**: Domain-driven service boundaries
- 📡 **Event-driven**: Async messaging with NATS/Kafka
- 🔄 **CQRS**: Command Query Responsibility Segregation
- 📊 **Event Sourcing**: Immutable event logs

### 🛠️ Technology Stack
- 🟢 **Go**: High-performance backend services
- ⚛️ **React**: Interactive frontend dashboard  
- 🐳 **Docker**: Containerization & deployment
- ☁️ **AWS**: Managed cloud services

---

## ⚠️ Known Limitations & TODOs

### 🔒 Security
- [ ] 🔐 Production OAuth2/OIDC integration
- [ ] 🔄 Key rotation automation
- [ ] 🛡️ mTLS between services
- [ ] 📋 RBAC implementation

### 📈 Scalability  
- [ ] 🔄 Horizontal auto-scaling
- [ ] ⚡ Circuit breaker patterns
- [ ] 📦 Dead letter queue handling
- [ ] 🗄️ Database sharding strategies

### 🔍 Observability
- [ ] 📊 Custom business metrics
- [ ] 🚨 SLO-based alerting  
- [ ] 📈 Performance baselines
- [ ] 🔗 Full trace instrumentation

---

## 🤝 Contributing

We welcome contributions! Please see our contributing guidelines:

1. 🍴 Fork the repository
2. 🌿 Create a feature branch (`git checkout -b feature/amazing-feature`)
3. ✨ Make your changes
4. 🧪 Add tests for new functionality
5. ✅ Ensure all tests pass
6. 📝 Update documentation
7. 🚀 Submit a pull request

---

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

**Copyright (c) 2025 Skander A.**

---

## 🆘 Support & Community

- 📖 **Documentation**: [docs/](docs/)
- 🐛 **Issues**: [GitHub Issues](https://github.com/karim4353/smartstream/issues)
- 💬 **Discussions**: [GitHub Discussions](https://github.com/karim4353/smartstream/discussions)

---

<div align="center">

**⭐ Star this repo if you find it helpful! ⭐**

Built with ❤️ by [Skander A.](https://github.com/karim4353)

</div>

