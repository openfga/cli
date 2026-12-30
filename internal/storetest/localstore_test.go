package storetest

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/openfga/go-sdk/client"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/openfga/cli/internal/authorizationmodel"
)

// buildModelWithNTypes returns a valid FGA model DSL string with n type definitions.
func buildModelWithNTypes(n int) string {
	var builder strings.Builder

	builder.WriteString("model\n  schema 1.1\n\ntype user\n")

	for i := 1; i < n; i++ {
		fmt.Fprintf(&builder, "\ntype resource%d\n  relations\n    define owner: [user]\n", i)
	}

	return builder.String()
}

func TestGetLocalServerModelAndTuples_MaxTypesLimit(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name        string
		numTypes    int
		maxTypes    int
		expectError bool
	}{
		{
			name:        "model within default limit succeeds",
			numTypes:    6,
			maxTypes:    100,
			expectError: false,
		},
		{
			name:        "model exceeding custom limit fails",
			numTypes:    6,
			maxTypes:    5,
			expectError: true,
		},
		{
			name:        "model within custom limit succeeds",
			numTypes:    6,
			maxTypes:    10,
			expectError: false,
		},
		{
			name:        "model at exact custom limit succeeds",
			numTypes:    5,
			maxTypes:    5,
			expectError: false,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			model := buildModelWithNTypes(testCase.numTypes)
			storeData := &StoreData{Model: model}
			config := LocalServerConfig{MaxTypesPerAuthorizationModel: testCase.maxTypes}

			fgaServer, authModel, stopFn, err := getLocalServerModelAndTuples(
				storeData, authorizationmodel.ModelFormatDefault, config,
			)
			require.NoError(t, err)

			defer stopFn()

			assert.NotNil(t, fgaServer)
			assert.NotNil(t, authModel)

			// Try writing the model to the embedded server — this is where the limit is enforced
			_, _, err = initLocalStore(context.Background(), fgaServer, authModel.GetProtoModel(), nil)

			if testCase.expectError {
				require.Error(t, err)
				assert.Contains(t, err.Error(), "exceeds the allowed limit")
			} else {
				require.NoError(t, err)
			}
		})
	}
}

// buildNestedFoldersStoreData returns store data in which user:anne can view folder:1 only through
// the given number of nested parent folders, with a test that checks this access.
func buildNestedFoldersStoreData(depth int) *StoreData {
	tuples := []client.ClientContextualTupleKey{
		{User: "user:anne", Relation: "viewer", Object: fmt.Sprintf("folder:%d", depth+1)},
	}

	for i := 1; i <= depth; i++ {
		tuples = append(tuples, client.ClientContextualTupleKey{
			User:     fmt.Sprintf("folder:%d", i+1),
			Relation: "parent",
			Object:   fmt.Sprintf("folder:%d", i),
		})
	}

	return &StoreData{
		Model: `model
  schema 1.1

type user

type folder
  relations
    define parent: [folder]
    define viewer: [user] or viewer from parent`,
		Tuples: tuples,
		Tests: []ModelTest{{
			Name: "nested-folders",
			Check: []ModelTestCheck{{
				User:       "user:anne",
				Object:     "folder:1",
				Assertions: map[string]bool{"viewer": true},
			}},
		}},
	}
}

func TestRunTests_ResolveNodeLimits(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name        string
		depth       int
		config      LocalServerConfig
		expectError bool
	}{
		{
			name:   "nesting within the default resolve node limit passes",
			depth:  10,
			config: LocalServerConfig{},
		},
		{
			name:        "nesting beyond the default resolve node limit fails",
			depth:       30,
			config:      LocalServerConfig{},
			expectError: true,
		},
		{
			name:   "nesting within a raised resolve node limit passes",
			depth:  30,
			config: LocalServerConfig{ResolveNodeLimit: 50},
		},
		{
			name:        "nesting beyond a lowered resolve node limit fails",
			depth:       10,
			config:      LocalServerConfig{ResolveNodeLimit: 5},
			expectError: true,
		},
		{
			name:   "resolve node breadth limit of one passes",
			depth:  10,
			config: LocalServerConfig{ResolveNodeBreadthLimit: 1},
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			testCase.config.MaxTypesPerAuthorizationModel = 100

			results, err := RunTests(
				t.Context(),
				nil,
				buildNestedFoldersStoreData(testCase.depth),
				authorizationmodel.ModelFormatDefault,
				testCase.config,
			)
			require.NoError(t, err)
			require.Len(t, results.Results, 1)
			require.Len(t, results.Results[0].CheckResults, 1)

			checkResult := results.Results[0].CheckResults[0]
			if testCase.expectError {
				require.Error(t, checkResult.Error)
				assert.Contains(t, checkResult.Error.Error(), "too many rewrite rules")
				assert.False(t, results.IsPassing())
			} else {
				require.NoError(t, checkResult.Error)
				assert.True(t, results.IsPassing())
			}
		})
	}
}
