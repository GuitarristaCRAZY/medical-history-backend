package medicalevaluations

import "medical_history_go_backend/testing"

// GetBaseTestCases retorna los casos de prueba base para crear datos iniciales
func GetBaseTestCases(patientID string) []testing.TestCase {
	return []testing.TestCase{
		{
			Name:      "BASE 1: RestPeriod del 1 al 10 de Enero 2024",
			Operation: CreateMedicalEvaluationMutation,
			Variables: CreateMedicalEvaluationInput(patientID, map[string]interface{}{
				"consultationReason": "Dolor lumbar agudo",
				"currentIllness":     "Lumbalgia mecánica por sobreesfuerzo",
				"diagnostic":         "Contractura muscular paravertebral",
				"medicalTreatment":   "Reposo, analgésicos, relajantes musculares",
				"kind":               "regular",
				"productionDate":     "1704067200",
				"restPeriod": map[string]interface{}{
					"issuingOrganization": "Hospital Central",
					"productionDate":      "1704067200",
					"startDate":           "1704067200",
					"endDate":             "1704931200",
					"reinstatementDate":   "1704931200",
					"kind":                "personalRest",
					"isExternal":          false,
					"isMedicalRest":       true,
				},
			}),
			ExpectError: false,
		},
		{
			Name:      "BASE 2: RestPeriod del 20 al 31 de Enero 2024 (con vacaciones 2024)",
			Operation: CreateMedicalEvaluationMutation,
			Variables: CreateMedicalEvaluationInput(patientID, map[string]interface{}{
				"consultationReason": "Post-operatorio hernia inguinal",
				"currentIllness":     "Hernia inguinal derecha operada",
				"diagnostic":         "Post-operatorio inmediato de hernioplastia",
				"medicalTreatment":   "Reposo absoluto, analgésicos, antibióticos",
				"kind":               "regular",
				"productionDate":     "1705708800",
				"restPeriod": map[string]interface{}{
					"issuingOrganization": "Clínica Quirúrgica",
					"productionDate":      "1705708800",
					"startDate":           "1705708800",
					"endDate":             "1706659200",
					"reinstatementDate":   "1706659200",
					"kind":                "personalRest",
					"isExternal":          false,
					"isMedicalRest":       true,
					"vacationPeriods": []interface{}{
						map[string]interface{}{
							"initialYear": 2024,
							"finishYear":  2024,
						},
					},
				},
			}),
			ExpectError: false,
		},
	}
}
