package cathedral

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/metruzanca/gothic"
)

func mustRequest(t testing.TB, method, target string, headers map[string]string, body io.Reader) *http.Request {
	t.Helper()
	req, err := http.NewRequest(method, target, body)
	if err != nil {
		t.Fatalf("build request: %v", err)
	}
	for key, value := range headers {
		req.Header.Set(key, value)
	}
	return req
}

// registerBody adapts a raw-body procedure to the gothic.Procedure descriptor
// for tests that decode the request themselves.
func registerBody(reg gothic.ProcedureRegistrar, name string, fn func(context.Context, []byte) (any, error)) {
	reg.RegisterProcedure(gothic.Procedure{
		Name: name,
		Bind: func(body []byte) (any, error) { return body, nil },
		Run: func(ctx context.Context, args any) (any, error) {
			body, _ := args.([]byte)
			return fn(ctx, body)
		},
	})
}
