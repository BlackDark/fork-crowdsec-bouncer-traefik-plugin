package crowdsec_bouncer_traefik_plugin //nolint:revive,stylecheck

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/maxlerebourg/crowdsec-bouncer-traefik-plugin/pkg/configuration"
)

func TestNew_StreamStartupBlock(t *testing.T) {
	streamTicker = nil
	metricsTicker = nil

	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "/v1/decisions/stream") {
			time.Sleep(2 * time.Second)
			_, _ = w.Write([]byte(`{"new":[],"deleted":[]}`))
			return
		}
		http.NotFound(w, r)
	}))
	t.Cleanup(slow.Close)

	host := strings.TrimPrefix(slow.URL, "http://")
	next := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})

	t.Run("disabled returns before slow LAPI", func(t *testing.T) {
		streamTicker = nil
		metricsTicker = nil

		cfg := CreateConfig()
		cfg.Enabled = true
		cfg.CrowdsecMode = configuration.StreamMode
		cfg.StreamStartupBlock = false
		cfg.CrowdsecLapiScheme = configuration.HTTP
		cfg.CrowdsecLapiHost = host
		cfg.CrowdsecLapiKey = "test-key"
		cfg.MetricsUpdateIntervalSeconds = 0

		start := time.Now()
		_, err := New(context.Background(), next, cfg, "stream-nonblock")
		elapsed := time.Since(start)
		if err != nil {
			t.Fatalf("New() error: %v", err)
		}
		if elapsed > 750*time.Millisecond {
			t.Fatalf("New() blocked %v with streamStartupBlock=false", elapsed)
		}
	})

	t.Run("enabled waits for slow LAPI", func(t *testing.T) {
		streamTicker = nil
		metricsTicker = nil
		isCrowdsecStreamStartup = true

		cfg := CreateConfig()
		cfg.Enabled = true
		cfg.CrowdsecMode = configuration.StreamMode
		cfg.StreamStartupBlock = true
		cfg.CrowdsecLapiScheme = configuration.HTTP
		cfg.CrowdsecLapiHost = host
		cfg.CrowdsecLapiKey = "test-key"
		cfg.MetricsUpdateIntervalSeconds = 0

		start := time.Now()
		_, err := New(context.Background(), next, cfg, "stream-block")
		elapsed := time.Since(start)
		if err != nil {
			t.Fatalf("New() error: %v", err)
		}
		if elapsed < 1500*time.Millisecond {
			t.Fatalf("New() returned in %v with streamStartupBlock=true, expected LAPI delay", elapsed)
		}
	})
}
