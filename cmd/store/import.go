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

package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"strings"
	"time"

	"github.com/schollz/progressbar/v3"

	openfgav1 "github.com/openfga/api/proto/openfga/v1"
	openfga "github.com/openfga/go-sdk"
	"github.com/openfga/go-sdk/client"
	"github.com/spf13/cobra"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	"github.com/openfga/cli/cmd/model"
	"github.com/openfga/cli/internal/authorizationmodel"
	"github.com/openfga/cli/internal/cmdutils"
	"github.com/openfga/cli/internal/fga"
	"github.com/openfga/cli/internal/output"
	"github.com/openfga/cli/internal/storetest"
	"github.com/openfga/cli/internal/tuple"
)

const (
	progressBarWidth         = 40
	progressBarSleepDelay    = 10 // time.Millisecond
	progressBarThrottleValue = 65
	progressBarUpdateDelay   = 5 * time.Millisecond
	maxAssertionsPerWrite    = 100
	// The API accepts at most 20 contextual tuples per assertion.
	maxContextualTuplesPerAssertion = 20
	// The API rejects WriteAssertions requests whose assertions add up to more than 64000 bytes in proto encoding.
	maxAssertionsRequestBytes = 64000
	expressionConditionName   = "$expression"
)

var errExpressionConditionNotSupported = errors.New( //nolint:err113
	"writing tuples with $expression conditions is not yet supported by the OpenFGA Go SDK; " +
		"use 'fga model test' to test models that use inline expressions",
)

// createStore creates a new store with the given client configuration and store data.
func createStore(
	ctx context.Context,
	clientConfig *fga.ClientConfig,
	fgaClient client.SdkClient,
	storeData *storetest.StoreData,
	format authorizationmodel.ModelFormat,
	fileName string,
) (*CreateStoreAndModelResponse, error) {
	storeDataName := storeData.Name
	if storeDataName == "" {
		storeDataName = strings.TrimSuffix(path.Base(fileName), ".fga.yaml")
	}

	// The contain base travels with the store data so that a modular model
	// referenced from the store file keeps its module reads contained on the
	// create path too, exactly as updateStore does.
	createStoreAndModelResponse, err := CreateStoreWithModelContained(
		ctx, fgaClient, storeDataName, storeData.Model, format, storeData.ModelContainBase())
	if err != nil {
		return nil, err
	}

	clientConfig.StoreID = createStoreAndModelResponse.Store.Id

	return createStoreAndModelResponse, nil
}

// updateStore updates an existing store with the given client configuration, store data, and store ID.
func updateStore(
	ctx context.Context,
	clientConfig *fga.ClientConfig,
	fgaClient client.SdkClient,
	storeData *storetest.StoreData,
	format authorizationmodel.ModelFormat,
	storeID string,
) (*CreateStoreAndModelResponse, error) {
	store, err := fgaClient.GetStore(ctx).Execute()

	response := &CreateStoreAndModelResponse{
		Store: client.ClientCreateStoreResponse{
			Id: storeID,
		},
	}

	if err != nil && store != nil {
		response.Store.CreatedAt = store.GetCreatedAt()
		response.Store.Name = store.GetName()
		response.Store.UpdatedAt = store.GetUpdatedAt()
	}

	authModel := authorizationmodel.AuthzModel{}
	clientConfig.StoreID = storeID

	if err := authModel.ReadModelFromStringContained(storeData.Model, format, storeData.ModelContainBase()); err != nil {
		return nil, fmt.Errorf("failed to read model: %w", err)
	}

	modelWriteRes, err := model.Write(ctx, fgaClient, authModel)
	if err != nil {
		return nil, fmt.Errorf("failed to write model: %w", err)
	}

	response.Model = modelWriteRes

	return response, nil
}

