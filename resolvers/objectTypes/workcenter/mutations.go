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
package workcenter

import (
	gqlerrors "medical_history_go_backend/lib/gql_errors"
	"medical_history_go_backend/models"
	"regexp"

	"github.com/pjmd89/gogql/lib/gql/definitionError"
	"github.com/pjmd89/gogql/lib/resolvers"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"gopkg.in/mgo.v2/bson"
)

func (o *WorkCenter) createWorkCenterMutation(info resolvers.ResolverInfo) (r resolvers.DataReturn, err definitionError.GQLError) {
	input := info.Args["input"].(map[string]any)

	wcName := input["name"].(string)
	if len(wcName) == 0 {
		err = definitionError.NewError(gqlerrors.ERR_WORKCENTER_FIELD_NAME_IS_EMPTY, nil)
		return nil, err
	}

	where := map[string]any{
		"name": map[string]any{
			"$regex":   "^" + regexp.QuoteMeta(wcName) + "$",
			"$options": "i",
		},
	}

	workCenterSrch, findErr := o.model.Read(where, nil)
	if findErr != nil {
		err = definitionError.NewError(gqlerrors.ERR_FETCH_FAILED, nil)
		return
	}

	if wcDB, ok := workCenterSrch.([]models.WorkCenter); ok && len(wcDB) > 0 {
		return nil, definitionError.NewError(gqlerrors.ERR_WORKCENTER_ALREADY_EXISTS, nil)
	}

	createdWC, createdErr := o.model.Create(input, nil)
	if createdErr != nil {
		return nil, definitionError.NewError(gqlerrors.ERR_COULD_NOT_CREATE_WORKCENTER, nil)
	}

	createdWCenter := createdWC

	return createdWCenter, nil
}
func (o *WorkCenter) updateWorkCenterMutation(info resolvers.ResolverInfo) (r resolvers.DataReturn, err definitionError.GQLError) {
	input := info.Args["input"].(map[string]any)
	if len(input) == 0 {
		return nil, definitionError.NewError(gqlerrors.ERR_INVALID_INPUT, nil)
	}

	wcId, ok := input["_id"].(primitive.ObjectID)
	wcIdRaw := wcId.Hex()
	if !ok || !bson.IsObjectIdHex(wcIdRaw) {
		return nil, definitionError.NewError(gqlerrors.ERR_INVALID_WORKCENTER_ID, nil)
	}

	where := map[string]any{"_id": wcId}

	wcSearch, _ := o.model.Read(where, nil)

	wcResult, ok := wcSearch.([]models.WorkCenter)
	if !ok || len(wcResult) == 0 {
		return nil, definitionError.NewError(gqlerrors.ERR_WORKCENTER_NOT_EXIST, nil)
	}

	newName := input["name"].(string)
	whereName := map[string]any{
		"name": map[string]any{
			"$regex":   "^" + regexp.QuoteMeta(newName) + "$",
			"$options": "i",
		},
	}

	UnicNamevalidation, _ := o.model.Read(whereName, nil)

	wcDB, ok := UnicNamevalidation.([]models.WorkCenter)
	if ok && len(wcDB) > 0 {
		return nil, definitionError.NewError(gqlerrors.ERR_WORKCENTER_ALREADY_EXISTS, nil)
	}

	input["name"] = newName

	updateWC, updtErr := o.model.Update(input, where, nil)
	if updtErr != nil || len(updateWC.([]models.WorkCenter)) == 0 {
		return nil, definitionError.NewError(gqlerrors.ERR_COULD_NOT_UPDATE_WORKCENTER, nil)
	}
	updatedWc := updateWC.([]models.WorkCenter)[0]
	return updatedWc, nil
}
func (o *WorkCenter) deleteWorkCenterMutation(info resolvers.ResolverInfo) (r resolvers.DataReturn, err definitionError.GQLError) {
	wcId, ok := info.Args["input"].(primitive.ObjectID)
	wcIdRaw := wcId.Hex()
	if !ok || !bson.IsObjectIdHex(wcIdRaw) {
		return nil, definitionError.NewError(gqlerrors.ERR_INVALID_WORKCENTER_ID, nil)
	}

	wcID, _ := primitive.ObjectIDFromHex(wcIdRaw)
	where := map[string]any{"_id": wcID}

	wcSearch, findErr := o.model.Read(where, nil)
	if findErr != nil {
		return nil, definitionError.NewError(gqlerrors.ERR_FETCH_FAILED, nil)
	}

	wcFound, ok := wcSearch.([]models.WorkCenter)
	if ok && len(wcFound) == 0 {
		return nil, definitionError.NewError(gqlerrors.ERR_WORKCENTER_NOT_EXIST, nil)
	}

	inJtitle := map[string]any{"workCenter": wcID}

	WcInJT, findError := o.jTmodel.Read(inJtitle, nil)
	if findError != nil {
		return nil, definitionError.NewError(gqlerrors.ERR_FETCH_FAILED, nil)
	}

	inJtFound, ok := WcInJT.([]models.JobTitle)
	if ok && len(inJtFound) > 0 {
		return nil, definitionError.NewError(gqlerrors.ERR_WORKCENTER_HAS_ASSOCIATED_JOBTITLES, nil)
	}

	deleteWc, deleteErr := o.model.Delete(where, nil)
	if deleteErr != nil || len(deleteWc.([]models.WorkCenter)) == 0 {
		return nil, definitionError.NewError(gqlerrors.ERR_COULD_NOT_DELETE_WORKCENTER, nil)
	}

	deletedWc := deleteWc.([]models.WorkCenter)[0]

	return deletedWc, nil
}
