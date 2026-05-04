package main

import (
"fmt"
"time"
)

// SeedStockMovements crea movimientos de inventario
func SeedStockMovements(client *GraphQLClient, itemIDs, conceptIDs []string) (int, error) {
if len(itemIDs) == 0 || len(conceptIDs) == 0 {
return 0, fmt.Errorf("se necesitan items y conceptos")
}

// Rango temporal: últimos 6 meses
endDate := time.Now()
startDate := endDate.AddDate(0, -6, 0)

// Crear 100-150 movimientos
targetMovements := RandomInt(100, 150)
created := 0
errorCount := 0
maxErrors := 5 // Mostrar solo los primeros 5 errores

// Primero crear movimientos de entrada (40%)
numEntries := int(float64(targetMovements) * 0.4)
for i := 0; i < numEntries; i++ {
// Seleccionar concepto de entrada
conceptID := selectEntryConcept(conceptIDs)
if conceptID == "" {
conceptID = conceptIDs[RandomInt(0, len(conceptIDs)-1)]
}

_ = RandomDateInRange(startDate, endDate)

// Crear detalles (1-5 ítems)
numDetails := RandomInt(1, 5)
details := make([]map[string]interface{}, 0, numDetails)

selectedItems := make(map[string]bool)
for j := 0; j < numDetails; j++ {
itemID := itemIDs[RandomInt(0, len(itemIDs)-1)]

// Evitar duplicados en el mismo movimiento
if selectedItems[itemID] {
continue
}
selectedItems[itemID] = true

quantity := RandomFloat(5, 100)

// CORREGIDO: usar "item" en lugar de "itemID"
details = append(details, map[string]interface{}{
"item":     itemID,
"quantity": quantity,
})
}

if len(details) == 0 {
continue
}

// Crear movimiento de entrada - CORREGIDO: usar "movementConcept" en lugar de "movementConceptID"
input := map[string]interface{}{
"movementConcept": conceptID,
"kind":            "entry",
"details":         details,
}

_, err := client.CreateStockMovement(input)
if err != nil {
// Mostrar solo los primeros errores para debugging
if errorCount < maxErrors {
fmt.Printf("\n⚠️  Error creando movimiento de entrada: %v", err)
errorCount++
}
continue
}

created++
}

// Luego crear movimientos de salida (60%)
numExits := targetMovements - numEntries
for i := 0; i < numExits; i++ {
// Seleccionar concepto de salida
conceptID := selectExitConcept(conceptIDs)
if conceptID == "" {
conceptID = conceptIDs[RandomInt(0, len(conceptIDs)-1)]
}

_ = RandomDateInRange(startDate, endDate)

// Crear detalles (1-3 ítems para salidas)
numDetails := RandomInt(1, 3)
details := make([]map[string]interface{}, 0, numDetails)

selectedItems := make(map[string]bool)
for j := 0; j < numDetails; j++ {
itemID := itemIDs[RandomInt(0, len(itemIDs)-1)]

if selectedItems[itemID] {
continue
}
selectedItems[itemID] = true

// Cantidad de salida (conservadora para no agotar stock)
quantity := RandomFloat(1, 20)

// CORREGIDO: usar "item" en lugar de "itemID"
details = append(details, map[string]interface{}{
"item":     itemID,
"quantity": quantity,
})
}

if len(details) == 0 {
continue
}

// Crear movimiento de salida - CORREGIDO: usar "movementConcept" en lugar de "movementConceptID"
input := map[string]interface{}{
"movementConcept": conceptID,
"kind":            "exit",
"details":         details,
}

_, err := client.CreateStockMovement(input)
if err != nil {
// Mostrar solo los primeros errores para debugging
if errorCount < maxErrors {
fmt.Printf("\n⚠️  Error creando movimiento de salida: %v", err)
errorCount++
}
continue
}

created++
}

return created, nil
}

// selectEntryConcept selecciona un concepto de entrada
func selectEntryConcept(conceptIDs []string) string {
// Los primeros 4 conceptos son de entrada
if len(conceptIDs) >= 4 {
return conceptIDs[RandomInt(0, 3)]
}
return ""
}

// selectExitConcept selecciona un concepto de salida
func selectExitConcept(conceptIDs []string) string {
// Los conceptos 4-9 son de salida
if len(conceptIDs) >= 10 {
return conceptIDs[RandomInt(4, 9)]
}
return ""
}
