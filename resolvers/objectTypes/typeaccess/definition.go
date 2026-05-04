/*
 * Generado para TypeAccess.
 *
 * Este archivo define el resolver para el tipo TypeAccess.
 */
package typeaccess

import (
	"medical_history_go_backend/models"

	"github.com/pjmd89/gogql/lib/gql/definitionError"
	"github.com/pjmd89/gogql/lib/resolvers"
	"github.com/pjmd89/goutils/dbutils"
)

type TypeAccess struct {
	model models.TypeAccess
}

func NewTypeAccess(db dbutils.DBInterface) (o resolvers.ObjectTypeInterface) {
	o = &TypeAccess{
		model: models.TypeAccess{},
	}
	o.(*TypeAccess).model.Init(models.TypeAccess{}, db)
	return o
}

func (o *TypeAccess) Resolver(info resolvers.ResolverInfo) (r resolvers.DataReturn, err definitionError.GQLError) {
	switch info.Operation {
	case "query":
		switch info.Resolver {
		case "getAccess":
			r, err = o.getAccess(info)
			break
		case "edges":
			r, err = o.edges(info)
			break
		case "permissions":
			r, err = o.permissions(info)
			break
		}

	case "mutation":
		switch info.Resolver {
		case "syncTypeAccess":
			r, err = o.syncTypeAccessMutation(info)
			break
		}
		break
	}
	return
}

func (o *TypeAccess) Subscribe(info resolvers.ResolverInfo) (r bool) {
	return
}
