package api

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const storeID = "01H0H015178Y2V4CX10C2KGHF4"

type received struct {
	method, uri, body, accept, token, header string
}

// server records the last request, and answers it with the status and the body.
func server(t *testing.T, status int, response string) (*httptest.Server, *received) {
	t.Helper()

	last := &received{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		*last = received{
			method: r.Method,
			uri:    r.URL.RequestURI(),
			body:   string(body),
			accept: r.Header.Get("Accept"),
			token:  r.Header.Get("Authorization"),
			header: r.Header.Get("X-Test"),
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = io.WriteString(w, response)
	}))
	t.Cleanup(srv.Close)

	return srv, last
}

// runAPI runs the command as a subcommand does, with the flags that the root command has.
func runAPI(t *testing.T, srv *httptest.Server, stdin string, args ...string) (string, error) {
	t.Helper()

	var out bytes.Buffer

	cmd := newAPICmd()
	cmd.SilenceUsage = true
	cmd.SilenceErrors = true
	cmd.Flags().String("api-url", srv.URL, "")
	cmd.Flags().String("api-token", "", "")
	cmd.Flags().StringArray("custom-headers", nil, "")
	cmd.SetIn(strings.NewReader(stdin))
	cmd.SetOut(&out)
	cmd.SetArgs(args)

	err := cmd.ExecuteContext(t.Context())

	return out.String(), err
}

func TestRequest(t *testing.T) {
	t.Parallel()

	file := filepath.Join(t.TempDir(), "body.json")
	require.NoError(t, os.WriteFile(file, []byte(`{"from":"file"}`), 0o600))

	tests := map[string]struct {
		args  []string
		stdin string
		want  received
	}{
		"GET is the default with no body": {
			args: []string{"stores"},
			want: received{method: "GET", uri: "/stores"},
		},
		"POST is the default with a body": {
			args: []string{"/stores", "--data", `{"name":"demo"}`},
			want: received{method: "POST", uri: "/stores", body: `{"name":"demo"}`},
		},
		"the method has any case": {
			args: []string{"delete", "/stores/x"},
			want: received{method: "DELETE", uri: "/stores/x"},
		},
		"a method overrides the default": {
			args: []string{"put", "stores/x", "-d", `{}`},
			want: received{method: "PUT", uri: "/stores/x", body: `{}`},
		},
		"the body comes from a file": {
			args:  []string{"stores", "--data", "@" + file},
			stdin: `{"from":"stdin"}`,
			want:  received{method: "POST", uri: "/stores", body: `{"from":"file"}`},
		},
		"the body comes from standard input": {
			args:  []string{"stores", "--data", "@-"},
			stdin: "{\"from\":\"stdin\"}\n",
			want:  received{method: "POST", uri: "/stores", body: `{"from":"stdin"}`},
		},
		"the body comes from a pipe without the flag": {
			args:  []string{"stores"},
			stdin: `{"from":"pipe"}`,
			want:  received{method: "POST", uri: "/stores", body: `{"from":"pipe"}`},
		},
		"an explicit GET leaves the pipe alone": {
			args:  []string{"get", "stores"},
			stdin: `{"from":"pipe"}`,
			want:  received{method: "GET", uri: "/stores"},
		},
		"query parameters are added and escaped": {
			args: []string{"stores", "-q", "page_size=10", "-q", "name=a=b &c", "-q", "tag=1", "-q", "tag=2"},
			want: received{method: "GET", uri: "/stores?name=a%3Db+%26c&page_size=10&tag=1&tag=2"},
		},
		"the store ID replaces its placeholder": {
			args: []string{"stores/{store_id}/check", "--store-id", storeID, "-d", `{}`},
			want: received{method: "POST", uri: "/stores/" + storeID + "/check", body: `{}`},
		},
		"the token and the custom headers are sent": {
			args: []string{"stores", "--api-token", "secret", "--custom-headers", "X-Test: yes"},
			want: received{method: "GET", uri: "/stores", token: "Bearer secret", header: "yes"},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			srv, got := server(t, http.StatusNoContent, "")

			_, err := runAPI(t, srv, test.stdin, test.args...)

			require.NoError(t, err)

			test.want.accept = "application/json"
			assert.Equal(t, test.want, *got)
		})
	}
}

