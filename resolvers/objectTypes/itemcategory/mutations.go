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
package itemcategory

import (
	gqlerrors "medical_history_go_backend/lib/gql_errors"

	"medical_history_go_backend/models"

	"github.com/pjmd89/gogql/lib/gql/definitionError"
	"github.com/pjmd89/gogql/lib/resolvers"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"gopkg.in/mgo.v2/bson"
)

func (o *ItemCategory) createItemCategoryMutation(info resolvers.ResolverInfo) (r resolvers.DataReturn, err definitionError.GQLError) {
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
	itemCateSrch, findErr := o.model.Read(where, nil)
	if findErr != nil {
		return nil, definitionError.NewError(gqlerrors.ERR_FETCH_FAILED, nil)
	}
	foundItemCategory, ok := itemCateSrch.([]models.ItemCategory)
	if ok && len(foundItemCategory) > 0 {
		return nil, definitionError.NewError(gqlerrors.ERR_ITEM_CATEGORY_ALREADY_EXISTS, nil)
	}

	input["name"] = name
	CreateItem, creatErr := o.model.Create(input, nil)
	if creatErr != nil {
		return nil, definitionError.NewError(gqlerrors.ERR_CREATE_ITEM_CATEGORY_FAILED, nil)
	}
	return CreateItem, nil
}
func (o *ItemCategory) updateItemCategoryMutation(info resolvers.ResolverInfo) (r resolvers.DataReturn, err definitionError.GQLError) {
	input := info.Args["input"].(map[string]any)
	if len(input) == 0 {
		return r, definitionError.NewError(gqlerrors.ERR_INVALID_INPUT, nil)
	}
	itemObjectID, ok := input["_id"].(primitive.ObjectID)
	idRaw := itemObjectID.Hex()
	if !ok || !bson.IsObjectIdHex(idRaw) {
		return nil, definitionError.NewError(gqlerrors.ERROR_EMPTY_OR_INVALID_ID, nil)
	}
	id, _ := primitive.ObjectIDFromHex(idRaw)
	where := map[string]any{"_id": id}
	findID, findErr := o.model.Read(where, nil)
	if findErr != nil {
		return nil, definitionError.NewError(gqlerrors.ERR_FETCH_FAILED, nil)
	}
	whereName := map[string]any{
		"name": map[string]any{
			"$regex":   "^" + input["name"].(string) + "$",
			"$options": "i",
		},
	}
	itemCateSrch, findErr := o.model.Read(whereName, nil)
	if findErr != nil {
		return nil, definitionError.NewError(gqlerrors.ERR_FETCH_FAILED, nil)
	}
	foundItemCategory, ok := itemCateSrch.([]models.ItemCategory)
	if ok && len(foundItemCategory) > 0 {
		return nil, definitionError.NewError(gqlerrors.ERR_ITEM_CATEGORY_ALREADY_EXISTS, nil)
	}

	foundItem, ok := findID.([]models.ItemCategory)
	if !ok || len(foundItem) == 0 {
		return nil, definitionError.NewError(gqlerrors.ERR_ITEM_CATEGORY_NOT_FOUND, nil)
	}
	name, ok := input["name"].(string)
	if !ok || len(name) == 0 {
		return nil, definitionError.NewError(gqlerrors.ERR_NAME_FIELD_IS_EMPTY, nil)
	}
	input["name"] = name
	updateID, updateErr := o.model.Update(input, map[string]any{"_id": id}, nil)
	if updateErr != nil || len(updateID.([]models.ItemCategory)) == 0 {
		return nil, definitionError.NewError(gqlerrors.ERR_UPDATE_ITEM_CATEGORY_FAILED, nil)
	}
	updatedItem := updateID.([]models.ItemCategory)[0]
	return updatedItem, nil
}
