package storetest

import (
	"errors"
	"testing"

	openfga "github.com/openfga/go-sdk"
	"github.com/openfga/go-sdk/client"
	"github.com/stretchr/testify/assert"
)

func checkResult(user, relation, object string, expected bool, got *bool, err error) ModelTestCheckSingleResult {
	return ModelTestCheckSingleResult{
		Request:  client.ClientCheckRequest{User: user, Relation: relation, Object: object},
		Expected: expected,
		Got:      got,
		Error:    err,
	}
}

func listObjectsResult(user, relation, objectType string, expected, got []string) ModelTestListObjectsSingleResult {
	return ModelTestListObjectsSingleResult{
		Request:  client.ClientListObjectsRequest{User: user, Relation: relation, Type: objectType},
		Expected: expected,
		Got:      got,
	}
}

func listUsersResult(object, relation, userType string, expected, got []string) ModelTestListUsersSingleResult {
	fgaObject, _ := convertStoreObjectToObject(object)

	return ModelTestListUsersSingleResult{
		Request: client.ClientListUsersRequest{
			Object:      fgaObject,
			Relation:    relation,
			UserFilters: []openfga.UserTypeFilter{{Type: userType}},
		},
		Expected: ModelTestListUsersAssertion{Users: expected},
		Got:      ModelTestListUsersAssertion{Users: got},
	}
}

func TestTestResultFriendlyFailuresDisplay(t *testing.T) {
	t.Parallel()

	trueValue, falseValue := true, false

	testCases := map[string]struct {
		result   TestResult
		expected string
	}{
		"passing test": {
			result: TestResult{
				Name: "test-1",
				CheckResults: []ModelTestCheckSingleResult{
					checkResult("user:anne", "can_view", "folder:1", true, &trueValue, nil),
				},
				ListObjectsResults: []ModelTestListObjectsSingleResult{
					listObjectsResult("user:anne", "can_view", "folder", []string{"folder:1"}, []string{"folder:1"}),
				},
			},
			expected: "",
		},
		"failing check": {
			result: TestResult{
				Name: "test-1",
				CheckResults: []ModelTestCheckSingleResult{
					checkResult("user:anne", "can_view", "folder:1", true, &trueValue, nil),
					checkResult("user:anne", "can_share", "folder:1", false, &trueValue, nil),
				},
				ListObjectsResults: []ModelTestListObjectsSingleResult{
					listObjectsResult("user:anne", "can_view", "folder", []string{"folder:1"}, []string{"folder:1"}),
				},
			},
			expected: "(FAILING) test-1: Checks (1/2 passing) | ListObjects (1/1 passing)\n" +
				"ⅹ Check(user=user:anne,relation=can_share,object=folder:1): expected=false, got=true",
		},
		"check that errored": {
			result: TestResult{
				Name: "test-1",
				CheckResults: []ModelTestCheckSingleResult{
					checkResult("user:beth", "editor", "document:roadmap", true, nil, errors.New("relation not found")),
				},
			},
			expected: "(FAILING) test-1: Checks (0/1 passing)\n" +
				"ⅹ Check(user=user:beth,relation=editor,object=document:roadmap): expected=true, got=N/A, " +
				"error=relation not found",
		},
		"failing assertions of every kind": {
			result: TestResult{
				Name: "test-1",
				CheckResults: []ModelTestCheckSingleResult{
					checkResult("user:carl", "can_write", "folder:2", true, &falseValue, nil),
				},
				ListObjectsResults: []ModelTestListObjectsSingleResult{
					listObjectsResult("user:beth", "can_write", "document", []string{"document:roadmap"}, []string{}),
				},
				ListUsersResults: []ModelTestListUsersSingleResult{
					listUsersResult("folder:1", "can_view", "user", []string{"user:anne"}, []string{}),
				},
			},
			expected: "(FAILING) test-1: Checks (0/1 passing) | ListObjects (0/1 passing) | ListUsers (0/1 passing)\n" +
				"ⅹ Check(user=user:carl,relation=can_write,object=folder:2): expected=true, got=false\n" +
				"ⅹ ListObjects(user=user:beth,relation=can_write,type=document): expected=[document:roadmap], got=[]\n" +
				"ⅹ ListUsers(object={Type:folder Id:1},relation=can_view,user_filter={Type:user Relation:<nil>}): " +
				"expected={Users:[user:anne]}, got={Users:[]}",
		},
		"checks and list users without list objects": {
			result: TestResult{
				Name: "test-1",
				CheckResults: []ModelTestCheckSingleResult{
					checkResult("user:anne", "can_view", "folder:2", true, &falseValue, nil),
				},
				ListUsersResults: []ModelTestListUsersSingleResult{
					listUsersResult("document:roadmap", "viewer", "group", []string{"group:eng"}, []string{"group:eng"}),
				},
			},
			expected: "(FAILING) test-1: Checks (0/1 passing) | ListUsers (1/1 passing)\n" +
				"ⅹ Check(user=user:anne,relation=can_view,object=folder:2): expected=true, got=false",
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, testCase.expected, testCase.result.FriendlyFailuresDisplay())
		})
	}
}
