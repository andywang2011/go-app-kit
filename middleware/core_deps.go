package middleware

import (
	"github.com/andywang2011/go-app-kit/core"

	libI18n "github.com/andywang2011/go-i18n"
	"github.com/gin-gonic/gin"
)

// InjectCoreDeps stores the core dependencies (i18n engine and options such as
// core.WithErrorDetail) on the Gin context so core.Context can resolve them per
// request.
func InjectCoreDeps(engine *libI18n.Engine, opts ...core.DepsOption) gin.HandlerFunc {
	return func(c *gin.Context) {
		core.SetCoreDepsOnGin(c, engine, opts...)
		c.Next()
	}
}
