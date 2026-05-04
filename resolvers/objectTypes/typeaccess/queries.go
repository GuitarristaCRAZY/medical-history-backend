package typeaccess

import (
	"medical_history_go_backend/lib"
	gqlerrors "medical_history_go_backend/lib/gql_errors"
	"medical_history_go_backend/lib/utils"
	"medical_history_go_backend/models"

	"github.com/pjmd89/gogql/lib/gql/definitionError"
	"github.com/pjmd89/gogql/lib/resolvers"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func (o *TypeAccess) edges(info resolvers.ResolverInfo) (r resolvers.DataReturn, err definitionError.GQLError) {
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
	r = rr.([]models.TypeAccess)
	return
}

func (o *TypeAccess) getAccess(info resolvers.ResolverInfo) (r resolvers.DataReturn, err definitionError.GQLError) {
	r = lib.NewEdge(info, "typeAccess")
	return
}

func (o *TypeAccess) permissions(info resolvers.ResolverInfo) (r resolvers.DataReturn, err definitionError.GQLError) {
	// Función auxiliar que adapta el método Read del modelo (aunque no se use para VacationPeriod)
	readFunc := func(filter map[string]any) (interface{}, error) {
		return o.model.Read(filter, nil)
	}

	resolverName := info.Resolver
	fieldName := utils.CapitalizeFirst(resolverName)

	result, getErr := utils.GetFieldFromParent(info, fieldName, readFunc)
	if getErr != nil {
		return nil, nil
	}

	r = result
	return
}
