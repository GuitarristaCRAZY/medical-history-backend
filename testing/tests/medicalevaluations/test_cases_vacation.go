package medicalevaluations

import "medical_history_go_backend/testing"

// GetVacationErrorTestCases retorna los casos de prueba de errores de validación de vacaciones
func GetVacationErrorTestCases(patientID string) []testing.TestCase {
	return []testing.TestCase{
		{
			Name:      "ERROR 4: Período vacacional incompleto (sin finishYear)",
			Operation: CreateMedicalEvaluationMutation,
			Variables: CreateMedicalEvaluationInput(patientID, map[string]interface{}{
				"consultationReason": "Tendinitis de hombro",
				"currentIllness":     "Tendinitis del manguito rotador",
				"diagnostic":         "Tendinitis del supraespinoso",
				"medicalTreatment":   "Reposo, antiinflamatorios, fisioterapia",
				"kind":               "regular",
				"productionDate":     "1707264000",
				"restPeriod": map[string]interface{}{
					"issuingOrganization": "Centro de Rehabilitación",
					"productionDate":      "1707264000",
					"startDate":           "1707264000",
					"endDate":             "1708473600",
					"reinstatementDate":   "1708473600",
					"kind":                "personalRest",
					"isExternal":          false,
					"isMedicalRest":       true,
					"vacationPeriods": []interface{}{
						map[string]interface{}{
							"initialYear": 2025,
						},
					},
				},
			}),
			ExpectError:  true,
			ExpectedCode: "098",
		},
		{
			Name:      "ERROR 5: Rango de años inválido (initialYear > finishYear)",
			Operation: CreateMedicalEvaluationMutation,
			Variables: CreateMedicalEvaluationInput(patientID, map[string]interface{}{
				"consultationReason": "Cirugía de vesícula",
				"currentIllness":     "Colelitiasis sintomática",
				"diagnostic":         "Colecistitis crónica litiásica",
				"medicalTreatment":   "Colecistectomía laparoscópica",
				"kind":               "regular",
				"productionDate":     "1707868800",
				"restPeriod": map[string]interface{}{
					"issuingOrganization": "Clínica de Cirugía",
					"productionDate":      "1707868800",
					"startDate":           "1707868800",
					"endDate":             "1709078400",
					"reinstatementDate":   "1709078400",
					"kind":                "personalRest",
					"isExternal":          false,
					"isMedicalRest":       true,
					"vacationPeriods": []interface{}{
						map[string]interface{}{
							"initialYear": 2026,
							"finishYear":  2024,
						},
					},
				},
			}),
			ExpectError:  true,
			ExpectedCode: "099",
		},
		{
			Name:      "ERROR 6: Período vacacional ya asignado (duplicado)",
			Operation: CreateMedicalEvaluationMutation,
			Variables: CreateMedicalEvaluationInput(patientID, map[string]interface{}{
				"consultationReason": "Gripe severa",
				"currentIllness":     "Síndrome gripal con fiebre alta",
				"diagnostic":         "Influenza tipo A",
				"medicalTreatment":   "Reposo, antivirales, antipiréticos",
				"kind":               "regular",
				"productionDate":     "1709683200",
				"restPeriod": map[string]interface{}{
					"issuingOrganization": "Centro Médico",
					"productionDate":      "1709683200",
					"startDate":           "1709683200",
					"endDate":             "1710288000",
					"reinstatementDate":   "1710288000",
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
			ExpectError:  true,
			ExpectedCode: "100",
		},
	}
}
