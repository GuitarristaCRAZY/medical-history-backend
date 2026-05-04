/*
 * Generado por gqlgenerate.
 *
 * Este archivo puede contener errores, de ser asi, coloca el issue en el repositorio de github
 * https://github.com/pjmd89/gogql
 *
 * Estos arvhivos corren riesgo de sobreescritura, por ese motivo gqlgnerate crea una carpeta llamada generate, asi que,
 * copia todas las carpetas que estan dentro de la carpeta generate y pegalas en la carpeta raiz de tu proyecto.
 *
 * gqlgenerate no creara archivos en la carpeta raiz de tu modulo porque puedes sufrir perdida de informacion.
 */
package edgestockmovement

import (
	"medical_history_go_backend/models"

	"github.com/pjmd89/gogql/lib/gql/definitionError"
	"github.com/pjmd89/gogql/lib/resolvers"
	"github.com/pjmd89/goutils/dbutils"
)

type EdgeStockMovement struct {
	model models.EdgeStockMovement
}

func NewEdgeStockMovement(db dbutils.DBInterface) (o resolvers.ObjectTypeInterface) {
	o = &EdgeStockMovement{
		model: models.EdgeStockMovement{},
	}
	o.(*EdgeStockMovement).model.Init(models.EdgeStockMovement{}, db)
	return o
}
func (o *EdgeStockMovement) Resolver(info resolvers.ResolverInfo) (r resolvers.DataReturn, err definitionError.GQLError) {
	switch info.Operation {
	case "query":
		switch info.Resolver {
		case "getStockMovements":
			r, err = o.getStockMovementsQuery(info)
			break
		}
		break
	case "mutation":
		break
	}
	return
}
func (o *EdgeStockMovement) Subscribe(info resolvers.ResolverInfo) (r bool) {
	return
}
