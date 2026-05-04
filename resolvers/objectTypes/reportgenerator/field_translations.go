package reportgenerator

// fieldTranslations contiene los mapeos de nombres de campos a español para cada modelo
var fieldTranslations = map[string]map[string]string{
	"user": {
		"Id":                 "ID",
		"FirstName":          "Nombre",
		"LastName":           "Apellido",
		"DocumentID":         "Cédula",
		"CellPhone":          "Teléfono",
		"Email":              "Correo Electrónico",
		"Address":            "Dirección",
		"BirthDate":          "Fecha de Nacimiento",
		"HealthRegistration": "Registro Sanitario",
		"Role":               "Rol",
		"Gender":             "Género",
		"MedicalRecord":      "Historia Médica",
		"JobTitle":           "Cargo",
		"JobTitleStartDate":  "Fecha de Inicio en Cargo",
		"Created":            "Fecha de Creación",
		"Updated":            "Fecha de Actualización",
		"IsActive":           "Activo",
		"IsBlocked":          "Bloqueado",
		"IsExternalMedic":    "Médico Externo",
		"LoginFailures":      "Intentos Fallidos de Login",
	},
	"medicalevaluation": {
		"Id":                  "ID",
		"Patient":             "Paciente",
		"ConsultationReason":  "Motivo de Consulta",
		"CurrentIllness":      "Enfermedad Actual",
		"PhysicalExamination": "Examen Físico",
		"Diagnostic":          "Diagnóstico",
		"MedicalTreatment":    "Tratamiento Médico",
		"TreatingDoctor":      "Médico Tratante",
		"RestPeriod":          "Período de Reposo",
		"Delivery":            "Entrega",
		"Created":             "Fecha de Creación",
		"Updated":             "Fecha de Actualización",
		"Kind":                "Tipo de Evaluación",
		"ProductionDate":      "Fecha de Producción",
	},
	"stockmovement": {
		"Id":              "ID",
		"MovementNumber":  "Número de Movimiento",
		"MovementConcept": "Concepto de Movimiento",
		"Kind":            "Tipo de Movimiento",
		"WasCanceled":     "Cancelado",
		"User":            "Usuario",
		"Created":         "Fecha de Creación",
		"Updated":         "Fecha de Actualización",
	},
	"restperiod": {
		"IssuingOrganization": "Organización Emisora",
		"IssuingDoctor":       "Médico Emisor",
		"ProductionDate":      "Fecha de Producción",
		"StartDate":           "Fecha de Inicio",
		"EndDate":             "Fecha de Fin",
		"ReinstatementDate":   "Fecha de Reincorporación",
		"Kind":                "Tipo",
		"IsExternal":          "Externo",
		"IsMedicalRest":       "Reposo Médico",
		"VacationPeriods":     "Períodos de Vacaciones",
	},
	"item": {
		"Id":           "ID",
		"Name":         "Nombre",
		"ItemCategory": "Categoría",
		"Quantity":     "Cantidad",
	},
	"itemcategory": {
		"Id":   "ID",
		"Name": "Nombre",
	},
	"workcenter": {
		"Id":   "ID",
		"Name": "Nombre",
	},
	"jobtitle": {
		"Id":         "ID",
		"Name":       "Nombre",
		"WorkCenter": "Centro de Trabajo",
	},
	"movementconcept": {
		"Id":   "ID",
		"Name": "Nombre",
	},
	"movementdetail": {
		"Id":             "ID",
		"MovementNumber": "Número de Movimiento",
		"Item":           "Artículo",
		"Quantity":       "Cantidad",
	},
	"stock": {
		"Id":       "ID",
		"Item":     "Artículo",
		"Quantity": "Cantidad",
	},
	"physicalexamination": {
		"General":         "General",
		"Skin":            "Piel",
		"EarNoseThroat":   "Oído, Nariz y Garganta",
		"Cardiopulmonary": "Cardiopulmonar",
		"Abdomen":         "Abdomen",
		"Neurological":    "Neurológico",
		"Psychiatric":     "Psiquiátrico",
	},
	"medicalrecord": {
		"RecordStartDate":        "Fecha de Inicio del Registro",
		"FamilyMedicalHistory":   "Antecedentes Médicos Familiares",
		"PersonalMedicalHistory": "Antecedentes Médicos Personales",
	},
	"typeaccess": {
		"Id":   "ID",
		"Name": "Nombre",
	},
	"changelog": {
		"Version":     "Versión",
		"Date":        "Fecha",
		"Description": "Descripción",
	},
	"systeminfo": {
		"Version":     "Versión",
		"Name":        "Nombre",
		"Description": "Descripción",
		"ChangeLog":   "Registro de Cambios",
	},
	"verificationcode": {
		"User":    "Usuario",
		"IsCheck": "Verificado",
	},
	"upload": {
		"Name":         "Nombre",
		"Size":         "Tamaño",
		"Type":         "Tipo",
		"Folder":       "Carpeta",
		"SizeUploaded": "Tamaño Subido",
		"Display":      "Mostrar",
	},
	"vacationperiod": {
		"InitialYear": "Año Inicial",
		"FinishYear":  "Año Final",
	},
	"logged": {
		"User": "Usuario",
	},
	"pageinfo": {
		"Page":    "Página",
		"Pages":   "Páginas",
		"Shown":   "Mostrados",
		"Total":   "Total",
		"Overall": "Total General",
		"Split":   "División",
	},
}

// getFieldTranslation obtiene la traducción de un campo para un modelo específico
// Retorna la traducción y un booleano indicando si existe traducción
func getFieldTranslation(modelName, fieldName string) (string, bool) {
	norm := normalizeModelName(modelName)
	if translations, ok := fieldTranslations[norm]; ok {
		if translated, ok := translations[fieldName]; ok {
			return translated, true
		}
	}
	return "", false // No hay traducción disponible
}

// enumTranslations contiene los mapeos de valores de enums a español
var enumTranslations = map[string]string{
	// RoleEnum
	"admin": "Administrador",
	"medic": "Médico",
	"user":  "Usuario",

	// GenderEnum
	"male":   "Masculino",
	"female": "Femenino",
	"other":  "Otro",

	// EvaluationKindEnum
	"regular":       "Regular",
	"preVacation":   "Pre-Vacacional",
	"postVacation":  "Post-Vacacional",
	"preEmployment": "Pre-Empleo",

	// MedicalRestKindEnum
	"personalRest": "Reposo Personal",
	"restForCare":  "Reposo por Cuidado",
	"vacation":     "Vacaciones",

	// MovementKindEnum
	"entry": "Entrada",
	"exit":  "Salida",
}

// getEnumTranslation obtiene la traducción de un valor de enum
func getEnumTranslation(enumValue string) string {
	if translated, ok := enumTranslations[enumValue]; ok {
		return translated
	}
	return enumValue // Fallback al valor original
}
