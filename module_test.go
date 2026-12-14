package appkit

import (
	"testing"

	"github.com/gin-gonic/gin"
)

// fakeModule verifies the Module interface is implementable.
type fakeModule struct {
	name       string
	enabled    bool
	registered bool
}

func (m *fakeModule) Name() string              { return m.name }
func (m *fakeModule) Enabled() bool             { return m.enabled }
func (m *fakeModule) Register(*gin.RouterGroup) { m.registered = true }

// compile-time assertions.
var _ Module = (*fakeModule)(nil)

func TestModuleContract(t *testing.T) {
	gin.SetMode(gin.TestMode)
	m := &fakeModule{name: "demo", enabled: true}
	if m.Name() != "demo" || !m.Enabled() {
		t.Fatalf("module metadata: %+v", m)
	}
	g := gin.New().Group("/x")
	m.Register(g)
	if !m.registered {
		t.Fatal("Register not invoked")
	}
}
