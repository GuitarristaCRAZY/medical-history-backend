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
package medicalevaluation

import (
	"medical_history_go_backend/models"

	"github.com/pjmd89/gogql/lib/gql/definitionError"
	"github.com/pjmd89/gogql/lib/resolvers"
	"github.com/pjmd89/goutils/dbutils"
)

type MedicalEvaluation struct {
	model     models.MedicalEvaluation
	userModel models.User
}

func NewMedicalEvaluation(db dbutils.DBInterface) (o resolvers.ObjectTypeInterface) {
	o = &MedicalEvaluation{
		model:     models.MedicalEvaluation{},
		userModel: models.User{},
	}
	o.(*MedicalEvaluation).model.Init(models.MedicalEvaluation{}, db)
	o.(*MedicalEvaluation).userModel.Init(models.User{}, db)
	return o
}
func (o *MedicalEvaluation) Resolver(info resolvers.ResolverInfo) (r resolvers.DataReturn, err definitionError.GQLError) {
	switch info.Operation {
	case "query":
		switch info.Resolver {
		case "medicalEvaluation":
			r, err = o.medicalEvaluation(info)
			break
		case "edges":
			r, err = o.edges(info)
			break
		case "evals":
			r, err = o.evals(info)
			break
		}
	case "mutation":
		switch info.Resolver {
		case "medicalEvaluation":
			r, err = o.medicalEvaluation(info)
			break
		case "createMedicalEvaluation":
			r, err = o.createMedicalEvaluationMutation(info)

			break
		case "updateMedicalEvaluation":
			r, err = o.updateMedicalEvaluationMutation(info)
			break
		case "deleteMedicalEvaluation":
			r, err = o.deleteMedicalEvaluationMutation(info)
			break
		}
		break
	}
	return
}
func (o *MedicalEvaluation) Subscribe(info resolvers.ResolverInfo) (r bool) {
	return
}

//si agrego ese resolver aqui funcionaria?
