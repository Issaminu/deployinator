package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

const testSecret = "test-secret"

func sign(secret, body string) string {
	h := hmac.New(sha256.New, []byte(secret))
	h.Write([]byte(body))
	return "sha256=" + hex.EncodeToString(h.Sum(nil))
}

// setup runs the test in a temporary directory with one deploy script and one script outside deploy_scripts.
// Each script creates a marker file when it runs.
func setup(t *testing.T) (router *gin.Engine, dir string) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	t.Setenv("SECRET_KEY", testSecret)

	dir = t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "deploy_scripts"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(dir, "deploy_scripts", "ok.sh"), "touch ran-ok\n")
	writeFile(t, filepath.Join(dir, "evil.sh"), "touch ran-evil\n")

	previous, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chdir(previous) })

	router = gin.New()
	router.Use(validateSecret)
	router.POST("/*projectName", handleProjectDeploy)
	return router, dir
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o755); err != nil {
		t.Fatal(err)
	}
}

func post(router http.Handler, path, body, signature string) int {
	request := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	if signature != "" {
		request.Header.Set("X-Hub-Signature-256", signature)
	}
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	return recorder.Code
}

func exists(dir, name string) bool {
	_, err := os.Stat(filepath.Join(dir, name))
	return err == nil
}

func TestListenAddrDefaultsToLoopback(t *testing.T) {
	t.Setenv("LISTEN_ADDR", "")
	if got := listenAddr(); got != "127.0.0.1:4444" {
		t.Fatalf("listenAddr() = %q, want 127.0.0.1:4444", got)
	}
	t.Setenv("LISTEN_ADDR", "127.0.0.1:5555")
	if got := listenAddr(); got != "127.0.0.1:5555" {
		t.Fatalf("listenAddr() = %q, want 127.0.0.1:5555", got)
	}
}

func TestSignedRequestRunsScript(t *testing.T) {
	router, dir := setup(t)

	if code := post(router, "/ok", "{}", sign(testSecret, "{}")); code != http.StatusOK {
		t.Fatalf("status = %d, want 200", code)
	}
	if !exists(dir, "ran-ok") {
		t.Fatal("the script did not run")
	}
}

func TestUnsignedOrWronglySignedRequestIsRejected(t *testing.T) {
	router, dir := setup(t)

	if code := post(router, "/ok", "{}", ""); code != http.StatusUnauthorized {
		t.Errorf("no signature: status = %d, want 401", code)
	}
	if code := post(router, "/ok", "{}", sign("other-secret", "{}")); code != http.StatusUnauthorized {
		t.Errorf("wrong signature: status = %d, want 401", code)
	}
	if exists(dir, "ran-ok") {
		t.Fatal("a rejected request ran the script")
	}
}

func TestProjectNameCannotLeaveScriptDirectory(t *testing.T) {
	router, dir := setup(t)

	for _, path := range []string{"/../evil", "/ok/../../evil", "/./ok", "/ok/", "/sub/ok", "/ok.sh"} {
		if code := post(router, path, "{}", sign(testSecret, "{}")); code != http.StatusNotFound {
			t.Errorf("%s: status = %d, want 404", path, code)
		}
	}
	if exists(dir, "ran-evil") || exists(dir, "ran-ok") {
		t.Fatal("an invalid project name ran a script")
	}
}

func TestEmptySecretKeyRejectsEveryRequest(t *testing.T) {
	router, dir := setup(t)
	t.Setenv("SECRET_KEY", "")

	if code := post(router, "/ok", "{}", sign("", "{}")); code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", code)
	}
	if exists(dir, "ran-ok") {
		t.Fatal("a request signed with an empty key ran the script")
	}
}

func TestUnsetSecretKeyRejectsEveryRequest(t *testing.T) {
	router, dir := setup(t)
	os.Unsetenv("SECRET_KEY")

	if code := post(router, "/ok", "{}", sign("", "{}")); code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", code)
	}
	if exists(dir, "ran-ok") {
		t.Fatal("a request ran the script without a configured secret")
	}
}
