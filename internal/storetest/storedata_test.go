package storetest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	openfga "github.com/openfga/go-sdk"
	"github.com/openfga/go-sdk/client"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/openfga/cli/internal/authorizationmodel"
)

func writeTempFile(t *testing.T, dir, name, content string) string {
	t.Helper()

	file := filepath.Join(dir, name)

	err := os.WriteFile(file, []byte(content), 0o600)
	if err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}

	return file
}

func TestLoadTuples(t *testing.T) {
	t.Parallel()
	tempDir := t.TempDir()

	tupleContent := `[
  {"user": "user:jon", "relation": "viewer", "object": "document:doc1"},
  {"user": "user:sam", "relation": "editor", "object": "document:doc2"}
]`

	tupleFile := writeTempFile(t, tempDir, "tuples1.json", tupleContent)

	tupleFile2 := writeTempFile(t, tempDir, "tuples2.json", `[
  {"user": "user:jon", "relation": "viewer", "object": "document:doc1"},
  {"user": "user:amy", "relation": "editor", "object": "document:doc3"}
]`)

	cases := []struct {
		name         string
		storeData    StoreData
		expectErr    bool
		expectTuples int
	}{
		{
			name:         "no tuple file or tuple files",
			storeData:    StoreData{},
			expectTuples: 0,
		},
		{
			name: "single tuple_file",
			storeData: StoreData{
				TupleFile: filepath.Base(tupleFile),
			},
			expectTuples: 2,
		},
		{
			name: "multiple tuple_files no dedup",
			storeData: StoreData{
				TupleFiles: []string{filepath.Base(tupleFile), filepath.Base(tupleFile2)},
			},
			expectTuples: 4,
		},
		{
			name: "combined tuple_file and tuple_files",
			storeData: StoreData{
				TupleFile:  filepath.Base(tupleFile),
				TupleFiles: []string{filepath.Base(tupleFile2)},
			},
			expectTuples: 4,
		},
		{
			name: "test-level tuple file with error",
			storeData: StoreData{
				TupleFile: filepath.Base(tupleFile),
				Tests: []ModelTest{{
					Name:      "test1",
					TupleFile: "invalid.json",
				}},
			},
			expectErr: true,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			err := testCase.storeData.LoadTuples(tempDir, false)

			if testCase.expectErr {
				if err == nil {
					t.Errorf("expected error but got nil")
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}

				if got := len(testCase.storeData.Tuples); got != testCase.expectTuples {
					t.Errorf("expected %d tuples, got %d", testCase.expectTuples, got)
				}
			}
		})
	}
}

func TestReadFromFileWithDynamicCondition(t *testing.T) {
	t.Parallel()

	contents := strings.Join([]string{
		"name: dynamic-condition",
		"model: |",
		"  model",
		"    schema 1.1",
		"  type agent",
		"  type tool",
		"    relations",
		"      define can_call: [agent with $expression]",
		"tuples:",
		"  - user: agent:alice-claude",
		"    relation: can_call",
		"    object: tool:slack_send_message",
		"    condition:",
		"      name: $expression",
		"      context:",
		`        expression: "channel_name == '#product-announcements'"`,
		"        parameters:",
		"          channel_name: string",
		"tests: []",
	}, "\n")
	file := writeTempFile(t, t.TempDir(), "dynamic-condition.fga.yaml", contents)

	_, storeData, err := ReadFromFile(file, "", false)
	require.NoError(t, err)
	require.Len(t, storeData.Tuples, 1)
	require.NotNil(t, storeData.Tuples[0].Condition)
	assert.Equal(t, "$expression", storeData.Tuples[0].Condition.Name)
	assert.Equal(t, map[string]any{
		"expression": "channel_name == '#product-announcements'",
		"parameters": map[string]any{"channel_name": "string"},
	}, *storeData.Tuples[0].Condition.Context)
}

func TestRunTestsWithDynamicConditionFromFile(t *testing.T) {
	t.Parallel()

	_, storeData, err := ReadFromFile("../../tests/fixtures/dynamic-condition.fga.yaml", "", false)
	require.NoError(t, err)

	results, err := RunTests(t.Context(), nil, storeData, authorizationmodel.ModelFormatDefault, LocalServerConfig{
		MaxTypesPerAuthorizationModel: 100,
	})
	require.NoError(t, err)
	require.Len(t, results.Results, 1)

	testResult := results.Results[0]
	for _, r := range testResult.CheckResults {
		assert.True(t, r.TestResult, "check %s/%s/%s failed: got %v, want %v", r.Request.User, r.Request.Relation, r.Request.Object, r.Got, r.Expected)
	}
}

