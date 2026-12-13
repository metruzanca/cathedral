package cathedral

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	gothic "github.com/metruzanca/gothic"
)

func TestServerServesRuntimeModuleAndRPC(t *testing.T) {
	s := NewServer()
	gothic.RegisterModule("/_gothic/modules/test.js", []byte("export const x = 1;\n"))
	registerBody(s, "Ping", func(ctx context.Context, body []byte) (any, error) {
		return "pong", nil
	})
	s.Get("/", func(w http.ResponseWriter, r *http.Request) {
		_ = gothic.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			_, err := io.WriteString(w, "hello")
			return err
		}).Render(r.Context(), w)
	})

	ts := httptest.NewServer(s)
	defer ts.Close()

	res, err := http.Get(ts.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	_ = res.Body.Close()
	if res.StatusCode != http.StatusOK || string(body) != "hello" {
		t.Fatalf("GET / = %d %q", res.StatusCode, body)
	}

	res, err = http.Get(ts.URL + "/_gothic/runtime.js")
	if err != nil {
		t.Fatal(err)
	}
	body, _ = io.ReadAll(res.Body)
	_ = res.Body.Close()
	if res.StatusCode != http.StatusOK || !strings.Contains(string(body), "export function signal") {
		t.Fatalf("runtime.js = %d %q", res.StatusCode, body)
	}
	if got := res.Header.Get("Cache-Control"); got != "no-cache" {
		t.Fatalf("runtime.js cache-control = %q, want no-cache", got)
	}

	res, err = http.Get(ts.URL + gothic.ModuleURL("/_gothic/modules/test.js"))
	if err != nil {
		t.Fatal(err)
	}
	body, _ = io.ReadAll(res.Body)
	_ = res.Body.Close()
	if res.StatusCode != http.StatusOK || string(body) != "export const x = 1;\n" {
		t.Fatalf("module = %d %q", res.StatusCode, body)
	}
	if got := res.Header.Get("Cache-Control"); !strings.Contains(got, "immutable") {
		t.Fatalf("module cache-control = %q, want immutable", got)
	}

	res, err = http.Post(ts.URL+"/_gothic/rpc/Ping", "application/json", strings.NewReader(`{"args":[]}`))
	if err != nil {
		t.Fatal(err)
	}
	body, _ = io.ReadAll(res.Body)
	_ = res.Body.Close()
	if res.StatusCode != http.StatusOK || !strings.Contains(string(body), `"pong"`) {
		t.Fatalf("rpc = %d %q", res.StatusCode, body)
	}

	res, err = http.Post(ts.URL+"/_gothic/rpc/Missing", "application/json", strings.NewReader(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	body, _ = io.ReadAll(res.Body)
	_ = res.Body.Close()
	if res.StatusCode != http.StatusNotFound || !strings.Contains(string(body), "unknown procedure") {
		t.Fatalf("missing rpc = %d %q", res.StatusCode, body)
	}
}

type pathModel struct{ path string }

func (m pathModel) Init() gothic.Cmd                             { return nil }
func (m pathModel) Update(gothic.Msg) (gothic.Model, gothic.Cmd) { return m, nil }
func (m pathModel) View() gothic.Component {
	return gothic.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		_, err := io.WriteString(w, m.path)
		return err
	})
}

func TestMountAppCatchAll(t *testing.T) {
	s := NewServer()
	s.MountApp("/", gothic.NewAppFunc(func(r *http.Request) gothic.Model {
		return pathModel{path: r.URL.Path}
	}))
	ts := httptest.NewServer(s)
	defer ts.Close()

	for _, path := range []string{"/", "/about", "/items/42"} {
		res, err := http.Get(ts.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(res.Body)
		_ = res.Body.Close()
		if res.StatusCode != http.StatusOK || !strings.Contains(string(body), path) {
			t.Fatalf("GET %s = %d %q", path, res.StatusCode, body)
		}
	}

}

func TestServerServesNoDefaultAssets(t *testing.T) {
	s := NewServer()
	ts := httptest.NewServer(s)
	defer ts.Close()

	res, err := http.Get(ts.URL + "/_gothic/og.png")
	if err != nil {
		t.Fatal(err)
	}
	_ = res.Body.Close()
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("GET /_gothic/og.png = %d, want 404", res.StatusCode)
	}
}

func TestMountAppDocumentOptions(t *testing.T) {
	s := NewServer()
	s.SetDocument(gothic.Document{SiteName: "Gothic"})
	s.MountApp("/", gothic.NewApp(pathModel{}),
		gothic.WithDocument(gothic.Document{
			Title:       "Gothicbook",
			Description: "A design system demo.",
			Styles:      []string{"/style.css"},
		}),
	)
	ts := httptest.NewServer(s)
	defer ts.Close()

	res, err := http.Get(ts.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	_ = res.Body.Close()
	out := string(body)
	for _, want := range []string{
		"<!doctype html>",
		`<title>Gothicbook</title>`,
		`<meta name="description" content="A design system demo.">`,
		`<meta property="og:site_name" content="Gothicbook">`,
		`<link rel="stylesheet" href="/style.css">`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("document missing %q\n\n%s", want, out)
		}
	}
	// Server-wide styles are replaced for this mount only.
	if strings.Contains(out, "gothic-ui.css") {
		t.Errorf("unexpected server styles\n\n%s", out)
	}
}

func TestMountAppRenderError(t *testing.T) {
	s := NewServer()
	s.MountApp("/", gothic.NewApp(failingModel{}))
	ts := httptest.NewServer(s)
	defer ts.Close()

	res, err := http.Get(ts.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	_ = res.Body.Close()
	if res.StatusCode != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", res.StatusCode)
	}
	if strings.Contains(string(body), "<!doctype html>") {
		t.Fatalf("expected no partial document, got %q", body)
	}
}

type failingModel struct{}

func (failingModel) Init() gothic.Cmd                             { return nil }
func (failingModel) Update(gothic.Msg) (gothic.Model, gothic.Cmd) { return failingModel{}, nil }
func (failingModel) View() gothic.Component {
	return gothic.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		return io.ErrUnexpectedEOF
	})
}

type formTextArgs struct {
	Text string `json:"text"`
}

func TestProcedureFormRedirect(t *testing.T) {
	s := NewServer()
	s.RegisterProcedure(gothic.Procedure{
		Name: "FormEcho",
		Bind: func(body []byte) (any, error) {
			var args formTextArgs
			if err := gothic.UnmarshalArg(body, &args); err != nil {
				return nil, err
			}
			return &args, nil
		},
		Run: func(ctx context.Context, args any) (any, error) {
			return args.(*formTextArgs).Text, nil
		},
	})
	form := url.Values{"text": {"hi"}, "_redirect": {"/done"}}
	req := httptest.NewRequest(http.MethodPost, "/_gothic/rpc/FormEcho", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	s.ServeHTTP(w, req)
	if w.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, body = %s", w.Code, w.Body.String())
	}
	if got := w.Header().Get("Location"); got != "/done" {
		t.Fatalf("location = %q, want /done", got)
	}
}
