package config

import (
	"fmt"
	"net/url"
	"os"
	"time"
)

type Config struct {
	ListenAddr    string
	TargetURL     *url.URL
	MacAddress    string
	BroadcastAddr string
	WakeTimeout   time.Duration
	PollInterval  time.Duration
	WoLInterval   time.Duration
	HealthTimeout time.Duration
}

func Load() (Config, error) {
	mac := os.Getenv("OLLAMA_MAC")
	if mac == "" {
		return Config{}, fmt.Errorf("OLLAMA_MAC is required (e.g., fe:86:7e:61:82:f0)")
	}

	targetStr := envOr("OLLAMA_TARGET", "http://192.168.1.50:11434")
	targetURL, err := url.Parse(targetStr)
	if err != nil {
		return Config{}, fmt.Errorf("invalid OLLAMA_TARGET URL %q: %w", targetStr, err)
	}

	wakeTimeout, err := durationOr("WAKE_TIMEOUT", 2*time.Minute)
	if err != nil {
		return Config{}, err
	}
	pollInterval, err := durationOr("POLL_INTERVAL", 2*time.Second)
	if err != nil {
		return Config{}, err
	}
	wolInterval, err := durationOr("WOL_INTERVAL", 10*time.Second)
	if err != nil {
		return Config{}, err
	}
	healthTimeout, err := durationOr("HEALTH_TIMEOUT", 2*time.Second)
	if err != nil {
		return Config{}, err
	}

	return Config{
		ListenAddr:    envOr("LISTEN_ADDR", ":11434"),
		TargetURL:     targetURL,
		MacAddress:    mac,
		BroadcastAddr: envOr("WOL_BROADCAST", "255.255.255.255:9"),
		WakeTimeout:   wakeTimeout,
		PollInterval:  pollInterval,
		WoLInterval:   wolInterval,
		HealthTimeout: healthTimeout,
	}, nil
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func durationOr(key string, fallback time.Duration) (time.Duration, error) {
	v := os.Getenv(key)
	if v == "" {
		return fallback, nil
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return 0, fmt.Errorf("invalid %s duration %q: %w", key, v, err)
	}
	return d, nil
}
