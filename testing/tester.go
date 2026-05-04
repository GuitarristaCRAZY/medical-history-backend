package testing

import (
	"fmt"
	"strings"
	"time"

	"medical_history_go_backend/testing/core"
)

// GQLTester cliente para ejecutar tests GraphQL (API principal)
type GQLTester struct {
	config   core.TestConfig
	client   *core.Client
	auth     *core.Authenticator
	runner   *core.TestRunner
	reporter *core.Reporter
}

// NewGQLTester crea un nuevo tester GraphQL
func NewGQLTester(config core.TestConfig) *GQLTester {
	client := core.NewClient(config.Endpoint, config.Timeout, config.Verbose)
	auth := core.NewAuthenticator(client, config.LoginQuery, config.LoginVars, config.LogoutQuery)
	runner := core.NewTestRunner(client, config.Verbose)

	return &GQLTester{
		config: config,
		client: client,
		auth:   auth,
		runner: runner,
	}
}

// RunTestSuite ejecuta una suite completa de tests
func (t *GQLTester) RunTestSuite(testCases []core.TestCase) error {
	fmt.Println("\n" + strings.Repeat("=", 80))
	fmt.Println("🚀 Starting GraphQL Test Suite")
	fmt.Println(strings.Repeat("=", 80))

	// Login
	if err := t.auth.Login(); err != nil {
		return fmt.Errorf("authentication failed: %w", err)
	}

	// Ejecutar tests
	for _, tc := range testCases {
		t.runner.RunTest(tc)
		time.Sleep(100 * time.Millisecond) // Pequeña pausa entre tests
	}

	// Logout
	if err := t.auth.Logout(); err != nil {
		fmt.Printf("⚠️  Warning: logout failed: %v\n", err)
	}

	// Generar reporte
	t.reporter = core.NewReporter(t.runner.GetResults())
	t.reporter.PrintSummary()

	return nil
}

// RunTest ejecuta un caso de prueba individual
func (t *GQLTester) RunTest(testCase core.TestCase) core.TestResult {
	return t.runner.RunTest(testCase)
}

// GetResults devuelve todos los resultados
func (t *GQLTester) GetResults() []core.TestResult {
	return t.runner.GetResults()
}

// ExportResultsJSON exporta los resultados a JSON
func (t *GQLTester) ExportResultsJSON() (string, error) {
	if t.reporter == nil {
		t.reporter = core.NewReporter(t.runner.GetResults())
	}
	return t.reporter.ExportJSON()
}

// PrintSummary imprime un resumen de los resultados
func (t *GQLTester) PrintSummary() {
	if t.reporter == nil {
		t.reporter = core.NewReporter(t.runner.GetResults())
	}
	t.reporter.PrintSummary()
}

// GetStats devuelve estadísticas de los tests
func (t *GQLTester) GetStats() map[string]interface{} {
	if t.reporter == nil {
		t.reporter = core.NewReporter(t.runner.GetResults())
	}
	return t.reporter.GetStats()
}

// Re-export de tipos comunes para conveniencia
type (
	TestConfig      = core.TestConfig
	TestCase        = core.TestCase
	TestResult      = core.TestResult
	GraphQLResponse = core.GraphQLResponse
	GraphQLError    = core.GraphQLError
)
