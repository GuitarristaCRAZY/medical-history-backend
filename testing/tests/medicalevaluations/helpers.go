package medicalevaluations

// CreateMedicalEvaluationInput helper para crear el input de medical evaluation
func CreateMedicalEvaluationInput(patientID string, data map[string]interface{}) map[string]interface{} {
	input := map[string]interface{}{
		"patient": patientID,
		"physicalExamination": map[string]interface{}{
			"general":         "Paciente en buen estado general",
			"skin":            "Normal",
			"earNoseThroat":   "Normal",
			"cardiopulmonary": "Normal",
			"abdomen":         "Normal",
			"neurological":    "Normal",
			"psychiatric":     "Normal",
		},
	}

	// Merge con data proporcionada
	for k, v := range data {
		input[k] = v
	}

	return map[string]interface{}{
		"input": input,
	}
}

// CreateMedicalEvaluationMutation retorna la mutation base
const CreateMedicalEvaluationMutation = `
	mutation CreateMedicalEvaluation($input: CreateMedicalEvaluationInput!) {
		createMedicalEvaluation(input: $input) {
			_id
			patient{
				_id
				firstName
				lastName
			}
			consultationReason
			currentIllness
			diagnostic
			kind
			restPeriod {
				startDate
				endDate
				reinstatementDate
				kind
				vacationPeriods {
					initialYear
					finishYear
				}
			}
		}
	}
`
