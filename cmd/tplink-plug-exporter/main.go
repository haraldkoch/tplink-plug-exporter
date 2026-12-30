package main

import (
	"flag"
	"net/http"

	log "github.com/sirupsen/logrus"

	"github.com/haraldkoch/tplink-plug-exporter/internal/exporter"
)

// Set at build time with -ldflags "-X main.version=... -X main.commit=...".
var (
	version = "dev"
	commit  = "unknown"
)

func main() {
	var metricsAddr = flag.String("metrics.listen-addr", ":9233", "listen address for tplink-plug exporter")

	flag.Parse()
	s := exporter.NewHttpServer()
	log.Infof("Starting tplink-plug-exporter %s (commit %s)", version, commit)
	log.Infof("Accepting Prometheus Requests on %s", *metricsAddr)
	log.Fatal(http.ListenAndServe(*metricsAddr, s))
}
