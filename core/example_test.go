package core_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"

	"github.com/andywang2011/go-app-kit/core"
	"github.com/andywang2011/go-app-kit/errcode"
	"github.com/gin-gonic/gin"
)

// Success writes the {code,msg,data} envelope every service in this repository
// returns. A client can therefore branch on `code` alone, whatever endpoint it
// called. Note that success is code 200, not 0.
func ExampleContext_Success() {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/member", core.Handle(func(c *core.Context) {
		c.Success(gin.H{"id": 42, "name": "Alice"})
	}))

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/member", nil))

	fmt.Println(w.Code)
	fmt.Println(w.Body.String())

	// Output:
	// 200
	// {"code":200,"data":{"id":42,"name":"Alice"},"msg":"success"}
}

// FailWithErrCode renders an error with the same envelope and an HTTP 200: the
// transport succeeded, the operation did not. Detail is withheld unless the
// handler was explicitly built to expose it, so an internal message cannot
// escape to a client by accident.
func ExampleContext_FailWithErrCode() {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/member", core.Handle(func(c *core.Context) {
		err := errcode.WebNoRecord.WithDetail("member 42 absent from shard 3")
		c.FailWithErrCode(err, nil)
	}))

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/member", nil))

	fmt.Println(w.Code)
	fmt.Println(w.Body.String())

	// Output:
	// 200
	// {"code":40111,"data":null,"msg":"web.no_record"}
}
