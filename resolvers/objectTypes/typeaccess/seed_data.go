package typeaccess

// GetTypeAccessSeedData retorna el slice con todos los tipos de acceso disponibles en el sistema
// Este slice está listo para ser usado con model.Create() en un resolver
func GetTypeAccessSeedData() []map[string]any {
	return []map[string]any{
		{
			"name": "User",
			"operations": []string{
				"createUser",
				"updateUser",
				"changeUserActiveStatus",
				"unlockBlockedUser",
				"managePermissions",
			},
		},
		{
			"name": "EdgeUser",
			"operations": []string{
				"getUsers",
			},
		},
		{
			"name": "MedicalEvaluation",
			"operations": []string{
				"createMedicalEvaluation",
			},
		},
		{
			"name": "EdgeMedicalEvaluation",
			"operations": []string{
				"getMedicalEvaluations",
			},
		},
		{
			"name": "WorkCenter",
			"operations": []string{
				"createWorkCenter",
				"updateWorkCenter",
				"deleteWorkCenter",
			},
		},
		{
			"name": "EdgeWorkCenter",
			"operations": []string{
				"getWorkCenters",
			},
		},
		{
			"name": "JobTitle",
			"operations": []string{
				"createJobTitle",
				"updateJobTitle",
				"deleteJobTitle",
			},
		},
		{
			"name": "EdgeJobTitle",
			"operations": []string{
				"getJobTitles",
			},
		},
		{
			"name": "Item",
			"operations": []string{
				"createItem",
				"updateItem",
			},
		},
		{
			"name": "EdgeItem",
			"operations": []string{
				"getItems",
			},
		},
		{
			"name": "ItemCategory",
			"operations": []string{
				"createItemCategory",
				"updateItemCategory",
			},
		},
		{
			"name": "EdgeItemCategory",
			"operations": []string{
				"getItemCategories",
			},
		},
		{
			"name": "StockMovement",
			"operations": []string{
				"createStockMovement",
			},
		},
		{
			"name": "EdgeStockMovement",
			"operations": []string{
				"getStockMovements",
			},
		},
		{
			"name": "MovementConcept",
			"operations": []string{
				"createMovementConcept",
				"updateMovementConcept",
			},
		},
		{
			"name": "EdgeMovementConcept",
			"operations": []string{
				"getMovementConcepts",
			},
		},
		{
			"name": "EdgeMovementDetail",
			"operations": []string{
				"getMovementDetails",
			},
		},
	}
}
