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
package workcenter

import (
	"medical_history_go_backend/models"

	"github.com/pjmd89/gogql/lib/gql/definitionError"
	"github.com/pjmd89/gogql/lib/resolvers"
	"github.com/pjmd89/goutils/dbutils"
)

type WorkCenter struct {
	model   models.WorkCenter
	jTmodel models.JobTitle
}

func NewWorkCenter(db dbutils.DBInterface) (o resolvers.ObjectTypeInterface) {
	o = &WorkCenter{
		model:   models.WorkCenter{},
		jTmodel: models.JobTitle{},
	}
	o.(*WorkCenter).model.Init(models.WorkCenter{}, db)
	o.(*WorkCenter).jTmodel.Init(models.JobTitle{}, db)
	return o
}
func (o *WorkCenter) Resolver(info resolvers.ResolverInfo) (r resolvers.DataReturn, err definitionError.GQLError) {
	switch info.Operation {
	case "query":
		switch info.Resolver {
		case "workCenter":
			r, err = o.workCenter(info)
			break
		case "edges":
			r, err = o.edges(info)
		}
		break
	case "mutation":
		switch info.Resolver {
		case "workCenter":
			r, err = o.workCenter(info)
			break
		case "createWorkCenter":
			r, err = o.createWorkCenterMutation(info)
			break
		case "updateWorkCenter":
			r, err = o.updateWorkCenterMutation(info)
			break
		case "deleteWorkCenter":
			r, err = o.deleteWorkCenterMutation(info)
			break
		}
		break
	}
	return
}
func (o *WorkCenter) Subscribe(info resolvers.ResolverInfo) (r bool) {
	return
}
