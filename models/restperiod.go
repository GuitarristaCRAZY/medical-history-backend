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
 * ./home/ernie/projects/personal/medical_history/medical_history_go_backend/schema//objectTypes/restPeriod/type.gql:1
 */
package models

import (
	"medical_history_go_backend/models/enums"
	"medical_history_go_backend/resolvers/scalars"

	"github.com/pjmd89/mongomodel/mongomodel"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type RestPeriod struct {
	mongomodel.Model    `bson:"-" gql:"omit=true"`
	IssuingOrganization string                    `bson:"issuingOrganization" gql:"name=issuingOrganization"`
	IssuingDoctor       primitive.ObjectID        `bson:"issuingDoctor" gql:"name=issuingDoctor,objectID=true"`
	ProductionDate      scalars.DateTime          `bson:"productionDate" gql:"name=productionDate"`
	StartDate           scalars.DateTime          `bson:"startDate" gql:"name=startDate"`
	EndDate             scalars.DateTime          `bson:"endDate" gql:"name=endDate"`
	ReinstatementDate   scalars.DateTime          `bson:"reinstatementDate" gql:"name=reinstatementDate"`
	Kind                enums.MedicalRestKindEnum `bson:"kind" gql:"name=kind"`
	IsExternal          bool                      `bson:"isExternal" gql:"name=isExternal"`
	IsMedicalRest       bool                      `bson:"isMedicalRest" gql:"name=isMedicalRest"`
	VacationPeriods     []VacationPeriod          `bson:"vacationPeriods" gql:"name=vacationPeriods"`
}
