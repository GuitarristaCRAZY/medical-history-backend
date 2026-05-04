/*
 * Generado para EdgeTypeAccess.
 *
 * Este archivo define las queries para EdgeTypeAccess.
 */
package edgetypeaccess

import (
	"medical_history_go_backend/lib"

	"github.com/pjmd89/gogql/lib/gql/definitionError"
	"github.com/pjmd89/gogql/lib/resolvers"
)

func (o *EdgeTypeAccess) getAccessQuery(info resolvers.ResolverInfo) (r resolvers.DataReturn, err definitionError.GQLError) {
	r = lib.NewEdge(info, "typeAccess")
	return
}
