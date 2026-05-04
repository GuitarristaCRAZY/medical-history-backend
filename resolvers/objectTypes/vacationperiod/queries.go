package vacationperiod

import (
	"medical_history_go_backend/lib/utils"

	"github.com/pjmd89/gogql/lib/gql/definitionError"
	"github.com/pjmd89/gogql/lib/resolvers"
)

// vacationPeriods resuelve el campo vacationPeriods desde el parent (RestPeriod)
func (o *VacationPeriod) vacationPeriods(info resolvers.ResolverInfo) (r resolvers.DataReturn, err definitionError.GQLError) {
	// Función auxiliar que adapta el método Read del modelo (aunque no se use para VacationPeriod)
	readFunc := func(filter map[string]any) (interface{}, error) {
		return o.model.Read(filter, nil)
	}

	resolverName := info.Resolver
	fieldName := utils.CapitalizeFirst(resolverName)

	// Usar la función reutilizable para obtener el campo VacationPeriods del parent
	result, getErr := utils.GetFieldFromParent(info, fieldName, readFunc)
	if getErr != nil {
		return nil, nil
	}

	r = result
	return
}
