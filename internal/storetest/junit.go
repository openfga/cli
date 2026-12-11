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

package storetest

import (
	"encoding/xml"
	"fmt"
	"io"
	"time"
)

// TestFileResults holds the results of the tests read from a single test file.
type TestFileResults struct {
	File    string
	Results TestResults
}

type junitTestSuites struct {
	XMLName    xml.Name         `xml:"testsuites"`
	Tests      int              `xml:"tests,attr"`
	Failures   int              `xml:"failures,attr"`
	Errors     int              `xml:"errors,attr"`
	Time       string           `xml:"time,attr"`
	TestSuites []junitTestSuite `xml:"testsuite"`
}

type junitTestSuite struct {
	Name      string          `xml:"name,attr"`
	Tests     int             `xml:"tests,attr"`
	Failures  int             `xml:"failures,attr"`
	Errors    int             `xml:"errors,attr"`
	Time      string          `xml:"time,attr"`
	TestCases []junitTestCase `xml:"testcase"`
}

type junitTestCase struct {
	Name      string        `xml:"name,attr"`
	Classname string        `xml:"classname,attr"`
	Time      string        `xml:"time,attr"`
	Failure   *junitFailure `xml:"failure,omitempty"`
	Error     *junitFailure `xml:"error,omitempty"`
}

// junitFailure describes why a test case failed or errored.
type junitFailure struct {
	Message string `xml:"message,attr"`
	Body    string `xml:",chardata"`
}

// WriteJUnitReport writes the results as a JUnit XML report, with a test suite for each test
// file and a test case for each test in it.
//
// A failing test is reported as an error if any of its assertions could not be run, e.g.
// because a relation is not defined in the model, and as a failure otherwise.
func WriteJUnitReport(writer io.Writer, files []TestFileResults) error {
	report := junitTestSuites{}

	var reportDuration time.Duration

	for _, file := range files {
		suite := junitTestSuite{Name: file.File}

		var suiteDuration time.Duration

		for index, result := range file.Results.Results {
			testCase := buildJUnitTestCase(file.File, index, result)

			switch {
			case testCase.Error != nil:
				suite.Errors++
			case testCase.Failure != nil:
				suite.Failures++
			}

			suite.TestCases = append(suite.TestCases, testCase)
			suiteDuration += result.Duration
		}

		suite.Tests = len(suite.TestCases)
		suite.Time = formatJUnitDuration(suiteDuration)

		report.Tests += suite.Tests
		report.Failures += suite.Failures
		report.Errors += suite.Errors
		reportDuration += suiteDuration
		report.TestSuites = append(report.TestSuites, suite)
	}

	report.Time = formatJUnitDuration(reportDuration)

	xmlBytes, err := xml.MarshalIndent(report, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal JUnit report: %w", err)
	}

	if _, err = fmt.Fprintf(writer, "%s%s\n", xml.Header, xmlBytes); err != nil {
		return fmt.Errorf("failed to write JUnit report: %w", err)
	}

	return nil
}

// buildJUnitTestCase converts the result of the test at the given index of a test file to a JUnit
// test case.
//
// The test file is used as the test case's classname, since CI systems such as GitLab identify
// test cases by their classname and name, and tests in different files can have the same name.
func buildJUnitTestCase(file string, index int, result TestResult) junitTestCase {
	testCase := junitTestCase{
		Name:      result.Name,
		Classname: file,
		Time:      formatJUnitDuration(result.Duration),
	}

	// Test names are optional in test files, but JUnit consumers expect every test case to have one.
	if testCase.Name == "" {
		testCase.Name = fmt.Sprintf("test-%d", index+1)
	}

	summary, details := result.failureReport()
	if summary == "" {
		return testCase
	}

	failure := &junitFailure{Message: summary, Body: details}

	if result.hasErrors() {
		testCase.Error = failure
	} else {
		testCase.Failure = failure
	}

	return testCase
}

// formatJUnitDuration formats a duration as the number of seconds, which is what JUnit reports use.
func formatJUnitDuration(duration time.Duration) string {
	return fmt.Sprintf("%.3f", duration.Seconds())
}
