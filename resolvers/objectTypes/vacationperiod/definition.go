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
package vacationperiod

import (
	"medical_history_go_backend/models"

	"github.com/pjmd89/gogql/lib/gql/definitionError"
	"github.com/pjmd89/gogql/lib/resolvers"
	"github.com/pjmd89/goutils/dbutils"
)

type VacationPeriod struct {
	model models.VacationPeriod
}

func NewVacationPeriod(db dbutils.DBInterface) (o resolvers.ObjectTypeInterface) {
	o = &VacationPeriod{
		model: models.VacationPeriod{},
	}
	o.(*VacationPeriod).model.Init(models.VacationPeriod{}, db)
	return o
}
func (o *VacationPeriod) Resolver(info resolvers.ResolverInfo) (r resolvers.DataReturn, err definitionError.GQLError) {
	switch info.Operation {
	case "query":
		switch info.Resolver {
		case "vacationPeriods":
			r, err = o.vacationPeriods(info)
			break
		}
		break
	case "mutation":
		break
	}
	return
}
func (o *VacationPeriod) Subscribe(info resolvers.ResolverInfo) (r bool) {
	return
}
