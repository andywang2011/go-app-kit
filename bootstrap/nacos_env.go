package bootstrap

import (
	"fmt"
	"os"
	"strconv"

	libNacos "github.com/andywang2011/go-nacos"
)

// Deployment environment variable names read at process startup. This is the
// one documented place where the Nacos bootstrap touches the environment;
// go-nacos itself never reads it.
const (
	EnvNacosNamespace = "NACOS_NAMESPACE"
	EnvNacosServer    = "NACOS_SERVER"
	EnvNacosPort      = "NACOS_PORT"
	EnvNacosUsername  = "NACOS_USERNAME"
	EnvNacosPassword  = "NACOS_PASSWORD"
	EnvNacosSkip      = "NACOS_SKIP"
	// EnvNacosScheme selects the server scheme ("https" or "http"). Unset means
	// https; plaintext http must be requested explicitly.
	EnvNacosScheme = "NACOS_SCHEME"
	// EnvNacosGrpcPort overrides the gRPC port (default: NACOS_PORT+1000).
	EnvNacosGrpcPort = "NACOS_GRPC_PORT"
	// EnvNacosTLSCAFile names the CA file for an https server with a private CA.
	EnvNacosTLSCAFile = "NACOS_TLS_CA_FILE"
)

// Getenv looks up an environment variable. Production code passes os.Getenv
// (the default when nil); tests pass a map lookup instead of calling t.Setenv.
type Getenv func(key string) string

func (g Getenv) orDefault() Getenv {
	if g == nil {
		return os.Getenv
	}
	return g
}

// NacosSkipped reports whether the Nacos bootstrap is disabled, either by the
// explicit flag ("Y") or by NACOS_SKIP=Y.
func NacosSkipped(getenv Getenv, flag string) bool {
	return flag == "Y" || getenv.orDefault()(EnvNacosSkip) == "Y"
}

// NacosNamespace returns NACOS_NAMESPACE.
func NacosNamespace(getenv Getenv) string {
	return getenv.orDefault()(EnvNacosNamespace)
}

// NacosConfigFromEnv builds a go-nacos Config from NACOS_* variables plus the
// data id and group found in the meta YAML file at metaPath.
func NacosConfigFromEnv(getenv Getenv, metaPath, namespace string) (libNacos.Config, error) {
	env := getenv.orDefault()
	meta, err := libNacos.LoadMetaFromYAML(metaPath, namespace)
	if err != nil {
		return libNacos.Config{}, err
	}
	port, err := strconv.ParseUint(env(EnvNacosPort), 10, 64)
	if err != nil || port == 0 {
		return libNacos.Config{}, fmt.Errorf("bootstrap: %s is required", EnvNacosPort)
	}
	cfg := meta.Apply(libNacos.Config{
		Address:     env(EnvNacosServer),
		Port:        port,
		Username:    env(EnvNacosUsername),
		Password:    env(EnvNacosPassword),
		NamespaceID: namespace,
		// Empty selects https; plaintext needs an explicit NACOS_SCHEME=http.
		Scheme:    env(EnvNacosScheme),
		TLSCAFile: env(EnvNacosTLSCAFile),
	})
	if v := env(EnvNacosGrpcPort); v != "" {
		if cfg.GrpcPort, err = strconv.ParseUint(v, 10, 64); err != nil {
			return libNacos.Config{}, fmt.Errorf("bootstrap: invalid %s: %w", EnvNacosGrpcPort, err)
		}
	}
	return cfg, cfg.Validate()
}
