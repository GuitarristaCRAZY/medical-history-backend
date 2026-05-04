package main

import (
	"fmt"
	"strconv"
	"time"
)

// SeedWorkCenters crea los centros de trabajo
func SeedWorkCenters(client *GraphQLClient) ([]string, error) {
	names := []string{
		"Administración Central",
		"Operaciones y Producción",
		"Mantenimiento Industrial",
		"Salud Ocupacional",
		"Recursos Humanos",
		"Logística y Almacén",
		"Seguridad Industrial",
		"Calidad y Control",
	}

	ids := make([]string, 0, len(names))
	for _, name := range names {
		id, err := client.CreateWorkCenter(name)
		if err != nil {
			return nil, fmt.Errorf("error creando WorkCenter '%s': %w", name, err)
		}
		ids = append(ids, id)
	}

	return ids, nil
}

// SeedJobTitles crea los cargos laborales
func SeedJobTitles(client *GraphQLClient, workCenterIDs []string) ([]string, error) {
	if len(workCenterIDs) < 8 {
		return nil, fmt.Errorf("se necesitan al menos 8 WorkCenters")
	}

	jobTitlesByCenter := map[int][]string{
		0: {"Gerente General", "Contador", "Asistente Administrativo", "Secretaria"},
		1: {"Supervisor de Producción", "Operador de Máquina", "Técnico de Producción", "Operador General", "Ayudante de Producción"},
		2: {"Jefe de Mantenimiento", "Técnico Mecánico", "Técnico Eléctrico", "Soldador", "Ayudante de Mantenimiento"},
		3: {"Médico General", "Médico Especialista", "Enfermero", "Paramédico"},
		4: {"Jefe de RRHH", "Analista de RRHH", "Reclutador"},
		5: {"Jefe de Almacén", "Almacenista", "Despachador", "Montacarguista"},
		6: {"Supervisor de Seguridad", "Inspector de Seguridad", "Vigilante"},
		7: {"Jefe de Calidad", "Inspector de Calidad", "Analista de Calidad"},
	}

	ids := make([]string, 0)
	for centerIdx, titles := range jobTitlesByCenter {
		for _, title := range titles {
			id, err := client.CreateJobTitle(title, workCenterIDs[centerIdx])
			if err != nil {
				return nil, fmt.Errorf("error creando JobTitle '%s': %w", title, err)
			}
			ids = append(ids, id)
		}
	}

	return ids, nil
}

// MedicCredentials almacena las credenciales del médico creado
type MedicCredentials struct {
	Email    string
	Password string
}

