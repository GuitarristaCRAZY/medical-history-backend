package physicalexamination

import (
	"medical_history_go_backend/lib/utils"

	"github.com/pjmd89/gogql/lib/gql/definitionError"
	"github.com/pjmd89/gogql/lib/resolvers"
)

func (o *PhysicalExamination) physicalExamination(info resolvers.ResolverInfo) (r resolvers.DataReturn, err definitionError.GQLError) {
	// Función auxiliar que adapta el método Read del modelo
	readFunc := func(filter map[string]any) (interface{}, error) {
		return o.model.Read(filter, nil)
	}

	// Usar la función reutilizable para obtener el campo JobTitle
	result, getErr := utils.GetFieldFromParent(info, "PhysicalExamination", readFunc)
	if getErr != nil {
		return
	}

	r = result
	return
}
