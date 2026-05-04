package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

var (
	firstNames = []string{
		"Juan", "María", "Carlos", "Ana", "Luis", "Carmen", "José", "Laura",
		"Miguel", "Isabel", "Antonio", "Rosa", "Francisco", "Elena", "Manuel",
		"Patricia", "Pedro", "Sofía", "Javier", "Lucía", "Rafael", "Marta",
		"Diego", "Beatriz", "Andrés", "Cristina", "Fernando", "Raquel", "Alberto",
		"Teresa", "Roberto", "Silvia", "Jorge", "Pilar", "Enrique", "Gloria",
	}

	lastNames = []string{
		"García", "Rodríguez", "González", "Fernández", "López", "Martínez",
		"Sánchez", "Pérez", "Gómez", "Martín", "Jiménez", "Ruiz", "Hernández",
		"Díaz", "Moreno", "Muñoz", "Álvarez", "Romero", "Alonso", "Gutiérrez",
		"Navarro", "Torres", "Domínguez", "Vázquez", "Ramos", "Gil", "Ramírez",
		"Serrano", "Blanco", "Suárez", "Molina", "Morales", "Ortega", "Delgado",
	}

	streets = []string{
		"Calle Principal", "Avenida Libertador", "Calle Bolívar", "Avenida Sucre",
		"Calle Miranda", "Avenida Urdaneta", "Calle Carabobo", "Avenida Universidad",
		"Calle Comercio", "Avenida Las Acacias", "Calle Los Pinos", "Avenida Central",
	}

	medicalReasons = []string{
		"Dolor de cabeza persistente", "Chequeo médico rutinario", "Dolor abdominal",
		"Malestar general", "Dolor de espalda", "Resfriado común", "Dolor muscular",
		"Control de presión arterial", "Evaluación pre-vacacional", "Dolor de garganta",
		"Fatiga crónica", "Mareos", "Dolor en articulaciones", "Control post-operatorio",
	}

	illnessDescriptions = []string{
		"Paciente refiere cefalea de intensidad moderada desde hace 3 días",
		"Paciente asintomático, acude para evaluación de rutina",
		"Dolor abdominal difuso, sin irradiación, de 2 días de evolución",
		"Malestar general, astenia, adinamia desde hace 1 semana",
		"Lumbalgia mecánica, sin irradiación a miembros inferiores",
		"Rinorrea, odinofagia, tos seca desde hace 2 días",
		"Dolor muscular generalizado posterior a actividad física intensa",
		"Paciente hipertenso conocido, acude para control de cifras tensionales",
		"Paciente asintomático, evaluación pre-vacacional requerida",
		"Odinofagia intensa, disfagia leve, fiebre de 38°C",
	}

	diagnostics = []string{
		"Cefalea tensional", "Paciente sano", "Gastritis aguda", "Síndrome viral",
		"Lumbalgia mecánica", "Rinofaringitis aguda", "Mialgia post-ejercicio",
		"Hipertensión arterial controlada", "Apto para vacaciones", "Faringitis aguda",
		"Síndrome de fatiga crónica", "Vértigo posicional", "Artralgia inespecífica",
		"Evolución post-operatoria satisfactoria",
	}

	treatments = []string{
		"Paracetamol 500mg cada 8 horas por 5 días, reposo relativo",
		"Continuar con hábitos saludables, control en 6 meses",
		"Omeprazol 20mg en ayunas por 14 días, dieta blanda",
		"Reposo, hidratación abundante, antipiréticos si fiebre",
		"Diclofenaco 50mg cada 12 horas por 7 días, fisioterapia",
		"Loratadina 10mg cada 24 horas, lavados nasales con solución salina",
		"Ibuprofeno 400mg cada 8 horas por 3 días, reposo",
		"Continuar con antihipertensivos, control mensual",
		"Ninguno, paciente apto para actividades vacacionales",
		"Amoxicilina 500mg cada 8 horas por 7 días, analgésicos",
	}

	physicalExamTexts = []string{
		"Paciente en buen estado general", "Paciente consciente, orientado",
		"Signos vitales estables", "Paciente alerta y colaborador",
		"Estado general conservado", "Paciente hidratado, afebril",
	}

	// Mapa para rastrear emails generados y evitar duplicados
	generatedEmails = make(map[string]bool)
	emailMutex      sync.Mutex
	emailCounter    int
)

// RandomName genera un nombre completo aleatorio
func RandomName() (firstName, lastName string) {
	firstName = firstNames[rand.Intn(len(firstNames))]
	lastName = lastNames[rand.Intn(len(lastNames))]
	return
}

