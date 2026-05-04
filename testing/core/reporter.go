package core

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// Reporter genera reportes de los resultados de tests
type Reporter struct {
	results []TestResult
}

// NewReporter crea un nuevo reporter
func NewReporter(results []TestResult) *Reporter {
	return &Reporter{
		results: results,
	}
}

// PrintSummary imprime un resumen de los resultados
func (r *Reporter) PrintSummary() {
	fmt.Println("\n" + strings.Repeat("=", 80))
	fmt.Println("📊 TEST SUMMARY")
	fmt.Println(strings.Repeat("=", 80))

	total := len(r.results)
	if total == 0 {
		fmt.Println("\n⚠️  No tests were executed")
		fmt.Println(strings.Repeat("=", 80))
		return
	}

	passed := 0
	failed := 0
	totalDuration := time.Duration(0)

	for _, result := range r.results {
		if result.Success {
			passed++
		} else {
			failed++
		}
		totalDuration += result.Duration
	}

	fmt.Printf("\nTotal Tests:     %d\n", total)
	fmt.Printf("✅ Passed:       %d (%.1f%%)\n", passed, float64(passed)/float64(total)*100)
	fmt.Printf("❌ Failed:       %d (%.1f%%)\n", failed, float64(failed)/float64(total)*100)
	fmt.Printf("⏱️  Total Time:   %v\n", totalDuration)
	fmt.Printf("⏱️  Average Time: %v\n", totalDuration/time.Duration(total))

	if failed > 0 {
		fmt.Println("\n❌ Failed Tests:")
		for _, result := range r.results {
			if !result.Success {
				fmt.Printf("  - %s: %s\n", result.TestName, result.Description)
			}
		}
	}

	fmt.Println(strings.Repeat("=", 80))
}

// ExportJSON exporta los resultados a formato JSON
func (r *Reporter) ExportJSON() (string, error) {
	data, err := json.MarshalIndent(r.results, "", "  ")
	if err != nil {
		return "", fmt.Errorf("error marshaling results: %w", err)
	}
	return string(data), nil
}

// GetStats devuelve estadísticas de los tests
func (r *Reporter) GetStats() map[string]interface{} {
	total := len(r.results)
	if total == 0 {
		return map[string]interface{}{
			"total":     0,
			"passed":    0,
			"failed":    0,
			"pass_rate": 0.0,
		}
	}

	passed := 0
	failed := 0
	totalDuration := time.Duration(0)

	for _, result := range r.results {
		if result.Success {
			passed++
		} else {
			failed++
		}
		totalDuration += result.Duration
	}

	return map[string]interface{}{
		"total":        total,
		"passed":       passed,
		"failed":       failed,
		"pass_rate":    float64(passed) / float64(total) * 100,
		"total_time":   totalDuration.String(),
		"average_time": (totalDuration / time.Duration(total)).String(),
	}
}
