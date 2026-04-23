# Local deployment

Please find the instruction to deploy the CI/CD platform on local in this file.

## CLI

The `cli` folder contains the code for the CLI layer. To install the CLI on local, please run

```bash
# From the project root folder
cd cli && make install
```

## Control plane

Navigate to the `control-plane` folder and run the following command to run the control plane API server.

```bash
# Run a RabbitMQ instance at port 5672
docker run -d --name rabbitmq -p 5672:5672 -p 15672:15672 rabbitmq:management

# Run MinIO
docker run -d -p 9000:9000 -p 9001:9001 --name minio -e "MINIO_ROOT_USER=minioadmin" -e "MINIO_ROOT_PASSWORD=minioadmin" -v ~/minio/data:/data minio/minio server /data --console-address ":9001"

# Run Redis
docker run -d -p 6379:6379 --name redis -d redis:latest

# From the project root folder
cd control-plane && make run
```

To run healthcheck on the API Server, please run

```bash
❯ curl http://localhost:8080/health
OK
```

The OpenAPI specs is defined in `control-plane/openapi.yml`

## Observability

The control plane offers metrics with Prometheus and Grafana. For local development, please run these two pieces in Docker

```bash
# From the project root folder
cd devops/local

# Prometheus
docker run -d -p 9090:9090 --name prometheus \
  -v $(pwd)/prometheus.yml:/etc/prometheus/prometheus.yml \
  prom/prometheus

# Grafana
docker run -d -p 3000:3000 --name grafana grafana/grafana
```

The Grafana dashboard should be visible at http://localhost:3000 with the default credentials of `admin/admin`.

The metrics are defined in `control-plane/internal/metrics/metrics.go`