// importStore imports store data, either creating a new store or updating an existing one.
func importStore(
	ctx context.Context,
	clientConfig *fga.ClientConfig,
	fgaClient client.SdkClient,
	storeData *storetest.StoreData,
	format authorizationmodel.ModelFormat,
	storeID string,
	maxTuplesPerWrite, maxParallelRequests int,
	fileName string,
) (*CreateStoreAndModelResponse, error) {
	if err := storeData.Validate(); err != nil {
		return nil, err //nolint:wrapcheck
	}

	for _, t := range storeData.Tuples {
		if t.Condition != nil && t.Condition.GetName() == expressionConditionName {
			return nil, errExpressionConditionNotSupported
		}
	}

	response, err := createOrUpdateStore(ctx, clientConfig, fgaClient, storeData, format, storeID, fileName)
	if err != nil {
		return nil, err
	}

	if len(storeData.Tuples) != 0 {
		err = importTuples(
			ctx, fgaClient, storeData.Tuples, maxTuplesPerWrite, maxParallelRequests,
		)
		if err != nil {
			return nil, err
		}
	}

	if len(storeData.Tests) != 0 && response.Model != nil {
		err = importAssertions(ctx, fgaClient, storeData.Tests, response.Store.Id, response.Model.AuthorizationModelId)
		if err != nil {
			return nil, err
		}
	}

	return response, nil
}

func createOrUpdateStore(
	ctx context.Context,
	clientConfig *fga.ClientConfig,
	fgaClient client.SdkClient,
	storeData *storetest.StoreData,
	format authorizationmodel.ModelFormat,
	storeID string,
	fileName string,
) (*CreateStoreAndModelResponse, error) {
	if storeID == "" {
		return createStore(ctx, clientConfig, fgaClient, storeData, format, fileName)
	}

	return updateStore(ctx, clientConfig, fgaClient, storeData, format, storeID)
}

func importTuples(
	ctx context.Context, fgaClient client.SdkClient,
	tuples []openfga.TupleKey,
	maxTuplesPerWrite, maxParallelRequests int,
) error {
	bar := createProgressBar(len(tuples))

	for index := 0; index < len(tuples); index += maxTuplesPerWrite {
		end := min(index+maxTuplesPerWrite, len(tuples))

		writeRequest := client.ClientWriteRequest{
			Writes: tuples[index:end],
		}

		options := client.ClientWriteOptions{
			Conflict: client.ClientWriteConflictOptions{
				OnDuplicateWrites: client.CLIENT_WRITE_REQUEST_ON_DUPLICATE_WRITES_IGNORE,
			},
		}

		if _, err := tuple.ImportTuplesWithoutRampUp(
			ctx, fgaClient, maxTuplesPerWrite, maxParallelRequests, writeRequest, options); err != nil {
			return fmt.Errorf("failed to import tuples: %w", err)
		}

		if err := bar.Add(end - index); err != nil {
			return fmt.Errorf("failed to update progress bar: %w", err)
		}

		time.Sleep(progressBarUpdateDelay)
	}

	if err := bar.Finish(); err != nil {
		return fmt.Errorf("failed to finish progress bar: %w", err)
	}

	return nil
}

func importAssertions(
	ctx context.Context,
	fgaClient client.SdkClient,
	modelTests []storetest.ModelTest,
	storeID string,
	modelID string,
) error {
	var assertions []client.ClientAssertion

	for _, modelTest := range modelTests {
		if len(modelTest.Check) > 0 {
			contextualTuples := modelTest.Tuples
			if len(contextualTuples) > maxContextualTuplesPerAssertion {
				fmt.Fprintf(os.Stderr,
					"Warning: test %q has %d tuples, but assertions accept at most %d contextual tuples, "+
						"so its assertions are written without them\n",
					modelTest.Name, len(contextualTuples), maxContextualTuplesPerAssertion)

				contextualTuples = nil
			}

			checkAssertions := getCheckAssertions(modelTest.Check, contextualTuples)
			assertions = append(assertions, checkAssertions...)
		}
	}

	if len(assertions) > 0 {
		writeOptions := client.ClientWriteAssertionsOptions{
			AuthorizationModelId: &modelID,
			StoreId:              &storeID,
		}

		if len(assertions) > maxAssertionsPerWrite {
			fmt.Fprintf(os.Stderr, "Warning: %d test assertions found, but only the first %d will be written\n",
				len(assertions), maxAssertionsPerWrite)
			assertions = assertions[:maxAssertionsPerWrite]
		}

		dropContextualTuplesOverSizeLimit(assertions)

		_, err := fgaClient.WriteAssertions(ctx).Body(assertions).Options(writeOptions).Execute()
		if err != nil {
			return fmt.Errorf("failed to import test assertions: %w", err)
		}
	}

	return nil
}

