package middleware

import (
	"regexp"

	"github.com/andywang2011/go-app-kit/def"
	"github.com/andywang2011/go-libs/random"
	"github.com/andywang2011/go-logging"

	"github.com/gin-gonic/gin"
)

// requestIDPattern is what a client-supplied request id must look like to reach
// logs and outbound headers.
var requestIDPattern = regexp.MustCompile(`^[A-Za-z0-9._:-]{1,128}$`)

// ginKeyPath carries the request path to the logger's v1 dimension.
const ginKeyPath = "v1"

func validRequestID(id string) bool { return requestIDPattern.MatchString(id) }

// SetV ensures every request carries an X-Request-Id (generating one when
// it is absent or malformed), stores it on the Gin context and Request.Context for outbound
// clients, and records the request path for the logging middleware.
func SetV(c *gin.Context) {
	xRequestID := c.GetHeader(def.XRequestID)
	if !validRequestID(xRequestID) {
		xRequestID = random.MustToken(32)
	}
	path := c.Request.URL.Path
	c.Set(def.XRequestID, xRequestID)
	c.Set(ginKeyPath, path)
	ctx := def.WithRequestID(c.Request.Context(), xRequestID)
	ctx = logging.Attach(ctx, xRequestID, path, "", "")
	c.Request = c.Request.WithContext(ctx)
	c.Next()
}
