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
 * ./home/ernie/projects/personal/medical_history/medical_history_go_backend/schema//objectTypes/stockMovement/type.gql:1
 */
package models

import (
	"medical_history_go_backend/models/enums"
	"medical_history_go_backend/resolvers/scalars"

	"github.com/pjmd89/mongomodel/mongomodel"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type StockMovement struct {
	mongomodel.Model `bson:"-" gql:"omit=true"`
	Id               primitive.ObjectID     `bson:"_id,omitempty" gql:"name=_id,id=true,objectID=true"`
	MovementNumber   int64                  `bson:"movementNumber" gql:"name=movementNumber"`
	MovementConcept  primitive.ObjectID     `bson:"movementConcept" gql:"name=movementConcept,objectID=true"`
	Details          []primitive.ObjectID   `bson:"details" gql:"name=details,objectID=true"`
	Kind             enums.MovementKindEnum `bson:"kind" gql:"name=kind"`
	WasCanceled      bool                   `bson:"wasCanceled" gql:"name=wasCanceled"`
	User             primitive.ObjectID     `bson:"user" gql:"name=user,objectID=true"`
	Created          scalars.DateTime       `bson:"created" gql:"name=created,created=true"`
	Updated          scalars.DateTime       `bson:"updated" gql:"name=updated,updated=true"`
}
