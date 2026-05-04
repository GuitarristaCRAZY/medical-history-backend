package medicalevaluations

import "medical_history_go_backend/testing"

// GetOverlapTestCases retorna los casos de prueba de errores de solapamiento
func GetOverlapTestCases(patientID string) []testing.TestCase {
	return []testing.TestCase{
		{
			Name:      "ERROR 1: Período envuelto por período existente (06 al 10 de enero 2024) (ENVELOPED)",
			Operation: CreateMedicalEvaluationMutation,
			Variables: CreateMedicalEvaluationInput(patientID, map[string]interface{}{
				"consultationReason": "Reagudización de dolor lumbar",
				"currentIllness":     "Lumbalgia persistente",
				"diagnostic":         "Contractura muscular no resuelta",
				"medicalTreatment":   "Continuar reposo y tratamiento",
				"kind":               "regular",
				"productionDate":     "1704499200",
				"restPeriod": map[string]interface{}{
					"issuingOrganization": "Hospital Central",
					"productionDate":      "1704499200",
					"startDate":           "1704499200",
					"endDate":             "1704844800",
					"reinstatementDate":   "1704844800",
					"kind":                "personalRest",
					"isExternal":          false,
					"isMedicalRest":       true,
				},
			}),
			ExpectError:  true,
			ExpectedCode: "101",
		},
		{
			Name:      "ERROR 2: Nuevo período solapa con período existente (28/12/2023 - 06/01/2024 )(OVERLAP INSIDE)",
			Operation: CreateMedicalEvaluationMutation,
			Variables: CreateMedicalEvaluationInput(patientID, map[string]interface{}{
				"consultationReason": "Esguince de tobillo",
				"currentIllness":     "Esguince grado II de tobillo izquierdo",
				"diagnostic":         "Lesión ligamentaria de tobillo",
				"medicalTreatment":   "Reposo, inmovilización, crioterapia",
				"kind":               "regular",
				"productionDate":     "1703721600",
				"restPeriod": map[string]interface{}{
					"issuingOrganization": "Centro Traumatológico",
					"productionDate":      "1703721600",
					"startDate":           "1703721600",
					"endDate":             "1704499200",
					"reinstatementDate":   "1704499200",
					"kind":                "personalRest",
					"isExternal":          false,
					"isMedicalRest":       true,
				},
			}),
			ExpectError:  true,
			ExpectedCode: "102",
		},
		{
			Name:      "ERROR 3: Período posterior que solapa con existente (25/01/2024 - 30/01/2024)",
			Operation: CreateMedicalEvaluationMutation,
			Variables: CreateMedicalEvaluationInput(patientID, map[string]interface{}{
				"consultationReason": "Fractura de muñeca",
				"currentIllness":     "Fractura de radio distal izquierdo",
				"diagnostic":         "Fractura cerrada de Colles",
				"medicalTreatment":   "Inmovilización con yeso, analgésicos",
				"kind":               "regular",
				"productionDate":     "1706140800",
				"restPeriod": map[string]interface{}{
					"issuingOrganization": "Hospital Traumatológico",
					"productionDate":      "1706140800",
					"startDate":           "1706140800",
					"endDate":             "1706572800",
					"reinstatementDate":   "1706572800",
					"kind":                "personalRest",
					"isExternal":          false,
					"isMedicalRest":       true,
				},
			}),
			ExpectError:  true,
			ExpectedCode: "101",
		},
	}
}
