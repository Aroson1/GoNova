# GoNova – High Performance Load Balancer & API Gateway

**GoNova** is a pluggable, production-grade edge system for modern backend infrastructures. It combines high-performance load balancing, robust API gateway features — all written in **Go**. 

This is my submission for the Gofr Summer of Code 2025.

---

## Features

### Load Balancer Core

* **Protocol Support**: HTTP/1.1, HTTP/2, gRPC
* **Load Balancing Strategies**: Round Robin, Least Connections, EWMA (latency-aware), Random
* **High Throughput Design**: Handles 200k+ RPS and 100k concurrent connections with sub-ms latency
* **TLS Termination**: Secure traffic handling with TLS support and passthrough

### API Gateway Capabilities

* **Authentication**: JWT, OAuth2 (with optional Google/GitHub integration)
* **Rate Limiting**: Per-IP, per-user, and custom policies using Redis
* **Routing**: Path-based, header-based, and version-aware routing
* **Transformation**: Request and response mutation for headers and bodies
* **gRPC-REST Transcoding**: Bridge REST clients with gRPC services
* **Hot Reloadable Configurations**: YAML/JSON reloading with zero downtime
* **CORS & Header Management**: Full control over cross-origin requests

<!-- ### Asynchronous Messaging (New)

* **RabbitMQ Integration**: Publish traffic logs, internal events, and processing jobs to queues
* **Async Workflows**: Offload heavy or deferred work (e.g., analytics, ML inferences, audit logging)
* **Custom Consumers**: Plug custom Go-based workers for various backend needs -->

### Observability

* **Prometheus Metrics**: Real-time performance and error monitoring
* **Distributed Tracing**: OpenTelemetry support with Jaeger / Tempo
* **Structured Logging**: Integration with Zap/Zerolog and central logging systems (Loki-compatible)

### Ecosystem Integrations

* **Service Discovery**: Dynamic service registry support via Consul/etcd
* **Admin API**: Manage routes, TLS certs, rate limits, and config from a REST interface
* **Web Dashboard** *(optional)*: Monitor traffic, view metrics, and manage configs
* **Developer Portal** *(optional)*: View API docs and manage API keys via Swagger/OpenAPI

---

## Tech Stack

* **Language**: Go 1.22+
* **Core Libraries**: `net/http`, `grpc-go`, `gorilla/mux`, `go-redis`, `streadway/amqp`
* **Messaging**: RabbitMQ (via `amqp` client)
* **Observability**: Prometheus, Jaeger, OpenTelemetry
* **Service Discovery**: Consul, etcd
* **Frontend (optional)**: Vue or React for dashboard and developer portal

---

## Project Structure

```
gobalancer/
├── cmd/
├── internal/
│   ├── core/
│   ├── http/
│   ├── grpc/
│   ├── auth/
│   ├── ratelimit/
│   ├── config/
│   ├── discovery/
│   └── queueconsumers/      # Worker implementations (e.g., logging, analytics)
├── pkg/
├── api/
├── webui/
├── scripts/
├── Dockerfile
├── docker-compose.yml       # Includes Redis, Observability stack
└── README.md
```

---

## Development Milestones

| Week    | Goal                   | Description                                                    |
| ------- | ---------------------- | -------------------------------------------------------------- |
| Week 1  | Foundation             | Setup project structure, Go modules, config system, Docker     |
| Week 2  | Load Balancer Core     | Implement HTTP/gRPC balancing and initial LB strategies        |
| Week 3  | API Gateway Layer      | Add authentication, routing, and rate limiting                 |
| Week 4  | Observability          | Integrate Prometheus, Jaeger, OpenTelemetry                    |
| Week 5  | Admin API + Hot Reload | RESTful config interface and hot-reloadable config loader      |
| Week 6 | Final Touches + UI     | TLS, logging, tests, optional UI and developer portal          |

---

## Running Locally

To spin up the full stack locally:

```bash
docker-compose up
```

Services launched:

* `gobalancer`: the main GoNova binary
* `redis`: used for rate limiting
* `prometheus` & `jaeger`: metrics and tracing infrastructure

