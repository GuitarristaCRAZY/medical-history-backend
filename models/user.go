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
 *
 * Este type fue obtenido del archivo:
 * ./home/ernie/projects/personal/medical_history/medical_history_go_backend/schema//objectTypes/user/type.gql:1
 */
package models

import (
	"medical_history_go_backend/models/enums"
	"medical_history_go_backend/resolvers/scalars"

	"github.com/pjmd89/mongomodel/mongomodel"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type User struct {
	mongomodel.Model   `bson:"-" gql:"omit=true"`
	Id                 primitive.ObjectID `bson:"_id,omitempty" gql:"name=_id,id=true,objectID=true"`
	FirstName          string             `bson:"firstName" gql:"name=firstName"`
	LastName           string             `bson:"lastName" gql:"name=lastName"`
	DocumentID         string             `bson:"documentID" gql:"name=documentID"`
	Password           string             `bson:"password" gql:"name=password"`
	CellPhone          string             `bson:"cellPhone" gql:"name=cellPhone"`
	Email              scalars.Email      `bson:"email" gql:"name=email"`
	Address            string             `bson:"address" gql:"name=address"`
	BirthDate          scalars.DateTime   `bson:"birthDate" gql:"name=birthDate"`
	HealthRegistration string             `bson:"healthRegistration" gql:"name=healthRegistration"`
	Role               enums.RoleEnum     `bson:"role" gql:"name=role"`
	Gender             enums.GenderEnum   `bson:"gender" gql:"name=gender"`
	MedicalRecord      MedicalRecord      `bson:"medicalRecord" gql:"name=medicalRecord"`
	JobTitle           primitive.ObjectID `bson:"jobTitle" gql:"name=jobTitle,objectID=true"`
	JobTitleStartDate  scalars.DateTime   `bson:"jobTitleStartDate" gql:"name=jobTitleStartDate"`
	Created            scalars.DateTime   `bson:"created" gql:"name=created,created=true"`
	Updated            scalars.DateTime   `bson:"updated" gql:"name=updated,updated=true"`
	IsActive           bool               `bson:"isActive" gql:"name=isActive"`
	IsBlocked          bool               `bson:"isBlocked" gql:"name=isBlocked"`
	IsExternalMedic    bool               `bson:"isExternalMedic" gql:"name=isExternalMedic"`
	LoginFailures      int                `bson:"loginFailures" gql:"name=loginFailures"`
	Permissions        []TypeAccess `bson:"permissions" gql:"name=permissions"`
}