// dropContextualTuplesOverSizeLimit removes the contextual tuples of assertions, starting from the last one,
// until the assertions fit in one WriteAssertions request. If they still don't fit, it then removes the
// context of the last assertions too, which earlier CLI versions never wrote either.
func dropContextualTuplesOverSizeLimit(assertions []client.ClientAssertion) {
	sizes := make([]int, len(assertions))
	total := 0

	for i := range assertions {
		sizes[i] = assertionSize(assertions[i])
		total += sizes[i]
	}

	shrink := func(skip func(client.ClientAssertion) bool, drop func(*client.ClientAssertion)) int {
		dropped := 0

		for i := len(assertions) - 1; i >= 0 && total > maxAssertionsRequestBytes; i-- {
			if skip(assertions[i]) {
				continue
			}

			drop(&assertions[i])
			size := assertionSize(assertions[i])
			total -= sizes[i] - size
			sizes[i] = size
			dropped++
		}

		return dropped
	}

	droppedTuples := shrink(
		func(a client.ClientAssertion) bool { return len(a.ContextualTuples) == 0 },
		func(a *client.ClientAssertion) { a.ContextualTuples = nil },
	)
	if droppedTuples > 0 {
		fmt.Fprintf(os.Stderr,
			"Warning: the test assertions are over the API's request size limit, "+
				"so %d of them are written without their test's tuples\n", droppedTuples)
	}

	droppedContexts := shrink(
		func(a client.ClientAssertion) bool { return a.Context == nil },
		func(a *client.ClientAssertion) { a.Context = nil },
	)
	if droppedContexts > 0 {
		fmt.Fprintf(os.Stderr,
			"Warning: the test assertions are still over the API's request size limit, "+
				"so %d of them are written without their check's context\n", droppedContexts)
	}
}

// assertionSize returns the size of the assertion as the server measures it: the SDK's JSON body decoded
// into the API's proto message.
func assertionSize(assertion client.ClientAssertion) int {
	encoded, err := json.Marshal(assertion.ToAssertion())
	if err != nil {
		return 0
	}

	var protoAssertion openfgav1.Assertion
	if err := protojson.Unmarshal(encoded, &protoAssertion); err != nil {
		return len(encoded)
	}

	return proto.Size(&protoAssertion)
}

// getCheckAssertions turns check tests into assertions. Each assertion carries the check's context and the
// test's tuples as contextual tuples, so it holds without writing those tuples to the store.
func getCheckAssertions(
	checkTests []storetest.ModelTestCheck,
	contextualTuples []client.ClientContextualTupleKey,
) []client.ClientAssertion {
	assertions := make([]client.ClientAssertion, 0, len(checkTests))

	for _, checkTest := range checkTests {
		users := storetest.GetEffectiveUsers(checkTest)
		objects := storetest.GetEffectiveObjects(checkTest)

		for _, user := range users {
			for _, object := range objects {
				for relation, expectation := range checkTest.Assertions {
					assertions = append(assertions, client.ClientAssertion{
						User:             user,
						Relation:         relation,
						Object:           object,
						Expectation:      expectation,
						Context:          checkTest.Context,
						ContextualTuples: contextualTuples,
					})
				}
			}
		}
	}

	return assertions
}

