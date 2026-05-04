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
package stockmovement

import (
	gqlerrors "medical_history_go_backend/lib/gql_errors"
	"medical_history_go_backend/lib/utils"
	"medical_history_go_backend/models"

	"github.com/pjmd89/gogql/lib/gql/definitionError"
	"github.com/pjmd89/gogql/lib/resolvers"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"gopkg.in/mgo.v2/bson"
)

func (o *StockMovement) createStockMovementMutation(info resolvers.ResolverInfo) (r resolvers.DataReturn, err definitionError.GQLError) {
	input, ok := info.Args["input"].(map[string]any)
	if !ok || len(input) == 0 {
		return nil, definitionError.NewError(gqlerrors.ERR_INVALID_INPUT, nil)
	}

	xdata, sessErr := utils.GetSession(info.SessionID)
	if sessErr != nil {
		return nil, definitionError.NewError(gqlerrors.ERR_COULD_NOT_READ_USER, nil)
	}

	if xdata.UserID == "" {
		return nil, definitionError.NewError(gqlerrors.ERR_COULD_NOT_READ_USER, nil)
	}

	kindStr, ok := input["kind"].(string)
	if !ok || len(kindStr) == 0 {
		return nil, definitionError.NewError(gqlerrors.ERR_INVALID_STOCKMOVEMENT_KIND, nil)
	}

	movementConceptOID, ok := input["movementConcept"].(primitive.ObjectID)
	movConceptStr := movementConceptOID.Hex()
	if !ok || !bson.IsObjectIdHex(movConceptStr) {
		return nil, definitionError.NewError(gqlerrors.ERR_INVALID_STOCKMOVEMENT_CONCEPT, nil)
	}
	movConceptID, _ := primitive.ObjectIDFromHex(movConceptStr)

	whereConcept := map[string]any{"_id": movConceptID}
	conceptRes, cErr := o.conceptModel.Read(whereConcept, nil)
	if cErr != nil {
		return nil, definitionError.NewError(gqlerrors.ERR_FETCH_FAILED, nil)
	}
	if list, ok := conceptRes.([]models.MovementConcept); !ok || len(list) == 0 {
		return nil, definitionError.NewError(gqlerrors.ERR_CONCEPT_NOT_FOUND, nil)
	}

	rawDetails, ok := input["details"].([]any)
	if !ok || len(rawDetails) == 0 {
		return nil, definitionError.NewError(gqlerrors.ERR_INVALID_STOCKMOVEMENT_DETAILS, nil)
	}
	delete(input, "details")

	countDB, countErr := o.model.Count(nil, nil)
	if countErr != nil {
		return nil, definitionError.NewError(gqlerrors.ERR_FETCH_FAILED, nil)
	}
	userID, _ := primitive.ObjectIDFromHex(xdata.UserID)
	input["movementNumber"] = countDB + 1
	input["movementConcept"] = movConceptID
	input["wasCanceled"] = false
	input["user"] = userID

	stockMovRaw, createErr := o.model.Create(input, nil)
	if createErr != nil {
		return nil, definitionError.NewError(gqlerrors.ERR_CREATE_STOCKMOVEMENT_FAILED, nil)
	}
	stockMovDoc, ok := stockMovRaw.(models.StockMovement)
	if !ok {
		return nil, definitionError.NewError(gqlerrors.ERR_INVALID_STOCKMOVEMENT_DATA, nil)
	}

	// Variables para posible rollback manual
	createdDetailIDs := make([]primitive.ObjectID, 0, len(rawDetails))
	updatedItemsRollback := make([]struct {
		ID     primitive.ObjectID
		OldQty float64
		NewQty float64
	}, 0, len(rawDetails))

	// Helper de rollback
	rollback := func() {
		// Revertir items
		for _, it := range updatedItemsRollback {
			whereItem := map[string]any{"_id": it.ID}
			data := map[string]any{"quantity": it.OldQty}
			_, _ = o.productModel.Update(data, whereItem, nil)
		}
		// Borrar detalles creados
		for _, detID := range createdDetailIDs {
			whereDet := map[string]any{"_id": detID}
			_, _ = o.movDetailModel.Delete(whereDet, nil)
		}
		// Borrar movimiento
		whereMov := map[string]any{"_id": stockMovDoc.Id}
		_, _ = o.model.Delete(whereMov, nil)
	}

	for _, d := range rawDetails {
		dm, ok := d.(map[string]any)
		if !ok {
			rollback()
			return nil, definitionError.NewError(gqlerrors.ERR_INVALID_STOCKMOVEMENT_DETAILS, nil)
		}

		itemOID, ok := dm["item"].(primitive.ObjectID)
		itemStr := itemOID.Hex()
		if !ok || !bson.IsObjectIdHex(itemStr) {
			rollback()
			return nil, definitionError.NewError(gqlerrors.ERR_INVALID_PRODUCT_ID_IN_DETAILS, nil)
		}
		itemID, _ := primitive.ObjectIDFromHex(itemStr)
		var qty float64
		switch q := dm["quantity"].(type) {
		case float64:
			qty = q
		case int:
			qty = float64(q)
		case int32:
			qty = float64(q)
		case int64:
			qty = float64(q)
		default:
			rollback()
			return nil, definitionError.NewError(gqlerrors.ERR_INVALID_QUANTITY_IN_DETAILS, nil)
		}
		if qty <= 0 {
			rollback()
			return nil, definitionError.NewError(gqlerrors.ERR_INVALID_QUANTITY_IN_DETAILS, nil)
		}

		whereProd := map[string]any{"_id": itemID}
		prodRes, pErr := o.productModel.Read(whereProd, nil)
		if pErr != nil {
			rollback()
			return nil, definitionError.NewError(gqlerrors.ERR_FETCH_FAILED, nil)
		}
		plist, ok := prodRes.([]models.Item)
		if !ok || len(plist) == 0 {
			rollback()
			return nil, definitionError.NewError(gqlerrors.ERR_PRODUCT_NOT_FOUND_IN_DETAILS, nil)
		}
		product := plist[0]

		currentQty := product.Quantity
		var newQty float64
		if kindStr == "exit" {
			if currentQty < qty {
				rollback()
				return nil, definitionError.NewError(gqlerrors.ERR_NOT_ENOUGH_STOCK, nil)
			}
			newQty = currentQty - qty
		} else {
			newQty = currentQty + qty
		}

		updateProd := map[string]any{"quantity": newQty}
		_, upErr := o.productModel.Update(updateProd, whereProd, nil)
		if upErr != nil {
			rollback()
			return nil, definitionError.NewError(gqlerrors.ERR_COULD_NOT_UPDATE_PRODUCT_STOCK, nil)
		}

		updatedItemsRollback = append(updatedItemsRollback, struct {
			ID     primitive.ObjectID
			OldQty float64
			NewQty float64
		}{ID: itemID, OldQty: currentQty, NewQty: newQty})

		detailInput := map[string]any{
			"movementNumber": input["movementNumber"],
			"item":           itemID,
			"quantity":       qty,
		}
		createdDetailRaw, detErr := o.movDetailModel.Create(detailInput, nil)
		if detErr != nil {
			rollback()
			return nil, definitionError.NewError(gqlerrors.ERR_CREATE_MOVEMENT_DETAIL_FAILED, nil)
		}
		detDoc, ok := createdDetailRaw.(models.MovementDetail)
		if !ok {
			rollback()
			return nil, definitionError.NewError(gqlerrors.ERR_CREATE_MOVEMENT_DETAIL_FAILED, nil)
		}
		createdDetailIDs = append(createdDetailIDs, detDoc.Id)
	}

	updateInput := map[string]any{
		"details": createdDetailIDs,
	}
	whereUpdate := map[string]any{"_id": stockMovDoc.Id}
	_, updErr := o.model.Update(updateInput, whereUpdate, nil)
	if updErr != nil {
		rollback()
		return nil, definitionError.NewError(gqlerrors.ERR_COULD_NOT_UPDATE_STOCK_MOVEMENT, nil)
	}

	finalRes, finalResErr := o.model.Read(whereUpdate, nil)
	if finalResErr != nil || len(finalRes.([]models.StockMovement)) == 0 {
		return nil, definitionError.NewError(gqlerrors.ERR_COULD_NOT_UPDATE_STOCK_MOVEMENT, nil)
	}
	updatedStockMov := finalRes.([]models.StockMovement)[0]
	return updatedStockMov, nil
}
func (o *StockMovement) cancelStockMovementMutation(info resolvers.ResolverInfo) (r resolvers.DataReturn, err definitionError.GQLError) {

	return
}