// SeedUsers crea usuarios (médicos, pacientes, médicos externos)
func SeedUsers(client *GraphQLClient, jobTitleIDs []string, availablePermissions []TypeAccess) (UserIDs, MedicCredentials, error) {
	userIDs := UserIDs{
		Doctors:         make([]string, 0),
		Patients:        make([]string, 0),
		ExternalDoctors: make([]string, 0),
	}

	var medicCreds MedicCredentials

	// Encontrar JobTitle de médico
	var medicJobTitleID string
	for _, jtID := range jobTitleIDs {
		medicJobTitleID = jtID
		break
	}

	// Crear médicos (15-20)
	numDoctors := RandomInt(15, 20)
	for i := 0; i < numDoctors; i++ {
		firstName, lastName := RandomName()
		email := RandomEmail(firstName, lastName)
		password := "Medic123!Seed"

		if i == 0 {
			email = fmt.Sprintf("medicoseed%d@hospital.com", i+1)
			medicCreds.Email = email
			medicCreds.Password = password
		}

		birthDate := RandomBirthDate()
		jobTitleStartDate := time.Now().AddDate(-2, 0, 0)

		// AGREGADO: healthRegistration único para que el backend asigne rol 'medic'
		input := map[string]interface{}{
			"firstName":          firstName,
			"lastName":           lastName,
			"documentID":         RandomDocumentID(),
			"email":              email,
			"password":           password,
			"cellPhone":          RandomPhone(),
			"address":            RandomAddress(),
			"birthDate":          strconv.FormatInt(birthDate.Unix(), 10),
			"gender":             randomGender(),
			"healthRegistration": RandomHealthRegistration(), // Genera rol 'medic'
			"medicalRecord": map[string]interface{}{
				"familyMedicalHistory":   "Sin antecedentes familiares relevantes",
				"personalMedicalHistory": "Sin antecedentes personales relevantes",
			},
			"jobTitleID":        medicJobTitleID,
			"jobTitleStartDate": strconv.FormatInt(jobTitleStartDate.Unix(), 10),
			"isExternalMedic":   false,
		}

		id, err := client.CreateUser(input)
		if err != nil {
			return userIDs, medicCreds, fmt.Errorf("error creando médico: %w", err)
		}

		// Solo activar el primer médico (el que usaremos para seeding)
		if i == 0 {
			// Primero asignar permisos completos usando los permisos reales del sistema
			if err := client.ManagePermissions(id, availablePermissions); err != nil {
				return userIDs, medicCreds, fmt.Errorf("error asignando permisos al médico: %w", err)
			}

			// Luego activar el usuario
			if err := client.ActivateUser(id); err != nil {
				return userIDs, medicCreds, fmt.Errorf("error activando médico: %w", err)
			}
		}

		userIDs.Doctors = append(userIDs.Doctors, id)
	}

	// Crear pacientes (120-150) - NO activar
	numPatients := RandomInt(120, 150)
	for i := 0; i < numPatients; i++ {
		firstName, lastName := RandomName()
		email := RandomEmail(firstName, lastName)
		password := "Patient123!"

		// Seleccionar JobTitle aleatorio
		var patientJobTitleID string
		if len(jobTitleIDs) > 0 {
			patientJobTitleID = jobTitleIDs[RandomInt(0, len(jobTitleIDs)-1)]
		}

		birthDate := RandomBirthDate()
		jobTitleStartDate := time.Now().AddDate(-1, 0, 0)

		input := map[string]interface{}{
			"firstName":  firstName,
			"lastName":   lastName,
			"documentID": RandomDocumentID(),
			"email":      email,
			"password":   password,
			"cellPhone":  RandomPhone(),
			"address":    RandomAddress(),
			"birthDate":  strconv.FormatInt(birthDate.Unix(), 10),
			"gender":     randomGender(),
			"medicalRecord": map[string]interface{}{
				"familyMedicalHistory":   randomMedicalHistory(),
				"personalMedicalHistory": randomMedicalHistory(),
			},
			"jobTitleID":        patientJobTitleID,
			"jobTitleStartDate": strconv.FormatInt(jobTitleStartDate.Unix(), 10),
			"isExternalMedic":   false,
		}

		id, err := client.CreateUser(input)
		if err != nil {
			return userIDs, medicCreds, fmt.Errorf("error creando paciente: %w", err)
		}

		// NO activar pacientes
		userIDs.Patients = append(userIDs.Patients, id)
	}

	// Crear médicos externos (5-8) - NO activar
	numExternalDoctors := RandomInt(5, 8)
	for i := 0; i < numExternalDoctors; i++ {
		firstName, lastName := RandomName()
		email := RandomEmail(firstName, lastName)
		password := "External123!"

		birthDate := RandomBirthDate()

		// AGREGADO: healthRegistration único para médicos externos también
		input := map[string]interface{}{
			"firstName":          firstName,
			"lastName":           lastName,
			"documentID":         RandomDocumentID(),
			"email":              email,
			"password":           password,
			"cellPhone":          RandomPhone(),
			"address":            RandomAddress(),
			"birthDate":          strconv.FormatInt(birthDate.Unix(), 10),
			"gender":             randomGender(),
			"healthRegistration": RandomHealthRegistration(), // Genera rol 'medic'
			"medicalRecord": map[string]interface{}{
				"familyMedicalHistory":   "Sin antecedentes familiares relevantes",
				"personalMedicalHistory": "Sin antecedentes personales relevantes",
			},
			"isExternalMedic": true,
		}

		id, err := client.CreateUser(input)
		if err != nil {
			return userIDs, medicCreds, fmt.Errorf("error creando médico externo: %w", err)
		}

		// NO activar médicos externos
		userIDs.ExternalDoctors = append(userIDs.ExternalDoctors, id)
	}

	return userIDs, medicCreds, nil
}

// randomGender retorna un género aleatorio
func randomGender() string {
	genders := []string{"male", "female", "other"}
	weights := []int{60, 38, 2}

	total := 0
	for _, w := range weights {
		total += w
	}

	r := RandomInt(1, total)
	cumulative := 0
	for i, w := range weights {
		cumulative += w
		if r <= cumulative {
			return genders[i]
		}
	}

	return "male"
}

// randomMedicalHistory retorna un historial médico aleatorio
func randomMedicalHistory() string {
	histories := []string{
		"Sin antecedentes relevantes",
		"Hipertensión arterial controlada",
		"Diabetes tipo 2 en tratamiento",
		"Asma bronquial leve",
		"Cirugía de apendicitis hace 5 años",
		"Fractura de brazo derecho hace 3 años",
		"Alergias estacionales",
		"Sin patologías crónicas conocidas",
	}
	return histories[RandomInt(0, len(histories)-1)]
}
