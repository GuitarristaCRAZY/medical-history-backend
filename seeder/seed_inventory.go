package main

import "fmt"

// SeedItemCategories crea las categorías de ítems
func SeedItemCategories(client *GraphQLClient) ([]string, error) {
	names := []string{
		"Medicamentos Analgésicos",
		"Medicamentos Antibióticos",
		"Material Quirúrgico",
		"Equipos de Protección Personal",
		"Material de Curación",
		"Instrumental Médico",
		"Consumibles de Laboratorio",
		"Equipos Médicos",
		"Medicamentos Antiinflamatorios",
		"Suministros de Oficina Médica",
	}

	ids := make([]string, 0, len(names))
	for _, name := range names {
		id, err := client.CreateItemCategory(name)
		if err != nil {
			return nil, fmt.Errorf("error creando ItemCategory '%s': %w", name, err)
		}
		ids = append(ids, id)
	}

	return ids, nil
}

// SeedItems crea los ítems de inventario
func SeedItems(client *GraphQLClient, categoryIDs []string) ([]string, error) {
	if len(categoryIDs) < 10 {
		return nil, fmt.Errorf("se necesitan al menos 10 categorías")
	}

	itemsByCategory := map[int][]struct {
		name     string
		minStock float64
		maxStock float64
	}{
		0: {
			{"Paracetamol 500mg", 100, 500},
			{"Ibuprofeno 400mg", 100, 500},
			{"Acetaminofén 500mg", 100, 500},
			{"Diclofenaco 50mg", 50, 300},
			{"Naproxeno 250mg", 50, 300},
		},
		1: {
			{"Amoxicilina 500mg", 80, 400},
			{"Azitromicina 500mg", 50, 250},
			{"Ciprofloxacina 500mg", 50, 250},
			{"Cefalexina 500mg", 60, 300},
		},
		2: {
			{"Guantes Quirúrgicos Talla M", 200, 1000},
			{"Guantes Quirúrgicos Talla L", 200, 1000},
			{"Mascarilla Quirúrgica", 300, 1500},
			{"Bata Quirúrgica", 50, 200},
			{"Gorro Quirúrgico", 100, 500},
		},
		3: {
			{"Guantes de Nitrilo", 200, 1000},
			{"Mascarilla N95", 100, 500},
			{"Lentes de Seguridad", 50, 200},
			{"Protector Facial", 30, 150},
			{"Tapabocas Desechable", 300, 1500},
		},
		4: {
			{"Gasa Estéril 10x10", 150, 700},
			{"Vendaje Elástico 5cm", 80, 400},
			{"Esparadrapo 2.5cm", 100, 500},
			{"Algodón 500g", 50, 250},
			{"Alcohol 70% 1L", 60, 300},
			{"Agua Oxigenada 1L", 50, 250},
		},
		5: {
			{"Termómetro Digital", 20, 100},
			{"Tensiómetro Digital", 15, 75},
			{"Estetoscopio", 10, 50},
			{"Otoscopio", 5, 25},
		},
		6: {
			{"Jeringa 5ml", 200, 1000},
			{"Jeringa 10ml", 150, 750},
			{"Aguja 21G", 200, 1000},
			{"Tubo de Ensayo", 100, 500},
			{"Portaobjetos", 150, 750},
		},
		7: {
			{"Nebulizador Portátil", 10, 50},
			{"Oxímetro de Pulso", 15, 75},
			{"Glucómetro", 20, 100},
		},
		8: {
			{"Prednisona 5mg", 50, 250},
			{"Dexametasona 4mg", 40, 200},
			{"Betametasona Crema", 30, 150},
		},
		9: {
			{"Papel Bond Carta", 50, 250},
			{"Carpetas Manila", 100, 500},
			{"Bolígrafos", 200, 1000},
			{"Formularios Médicos", 150, 750},
		},
	}

	ids := make([]string, 0)
	for catIdx, items := range itemsByCategory {
		for _, item := range items {
			initialStock := RandomFloat(item.minStock, item.maxStock)
			id, err := client.CreateItem(item.name, categoryIDs[catIdx], initialStock)
			if err != nil {
				return nil, fmt.Errorf("error creando Item '%s': %w", item.name, err)
			}
			ids = append(ids, id)
		}
	}

	return ids, nil
}

// SeedMovementConcepts crea los conceptos de movimiento
func SeedMovementConcepts(client *GraphQLClient) ([]string, error) {
	names := []string{
		"Compra a Proveedor",
		"Donación Recibida",
		"Ajuste de Inventario - Entrada",
		"Devolución de Paciente",
		"Entrega a Paciente",
		"Uso Interno - Consulta",
		"Ajuste de Inventario - Salida",
		"Pérdida o Deterioro",
		"Transferencia entre Áreas",
		"Consumo en Emergencia",
	}

	ids := make([]string, 0, len(names))
	for _, name := range names {
		id, err := client.CreateMovementConcept(name)
		if err != nil {
			return nil, fmt.Errorf("error creando MovementConcept '%s': %w", name, err)
		}
		ids = append(ids, id)
	}

	return ids, nil
}
