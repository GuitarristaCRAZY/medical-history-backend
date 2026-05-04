package typeaccess

import (
	"fmt"
	"medical_history_go_backend/lib"
	"medical_history_go_backend/models"

	"github.com/pjmd89/gogql/lib/gql/definitionError"
	"github.com/pjmd89/gogql/lib/resolvers"
)

// syncTypeAccessMutation sincroniza los datos de typeaccess en base de datos
func (o *TypeAccess) syncTypeAccessMutation(info resolvers.ResolverInfo) (r resolvers.DataReturn, err definitionError.GQLError) {
	_ = info // No se necesitan parámetros para esta operación

	o.SyncTypeAccessData()

	return "TypeAccess sincronizado exitosamente", nil
}

// SyncTypeAccessData sincroniza los datos de typeaccess en base de datos
// Si el registro existe, lo actualiza. Si no existe, lo crea.
func (o *TypeAccess) SyncTypeAccessData() error {
	seedData := GetTypeAccessSeedData()
	createdCount := 0
	updatedCount := 0

	for _, input := range seedData {
		name := input["name"].(string)

		// Buscar si ya existe un TypeAccess con ese nombre
		where := map[string]any{"name": name}

		existingData, readErr := o.model.Read(where, nil)
		if readErr != nil {
			lib.Logs.System.Error().Println("Error al buscar TypeAccess:", name, readErr)
			continue
		}

		existing, ok := existingData.([]models.TypeAccess)
		if ok && len(existing) > 0 {
			// El registro existe, actualizarlo
			updateWhere := map[string]any{"_id": existing[0].Id}
			updateData := map[string]any{
				"operations": input["operations"],
			}

			_, updateErr := o.model.Update(updateData, updateWhere, nil)
			if updateErr != nil {
				lib.Logs.System.Error().Println("Error al actualizar TypeAccess:", name, updateErr)
				continue
			}
			lib.Logs.System.Info().Println("TypeAccess actualizado:", name)
			updatedCount++
		} else {
			// El registro no existe, crearlo
			_, createErr := o.model.Create(input, nil)
			if createErr != nil {
				lib.Logs.System.Error().Println("Error al crear TypeAccess:", name, createErr)
				continue
			}
			lib.Logs.System.Info().Println("TypeAccess creado:", name)
			createdCount++
		}
	}

	lib.Logs.System.Info().Println(fmt.Sprintf("Sincronización TypeAccess completada: %d creados, %d actualizados", createdCount, updatedCount))
	return nil
}