// RandomEmail genera un email aleatorio único basado en nombre y apellido
func RandomEmail(firstName, lastName string) string {
	emailMutex.Lock()
	defer emailMutex.Unlock()

	domains := []string{"hospital.com", "clinica.com", "salud.gob", "medico.org"}
	baseEmail := fmt.Sprintf("%s%s",
		toLowerCase(firstName),
		toLowerCase(lastName))

	// Intentar generar email único
	for i := 0; i < 100; i++ {
		var email string
		if i == 0 {
			// Primera iteración: sin número
			email = fmt.Sprintf("%s@%s", baseEmail, domains[rand.Intn(len(domains))])
		} else {
			// Agregar contador para garantizar unicidad
			emailCounter++
			email = fmt.Sprintf("%s%d@%s", baseEmail, emailCounter, domains[rand.Intn(len(domains))])
		}

		if !generatedEmails[email] {
			generatedEmails[email] = true
			return email
		}
	}

	// Fallback: usar timestamp para garantizar unicidad absoluta
	emailCounter++
	email := fmt.Sprintf("%s%d%d@%s",
		baseEmail,
		emailCounter,
		time.Now().UnixNano()%10000,
		domains[rand.Intn(len(domains))])
	generatedEmails[email] = true
	return email
}

// RandomDocumentID genera una cédula venezolana aleatoria
func RandomDocumentID() string {
	prefix := []string{"V", "E"}
	number := rand.Intn(30000000) + 1000000
	return fmt.Sprintf("%s-%d", prefix[rand.Intn(len(prefix))], number)
}

// RandomPhone genera un número de teléfono venezolano
func RandomPhone() string {
	prefixes := []string{"+58412", "+58414", "+58424", "+58416", "+58426"}
	number := rand.Intn(9000000) + 1000000
	return fmt.Sprintf("%s%d", prefixes[rand.Intn(len(prefixes))], number)
}

// RandomAddress genera una dirección aleatoria
func RandomAddress() string {
	street := streets[rand.Intn(len(streets))]
	number := rand.Intn(200) + 1
	return fmt.Sprintf("%s #%d", street, number)
}

// RandomDateInRange genera una fecha aleatoria en un rango
func RandomDateInRange(start, end time.Time) time.Time {
	delta := end.Unix() - start.Unix()
	sec := rand.Int63n(delta) + start.Unix()
	return time.Unix(sec, 0)
}

// RandomBirthDate genera una fecha de nacimiento (18-65 años)
func RandomBirthDate() time.Time {
	now := time.Now()
	minAge := now.AddDate(-65, 0, 0)
	maxAge := now.AddDate(-18, 0, 0)
	return RandomDateInRange(minAge, maxAge)
}

// RandomConsultationReason retorna una razón de consulta aleatoria
func RandomConsultationReason() string {
	return medicalReasons[rand.Intn(len(medicalReasons))]
}

// RandomIllnessDescription retorna una descripción de enfermedad aleatoria
func RandomIllnessDescription() string {
	return illnessDescriptions[rand.Intn(len(illnessDescriptions))]
}

// RandomDiagnostic retorna un diagnóstico aleatorio
func RandomDiagnostic() string {
	return diagnostics[rand.Intn(len(diagnostics))]
}

// RandomTreatment retorna un tratamiento aleatorio
func RandomTreatment() string {
	return treatments[rand.Intn(len(treatments))]
}

// RandomPhysicalExamText retorna texto de examen físico aleatorio
func RandomPhysicalExamText() string {
	return physicalExamTexts[rand.Intn(len(physicalExamTexts))]
}

// toLowerCase convierte a minúsculas (simple)
func toLowerCase(s string) string {
	result := ""
	for _, r := range s {
		if r >= 'A' && r <= 'Z' {
			result += string(r + 32)
		} else {
			result += string(r)
		}
	}
	return result
}

// RandomFloat genera un float aleatorio entre min y max
func RandomFloat(min, max float64) float64 {
	return min + rand.Float64()*(max-min)
}

// RandomInt genera un int aleatorio entre min y max (inclusive)
func RandomInt(min, max int) int {
	return rand.Intn(max-min+1) + min
}

// init inicializa el generador de números aleatorios
func init() {
	rand.Seed(time.Now().UnixNano())
}

var (
healthRegistrationCounter = 0
healthRegistrationMutex   sync.Mutex
)

// RandomHealthRegistration genera un número de registro sanitario único
func RandomHealthRegistration() string {
healthRegistrationMutex.Lock()
defer healthRegistrationMutex.Unlock()

healthRegistrationCounter++
// Formato: MS-XXXXXX (Medical Staff)
return fmt.Sprintf("MS-%06d", healthRegistrationCounter)
}