func createProgressBar(total int) *progressbar.ProgressBar {
	return progressbar.NewOptions(total,
		progressbar.OptionSetWriter(os.Stderr),
		progressbar.OptionSetDescription("Importing tuples"),
		progressbar.OptionShowCount(),
		progressbar.OptionSetWidth(progressBarWidth),
		progressbar.OptionClearOnFinish(),
		progressbar.OptionFullWidth(),
		progressbar.OptionThrottle(progressBarThrottleValue*progressBarSleepDelay),
		progressbar.OptionShowIts(),
		progressbar.OptionSetItsString("tuples"),
		progressbar.OptionSetPredictTime(true),
		progressbar.OptionSetRenderBlankState(true),
		progressbar.OptionSetTheme(progressbar.Theme{
			Saucer:        "#",
			SaucerPadding: " ",
			BarStart:      "[",
			BarEnd:        "]",
		}),
	)
}

// importCmd represents the get command.
var importCmd = &cobra.Command{
	Use:     "import",
	Short:   "Import Store Data",
	Long:    `Import a store: updating the name, model and appending the global tuples`,
	Example: "fga store import --file=model.fga.yaml",
	RunE: func(cmd *cobra.Command, _ []string) error {
		clientConfig := cmdutils.GetClientConfig(cmd)

		storeID, err := cmd.Flags().GetString("store-id")
		if err != nil {
			return fmt.Errorf("failed to get store-id: %w", err)
		}

		maxTuplesPerWrite, err := cmd.Flags().GetInt("max-tuples-per-write")
		if err != nil {
			return fmt.Errorf("failed to parse max-tuples-per-write due to %w", err)
		}

		maxParallelRequests, err := cmd.Flags().GetInt("max-parallel-requests")
		if err != nil {
			return fmt.Errorf("failed to parse max-parallel-requests due to %w", err)
		}

		fileName, err := cmd.Flags().GetString("file")
		if err != nil {
			return fmt.Errorf("failed to get file name: %w", err)
		}

		allowExternalFiles, err := cmd.Flags().GetBool("allow-external-files")
		if err != nil {
			return fmt.Errorf("failed to get allow-external-files flag: %w", err)
		}

		format, storeData, err := storetest.ReadFromFile(fileName, "", allowExternalFiles)
		if err != nil {
			return fmt.Errorf("failed to read from file: %w", err)
		}

		fgaClient, err := clientConfig.GetFgaClient()
		if err != nil {
			return fmt.Errorf("failed to initialize FGA Client: %w", err)
		}

		createStoreAndModelResponse, err := importStore(
			cmd.Context(), &clientConfig, fgaClient, storeData, format,
			storeID, maxTuplesPerWrite, maxParallelRequests, fileName)
		if err != nil {
			return fmt.Errorf("failed to import store: %w", err)
		}

		// Print the response using output.Display without printing <nil>
		if outputErr := output.Display(createStoreAndModelResponse); outputErr != nil {
			return fmt.Errorf("failed to display output: %w", outputErr)
		}

		return nil
	},
}

func init() {
	importCmd.Flags().String("file", "", "File Name. The file should have the store")
	importCmd.Flags().String("store-id", "", "Store ID")
	importCmd.Flags().Int("max-tuples-per-write", tuple.MaxTuplesPerWrite, "Max tuples per write chunk.")
	importCmd.Flags().Int("max-parallel-requests", tuple.MaxParallelRequests, "Max number of requests to issue to the server in parallel.")                                                                                                //nolint:lll
	importCmd.Flags().Bool("allow-external-files", false, "Allow model_file, tuple_file and tuple_files references in the store file to resolve to paths outside the store file's directory. Only enable this for store files you trust.") //nolint:lll

	if err := importCmd.MarkFlagRequired("file"); err != nil {
		fmt.Printf("error setting flag as required - %v: %v\n", "cmd/models/write", err)
		os.Exit(1)
	}
}
