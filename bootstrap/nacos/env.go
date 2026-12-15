package nacos

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/andywang2011/go-app-kit/bootstrap"
	libNacos "github.com/andywang2011/go-nacos"
)

// Environment variables read by ConfigFromEnv.
const (
	EnvServer    = "NACOS_SERVER"    // host, required
	EnvPort      = "NACOS_PORT"      // HTTP port, required
	EnvNamespace = "NACOS_NAMESPACE" // namespace id, required
	EnvDataID    = "NACOS_DATA_ID"   // data id holding the YAML, required
	EnvGroup     = "NACOS_GROUP"     // group; empty means DefaultGroup
	EnvUsername  = "NACOS_USERNAME"
	EnvPassword  = "NACOS_PASSWORD"
	// EnvPasswordFile names a file holding the password (a mounted secret);
	// it may not be combined with EnvPassword.
	EnvPasswordFile = "NACOS_PASSWORD_FILE"
	// EnvScheme selects "https" (default) or "http"; plaintext must be explicit.
	EnvScheme = "NACOS_SCHEME"
	// EnvGrpcPort overrides the gRPC port (default: NACOS_PORT+1000).
	EnvGrpcPort = "NACOS_GRPC_PORT"
	// EnvTLSCAFile names the CA file for an https server with a private CA.
	EnvTLSCAFile = "NACOS_TLS_CA_FILE"
)

// DefaultGroup is the Nacos group used when NACOS_GROUP is empty.
const DefaultGroup = "DEFAULT_GROUP"

// ConfigFromEnv builds a go-nacos Config from the NACOS_* variables; getenv
// nil uses os.Getenv.
func ConfigFromEnv(getenv bootstrap.Getenv) (libNacos.Config, error) {
	if getenv == nil {
		getenv = os.Getenv
	}
	var missing []string
	for _, k := range []string{EnvServer, EnvPort, EnvNamespace, EnvDataID} {
		if strings.TrimSpace(getenv(k)) == "" {
			missing = append(missing, k)
		}
	}
	if len(missing) > 0 {
		return libNacos.Config{}, fmt.Errorf("nacos: required environment variables not set: %s", strings.Join(missing, ", "))
	}
	port, err := strconv.ParseUint(getenv(EnvPort), 10, 64)
	if err != nil || port == 0 {
		return libNacos.Config{}, fmt.Errorf("nacos: invalid %s", EnvPort)
	}
	password, err := passwordFromEnv(getenv)
	if err != nil {
		return libNacos.Config{}, err
	}
	group := strings.TrimSpace(getenv(EnvGroup))
	if group == "" {
		group = DefaultGroup
	}
	cfg := libNacos.DefaultConfig()
	cfg.Address = strings.TrimSpace(getenv(EnvServer))
	cfg.Port = port
	cfg.NamespaceID = strings.TrimSpace(getenv(EnvNamespace))
	cfg.DataID = strings.TrimSpace(getenv(EnvDataID))
	cfg.Group = group
	cfg.Username = getenv(EnvUsername)
	cfg.Password = password
	cfg.Scheme = getenv(EnvScheme)
	cfg.TLSCAFile = getenv(EnvTLSCAFile)
	if v := getenv(EnvGrpcPort); v != "" {
		if cfg.GrpcPort, err = strconv.ParseUint(v, 10, 64); err != nil {
			return libNacos.Config{}, fmt.Errorf("nacos: invalid %s", EnvGrpcPort)
		}
	}
	err = cfg.Validate()
	return cfg, err
}

func passwordFromEnv(getenv bootstrap.Getenv) (string, error) {
	direct, file := getenv(EnvPassword), getenv(EnvPasswordFile)
	switch {
	case direct != "" && file != "":
		return "", fmt.Errorf("nacos: both %s and %s are set", EnvPassword, EnvPasswordFile)
	case file != "":
		data, err := os.ReadFile(file) //nolint:gosec // G304: the deployment names the secret file
		if err != nil {
			return "", fmt.Errorf("nacos: read %s: %w", EnvPasswordFile, err)
		}
		return strings.TrimRight(string(data), "\r\n"), nil
	}
	return direct, nil
}
