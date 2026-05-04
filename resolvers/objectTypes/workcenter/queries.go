package workcenter

import (
	"medical_history_go_backend/lib"
	"medical_history_go_backend/models"

	gqlerrors "medical_history_go_backend/lib/gql_errors"
	"medical_history_go_backend/lib/utils"

	"github.com/pjmd89/gogql/lib/gql/definitionError"
	"github.com/pjmd89/gogql/lib/resolvers"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func (o *WorkCenter) edges(info resolvers.ResolverInfo) (r resolvers.DataReturn, err definitionError.GQLError) {

	var opts []*options.FindOptions
	if info.Parent.(lib.Edge).FindOpts != nil {
		opts = append(opts, info.Parent.(lib.Edge).FindOpts...)
	}
	if info.Directives["sort"] != nil {
		opts = append(opts, info.Directives["sort"].(*options.FindOptions))
	}
	rr, rerr := o.model.Read(info.Parent.(lib.Edge).Where, opts)
	if rerr != nil {
		lib.Logs.System.Warning().Println(gqlerrors.ERROR_QUERY_USER)
		err = definitionError.NewError(gqlerrors.ERROR_QUERY_USER, nil)
		return
	}
	r = rr.([]models.WorkCenter)
	return
}

func (o *WorkCenter) workCenter(info resolvers.ResolverInfo) (r resolvers.DataReturn, err definitionError.GQLError) {
	// Función auxiliar que adapta el método Read del modelo
	readFunc := func(filter map[string]any) (interface{}, error) {
		return o.model.Read(filter, nil)
	}

	// Usar la función reutilizable para obtener el campo WorkCenter
	result, getErr := utils.GetFieldFromParent(info, "WorkCenter", readFunc)
	if getErr != nil {
		return
	}

	r = result
	return
}
