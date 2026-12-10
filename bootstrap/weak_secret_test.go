package bootstrap

import (
	"testing"

	"github.com/andywang2011/go-app-kit/def"
	"github.com/spf13/viper"
)

// SEC-008: placeholders match regardless of case, and signing / index keys have
// a minimum length.
func TestValidateSecretsRejectsWeakValues(t *testing.T) {
	t.Cleanup(viper.Reset)
	for _, v := range []string{"Password", "CHANGEME", "a", "only-twenty-bytes!!!"} {
		viper.Reset()
		viper.Set("jwt.secret", v)
		if err := ValidateSecrets(def.EnvProduction, "jwt.secret"); err == nil {
			t.Errorf("jwt.secret %q accepted", v)
		}
	}
	viper.Reset()
	viper.Set("jwt.secret", "9f8c1d2e3b4a59687766554433221100")
	viper.Set("mysql.default.password", "short-but-fine")
	if err := ValidateSecrets(def.EnvProduction, "jwt.secret", "mysql.default.password"); err != nil {
		t.Fatal(err)
	}
}
