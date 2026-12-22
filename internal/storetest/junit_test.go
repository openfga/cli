package storetest

import (
	"bytes"
	"encoding/xml"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWriteJUnitReport(t *testing.T) {
	t.Parallel()

	trueValue, falseValue := true, false

	files := []TestFileResults{
		{
			File: "tests/folders.fga.yaml",
			Results: TestResults{Results: []TestResult{
				{
					Name: "owners-can-view",
					CheckResults: []ModelTestCheckSingleResult{
						checkResult("user:anne", "can_view", "folder:1", true, &trueValue, nil),
					},
					Duration: 1500 * time.Millisecond,
				},
				{
					Name: "owners-can-share",
					CheckResults: []ModelTestCheckSingleResult{
						checkResult("user:anne", "can_view", "folder:1", true, &trueValue, nil),
						checkResult("user:anne", "can_share", "folder:1", true, &falseValue, nil),
					},
					ListObjectsResults: []ModelTestListObjectsSingleResult{
						listObjectsResult("user:anne", "can_view", "folder", []string{"folder:1"}, []string{"folder:1"}),
					},
					Duration: 250 * time.Millisecond,
				},
			}},
		},
		{
			File: "tests/documents.fga.yaml",
			Results: TestResults{Results: []TestResult{
				{
					Name: "editors-can-edit",
					CheckResults: []ModelTestCheckSingleResult{
						checkResult("user:beth", "can_view", "document:roadmap", false, &trueValue, nil),
						checkResult("user:beth", "editor", "document:roadmap", true, nil, errors.New("relation not found")),
					},
					Duration: 2 * time.Millisecond,
				},
				{
					CheckResults: []ModelTestCheckSingleResult{
						checkResult("user:carl", "can_view", "document:roadmap", false, &falseValue, nil),
					},
				},
			}},
		},
	}

	var report bytes.Buffer

	require.NoError(t, WriteJUnitReport(&report, files))

	expected := `<?xml version="1.0" encoding="UTF-8"?>
<testsuites tests="4" failures="1" errors="1" time="1.752">
  <testsuite name="tests/folders.fga.yaml" tests="2" failures="1" errors="0" time="1.750">
    <testcase name="owners-can-view" classname="tests/folders.fga.yaml" time="1.500"></testcase>
    <testcase name="owners-can-share" classname="tests/folders.fga.yaml" time="0.250">
      <failure message="Checks (1/2 passing) | ListObjects (1/1 passing)">ⅹ Check(user=user:anne,relation=can_share,object=folder:1): expected=true, got=false</failure>
    </testcase>
  </testsuite>
  <testsuite name="tests/documents.fga.yaml" tests="2" failures="0" errors="1" time="0.002">
    <testcase name="editors-can-edit" classname="tests/documents.fga.yaml" time="0.002">
      <error message="Checks (0/2 passing)">ⅹ Check(user=user:beth,relation=can_view,object=document:roadmap): expected=false, got=true&#xA;ⅹ Check(user=user:beth,relation=editor,object=document:roadmap): expected=true, got=N/A, error=relation not found</error>
    </testcase>
    <testcase name="test-2" classname="tests/documents.fga.yaml" time="0.000"></testcase>
  </testsuite>
</testsuites>
`
	assert.Equal(t, expected, report.String())
}

// Tests in different files can have the same name, so each test case is identified by its file too.
func TestWriteJUnitReportWithSameTestNamesInDifferentFiles(t *testing.T) {
	t.Parallel()

	files := []TestFileResults{
		{
			File:    "stores/a/store.fga.yaml",
			Results: TestResults{Results: []TestResult{{Name: "admins-can-view"}, {}}},
		},
		{
			File:    "stores/b/store.fga.yaml",
			Results: TestResults{Results: []TestResult{{Name: "admins-can-view"}, {}}},
		},
	}

	var report bytes.Buffer

	require.NoError(t, WriteJUnitReport(&report, files))

	var parsed junitTestSuites

	require.NoError(t, xml.Unmarshal(report.Bytes(), &parsed))
	require.Len(t, parsed.TestSuites, 2)

	type testCaseID struct{ classname, name string }

	testCaseIDs := map[testCaseID]bool{}

	for _, suite := range parsed.TestSuites {
		for _, testCase := range suite.TestCases {
			assert.Equal(t, suite.Name, testCase.Classname)

			testCaseIDs[testCaseID{testCase.Classname, testCase.Name}] = true
		}
	}

	assert.Equal(t, map[testCaseID]bool{
		{"stores/a/store.fga.yaml", "admins-can-view"}: true,
		{"stores/a/store.fga.yaml", "test-2"}:          true,
		{"stores/b/store.fga.yaml", "admins-can-view"}: true,
		{"stores/b/store.fga.yaml", "test-2"}:          true,
	}, testCaseIDs)
}

func TestWriteJUnitReportWithoutResults(t *testing.T) {
	t.Parallel()

	var report bytes.Buffer

	require.NoError(t, WriteJUnitReport(&report, nil))

	assert.Equal(t, `<?xml version="1.0" encoding="UTF-8"?>
<testsuites tests="0" failures="0" errors="0" time="0.000"></testsuites>
`, report.String())
}

func TestWriteJUnitReportFromTestRun(t *testing.T) {
	t.Parallel()

	contents := strings.Join([]string{
		"name: folders",
		"model: |",
		"  model",
		"    schema 1.1",
		"  type user",
		"  type folder",
		"    relations",
		"      define owner: [user]",
		"      define can_view: owner",
		"tuples:",
		"  - user: user:anne",
		"    relation: owner",
		"    object: folder:1",
		"tests:",
		"  - name: owners-can-view",
		"    check:",
		"      - user: user:anne",
		"        object: folder:1",
		"        assertions:",
		"          can_view: true",
		"  - name: others-can-view",
		"    check:",
		"      - user: user:beth",
		"        object: folder:1",
		"        assertions:",
		"          can_view: true",
	}, "\n")
	file := writeTempFile(t, t.TempDir(), "folders.fga.yaml", contents)

	format, storeData, err := ReadFromFile(file, "", false)
	require.NoError(t, err)

	results, err := RunTests(t.Context(), nil, storeData, format, LocalServerConfig{
		MaxTypesPerAuthorizationModel: 100,
	})
	require.NoError(t, err)

	var report bytes.Buffer

	require.NoError(t, WriteJUnitReport(&report, []TestFileResults{{File: file, Results: results}}))

	var parsed junitTestSuites

	require.NoError(t, xml.Unmarshal(report.Bytes(), &parsed))

	assert.Equal(t, 2, parsed.Tests)
	assert.Equal(t, 1, parsed.Failures)
	assert.Equal(t, 0, parsed.Errors)
	require.Len(t, parsed.TestSuites, 1)

	suite := parsed.TestSuites[0]
	assert.Equal(t, file, suite.Name)
	require.Len(t, suite.TestCases, 2)

	assert.Equal(t, "owners-can-view", suite.TestCases[0].Name)
	assert.Equal(t, file, suite.TestCases[0].Classname)
	assert.Nil(t, suite.TestCases[0].Failure)
	assert.Nil(t, suite.TestCases[0].Error)

	assert.Equal(t, "others-can-view", suite.TestCases[1].Name)
	assert.Equal(t, file, suite.TestCases[1].Classname)
	assert.Nil(t, suite.TestCases[1].Error)
	require.NotNil(t, suite.TestCases[1].Failure)
	assert.Equal(t, "Checks (0/1 passing)", suite.TestCases[1].Failure.Message)
	assert.Equal(t,
		"ⅹ Check(user=user:beth,relation=can_view,object=folder:1): expected=true, got=false",
		suite.TestCases[1].Failure.Body)

	for _, result := range results.Results {
		assert.Positive(t, result.Duration, "test %s should have a duration", result.Name)
	}
}
