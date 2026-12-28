/*
Copyright © 2023 OpenFGA

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

	http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

// Package api contains the command that sends a request to any endpoint of the OpenFGA API.
package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strings"

	openfga "github.com/openfga/go-sdk"
	"github.com/spf13/cobra"

	"github.com/openfga/cli/internal/clierrors"
	"github.com/openfga/cli/internal/cmdutils"
	"github.com/openfga/cli/internal/output"
)

const (
	operationName    = "API"
	storeIDParameter = "store_id"
	maxArgs          = 2
)

// APICmd represents the api command.
var APICmd = newAPICmd() //nolint:revive

func newAPICmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "api [method] <path>",
		Short: "Make an Authenticated Request to the OpenFGA API",
		Long: `Send an authenticated request to any OpenFGA API endpoint, and print the response.

The method defaults to GET, or to POST when there is a request body. The path is relative to --api-url, and {store_id} in it is replaced with the store ID.

The request body comes from --data, or from standard input when it is piped. Standard input is not read when the method is GET.`, //nolint:lll
		Example: `fga api stores
fga api post "stores/{store_id}/batch-check" --store-id=01H0H015178Y2V4CX10C2KGHF4 --data @checks.json
fga api "stores/{store_id}/streamed-list-objects" --store-id=01H0H015178Y2V4CX10C2KGHF4 --stream --data '{"type":"document","relation":"reader","user":"user:anne"}'`, //nolint:lll
		Args: cobra.RangeArgs(1, maxArgs),
		RunE: run,
	}

	cmd.Flags().String("store-id", "", "Store ID that replaces {store_id} in the path")
	cmd.Flags().StringP("data", "d", "", "JSON request body. Use @file to read it from a file, or @- to read it from standard input")              //nolint:lll
	cmd.Flags().StringArrayP("query", "q", []string{}, "Query parameter in 'key=value' format (repeat option for multiple values)")                //nolint:lll
	cmd.Flags().Bool("stream", false, "Treat the endpoint as a streaming endpoint, and print each result as it arrives, one JSON object per line") //nolint:lll

	return cmd
}

func run(cmd *cobra.Command, args []string) error {
	method, path := "", args[0]
	if len(args) == maxArgs {
		method, path = strings.ToUpper(args[0]), args[1]
	}

	body, err := readBody(cmd, method)
	if err != nil {
		return err
	}

	if method == "" {
		method = http.MethodGet
		if body != "" {
			method = http.MethodPost
		}
	}

	storeID, _ := cmd.Flags().GetString("store-id")
	query, _ := cmd.Flags().GetStringArray("query")

	request, err := buildRequest(method, path, storeID, query, body)
	if err != nil {
		return err
	}

	clientConfig := cmdutils.GetClientConfig(cmd)

	fgaClient, err := clientConfig.GetFgaClient()
	if err != nil {
		return fmt.Errorf("failed to initialize FGA Client due to %w", err)
	}

	ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt)
	defer stop()

	if stream, _ := cmd.Flags().GetBool("stream"); stream {
		return executeStreaming(ctx, fgaClient.GetAPIExecutor(), request, cmd.OutOrStdout())
	}

	return execute(ctx, fgaClient.GetAPIExecutor(), request, cmd.OutOrStdout())
}

// readBody returns the request body, which is empty if there is none.
func readBody(cmd *cobra.Command, method string) (string, error) {
	data, _ := cmd.Flags().GetString("data")

	var (
		body []byte
		err  error
	)

	switch {
	case data == "@-":
		body, err = io.ReadAll(cmd.InOrStdin())
	case strings.HasPrefix(data, "@"):
		body, err = os.ReadFile(strings.TrimPrefix(data, "@"))
	case cmd.Flags().Changed("data"):
		body = []byte(data)
	case method != http.MethodGet && isPiped(cmd.InOrStdin()):
		body, err = io.ReadAll(cmd.InOrStdin())
	}

	if err != nil {
		return "", fmt.Errorf("failed to read the request body: %w", err)
	}

	body = bytes.TrimSpace(body)
	if len(body) > 0 && !json.Valid(body) {
		return "", clierrors.ValidationError("data", "the request body is not valid JSON")
	}

	return string(body), nil
}

// isPiped returns whether the input is a pipe or a file, and not a terminal or the null device.
func isPiped(input io.Reader) bool {
	file, ok := input.(*os.File)
	if !ok {
		return true
	}

	info, err := file.Stat()

	return err == nil && (info.Mode().IsRegular() || info.Mode()&os.ModeNamedPipe != 0)
}

func buildRequest(method, path, storeID string, query []string, body string) (openfga.APIExecutorRequest, error) {
	path = "/" + strings.TrimPrefix(path, "/")
	builder := openfga.NewAPIExecutorRequestBuilder(operationName, method, path)

	if strings.Contains(path, "{"+storeIDParameter+"}") {
		if storeID == "" {
			return openfga.APIExecutorRequest{}, clierrors.ValidationError("store-id", "the path has {store_id}, but no store ID is set")
		}

		builder = builder.WithPathParameter(storeIDParameter, storeID)
	}

	parameters := url.Values{}

	for _, parameter := range query {
		key, value, found := strings.Cut(parameter, "=")
		if !found || key == "" {
			return openfga.APIExecutorRequest{}, clierrors.ValidationError("query", fmt.Sprintf("expected 'key=value', got %q", parameter))
		}

		parameters.Add(key, value)
	}

	builder = builder.WithQueryParameters(parameters)

	if body != "" {
		builder = builder.WithBody(body)
	}

	return builder.Build(), nil
}

func execute(ctx context.Context, executor openfga.APIExecutor, request openfga.APIExecutorRequest, out io.Writer) error {
	response, err := executor.Execute(ctx, request)
	if err != nil {
		return requestError(err)
	}

	body := bytes.TrimSpace(response.Body)
	if len(body) == 0 {
		return nil
	}

	if json.Valid(body) {
		return output.Display(json.RawMessage(body)) //nolint:wrapcheck
	}

	return printLine(out, body)
}

// executeStreaming prints each result without a buffer, so that another program can read it while the request runs.
func executeStreaming(
	ctx context.Context, executor openfga.APIExecutor, request openfga.APIExecutorRequest, out io.Writer,
) error {
	channel, err := executor.ExecuteStreaming(ctx, request, openfga.DefaultStreamBufferSize)
	if err != nil {
		return requestError(err)
	}
	defer channel.Close()

	// The SDK sends an error before it closes the results, so the results that came before the error are printed first.
	for result := range channel.Results {
		if err := printLine(out, result); err != nil {
			return err
		}
	}

	if err := <-channel.Errors; err != nil {
		return fmt.Errorf("stream failed: %w", err)
	}

	return nil
}

func printLine(out io.Writer, line []byte) error {
	if _, err := fmt.Fprintf(out, "%s\n", line); err != nil {
		return fmt.Errorf("failed to write the response: %w", err)
	}

	return nil
}

// requestError shows the status and the body of an error response of the API.
func requestError(err error) error {
	var apiErr interface {
		error
		Body() []byte
		ResponseStatusCode() int
	}

	if errors.As(err, &apiErr) && apiErr.ResponseStatusCode() != 0 {
		return fmt.Errorf("request failed with status %d: %s", apiErr.ResponseStatusCode(), bytes.TrimSpace(apiErr.Body()))
	}

	return fmt.Errorf("request failed: %w", err)
}
