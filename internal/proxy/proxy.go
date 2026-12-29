package proxy

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httputil"
	"sync"
	"time"

	"github.com/THasthika/ollama-wol-proxy/internal/config"
	"github.com/THasthika/ollama-wol-proxy/internal/wol"
)

type Proxy struct {
	cfg     config.Config
	reverse *httputil.ReverseProxy
	wakeMu  sync.Mutex
	client  *http.Client
}

func New(cfg config.Config) *Proxy {
	rp := &httputil.ReverseProxy{
		Rewrite: func(pr *httputil.ProxyRequest) {
			pr.SetURL(cfg.TargetURL)
			pr.Out.Host = cfg.TargetURL.Host
			pr.SetXForwarded()
		},
		// Flush immediately so Ollama's token streaming isn't buffered.
		FlushInterval: -1,
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			slog.Error("proxy error", "method", r.Method, "path", r.URL.Path, "err", err)
			http.Error(w, fmt.Sprintf("upstream error: %v", err), http.StatusBadGateway)
		},
	}

	return &Proxy{
		cfg:     cfg,
		reverse: rp,
		client:  &http.Client{Timeout: cfg.HealthTimeout},
	}
}

func (p *Proxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !p.isAlive() {
		slog.Info("backend offline, initiating Wake-on-LAN", "method", r.Method, "path", r.URL.Path)
		if err := p.ensureAwake(r.Context()); err != nil {
			slog.Error("failed to wake backend", "err", err)
			http.Error(w, fmt.Sprintf("Ollama backend failed to wake: %v", err), http.StatusGatewayTimeout)
			return
		}
		slog.Info("backend awake, proxying request", "method", r.Method, "path", r.URL.Path)
	}

	p.reverse.ServeHTTP(w, r)
}

func (p *Proxy) isAlive() bool {
	resp, err := p.client.Get(p.cfg.TargetURL.String())
	if err != nil {
		return false
	}
	resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

func (p *Proxy) ensureAwake(reqCtx context.Context) error {
	p.wakeMu.Lock()
	defer p.wakeMu.Unlock()

	// Re-check after acquiring lock in case another request already woke the host.
	if p.isAlive() {
		return nil
	}

	// Use Background() so a disconnecting client (e.g. /api/tags) doesn't abort the WoL loop.
	wakeCtx, cancel := context.WithTimeout(context.Background(), p.cfg.WakeTimeout)
	defer cancel()

	if err := wol.Send(p.cfg.MacAddress, p.cfg.BroadcastAddr); err != nil {
		return fmt.Errorf("initial WoL send error: %w", err)
	}

	pollTicker := time.NewTicker(p.cfg.PollInterval)
	defer pollTicker.Stop()

	wolTicker := time.NewTicker(p.cfg.WoLInterval)
	defer wolTicker.Stop()

	for {
		select {
		case <-wakeCtx.Done():
			return fmt.Errorf("timed out after %s waiting for Ollama: %w", p.cfg.WakeTimeout, wakeCtx.Err())
		case <-reqCtx.Done():
			// The client disconnected, don't kill the wake process for everyone else—just bail out of waiting for this request.
			return fmt.Errorf("client disconnected while waiting for wake: %w", reqCtx.Err())
		case <-pollTicker.C:
			if p.isAlive() {
				return nil
			}
		case <-wolTicker.C:
			slog.Warn("backend still offline, retrying Wake-on-LAN packet")
			if err := wol.Send(p.cfg.MacAddress, p.cfg.BroadcastAddr); err != nil {
				slog.Error("WoL retry failed", "err", err)
			}
		}
	}
}
