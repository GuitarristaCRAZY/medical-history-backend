package user

import (
	"medical_history_go_backend/lib"
	"medical_history_go_backend/models"

	gqlerrors "medical_history_go_backend/lib/gql_errors"
	"medical_history_go_backend/lib/utils"

	"github.com/pjmd89/gogql/lib/gql"
	"github.com/pjmd89/gogql/lib/gql/definitionError"
	"github.com/pjmd89/gogql/lib/resolvers"
	"github.com/pjmd89/goutils/dbutils"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func (o *User) edges(info resolvers.ResolverInfo) (r resolvers.DataReturn, err definitionError.GQLError) {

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
	r = rr.([]models.User)
	return
}

func (o *User) user(info resolvers.ResolverInfo) (r resolvers.DataReturn, err definitionError.GQLError) {
	// Función auxiliar que adapta el método Read del modelo
	readFunc := func(filter map[string]any) (interface{}, error) {
		return o.model.Read(filter, nil)
	}
	resolverName := info.Resolver
	fieldName := utils.CapitalizeFirst(resolverName)

	// Usar la función reutilizable para obtener el campo JobTitle
	result, getErr := utils.GetFieldFromParent(info, fieldName, readFunc)
	if getErr != nil {
		return
	}

	r = result
	return
}

func UserIsAuthorized(userID primitive.ObjectID, authInfo gql.AuthorizateInfo, db dbutils.DBInterface) (r bool) {
	userResolver := NewUser(db).(*User)

	typeWhere := bson.M{
		"name":       authInfo.DstType,
		"operations": authInfo.Resolver,
	}

	typeCount, _ := userResolver.accessModel.Count(typeWhere, nil)
	if typeCount == 0 {
		return true
	}

	userWhere := bson.M{
		"_id":         userID,
		"permissions": bson.M{"$elemMatch": typeWhere},
	}

	countResult, _ := userResolver.model.Count(userWhere, nil)
	return countResult > 0
}
