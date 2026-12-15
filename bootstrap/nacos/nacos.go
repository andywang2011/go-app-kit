// Package nacos is a bootstrap.Source that reads the application configuration
// from Nacos and watches it for changes.
//
// The Nacos data id holds the same YAML schema as the application's
// config.yaml, so moving a deployment between Nacos and a mounted file needs
// no code change. The content is kept in memory only (this package never
// writes it to the working directory); the Nacos SDK keeps its own cache under
// go-nacos Config.CacheDir.
//
//	cfg, err := bootstrap.Load(ctx, bootstrap.LoadOptions{
//		Sources: []bootstrap.Source{
//			bootstrap.Embedded("config.yaml", defaults),
//			nacos.FromEnv(),
//		},
//		Validate: validator,
//	})
//
// Connection settings come from the NACOS_* environment variables (see the
// Env constants); NACOS_PASSWORD may instead be read from the file named by
// NACOS_PASSWORD_FILE. This module is separate from bootstrap so that
// applications without Nacos do not depend on the Nacos SDK.
package nacos

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"sync"

	"github.com/andywang2011/go-app-kit/bootstrap"
	libNacos "github.com/andywang2011/go-nacos"
)

// Client is the subset of the go-nacos client used here (injectable for tests).
type Client interface {
	Download(ctx context.Context) (string, error)
	Watch(ctx context.Context, onChange func(content []byte) error) error
	Close() error
}

// ClientFactory builds a Client from a go-nacos Config.
type ClientFactory func(cfg libNacos.Config) (Client, error)

func defaultFactory(cfg libNacos.Config) (Client, error) {
	return libNacos.NewClient(cfg)
}

// Options configures New.
type Options struct {
	// Getenv supplies the NACOS_* variables; nil uses os.Getenv.
	Getenv bootstrap.Getenv
	// ClientFactory overrides how the client is built (tests); nil uses go-nacos.
	ClientFactory ClientFactory
	// Config, when non-nil, is used instead of reading NACOS_* variables.
	Config *libNacos.Config
}

// Source reads one Nacos data id. It implements bootstrap.Source and
// bootstrap.Watcher. Use one Source per Load.
type Source struct {
	opts Options

	mu     sync.Mutex
	client Client
	layer  map[string]any
}

// FromEnv returns a Source configured from the NACOS_* environment variables.
func FromEnv() *Source { return New(Options{}) }

// New returns a Source. Nothing is contacted until Load.
func New(opts Options) *Source {
	if opts.ClientFactory == nil {
		opts.ClientFactory = defaultFactory
	}
	return &Source{opts: opts}
}

// Name implements bootstrap.Source.
func (s *Source) Name() string { return "nacos" }

// Load downloads the data id on the first call and returns the cached layer
// afterwards; Watch keeps the cache current.
func (s *Source) Load(ctx context.Context) (map[string]any, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.layer != nil {
		return s.layer, nil
	}
	cfg, err := s.config()
	if err != nil {
		return nil, err
	}
	client, err := s.opts.ClientFactory(cfg)
	if err != nil {
		return nil, fmt.Errorf("nacos: client: %w", err)
	}
	content, err := client.Download(ctx)
	if err != nil {
		_ = client.Close()
		return nil, fmt.Errorf("nacos: download: %w", err)
	}
	layer, err := bootstrap.ParseYAML([]byte(content))
	if err != nil {
		_ = client.Close()
		return nil, err
	}
	if strings.EqualFold(strings.TrimSpace(cfg.Scheme), "http") {
		log.Printf("WARNING: config is fetched from Nacos over plain http; credentials and secrets are readable on the network")
	}
	s.client, s.layer = client, layer
	return layer, nil
}

// Watch implements bootstrap.Watcher. A change that is not valid YAML is
// logged and ignored. The client is closed when ctx is done.
func (s *Source) Watch(ctx context.Context, onChange func()) error {
	s.mu.Lock()
	client := s.client
	s.mu.Unlock()
	if client == nil {
		return errors.New("nacos: Watch before a successful Load")
	}
	err := client.Watch(ctx, func(data []byte) error {
		layer, err := bootstrap.ParseYAML(data)
		if err != nil {
			log.Printf("nacos: ignoring config change: %v", err)
			return err
		}
		s.mu.Lock()
		s.layer = layer
		s.mu.Unlock()
		onChange()
		return nil
	})
	if err != nil {
		return err
	}
	go func() {
		<-ctx.Done()
		_ = client.Close()
	}()
	return nil
}

func (s *Source) config() (libNacos.Config, error) {
	if s.opts.Config != nil {
		cfg := *s.opts.Config
		err := cfg.Validate()
		return cfg, err
	}
	return ConfigFromEnv(s.opts.Getenv)
}
