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
package item

import (
	gqlerrors "medical_history_go_backend/lib/gql_errors"
	"medical_history_go_backend/models"

	"github.com/pjmd89/gogql/lib/gql/definitionError"
	"github.com/pjmd89/gogql/lib/resolvers"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"gopkg.in/mgo.v2/bson"
)

func (o *Item) createItemMutation(info resolvers.ResolverInfo) (r resolvers.DataReturn, err definitionError.GQLError) {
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
	itemSrch, findErr := o.model.Read(where, nil)
	if findErr != nil {
		return nil, definitionError.NewError(gqlerrors.ERR_FETCH_FAILED, nil)
	}
	foundItem, ok := itemSrch.([]models.Item)
	if ok && len(foundItem) > 0 {
		return nil, definitionError.NewError(gqlerrors.ERR_ITEM_ALREADY_EXISTS, nil)
	}

	itemCatObjectID, ok := input["itemCategory"].(primitive.ObjectID)
	itemCat := itemCatObjectID.Hex()
	if !ok || len(itemCat) == 0 || !bson.IsObjectIdHex(itemCat) {
		return nil, definitionError.NewError(gqlerrors.ERR_ITEM_CATEGORY_INVALID_ID, nil)
	}
	ItemID, _ := primitive.ObjectIDFromHex(itemCat)
	whereItemCat := map[string]any{"_id": ItemID}
	itemCatSrch, findErr := o.itemModel.Read(whereItemCat, nil)
	itemFound, ok := itemCatSrch.([]models.ItemCategory)
	if !ok || len(itemFound) == 0 {
		return nil, definitionError.NewError(gqlerrors.ERR_ITEM_CATEGORY_NOT_FOUND, nil)
	}
	input["itemCategory"] = ItemID
	CreateItem, creatErr := o.model.Create(input, nil)
	if creatErr != nil {
		return nil, definitionError.NewError(gqlerrors.ERR_CREATE_ITEM_FAILED, nil)
	}

	return CreateItem, nil
}
func (o *Item) updateItemMutation(info resolvers.ResolverInfo) (r resolvers.DataReturn, err definitionError.GQLError) {
	input := info.Args["input"].(map[string]any)
	if len(input) == 0 {
		return r, definitionError.NewError(gqlerrors.ERR_INVALID_INPUT, nil)
	}
	itemObjectID, ok := input["_id"].(primitive.ObjectID)
	id := itemObjectID.Hex()
	if !ok || len(id) == 0 || !bson.IsObjectIdHex(id) {
		return nil, definitionError.NewError(gqlerrors.ERR_ITEM_INVALID_ID, nil)
	}
	idObject, _ := primitive.ObjectIDFromHex(id)
	where := map[string]any{"_id": idObject}
	findID, findErr := o.model.Read(where, nil)
	if findErr != nil {
		return nil, definitionError.NewError(gqlerrors.ERR_FETCH_FAILED, nil)
	}
	foundItem, ok := findID.([]models.Item)
	if !ok || len(foundItem) == 0 {
		return nil, definitionError.NewError(gqlerrors.ERR_ITEM_NOT_FOUND, nil)
	}
	NewName, ok := input["name"].(string)
	if !ok || len(NewName) == 0 {
		return nil, definitionError.NewError(gqlerrors.ERR_NAME_FIELD_IS_EMPTY, nil)
	}
	itemCatObjectID, ok := input["itemCategory"].(primitive.ObjectID)
	itemCat := itemCatObjectID.Hex()
	if !ok || len(itemCat) == 0 || !bson.IsObjectIdHex(itemCat) {
		return nil, definitionError.NewError(gqlerrors.ERR_ITEM_CATEGORY_INVALID_ID, nil)
	}
	ItemID, _ := primitive.ObjectIDFromHex(itemCat)
	whereItemCat := map[string]any{"_id": ItemID}
	itemCatSrch, findErr := o.itemModel.Read(whereItemCat, nil)
	itemFound, ok := itemCatSrch.([]models.ItemCategory)
	if !ok || len(itemFound) == 0 {
		return nil, definitionError.NewError(gqlerrors.ERR_ITEM_CATEGORY_NOT_FOUND, nil)
	}
	input["itemCategory"] = ItemID
	updateItem, updateErr := o.model.Update(input, where, nil)
	if updateErr != nil || len(updateItem.([]models.Item)) == 0 {
		return nil, definitionError.NewError(gqlerrors.ERR_UPDATE_ITEM_FAILED, nil)
	}
	updatedItem := updateItem.([]models.Item)[0]
	return updatedItem, nil
}
