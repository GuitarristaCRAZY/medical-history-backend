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
package edgerestperiod

import (
	"medical_history_go_backend/models"

	"github.com/pjmd89/gogql/lib/gql/definitionError"
	"github.com/pjmd89/gogql/lib/resolvers"
	"github.com/pjmd89/goutils/dbutils"
)

type EdgeRestPeriod struct {
	model models.EdgeRestPeriod
}

func NewEdgeRestPeriod(db dbutils.DBInterface) (o resolvers.ObjectTypeInterface) {
	o = &EdgeRestPeriod{
		model: models.EdgeRestPeriod{},
	}
	o.(*EdgeRestPeriod).model.Init(models.EdgeRestPeriod{}, db)
	return o
}
func (o *EdgeRestPeriod) Resolver(info resolvers.ResolverInfo) (r resolvers.DataReturn, err definitionError.GQLError) {
	switch info.Operation {
	case "query":
		switch info.Resolver {
		case "getRestPeriods":
			r, err = o.getRestPeriodsQuery(info)
			break
		}
		break
	case "mutation":
		break
	}
	return
}
func (o *EdgeRestPeriod) Subscribe(info resolvers.ResolverInfo) (r bool) {
	return
}
