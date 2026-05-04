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
	"medical_history_go_backend/models"

	"github.com/pjmd89/gogql/lib/gql/definitionError"
	"github.com/pjmd89/gogql/lib/resolvers"
	"github.com/pjmd89/goutils/dbutils"
)

type StockMovement struct {
	model          models.StockMovement
	conceptModel   models.MovementConcept
	productModel   models.Item
	movDetailModel models.MovementDetail
}

func NewStockMovement(db dbutils.DBInterface) (o resolvers.ObjectTypeInterface) {
	o = &StockMovement{
		model:          models.StockMovement{},
		conceptModel:   models.MovementConcept{},
		productModel:   models.Item{},
		movDetailModel: models.MovementDetail{},
	}
	o.(*StockMovement).model.Init(models.StockMovement{}, db)
	o.(*StockMovement).conceptModel.Init(models.MovementConcept{}, db)
	o.(*StockMovement).productModel.Init(models.Item{}, db)
	o.(*StockMovement).movDetailModel.Init(models.MovementDetail{}, db)
	return o
}
func (o *StockMovement) Resolver(info resolvers.ResolverInfo) (r resolvers.DataReturn, err definitionError.GQLError) {
	switch info.Operation {
	case "query":
		switch info.Resolver {
		case "stockMovement":
			r, err = o.stockMovement(info)
			break
		case "edges":
			r, err = o.edges(info)
			break
		}
		break
	case "mutation":
		switch info.Resolver {
		case "stockMovement":
			r, err = o.stockMovement(info)
			break
		case "createStockMovement":
			r, err = o.createStockMovementMutation(info)
			break
		case "cancelStockMovement":
			r, err = o.cancelStockMovementMutation(info)
			break
		}
		break
	}
	return
}
func (o *StockMovement) Subscribe(info resolvers.ResolverInfo) (r bool) {
	return
}
