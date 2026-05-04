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
 * ./home/ernie/projects/personal/medical_history/medical_history_go_backend/schema//objectTypes/medicalEvaluation/type.gql:1
 */
package models

import (
	"medical_history_go_backend/models/enums"
	"medical_history_go_backend/resolvers/scalars"

	"github.com/pjmd89/mongomodel/mongomodel"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type MedicalEvaluation struct {
	mongomodel.Model    `bson:"-" gql:"omit=true"`
	Id                  primitive.ObjectID       `bson:"_id,omitempty" gql:"name=_id,id=true,objectID=true"`
	Patient             primitive.ObjectID       `bson:"patient" gql:"name=patient,objectID=true"`
	ConsultationReason  string                   `bson:"consultationReason" gql:"name=consultationReason"`
	CurrentIllness      string                   `bson:"currentIllness" gql:"name=currentIllness"`
	PhysicalExamination PhysicalExamination      `bson:"physicalExamination" gql:"name=physicalExamination"`
	Diagnostic          string                   `bson:"diagnostic" gql:"name=diagnostic"`
	MedicalTreatment    string                   `bson:"medicalTreatment" gql:"name=medicalTreatment"`
	TreatingDoctor      primitive.ObjectID       `bson:"treatingDoctor" gql:"name=treatingDoctor,objectID=true"`
	RestPeriod          *RestPeriod              `bson:"restPeriod" gql:"name=restPeriod"`
	Delivery            primitive.ObjectID       `bson:"delivery" gql:"name=delivery,objectID=true"`
	Created             scalars.DateTime         `bson:"created" gql:"name=created,created=true"`
	Updated             scalars.DateTime         `bson:"updated" gql:"name=updated,updated=true"`
	Kind                enums.EvaluationKindEnum `bson:"kind" gql:"name=kind"`
	ProductionDate      scalars.DateTime         `bson:"productionDate" gql:"name=productionDate"`
}
