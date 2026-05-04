/*
 * Generado para EdgeTypeAccess.
 *
 * Este archivo define el resolver para el tipo EdgeTypeAccess.
 */
package edgetypeaccess

import (
	"medical_history_go_backend/models"

	"github.com/pjmd89/gogql/lib/gql/definitionError"
	"github.com/pjmd89/gogql/lib/resolvers"
	"github.com/pjmd89/goutils/dbutils"
)

type EdgeTypeAccess struct {
	model models.EdgeTypeAccess
}

func NewEdgeTypeAccess(db dbutils.DBInterface) (o resolvers.ObjectTypeInterface) {
	o = &EdgeTypeAccess{
		model: models.EdgeTypeAccess{},
	}
	o.(*EdgeTypeAccess).model.Init(models.EdgeTypeAccess{}, db)
	return o
}

func (o *EdgeTypeAccess) Resolver(info resolvers.ResolverInfo) (r resolvers.DataReturn, err definitionError.GQLError) {
	switch info.Operation {
	case "query":
		switch info.Resolver {
		case "getAccess":
			r, err = o.getAccessQuery(info)
			break
		}
		break
	case "mutation":
		break
	}
	return
}

func (o *EdgeTypeAccess) Subscribe(info resolvers.ResolverInfo) (r bool) {
	return
}
