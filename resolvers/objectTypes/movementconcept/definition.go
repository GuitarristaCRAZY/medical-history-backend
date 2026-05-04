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
package movementconcept

import (
	"medical_history_go_backend/models"

	"github.com/pjmd89/gogql/lib/gql/definitionError"
	"github.com/pjmd89/gogql/lib/resolvers"
	"github.com/pjmd89/goutils/dbutils"
)

type MovementConcept struct {
	model models.MovementConcept
}

func NewMovementConcept(db dbutils.DBInterface) (o resolvers.ObjectTypeInterface) {
	o = &MovementConcept{
		model: models.MovementConcept{},
	}
	o.(*MovementConcept).model.Init(models.MovementConcept{}, db)
	return o
}
func (o *MovementConcept) Resolver(info resolvers.ResolverInfo) (r resolvers.DataReturn, err definitionError.GQLError) {
	switch info.Operation {
	case "query":
		switch info.Resolver {
		case "movementConcept":
			r, err = o.movementConcept(info)
			break
		case "edges":
			r, err = o.edges(info)
			break
		}
		break
	case "mutation":
		switch info.Resolver {
		case "movementConcept":
			r, err = o.movementConcept(info)
			break

		case "createMovementConcept":
			r, err = o.createMovementConceptMutation(info)
			break
		case "updateMovementConcept":
			r, err = o.updateMovementConceptMutation(info)
			break
		}
		break
	}
	return
}
func (o *MovementConcept) Subscribe(info resolvers.ResolverInfo) (r bool) {
	return
}
