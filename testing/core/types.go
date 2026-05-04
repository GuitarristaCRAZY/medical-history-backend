package core

import (
	"encoding/json"
	"time"
)

// GraphQLRequest representa una solicitud GraphQL
type GraphQLRequest struct {
	Query     string                 `json:"query"`
	Variables map[string]interface{} `json:"variables,omitempty"`
}

// GraphQLResponse representa la respuesta de GraphQL
type GraphQLResponse struct {
	Data   json.RawMessage        `json:"data"`
	Errors []GraphQLError         `json:"errors,omitempty"`
	Raw    map[string]interface{} `json:"-"` // Respuesta completa raw
}

// GraphQLError representa un error de GraphQL
type GraphQLError struct {
	Message    string                 `json:"message"`
	Path       []interface{}          `json:"path,omitempty"`
	Extensions map[string]interface{} `json:"extensions,omitempty"`
}

// TestConfig configuración para el test
type TestConfig struct {
	Endpoint    string                 // URL del endpoint GraphQL
	LoginQuery  string                 // Query de login
	LoginVars   map[string]interface{} // Variables para login
	LogoutQuery string                 // Query de logout
	Verbose     bool                   // Mostrar detalles
	Timeout     time.Duration          // Timeout para requests
}

// TestCase representa un caso de prueba
type TestCase struct {
	Name         string                       // Nombre descriptivo del test
	Operation    string                       // Query o Mutation a ejecutar
	Variables    map[string]interface{}       // Variables a enviar
	ExpectError  bool                         // Si se espera un error
	ExpectedCode string                       // Código de error esperado (opcional)
	ValidateFunc func(*GraphQLResponse) error // Función personalizada de validación
}

// TestResult resultado de una prueba
type TestResult struct {
	TestName    string
	Success     bool
	ExecutedAt  time.Time
	Duration    time.Duration
	Response    *GraphQLResponse
	Error       error
	Description string
}
