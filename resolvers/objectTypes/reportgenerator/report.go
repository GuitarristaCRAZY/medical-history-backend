package reportgenerator

import (
	"medical_history_go_backend/models"

	"github.com/pjmd89/gogql/lib/resolvers"
	"github.com/pjmd89/goutils/dbutils"
)

type generateDoc struct {
	restPModel       models.RestPeriod
	stockMovModel    models.StockMovement
	medicalEvModel   models.MedicalEvaluation
	userModel        models.User
	itemModel        models.Item
	itemCatModel     models.ItemCategory
	jobTitleModel    models.JobTitle
	movConceptModel  models.MovementConcept
	movDetailModel   models.MovementDetail
	workCenterModel  models.WorkCenter
}

func NewGenerateDoc(db dbutils.DBInterface) (o resolvers.ObjectTypeInterface) {
	o = &generateDoc{
		restPModel:      models.RestPeriod{},
		stockMovModel:   models.StockMovement{},
		medicalEvModel:  models.MedicalEvaluation{},
		userModel:       models.User{},
		itemModel:       models.Item{},
		itemCatModel:    models.ItemCategory{},
		jobTitleModel:   models.JobTitle{},
		movConceptModel: models.MovementConcept{},
		movDetailModel:  models.MovementDetail{},
		workCenterModel: models.WorkCenter{},
	}
	o.(*generateDoc).restPModel.Init(models.RestPeriod{}, db)
	o.(*generateDoc).stockMovModel.Init(models.StockMovement{}, db)
	o.(*generateDoc).medicalEvModel.Init(models.MedicalEvaluation{}, db)
	o.(*generateDoc).userModel.Init(models.User{}, db)
	o.(*generateDoc).itemModel.Init(models.Item{}, db)
	o.(*generateDoc).itemCatModel.Init(models.ItemCategory{}, db)
	o.(*generateDoc).jobTitleModel.Init(models.JobTitle{}, db)
	o.(*generateDoc).movConceptModel.Init(models.MovementConcept{}, db)
	o.(*generateDoc).movDetailModel.Init(models.MovementDetail{}, db)
	o.(*generateDoc).workCenterModel.Init(models.WorkCenter{}, db)
	return o
}
