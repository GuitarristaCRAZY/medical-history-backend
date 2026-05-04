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
package medicalrecord

import (
	"medical_history_go_backend/models"

	"github.com/pjmd89/gogql/lib/gql/definitionError"
	"github.com/pjmd89/gogql/lib/resolvers"
	"github.com/pjmd89/goutils/dbutils"
)

type MedicalRecord struct {
	model models.MedicalRecord
}

func NewMedicalRecord(db dbutils.DBInterface) (o resolvers.ObjectTypeInterface) {
	o = &MedicalRecord{
		model: models.MedicalRecord{},
	}
	o.(*MedicalRecord).model.Init(models.MedicalRecord{}, db)
	return o
}
func (o *MedicalRecord) Resolver(info resolvers.ResolverInfo) (r resolvers.DataReturn, err definitionError.GQLError) {
	switch info.Operation {
	case "query":
		if user, ok := info.Parent.(models.User); ok {
			if user.MedicalRecord != (models.MedicalRecord{}) {
				r = user.MedicalRecord
			}
		}
		break
	case "mutation":
		if user, ok := info.Parent.(models.User); ok {
			if user.MedicalRecord != (models.MedicalRecord{}) {
				r = user.MedicalRecord
			}
		}
	}
	return
}
func (o *MedicalRecord) Subscribe(info resolvers.ResolverInfo) (r bool) {
	return
}
