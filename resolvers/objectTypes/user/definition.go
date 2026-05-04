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
package user

import (
	"medical_history_go_backend/models"

	"github.com/pjmd89/gogql/lib/gql/definitionError"
	"github.com/pjmd89/gogql/lib/resolvers"
	"github.com/pjmd89/goutils/dbutils"
)

type User struct {
	model       models.User
	jtModel     models.JobTitle
	accessModel models.TypeAccess
}

func NewUser(db dbutils.DBInterface) (o resolvers.ObjectTypeInterface) {
	o = &User{
		model:   models.User{},
		jtModel: models.JobTitle{},
	}
	o.(*User).model.Init(models.User{}, db)
	o.(*User).jtModel.Init(models.JobTitle{}, db)
	o.(*User).accessModel.Init(models.TypeAccess{}, db)
	return o
}
func (o *User) Resolver(info resolvers.ResolverInfo) (r resolvers.DataReturn, err definitionError.GQLError) {
	switch info.Operation {
	case "query":
		switch info.Resolver {
		case "user", "treatingDoctor", "patient", "issuingDoctor":
			r, err = o.user(info)
			break
		case "edges":
			r, err = o.edges(info)
			break
		}
		break
	case "mutation":
		switch info.Resolver {
		case "unlockBlockedUser":
			r, err = o.unlockBlockedUserMutation(info)
			break
		case "createUser":
			r, err = o.createUserMutation(info)
			break
		case "updateUser":
			r, err = o.updateUserMutation(info)
			break
		case "changeUserActiveStatus":
			r, err = o.changeUserActiveStatusMutation(info)
			break
		case "createAdminUser":
			r, err = o.createAdminUserMutation(info)
			break
		case "managePermissions":
			r, err = o.managePermissionsMutation(info)
			break
		case "resetPassword":
			r, err = o.resetPasswordMutation(info)
			break
		}
		break

	}
	return
}
func (o *User) Subscribe(info resolvers.ResolverInfo) (r bool) {
	return
}
