package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"medical_history_go_backend/testing"
	"medical_history_go_backend/testing/tests/medicalevaluations"
)

func main() {
	// Cargar configuración
	config, err := LoadConfig("testing/testing_config.json")
	if err != nil {
		log.Printf("⚠️  Warning: could not load testing_config.json: %v", err)
		log.Println("Using testing_config.example.json instead...")
		config, err = LoadConfig("testing/testing_config.example.json")
		if err != nil {
			log.Fatalf("❌ Could not load configuration: %v", err)
		}
	}

	fmt.Println("📋 Configuration loaded successfully")
	fmt.Printf("   Endpoint: %s\n", config.Endpoint)
	fmt.Printf("   Patient ID: %s\n", config.TestData.PatientID)
	fmt.Printf("   Verbose: %v\n\n", config.Verbose)

	// Crear tester
	testerConfig := BuildTesterConfig(config)
	tester := testing.NewGQLTester(testerConfig)

	// Obtener patientID
	patientID := config.TestData.PatientID

	// Construir suite de tests
	testCases := []testing.TestCase{}
	testCases = append(testCases, medicalevaluations.GetBaseTestCases(patientID)...)
	testCases = append(testCases, medicalevaluations.GetOverlapTestCases(patientID)...)
	testCases = append(testCases, medicalevaluations.GetVacationErrorTestCases(patientID)...)
	testCases = append(testCases, medicalevaluations.GetSuccessTestCases(patientID)...)

	// Ejecutar tests
	if err := tester.RunTestSuite(testCases); err != nil {
		log.Fatalf("❌ Test suite failed: %v", err)
	}

	// Exportar resultados
	timestamp := time.Now().Format("2006-01-02_15-04-05")
	filename := fmt.Sprintf("testing/test_report_%s.json", timestamp)

	resultsJSON, err := tester.ExportResultsJSON()
	if err != nil {
		log.Printf("⚠️  Warning: could not export results: %v", err)
	} else {
		if err := os.WriteFile(filename, []byte(resultsJSON), 0644); err != nil {
			log.Printf("⚠️  Warning: could not save results file: %v", err)
		} else {
			fmt.Printf("\n💾 Results saved to: %s\n", filename)
		}
	}
}
