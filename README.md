# EFA Exporter

Prometheus exporter for AWS Elastic Fabric Adapter (EFA) hardware counters.

## Features

- **Dynamic counter discovery** - Automatically exports all hw_counters from sysfs
- **Future-proof** - New EFA firmware counters are exported without code changes
- **Configurable filtering** - Include/exclude specific counters
- **Lightweight** - Single static binary, minimal resource usage

## Why not AWS efa-node-exporter?

AWS provides [efa-node-exporter](https://gallery.ecr.aws/hpc-cloud/efa-node-exporter), a fork of prometheus/node_exporter. However it has limitations:

| Issue            | AWS efa-node-exporter                             | This exporter       |
|------------------|---------------------------------------------------|---------------------|
| Counter list     | Hardcoded (18 counters)                           | Dynamic discovery   |
| Missing counters | 5 missing (retrans_*, impaired_*, unresponsive_*) | All counters        |
| Base version     | node_exporter v1.6.1 (stale)                      | Standalone, current |
| New counters     | Requires code change + rebuild                    | Automatic           |

## Installation

### Binary

```bash
go install github.com/dmonakhov/efa-exporter/cmd/efa-exporter@latest
```

### From source

```bash
git clone https://github.com/dmonakhov/efa-exporter.git
cd efa-exporter
go build -o efa-exporter ./cmd/efa-exporter
```

### Docker

```bash
docker build -t efa-exporter .
docker run -v /sys:/sys:ro -p 9101:9101 efa-exporter
```

## Usage

```bash
# Default: export all counters, collect every 30s
./efa-exporter

# Export only specific counters
./efa-exporter --include=tx_bytes,rx_bytes,tx_pkts,rx_pkts,retrans_pkts

# Exclude specific counters
./efa-exporter --exclude=lifespan

# Custom port
./efa-exporter --port=9102

# Faster collection (every 10s)
./efa-exporter --collect-interval=10000

# Drop-in replacement for AWS efa-node-exporter (same metric names)
./efa-exporter --metrics-prefix=node_amazonefa_
```

## Configuration

| Flag                   | Env Var                        | Default    | Description                                       |
|------------------------|--------------------------------|------------|---------------------------------------------------|
| `--port`               | `EFA_EXPORTER_PORT`            | `9101`     | HTTP listen port                                  |
| `--metrics-path`       | `EFA_EXPORTER_METRICS_PATH`    | `/metrics` | Metrics endpoint                                  |
| `--metrics-prefix`     | `EFA_EXPORTER_METRICS_PREFIX`  | `""`       | Prefix for metric names (for drop-in replacement) |
| `--include`            | `EFA_EXPORTER_INCLUDE`         | `""`       | Comma-separated counters to include (empty = all) |
| `--exclude`            | `EFA_EXPORTER_EXCLUDE`         | `""`       | Comma-separated counters to exclude               |
| `--collect-interval`   | `EFA_EXPORTER_INTERVAL`        | `30000`    | Interval between collections in ms                |
| `--enable-port-label`  | `EFA_EXPORTER_PORT_LABEL`      | `false`    | Add port label to metrics                         |
| `--enable-device-info` | `EFA_EXPORTER_DEVICE_INFO`     | `false`    | Export efa_device_info metric                     |

## Metrics

All EFA hardware counters are exported with the prefix `efa_hw_`:

```
# HELP efa_hw_tx_bytes EFA hardware counter: tx_bytes
# TYPE efa_hw_tx_bytes counter
efa_hw_tx_bytes{device="rdmap16s27"} 123456789

# HELP efa_hw_retrans_pkts EFA hardware counter: retrans_pkts
# TYPE efa_hw_retrans_pkts counter
efa_hw_retrans_pkts{device="rdmap16s27"} 42
```

### Available counters (EFA v1.x)

| Counter                       | Description                  |
|-------------------------------|------------------------------|
| `lifespan`                    | Counter age/uptime           |
| `rdma_read_bytes`             | RDMA read request bytes      |
| `rdma_read_resp_bytes`        | RDMA read response bytes     |
| `rdma_read_wr_err`            | RDMA read errors             |
| `rdma_read_wrs`               | RDMA read work requests      |
| `rdma_write_bytes`            | RDMA write bytes sent        |
| `rdma_write_recv_bytes`       | RDMA write bytes received    |
| `rdma_write_wr_err`           | RDMA write errors            |
| `rdma_write_wrs`              | RDMA write work requests     |
| `recv_bytes`                  | Receive bytes                |
| `recv_wrs`                    | Receive work requests        |
| `send_bytes`                  | Send bytes                   |
| `send_wrs`                    | Send work requests           |
| `tx_bytes`                    | Total TX bytes               |
| `tx_pkts`                     | Total TX packets             |
| `rx_bytes`                    | Total RX bytes               |
| `rx_pkts`                     | Total RX packets             |
| `rx_drops`                    | RX dropped packets           |
| `retrans_bytes`               | Retransmitted bytes          |
| `retrans_pkts`                | Retransmitted packets        |
| `retrans_timeout_events`      | Retransmission timeouts      |
| `impaired_remote_conn_events` | Remote connection impairment |
| `unresponsive_remote_events`  | Remote endpoint unresponsive |

## Kubernetes Deployment

See [k8s/daemonset.yaml](k8s/daemonset.yaml) for a DaemonSet manifest.

```bash
kubectl apply -f k8s/daemonset.yaml
```

The DaemonSet:
- Mounts `/sys` read-only for sysfs access
- Exposes port 9101 with Prometheus annotations
- Uses minimal resources (10m CPU, 32Mi memory)

## Prometheus Configuration

```yaml
scrape_configs:
  - job_name: 'efa'
    static_configs:
      - targets: ['localhost:9101']
```

Or with Kubernetes service discovery:

```yaml
scrape_configs:
  - job_name: 'efa'
    kubernetes_sd_configs:
      - role: pod
    relabel_configs:
      - source_labels: [__meta_kubernetes_pod_annotation_prometheus_io_scrape]
        action: keep
        regex: true
      - source_labels: [__meta_kubernetes_pod_label_app_kubernetes_io_name]
        action: keep
        regex: efa-exporter
```

## License

Apache License 2.0
