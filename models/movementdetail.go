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
 * ./home/ernie/projects/personal/medical_history/medical_history_go_backend/schema//objectTypes/movementDetail/type.gql:1
 */
package models

import (
	"github.com/pjmd89/mongomodel/mongomodel"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type MovementDetail struct {
	mongomodel.Model `bson:"-" gql:"omit=true"`
	Id               primitive.ObjectID `bson:"_id,omitempty" gql:"name=_id,id=true,objectID=true"`
	MovementNumber   int64              `bson:"movementNumber" gql:"name=movementNumber"`
	Item             primitive.ObjectID `bson:"item" gql:"name=item,objectID=true"`
	Quantity         float64            `bson:"quantity" gql:"name=quantity"`
}
