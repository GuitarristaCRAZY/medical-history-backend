package medicalevaluations

import "medical_history_go_backend/testing"

// GetSuccessTestCases retorna los casos de prueba exitosos
func GetSuccessTestCases(patientID string) []testing.TestCase {
	return []testing.TestCase{
		{
			Name:      "EXITOSO: Período vacacional válido (años 2025-2026)",
			Operation: CreateMedicalEvaluationMutation,
			Variables: CreateMedicalEvaluationInput(patientID, map[string]interface{}{
				"consultationReason": "Cirugía programada de rodilla",
				"currentIllness":     "Lesión meniscal de rodilla derecha",
				"diagnostic":         "Rotura de menisco medial",
				"medicalTreatment":   "Meniscectomía artroscópica",
				"kind":               "regular",
				"productionDate":     "1710892800",
				"restPeriod": map[string]interface{}{
					"issuingOrganization": "Hospital Ortopédico",
					"productionDate":      "1710892800",
					"startDate":           "1710892800",
					"endDate":             "1713484800",
					"reinstatementDate":   "1713484800",
					"kind":                "personalRest",
					"isExternal":          false,
					"isMedicalRest":       true,
					"vacationPeriods": []interface{}{
						map[string]interface{}{
							"initialYear": 2025,
							"finishYear":  2026,
						},
					},
				},
			}),
			ExpectError: false,
		},
	}
}
