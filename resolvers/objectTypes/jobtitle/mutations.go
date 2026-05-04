/*
 * Generado por gqlgenerate.
 *
 * Este archivo puede contener errores, de ser asi, coloca el issue en el repositorio de github
 * https://github.com/pjmd89/gogql
 *
 * Estos archivos corren riesgo de sobreescritura, por ese motivo gqlgnerate crea una carpeta llamada generate, asi que,
 * copia todas las carpetas que estan dentro de la carpeta generate y pegalas en la carpeta raiz de tu proyecto.
 *
 * gqlgenerate no creara archivos en la carpeta raiz de tu modulo porque puedes sufrir perdida de informacion.
 */
package jobtitle

import (
	gqlerrors "medical_history_go_backend/lib/gql_errors"
	"medical_history_go_backend/models"
	"regexp"

	"github.com/pjmd89/gogql/lib/gql/definitionError"
	"github.com/pjmd89/gogql/lib/resolvers"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"gopkg.in/mgo.v2/bson"
)

func (o *JobTitle) createJobTitleMutation(info resolvers.ResolverInfo) (r resolvers.DataReturn, err definitionError.GQLError) {
	input, ok := info.Args["input"].(map[string]any)
	if !ok {
		return nil, definitionError.NewError(gqlerrors.ERR_INVALID_INPUT, nil)
	}

	jobTitleName := input["name"].(string)
	if len(jobTitleName) == 0 {
		return nil, definitionError.NewError(gqlerrors.ERR_JOBTITLE_FIELD_IS_EMPTY, nil)
	}

	wcIdRaw, ok := input["workCenterID"].(primitive.ObjectID)
	workCenterID := wcIdRaw.Hex()
	if !ok || !bson.IsObjectIdHex(workCenterID) {
		return nil, definitionError.NewError(gqlerrors.ERR_INVALID_WORKCENTER_ID, nil)
	}

	wcId, _ := primitive.ObjectIDFromHex(workCenterID)
	whereWc := map[string]any{"_id": wcId}

	wcSrch, findError := o.wcModel.Read(whereWc, nil)
	if findError != nil {
		return nil, definitionError.NewError(gqlerrors.ERR_FETCH_FAILED, nil)
	}

	wcResult, ok := wcSrch.([]models.WorkCenter)
	if !ok || len(wcResult) == 0 {
		return nil, definitionError.NewError(gqlerrors.ERR_INVALID_WORKCENTER_ID, nil)
	}

	where := map[string]any{
		"name": map[string]any{
			"$regex":   "^" + regexp.QuoteMeta(jobTitleName) + "$",
			"$options": "i",
		},
	}

	JTsrch, findErr := o.model.Read(where, nil)
	if findErr != nil {
		return nil, definitionError.NewError(gqlerrors.ERR_FETCH_FAILED, nil)
	}

	jtDB, ok := JTsrch.([]models.JobTitle)
	if ok && len(jtDB) > 0 {
		return nil, definitionError.NewError(gqlerrors.ERR_JOBTITLE_ALREADY_EXISTS, nil)
	}

	input["workCenter"] = wcId

	createJT, createErr := o.model.Create(input, nil)
	if createErr != nil {
		return nil, definitionError.NewError(gqlerrors.ERR_COULD_NOT_CREATE_JOBTITLE, nil)
	}

	return createJT, nil
}
func (o *JobTitle) updateJobTitleMutation(info resolvers.ResolverInfo) (r resolvers.DataReturn, err definitionError.GQLError) {
	input := info.Args["input"].(map[string]any)

	jtObjectID, ok := input["_id"].(primitive.ObjectID)
	jtIdRaw := jtObjectID.Hex()
	if !ok || !bson.IsObjectIdHex(jtIdRaw) {
		return nil, definitionError.NewError(gqlerrors.ERR_INVALID_JOBTITLE_ID, nil)
	}

	jtID, _ := primitive.ObjectIDFromHex(jtIdRaw)
	where := map[string]any{"_id": jtID}

	jtSearc, _ := o.model.Read(where, nil)

	jtResult, ok := jtSearc.([]models.JobTitle)
	if ok && len(jtResult) == 0 {
		return nil, definitionError.NewError(gqlerrors.ERR_JOBTITLE_NOT_EXISTS, nil)
	}

	if newName, exists := input["name"].(string); exists {
		if len(newName) == 0 {
			return nil, definitionError.NewError(gqlerrors.ERR_JOBTITLE_FIELD_IS_EMPTY, nil)
		}
		whereName := map[string]any{
			"name": map[string]any{
				"$regex":   "^" + regexp.QuoteMeta(newName) + "$",
				"$options": "i",
			},
		}
		UnicNamevalidation, _ := o.model.Read(whereName, nil)
		jtDB, ok := UnicNamevalidation.([]models.JobTitle)
		if ok && len(jtDB) > 0 {
			return nil, definitionError.NewError(gqlerrors.ERR_JOBTITLE_ALREADY_EXISTS, nil)
		}
		input["name"] = newName
	}

	if wcIdRaw, exists := input["workCenterID"].(string); exists && len(wcIdRaw) > 0 {
		if !bson.IsObjectIdHex(wcIdRaw) {
			return nil, definitionError.NewError(gqlerrors.ERR_INVALID_WORKCENTER_ID, nil)
		}
		wcId, _ := primitive.ObjectIDFromHex(wcIdRaw)
		whereWc := map[string]any{"_id": wcId}
		wcSearch, findErr := o.wcModel.Read(whereWc, nil)
		wcResult, ok := wcSearch.([]models.WorkCenter)
		if findErr != nil || !ok || len(wcResult) == 0 {
			return nil, definitionError.NewError(gqlerrors.ERR_INVALID_WORKCENTER_ID, nil)
		}
		input["workCenter"] = wcId
	}

	updateJT, updateErr := o.model.Update(input, where, nil)
	if updateErr != nil {
		return nil, definitionError.NewError(gqlerrors.ERR_COULD_NOT_UPDATE_JOBTITLE, nil)
	}
	if len(updateJT.([]models.JobTitle)) == 0 {
		return nil, definitionError.NewError(gqlerrors.ERR_COULD_NOT_UPDATE_JOBTITLE, nil)
	}
	updatedJobTitle := updateJT.([]models.JobTitle)[0]
	return updatedJobTitle, nil
}
func (o *JobTitle) deleteJobTitleMutation(info resolvers.ResolverInfo) (r resolvers.DataReturn, err definitionError.GQLError) {
	jobTitleID, ok := info.Args["input"].(primitive.ObjectID)
	JobTitleRaw := jobTitleID.Hex()
	if !ok || !bson.IsObjectIdHex(JobTitleRaw) {
		return nil, definitionError.NewError(gqlerrors.ERR_INVALID_ID, nil)
	}

	JtID, _ := primitive.ObjectIDFromHex(JobTitleRaw)
	where := map[string]any{"_id": JtID}

	JtSearch, findErr := o.model.Read(where, nil)
	if findErr != nil {
		return nil, definitionError.NewError(gqlerrors.ERR_FETCH_FAILED, nil)
	}

	jtFound, ok := JtSearch.([]models.JobTitle)
	if ok && len(jtFound) == 0 {
		return nil, definitionError.NewError(gqlerrors.ERR_JOBTITLE_NOT_EXISTS, nil)
	}

	JtInUser := map[string]any{"jobTitle": JtID}

	userSearch, findError := o.userModel.Read(JtInUser, nil)
	if findError != nil {
		return nil, definitionError.NewError(gqlerrors.ERR_FETCH_FAILED, nil)
	}

	SearchResult, ok := userSearch.([]models.User)
	if ok && len(SearchResult) > 0 {
		return nil, definitionError.NewError(gqlerrors.ERR_JOBTITLE_IS_ASSOCIATED_WITH_A_USER, nil)
	}

	deleteJT, deleteErr := o.model.Delete(where, nil)
	if deleteErr != nil {
		return nil, definitionError.NewError(gqlerrors.ERR_COULD_NOT_DELETE_JOBTITLE, nil)
	}
	if len(deleteJT.([]models.JobTitle)) == 0 {
		return nil, definitionError.NewError(gqlerrors.ERR_COULD_NOT_DELETE_JOBTITLE, nil)
	}
	deletedJobTitle := deleteJT.([]models.JobTitle)[0]
	return deletedJobTitle, nil
}
