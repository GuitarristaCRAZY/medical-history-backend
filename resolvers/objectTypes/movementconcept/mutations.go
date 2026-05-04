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
package movementconcept

import (
	gqlerrors "medical_history_go_backend/lib/gql_errors"
	"medical_history_go_backend/models"

	"github.com/pjmd89/gogql/lib/gql/definitionError"
	"github.com/pjmd89/gogql/lib/resolvers"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"gopkg.in/mgo.v2/bson"
)

func (o *MovementConcept) createMovementConceptMutation(info resolvers.ResolverInfo) (r resolvers.DataReturn, err definitionError.GQLError) {
	input := info.Args["input"].(map[string]any)
	if len(input) == 0 {
		return r, definitionError.NewError(gqlerrors.ERR_INVALID_INPUT, nil)
	}
	name, ok := input["name"].(string)
	if !ok || len(name) == 0 {
		return nil, definitionError.NewError(gqlerrors.ERR_NAME_FIELD_IS_EMPTY, nil)
	}
	where := map[string]any{
		"name": map[string]any{
			"$regex":   "^" + name + "$",
			"$options": "i",
		},
	}
	movementConceptSrch, findErr := o.model.Read(where, nil)
	if findErr != nil {
		return nil, definitionError.NewError(gqlerrors.ERR_FETCH_FAILED, nil)
	}
	foundMovementConcept, ok := movementConceptSrch.([]models.MovementConcept)
	if ok && len(foundMovementConcept) > 0 {
		return nil, definitionError.NewError(gqlerrors.ERR_MOVEMENT_CONCEPT_ALREADY_EXISTS, nil)
	}
	input["name"] = name
	CreateMovementConcept, creatErr := o.model.Create(input, nil)
	if creatErr != nil {
		return nil, definitionError.NewError(gqlerrors.ERR_CREATE_MOVEMENT_CONCEPT_FAILED, nil)
	}
	return CreateMovementConcept, nil
}
func (o *MovementConcept) updateMovementConceptMutation(info resolvers.ResolverInfo) (r resolvers.DataReturn, err definitionError.GQLError) {
	input := info.Args["input"].(map[string]any)
	if len(input) == 0 {
		return r, definitionError.NewError(gqlerrors.ERR_INVALID_INPUT, nil)
	}
	conceptObjectID, ok := input["_id"].(primitive.ObjectID)
	id := conceptObjectID.Hex()
	if !ok || len(id) == 0 || !bson.IsObjectIdHex(id) {
		return nil, definitionError.NewError(gqlerrors.ERR_MOVEMENT_CONCEPT_INVALID_ID, nil)
	}
	idObject, _ := primitive.ObjectIDFromHex(id)
	where := map[string]any{"_id": idObject}
	findID, findErr := o.model.Read(where, nil)
	if findErr != nil {
		return nil, definitionError.NewError(gqlerrors.ERR_FETCH_FAILED, nil)
	}
	foundMovementConcept, ok := findID.([]models.MovementConcept)
	if !ok || len(foundMovementConcept) == 0 {
		return nil, definitionError.NewError(gqlerrors.ERR_MOVEMENT_CONCEPT_NOT_FOUND, nil)
	}
	NewName, ok := input["name"].(string)
	if !ok || len(NewName) == 0 {
		return nil, definitionError.NewError(gqlerrors.ERR_NAME_FIELD_IS_EMPTY, nil)
	}
	whereName := map[string]any{
		"name": map[string]any{
			"$regex":   "^" + NewName + "$",
			"$options": "i",
		},
	}
	movementConceptSrch, findErr := o.model.Read(whereName, nil)
	if findErr != nil {
		return nil, definitionError.NewError(gqlerrors.ERR_FETCH_FAILED, nil)
	}
	foundMovementConcept, ok = movementConceptSrch.([]models.MovementConcept)
	if ok && len(foundMovementConcept) > 0 {
		return nil, definitionError.NewError(gqlerrors.ERR_MOVEMENT_CONCEPT_ALREADY_EXISTS, nil)
	}
	input["name"] = NewName
	updatedMovementConcept, updateErr := o.model.Update(input, where, nil)
	if updateErr != nil || len(updatedMovementConcept.([]models.MovementConcept)) == 0 {
		return nil, definitionError.NewError(gqlerrors.ERR_UPDATE_MOVEMENT_CONCEPT_FAILED, nil)
	}
	updatedMC := updatedMovementConcept.([]models.MovementConcept)[0]
	return updatedMC, nil
}