func TestStoreDataValidate(t *testing.T) {
	t.Parallel()

	validSingle := StoreData{Tests: []ModelTest{{Name: "t1", Check: []ModelTestCheck{{
		User: "user:1", Object: "doc:1", Assertions: map[string]bool{"read": true},
	}}}}}
	assert.NoError(t, validSingle.Validate())

	validUsers := StoreData{Tests: []ModelTest{{Name: "t1", Check: []ModelTestCheck{{
		Users: []string{"user:1", "user:2"}, Object: "doc:1", Assertions: map[string]bool{"read": true},
	}}}}}
	assert.NoError(t, validUsers.Validate())

	validObjects := StoreData{Tests: []ModelTest{{Name: "t1", Check: []ModelTestCheck{{
		User: "user:1", Objects: []string{"doc:1", "doc:2"}, Assertions: map[string]bool{"read": true},
	}}}}}
	assert.NoError(t, validObjects.Validate())

	invalidBoth := StoreData{Tests: []ModelTest{{Name: "t1", Check: []ModelTestCheck{{
		User: "user:1", Users: []string{"user:2"}, Object: "doc:1", Assertions: map[string]bool{"read": true},
	}}}}}
	require.Error(t, invalidBoth.Validate())

	invalidObjectBoth := StoreData{Tests: []ModelTest{{Name: "t1", Check: []ModelTestCheck{{
		User: "user:1", Object: "doc:1", Objects: []string{"doc:2"}, Assertions: map[string]bool{"read": true},
	}}}}}
	require.Error(t, invalidObjectBoth.Validate())

	invalidNone := StoreData{Tests: []ModelTest{{Name: "t1", Check: []ModelTestCheck{{
		User: "user:1", Assertions: map[string]bool{"read": true},
	}}}}}
	require.Error(t, invalidNone.Validate())

	userFilter := []openfga.UserTypeFilter{{Type: "user"}}

	validListUsers := StoreData{Tests: []ModelTest{{Name: "t1", ListUsers: []ModelTestListUsers{{
		Object: "doc:1", UserFilter: userFilter,
	}}}}}
	require.NoError(t, validListUsers.Validate())

	invalidListUsersObject := StoreData{Tests: []ModelTest{{Name: "t1", ListUsers: []ModelTestListUsers{{
		Object: "doc1", UserFilter: userFilter,
	}}}}}
	require.ErrorContains(t, invalidListUsersObject.Validate(), ErrListUsersObjectInvalid.Error())

	missingUserFilter := StoreData{Tests: []ModelTest{{Name: "t1", ListUsers: []ModelTestListUsers{{
		Object: "doc:1",
	}}}}}
	require.ErrorContains(t, missingUserFilter.Validate(), ErrUserFilterRequired.Error())
}

func TestFriendlyFailuresDisplaySeparatesChecksAndListUsers(t *testing.T) {
	t.Parallel()

	result := TestResult{
		Name:         "t1",
		CheckResults: []ModelTestCheckSingleResult{{Expected: true, Got: openfga.PtrBool(false)}},
		ListUsersResults: []ModelTestListUsersSingleResult{{
			Request:  client.ClientListUsersRequest{UserFilters: []openfga.UserTypeFilter{{Type: "user"}}},
			Expected: ModelTestListUsersAssertion{Users: []string{"user:1"}},
		}},
	}

	assert.Contains(t, result.FriendlyFailuresDisplay(), "Checks (0/1 passing) | ListUsers (0/1 passing)")
}

func TestModelTestCheckStructTagsOmitEmpty(t *testing.T) {
	t.Parallel()

	// Test that struct can handle single user/object
	checkSingle := ModelTestCheck{
		User:       "user:anne",
		Object:     "folder:product-2021",
		Assertions: map[string]bool{"can_view": true},
	}
	assert.NotEmpty(t, checkSingle.User)
	assert.Empty(t, checkSingle.Users)
	assert.NotEmpty(t, checkSingle.Object)
	assert.Empty(t, checkSingle.Objects)

	// Test that struct can handle multiple users
	checkUsers := ModelTestCheck{
		Users:      []string{"user:anne", "user:bob"},
		Object:     "folder:product-2021",
		Assertions: map[string]bool{"can_view": true},
	}
	assert.Empty(t, checkUsers.User)
	assert.NotEmpty(t, checkUsers.Users)
	assert.Len(t, checkUsers.Users, 2)

	// Test that struct can handle multiple objects
	checkObjects := ModelTestCheck{
		User:       "user:anne",
		Objects:    []string{"folder:product-2021", "folder:product-2022"},
		Assertions: map[string]bool{"can_view": true},
	}
	assert.NotEmpty(t, checkObjects.User)
	assert.Empty(t, checkObjects.Object)
	assert.NotEmpty(t, checkObjects.Objects)
	assert.Len(t, checkObjects.Objects, 2)
}