func TestInvalidInput(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		args []string
		want string
	}{
		"no path":               {args: nil, want: "accepts between 1 and 2 arg(s)"},
		"no store ID":           {args: []string{"stores/{store_id}"}, want: "no store ID is set"},
		"another placeholder":   {args: []string{"stores/{other}"}, want: "not all path parameters were provided"},
		"query with no value":   {args: []string{"stores", "-q", "page_size"}, want: `expected 'key=value', got "page_size"`},
		"query with no key":     {args: []string{"stores", "-q", "=1"}, want: `expected 'key=value', got "=1"`},
		"body that is not JSON": {args: []string{"stores", "-d", "{"}, want: "not valid JSON"},
		"file that is missing":  {args: []string{"stores", "-d", "@missing.json"}, want: "failed to read the request body"},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			srv, got := server(t, http.StatusOK, "{}")

			_, err := runAPI(t, srv, "", test.args...)

			require.ErrorContains(t, err, test.want)
			assert.Empty(t, *got, "no request is sent")
		})
	}
}

func TestErrorResponse(t *testing.T) {
	t.Parallel()

	const body = `{"code":"validation_error","message":"bad relation"}`

	for _, flag := range []string{"--stream=false", "--stream"} {
		t.Run(flag, func(t *testing.T) {
			t.Parallel()

			srv, _ := server(t, http.StatusBadRequest, body)

			out, err := runAPI(t, srv, "", "stores", flag)

			require.EqualError(t, err, "request failed with status 400: "+body)
			assert.Empty(t, out)
		})
	}
}

func TestResponseThatIsNotJSON(t *testing.T) {
	t.Parallel()

	srv, _ := server(t, http.StatusOK, "{\"result\":1}\n{\"result\":2}\n")

	out, err := runAPI(t, srv, "", "stores")

	require.NoError(t, err)
	assert.Equal(t, "{\"result\":1}\n{\"result\":2}\n", out)
}

func TestStream(t *testing.T) {
	t.Parallel()

	srv, got := server(t, http.StatusOK, "{\"result\":{\"object\":\"document:1\"}}\n{\"result\":{\"object\":\"document:2\"}}\n")

	out, err := runAPI(t, srv, "", "stores/{store_id}/streamed-list-objects", "--store-id", storeID, "--stream", "-d", "{}")

	require.NoError(t, err)
	assert.Equal(t, "{\"object\":\"document:1\"}\n{\"object\":\"document:2\"}\n", out)
	assert.Equal(t, "application/x-ndjson", got.accept)
	assert.Equal(t, "POST", got.method)
}

func TestStreamErrorAfterResults(t *testing.T) {
	t.Parallel()

	var response strings.Builder
	for range 50 {
		response.WriteString("{\"result\":{\"object\":\"document:1\"}}\n")
	}

	response.WriteString("{\"error\":{\"code\":13,\"message\":\"deadline exceeded\"}}\n")

	srv, _ := server(t, http.StatusOK, response.String())

	out, err := runAPI(t, srv, "", "stores", "--stream")

	require.EqualError(t, err, "stream failed: deadline exceeded")
	assert.Equal(t, 50, strings.Count(out, "\n"))
}

// lineWriter gives each write to the test, which shows that the output has no buffer.
type lineWriter chan string

func (w lineWriter) Write(line []byte) (int, error) {
	w <- string(line)

	return len(line), nil
}

func TestStreamPrintsEachResultAsItArrives(t *testing.T) {
	t.Parallel()

	wait := make(chan struct{})
	release := sync.OnceFunc(func() { close(wait) })
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, "{\"result\":1}\n")
		_ = http.NewResponseController(w).Flush()

		<-wait

		_, _ = io.WriteString(w, "{\"result\":2}\n")
	}))
	defer srv.Close()

	lines := make(lineWriter)
	done := make(chan error, 1)
	cmd := newAPICmd()
	cmd.Flags().String("api-url", srv.URL, "")
	cmd.SetIn(strings.NewReader(""))
	cmd.SetOut(lines)
	cmd.SetArgs([]string{"stores", "--stream"})

	go func() { done <- cmd.ExecuteContext(t.Context()) }()

	for _, want := range []string{"1\n", "2\n"} {
		select {
		case line := <-lines:
			assert.Equal(t, want, line)
		case <-time.After(10 * time.Second):
			release()
			t.Fatal("the result did not arrive")
		}

		if want == "1\n" {
			release()
		}
	}

	require.NoError(t, <-done)
}
