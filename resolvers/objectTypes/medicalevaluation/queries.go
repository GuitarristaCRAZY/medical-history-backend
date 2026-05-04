package medicalevaluation

import (
	"medical_history_go_backend/lib"
	"medical_history_go_backend/lib/utils"
	"medical_history_go_backend/models"

	gqlerrors "medical_history_go_backend/lib/gql_errors"

	"github.com/pjmd89/gogql/lib/gql/definitionError"
	"github.com/pjmd89/gogql/lib/resolvers"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func (o *MedicalEvaluation) edges(info resolvers.ResolverInfo) (r resolvers.DataReturn, err definitionError.GQLError) {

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
	r = rr.([]models.MedicalEvaluation)
	return
}

func (o *MedicalEvaluation) medicalEvaluation(info resolvers.ResolverInfo) (r resolvers.DataReturn, err definitionError.GQLError) {
	// Función auxiliar que adapta el método Read del modelo
	readFunc := func(filter map[string]any) (interface{}, error) {
		return o.model.Read(filter, nil)
	}

	// Usar la función reutilizable para obtener el campo JobTitle
	result, getErr := utils.GetFieldFromParent(info, "MedicalEvaluation", readFunc)
	if getErr != nil {
		return
	}

	r = result
	return
}

func (o *MedicalEvaluation) evals(info resolvers.ResolverInfo) (r resolvers.DataReturn, err definitionError.GQLError) {
	limit := int64(2)
	skip := int64(0)

	paginationOptions := options.FindOptions{
		Limit: &limit,
		Skip:  &skip,
	}
	options := []*options.FindOptions{
		&paginationOptions,
	}

	// Usar la función reutilizable para obtener el campo JobTitle
	result, getErr := o.model.Read(nil, options)
	if getErr != nil {
		return
	}

	r = result
	return
}
