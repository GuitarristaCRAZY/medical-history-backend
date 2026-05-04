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
package restperiod

import (
	"medical_history_go_backend/models"

	"github.com/pjmd89/gogql/lib/gql/definitionError"
	"github.com/pjmd89/gogql/lib/resolvers"
	"github.com/pjmd89/goutils/dbutils"
)

type RestPeriod struct {
	model models.RestPeriod
}

func NewRestPeriod(db dbutils.DBInterface) (o resolvers.ObjectTypeInterface) {
	o = &RestPeriod{
		model: models.RestPeriod{},
	}
	o.(*RestPeriod).model.Init(models.RestPeriod{}, db)
	return o
}
func (o *RestPeriod) Resolver(info resolvers.ResolverInfo) (r resolvers.DataReturn, err definitionError.GQLError) {
	switch info.Operation {
	case "query":
		switch info.Resolver {
		case "restPeriod":
			r, err = o.restPeriod(info)
			break
		case "edges":
			r, err = o.edges(info)
			break
		}
		break
	case "mutation":
		if medicalevaluation, exist := info.Parent.(models.MedicalEvaluation); exist {
			r = medicalevaluation.RestPeriod
		}
		switch info.Resolver {
		case "restPeriod":
			r, err = o.restPeriod(info)
			break
		}
		break
	}
	return
}
func (o *RestPeriod) Subscribe(info resolvers.ResolverInfo) (r bool) {
	return
}
