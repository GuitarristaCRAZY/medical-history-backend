/*
 * Generado para TypeAccess.
 *
 * Este archivo define el modelo TypeAccess para el sistema de control de accesos.
 */
package models

import (
	"medical_history_go_backend/resolvers/scalars"

	"github.com/pjmd89/mongomodel/mongomodel"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type TypeAccess struct {
	mongomodel.Model `bson:"-" gql:"omit=true"`
	Id               primitive.ObjectID `bson:"_id,omitempty" gql:"name=_id,id=true,objectID=true"`
	Name             string             `bson:"name" gql:"name=name"`
	Operations       []string           `bson:"operations" gql:"name=operations"`
	Created          scalars.DateTime   `bson:"created" gql:"name=created,created=true"`
	Updated          scalars.DateTime   `bson:"updated" gql:"name=updated,updated=true"`
}
