package main

import (
	"fmt"
	"strconv"
	"time"
)

// SeedMedicalEvaluations crea evaluaciones médicas
func SeedMedicalEvaluations(client *GraphQLClient, userIDs UserIDs) (int, error) {
	if len(userIDs.Doctors) == 0 || len(userIDs.Patients) == 0 {
		return 0, fmt.Errorf("se necesitan médicos y pacientes")
	}

	// Rango temporal: últimos 6 meses
	endDate := time.Now()
	startDate := endDate.AddDate(0, -6, 0)

	// Mapa para rastrear evaluaciones por paciente por día
	patientDayMap := make(map[string]bool)

	// Crear 100-120 evaluaciones
	targetEvaluations := RandomInt(100, 120)
	created := 0
	attempts := 0
	maxAttempts := targetEvaluations * 3
	errorCount := 0
	maxErrors := 5 // Mostrar solo los primeros 5 errores

	for created < targetEvaluations && attempts < maxAttempts {
		attempts++

		// Seleccionar paciente aleatorio
		patientID := userIDs.Patients[RandomInt(0, len(userIDs.Patients)-1)]

		// Fecha de producción aleatoria
		productionDate := RandomDateInRange(startDate, endDate)
		dayKey := patientID + "-" + productionDate.Format("2006-01-02")

		// Validar: 1 evaluación por paciente por día
		if patientDayMap[dayKey] {
			continue
		}

		// Seleccionar tipo de evaluación
		kind := selectEvaluationKind()

		// Crear input - CORREGIDO: usar "patient" en lugar de "patientID"
		input := map[string]interface{}{
			"patient":            patientID,
			"consultationReason": RandomConsultationReason(),
			"currentIllness":     RandomIllnessDescription(),
			"physicalExamination": map[string]interface{}{
				"general":         RandomPhysicalExamText(),
				"skin":            "Normal, sin lesiones",
				"earNoseThroat":   "Sin alteraciones",
				"cardiopulmonary": "Ruidos cardíacos rítmicos, campos pulmonares limpios",
				"abdomen":         "Blando, depresible, no doloroso",
				"neurological":    "Consciente, orientado, sin déficit focal",
				"psychiatric":     "Tranquilo, colaborador",
			},
			"diagnostic":       RandomDiagnostic(),
			"medicalTreatment": RandomTreatment(),
			"kind":             kind,
			"productionDate":   strconv.FormatInt(productionDate.Unix(), 10),
		}

		// 30% de las evaluaciones tendrán período de reposo
		if RandomInt(1, 100) <= 30 {
			restPeriod := createRestPeriodInput(productionDate, userIDs)
			if restPeriod != nil {
				input["restPeriod"] = restPeriod
			}
		}

		_, err := client.CreateMedicalEvaluation(input)
		if err != nil {
			// Mostrar solo los primeros errores para debugging
			if errorCount < maxErrors {
				fmt.Printf("\n⚠️  Error creando evaluación (intento %d): %v", attempts, err)
				errorCount++
			}
			continue
		}

		created++
		patientDayMap[dayKey] = true
	}

	return created, nil
}

// selectEvaluationKind selecciona un tipo de evaluación
func selectEvaluationKind() string {
	kinds := []struct {
		kind   string
		weight int
	}{
		{"regular", 70},
		{"preVacation", 10},
		{"postVacation", 10},
		{"preEmployment", 5},
		{"other", 5},
	}

	total := 0
	for _, k := range kinds {
		total += k.weight
	}

	r := RandomInt(1, total)
	cumulative := 0
	for _, k := range kinds {
		cumulative += k.weight
		if r <= cumulative {
			return k.kind
		}
	}

	return "regular"
}

// createRestPeriodInput crea un input de período de reposo
func createRestPeriodInput(productionDate time.Time, userIDs UserIDs) map[string]interface{} {
	// Distribución de tipos de reposo
	kinds := []string{"personalRest", "restForCare", "vacation"}
	weights := []int{60, 30, 10}

	total := 0
	for _, w := range weights {
		total += w
	}

	r := RandomInt(1, total)
	cumulative := 0
	var kind string
	for i, w := range weights {
		cumulative += w
		if r <= cumulative {
			kind = kinds[i]
			break
		}
	}

	// Fechas coherentes
	startDate := productionDate.AddDate(0, 0, RandomInt(1, 3))
	daysOfRest := RandomInt(3, 15)
	endDate := startDate.AddDate(0, 0, daysOfRest)
	reinstatementDate := endDate.AddDate(0, 0, 1)

	// 20% de reposos son externos
	isExternal := RandomInt(1, 100) <= 20
	isMedicalRest := kind != "vacation"

	restPeriod := map[string]interface{}{
		"issuingOrganization": "Hospital Central",
		"productionDate":      strconv.FormatInt(productionDate.Unix(), 10),
		"startDate":           strconv.FormatInt(startDate.Unix(), 10),
		"endDate":             strconv.FormatInt(endDate.Unix(), 10),
		"reinstatementDate":   strconv.FormatInt(reinstatementDate.Unix(), 10),
		"kind":                kind,
		"isExternal":          isExternal,
		"isMedicalRest":       isMedicalRest,
	}

	// Si es externo, agregar médico externo emisor
	if isExternal && len(userIDs.ExternalDoctors) > 0 {
		externalDoctorID := userIDs.ExternalDoctors[RandomInt(0, len(userIDs.ExternalDoctors)-1)]
		restPeriod["issuingDoctor"] = externalDoctorID
	}

	return restPeriod
}
