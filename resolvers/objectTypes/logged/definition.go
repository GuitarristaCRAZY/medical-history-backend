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
package Logged

import (
	"medical_history_go_backend/models"

	"github.com/pjmd89/gogql/lib/gql/definitionError"
	"github.com/pjmd89/gogql/lib/resolvers"
	"github.com/pjmd89/goutils/dbutils"
)

type Logged struct {
	model models.Logged
	user  models.User
}

func NewLogged(db dbutils.DBInterface) (o resolvers.ObjectTypeInterface) {
	o = &Logged{
		model: models.Logged{},
		user:  models.User{},
	}
	o.(*Logged).model.Init(models.Logged{}, db)
	o.(*Logged).user.Init(models.User{}, db)
	return o
}
func (o *Logged) Resolver(info resolvers.ResolverInfo) (r resolvers.DataReturn, err definitionError.GQLError) {
	switch info.Operation {
	case "query":
		switch info.Resolver {
		case "login":
			r, err = o.Login(info)
			break
		case "logout":
			r, err = o.Logout(info)
			break
		}
		break
	}
	return
}
func (o *Logged) Subscribe(info resolvers.ResolverInfo) (r bool) {
	return
}
