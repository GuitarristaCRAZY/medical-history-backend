package core

import (
	"fmt"
	"strings"
	"time"
)

// TestRunner ejecuta casos de prueba
type TestRunner struct {
	client  *Client
	verbose bool
	results []TestResult
}

// NewTestRunner crea un nuevo runner de tests
func NewTestRunner(client *Client, verbose bool) *TestRunner {
	return &TestRunner{
		client:  client,
		verbose: verbose,
		results: make([]TestResult, 0),
	}
}

// RunTest ejecuta un caso de prueba individual
func (r *TestRunner) RunTest(testCase TestCase) TestResult {
	startTime := time.Now()
	result := TestResult{
		TestName:   testCase.Name,
		ExecutedAt: startTime,
	}

	fmt.Printf("\n🧪 Running: %s\n", testCase.Name)
	fmt.Println(strings.Repeat("-", 80))

	resp, err := r.client.Execute(testCase.Operation, testCase.Variables)
	result.Duration = time.Since(startTime)
	result.Response = resp

	if err != nil {
		result.Error = err
		result.Success = false
		result.Description = fmt.Sprintf("Execution error: %v", err)
		fmt.Printf("❌ FAILED: %s (error: %v)\n", testCase.Name, err)
		return result
	}

	// Validar según expectativas
	r.validateResult(&result, testCase, resp)

	if r.verbose && resp != nil {
		if len(resp.Errors) > 0 {
			fmt.Printf("Errors: %+v\n", resp.Errors)
		}
		if resp.Data != nil {
			dataStr := string(resp.Data)
			if len(dataStr) > 200 {
				dataStr = dataStr[:200] + "..."
			}
			fmt.Printf("Data: %s\n", dataStr)
		}
	}

	fmt.Printf("⏱️  Duration: %v\n", result.Duration)

	r.results = append(r.results, result)
	return result
}

// validateResult valida el resultado de un test
func (r *TestRunner) validateResult(result *TestResult, testCase TestCase, resp *GraphQLResponse) {
	if testCase.ExpectError {
		// Se esperaba un error
		if len(resp.Errors) == 0 {
			result.Success = false
			result.Description = "Expected error but got success response"
			fmt.Printf("❌ FAILED: Expected error but operation succeeded\n")
		} else {
			// Hay errores, validar código si se especificó
			if testCase.ExpectedCode != "" {
				codeFound := false
				for _, gqlErr := range resp.Errors {
					if code, ok := gqlErr.Extensions["code"].(string); ok && code == testCase.ExpectedCode {
						codeFound = true
						break
					}
				}
				if !codeFound {
					result.Success = false
					result.Description = fmt.Sprintf("Expected error code '%s' not found. Got: %v", testCase.ExpectedCode, resp.Errors)
					fmt.Printf("❌ FAILED: Expected error code '%s' not found\n", testCase.ExpectedCode)
				} else {
					result.Success = true
					result.Description = fmt.Sprintf("Got expected error code: %s", testCase.ExpectedCode)
					fmt.Printf("✅ PASSED: Got expected error code '%s'\n", testCase.ExpectedCode)
				}
			} else {
				result.Success = true
				result.Description = "Got expected error"
				fmt.Printf("✅ PASSED: Got expected error\n")
			}
		}
	} else {
		// Se esperaba éxito
		if len(resp.Errors) > 0 {
			result.Success = false
			result.Description = fmt.Sprintf("Unexpected errors: %v", resp.Errors)
			fmt.Printf("❌ FAILED: Unexpected errors: %v\n", resp.Errors[0].Message)
		} else {
			result.Success = true
			result.Description = "Operation successful"
			fmt.Printf("✅ PASSED: Operation successful\n")
		}
	}

	// Ejecutar función de validación personalizada si existe
	if testCase.ValidateFunc != nil {
		if err := testCase.ValidateFunc(resp); err != nil {
			result.Success = false
			result.Description = fmt.Sprintf("Custom validation failed: %v", err)
			fmt.Printf("❌ FAILED: Custom validation failed: %v\n", err)
		}
	}
}

// GetResults devuelve todos los resultados
func (r *TestRunner) GetResults() []TestResult {
	return r.results
}

// ClearResults limpia los resultados acumulados
func (r *TestRunner) ClearResults() {
	r.results = make([]TestResult, 0)
}
