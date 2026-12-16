package errcode_test

import (
	"errors"
	"fmt"

	"github.com/andywang2011/go-app-kit/errcode"
)

// An ErrCode is a stable numeric code plus an i18n key, and it satisfies the
// error interface, so business code can return one and every layer above can
// still use errors.Is.
func ExampleAsErrCode() {
	// A repository returns a kit error code...
	repoErr := func() error {
		return fmt.Errorf("loading member 42: %w", errcode.WebNoRecord)
	}

	err := repoErr()

	// ...and the HTTP layer recovers it through the wrapping.
	if ec, ok := errcode.AsErrCode(err); ok {
		fmt.Println("code:", ec.Code)
		fmt.Println("key:", ec.Key)
	}

	// errors.Is works on the sentinel directly.
	fmt.Println("is no-record:", errors.Is(err, errcode.WebNoRecord))

	// Output:
	// code: 40111
	// key: web.no_record
	// is no-record: true
}

// WithDetail carries a developer-facing explanation that is NOT sent to the
// client unless the handler was built with error detail exposed, which is a
// local-development setting. The public message stays the i18n one.
func ExampleErrCode_WithDetail() {
	ec := errcode.WebInvalidParam.
		WithDetail("expected page >= 1, got -3").
		WithArgs(map[string]interface{}{"field": "page"})

	fmt.Println("code:", ec.Code)
	fmt.Println("detail:", ec.Detail)
	fmt.Println("args:", ec.Args["field"])

	// WithDetail returns a copy: the shared sentinel is not mutated, so one
	// request cannot leak its detail into another's response.
	fmt.Println("sentinel untouched:", errcode.WebInvalidParam.Detail == "")

	// Output:
	// code: 40100
	// detail: expected page >= 1, got -3
	// args: page
	// sentinel untouched: true
}
