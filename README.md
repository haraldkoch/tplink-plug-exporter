# tplink-plug-exporter

Export TP-Link Smart Plug metrics to grafana dashboard

## Install

Download from [releases](https://github.com/haraldkoch/tplink-plug-exporter/releases) or run from docker

```
docker run -d -p 9233:9233 ghcr.io/haraldkoch/tplink-plug-exporter
```

### Usage

Use the -h flag to see full usage:

```
$ tplink-plug-exporter -h
Usage of tplink-plug-exporter:
  -metrics.listen-addr string
        listen address for tplink-plug exporter (default ":9233")
```

## Grafana dashboard

Search for `Kasa` inside grafana or install from https://grafana.com/grafana/dashboards/10957
![img](https://grafana.com/api/dashboards/10957/images/6954/image)

## Sample prometheus config

```yaml
# scrape kasa devices
scrape_configs:
  - job_name: "kasa"
    static_configs:
      - targets:
          # IP of your smart plugs
          - 192.168.0.233
          - 192.168.0.234
    metrics_path: /scrape
    relabel_configs:
      - source_labels: [__address__]
        target_label: __param_target
      - source_labels: [__param_target]
        target_label: instance
      - target_label: __address__
        # IP of the exporter
        replacement: localhost:9233

  # scrape kasa_exporter itself
  - job_name: "kasa_exporter"
    static_configs:
      - targets:
          # IP of the exporter
          - localhost:9233
```

## Docker Build Instructions

`GO_VERSION` is required. These commands use the version pinned in `.mise/config.toml`.

Build for the local platform:

```
docker build --build-arg GO_VERSION="$(mise config get tools.go)" -t <image-name>:latest .
```

Build for both `arm64` and `amd64`, and push them under one tag:

```
docker buildx build --platform linux/amd64,linux/arm64 --build-arg GO_VERSION="$(mise config get tools.go)" -t <image-name>:latest --push .
```

## See also

- Original reverse engineering work: https://github.com/softScheck/tplink-smartplug

[![Powered by DartNode](https://dartnode.com/branding/DN-Open-Source-sm.png)](https://dartnode.com "Powered by DartNode - Free VPS for Open Source")
