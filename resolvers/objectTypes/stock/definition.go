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
package stock

import (
	"medical_history_go_backend/models"

	"github.com/pjmd89/gogql/lib/gql/definitionError"
	"github.com/pjmd89/gogql/lib/resolvers"
	"github.com/pjmd89/goutils/dbutils"
)

type Stock struct {
	model models.Stock
}

func NewStock(db dbutils.DBInterface) (o resolvers.ObjectTypeInterface) {
	o = &Stock{
		model: models.Stock{},
	}
	o.(*Stock).model.Init(models.Stock{}, db)
	return o
}
func (o *Stock) Resolver(info resolvers.ResolverInfo) (r resolvers.DataReturn, err definitionError.GQLError) {
	switch info.Operation {
	case "query":
		switch info.Resolver {
		case "stock":
			r, err = o.stock(info)
			break
		case "edges":
			r, err = o.edges(info)
			break
		}
		break
	case "mutation":
		switch info.Resolver {
		case "stock":
			r, err = o.stock(info)
			break
		}
		break
	}
	return
}
func (o *Stock) Subscribe(info resolvers.ResolverInfo) (r bool) {
	return
}
