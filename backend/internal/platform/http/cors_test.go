package httpx

import (
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
)

// openAPIMethod matches an operation key in the spec, such as "    put:".
// Methods sit directly under a path, at four spaces of indentation.
var openAPIMethod = regexp.MustCompile(`(?m)^ {4}(get|put|post|patch|delete|head|options|trace):`)

// specMethods returns the distinct HTTP methods used by paths in openapi.yaml.
func specMethods(t *testing.T) []string {
	t.Helper()
	raw, err := os.ReadFile("../../../api/openapi.yaml")
	if err != nil {
		t.Fatalf("read spec: %v", err)
	}
	_, paths, ok := strings.Cut(string(raw), "\npaths:")
	if !ok {
		t.Fatal("no paths section in openapi.yaml")
	}
	if paths, _, ok = strings.Cut(paths, "\ncomponents:"); !ok {
		t.Fatal("no components section after paths in openapi.yaml")
	}
	seen := map[string]bool{}
	var methods []string
	for _, m := range openAPIMethod.FindAllStringSubmatch(paths, -1) {
		method := strings.ToUpper(m[1])
		if !seen[method] {
			seen[method] = true
			methods = append(methods, method)
		}
	}
	if len(methods) == 0 {
		t.Fatal("no methods found in openapi.yaml")
	}
	return methods
}

func TestCORSAllowsEveryMethodInSpec(t *testing.T) {
	t.Parallel()
	for _, method := range specMethods(t) {
		t.Run(method, func(t *testing.T) {
			t.Parallel()
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodOptions, "/v1/health", nil)
			req.Header.Set("Origin", "http://localhost:3000")
			req.Header.Set("Access-Control-Request-Method", method)
			testRouter(nil).ServeHTTP(rec, req)

			allowed := rec.Header().Get("Access-Control-Allow-Methods")
			for _, got := range strings.Split(allowed, ",") {
				if strings.TrimSpace(got) == method {
					return
				}
			}
			t.Errorf("Allow-Methods = %q, want it to include %s", allowed, method)
		})
	}
}
