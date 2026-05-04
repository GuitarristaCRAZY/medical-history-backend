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
package medicalevaluation

import (
	gqlerrors "medical_history_go_backend/lib/gql_errors"
	"medical_history_go_backend/lib/utils"
	"medical_history_go_backend/models"
	"time"

	"github.com/pjmd89/gogql/lib/gql/definitionError"
	"github.com/pjmd89/gogql/lib/resolvers"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"gopkg.in/mgo.v2/bson"
)

// processPhysicalExamination procesa y valida el examen físico
func (o *MedicalEvaluation) processPhysicalExamination(input map[string]any) {
	physicalEx, exist := input["physicalExamination"].(map[string]any)
	if !exist {
		return
	}

	if gral, ok := physicalEx["general"].(string); ok {
		physicalEx["general"] = gral
	}
	if skin, ok := physicalEx["skin"].(string); ok {
		physicalEx["skin"] = skin
	}
	if earNoseTh, ok := physicalEx["earNoseThroat"].(string); ok {
		physicalEx["earNoseThroat"] = earNoseTh
	}
	if cardioP, ok := physicalEx["cardiopulmonary"].(string); ok {
		physicalEx["cardiopulmonary"] = cardioP
	}
	if abdomen, ok := physicalEx["abdomen"].(string); ok {
		physicalEx["abdomen"] = abdomen
	}
	if neuro, ok := physicalEx["neurological"].(string); ok {
		physicalEx["neurological"] = neuro
	}
	if psycho, ok := physicalEx["psychiatric"].(string); ok {
		physicalEx["psychiatric"] = psycho
	}
	input["physicalExamination"] = physicalEx
}

// processRestPeriod procesa y valida el período de reposo
func (o *MedicalEvaluation) processRestPeriod(input map[string]any, patientId primitive.ObjectID, sessionID string) (err definitionError.GQLError) {
	restPe, exist := input["restPeriod"]
	if !exist {
		return nil
	}

	restPeriodKind, ok := restPe.(map[string]any)["kind"]
	if !ok || restPeriodKind == nil {
		delete(input, "restPeriod")
		return nil
	}

	restPe = restPe.(map[string]any)
	restPeMap := restPe.(map[string]any)
	// Validar fechas requeridas
	if productionDate, ok := restPeMap["productionDate"].(int64); !ok || productionDate == 0 {
		return definitionError.NewError(gqlerrors.ERR_REST_PERIOD_PRODUCTION_DATE_IS_EMPTY, nil)
	}
	if startDateStr, ok := restPeMap["startDate"].(string); ok && len(startDateStr) == 0 {
		return definitionError.NewError(gqlerrors.ERR_REST_PERIOD_START_DATE_IS_EMPTY, nil)
	}
	if endDateStr, ok := restPeMap["endDate"].(string); ok && len(endDateStr) == 0 {
		return definitionError.NewError(gqlerrors.ERR_REST_PERIOD_END_DATE_IS_EMPTY, nil)
	}
	if reinstDate, ok := restPeMap["reinstatementDate"].(string); ok && len(reinstDate) == 0 {
		return definitionError.NewError(gqlerrors.ERR_REINSTATEMENT_DATE_IS_EMPTY, nil)
	}

	// Obtener las fechas del nuevo período de reposo
	newStartDate, _ := restPeMap["startDate"].(int64)
	newReinstatementDate, _ := restPeMap["reinstatementDate"].(int64)

	// Validar que no se monte sobre períodos de reposo pasados
	// Primera validación: verificar si un período pasado envuelve el inicio del nuevo período
	whereEnvelopsPast := map[string]any{
		"patient":                      patientId,
		"restPeriod.startDate":         bson.M{"$lte": newStartDate},
		"restPeriod.reinstatementDate": bson.M{"$gte": newStartDate},
	}

	envelopsPastCount, countErr := o.model.Count(whereEnvelopsPast, nil)
	if countErr != nil {
		return definitionError.NewError(gqlerrors.ERR_FETCH_FAILED, nil)
	}
	if envelopsPastCount > 0 {
		return definitionError.NewError(gqlerrors.ERR_REST_PERIOD_ENVELOPED_BY_PAST, nil)
	}

	// Segunda validación: verificar si un período pasado inicia dentro del nuevo período
	whereOverlapPastInside := map[string]any{
		"patient": patientId,
		"restPeriod.startDate": bson.M{
			"$gt": newStartDate,
			"$lt": newReinstatementDate,
		},
	}

	overlapPastInsideCount, countErr2 := o.model.Count(whereOverlapPastInside, nil)
	if countErr2 != nil {
		return definitionError.NewError(gqlerrors.ERR_FETCH_FAILED, nil)
	}
	if overlapPastInsideCount > 0 {
		return definitionError.NewError(gqlerrors.ERR_REST_PERIOD_OVERLAPS_PAST_PERIOD, nil)
	}

	// Procesar doctor emisor
	isExternal, ok := restPeMap["isExternal"].(bool)
	if ok && !isExternal {
		xdata, sessErr := utils.GetSession(sessionID)
		if sessErr != nil {
			return definitionError.NewError(gqlerrors.ERR_COULD_NOT_READ_USER, nil)
		}
		restPeMap["issuingDoctor"] = xdata.UserID
	}
	if docObjectID, ok := restPeMap["issuingDoctor"].(primitive.ObjectID); ok {
		docID := docObjectID.Hex()
		if len(docID) == 0 || !bson.IsObjectIdHex(docID) {
			return definitionError.NewError(gqlerrors.ERROR_EMPTY_OR_INVALID_ID, nil)
		}
		find, _ := primitive.ObjectIDFromHex(docID)
		where := map[string]any{"_id": find}
		doctor, _ := o.userModel.Read(where, nil)
		if doctor == nil || len(doctor.([]models.User)) == 0 {
			return definitionError.NewError(gqlerrors.ERR_USER_NOT_FOUND, nil)
		}

		// Si es certificado externo, validar que el doctor tenga isExternalMedic en true
		if isExternal {
			doctorUser := doctor.([]models.User)[0]
			if !doctorUser.IsExternalMedic {
				return definitionError.NewError(gqlerrors.ERR_DOCTOR_NOT_EXTERNAL_MEDIC, nil)
			}
		}

		restPeMap["issuingDoctor"] = find
	}

	// Validar organización emisora para certificados externos
	if issuOrg, ok := restPeMap["issuingOrganization"].(string); ok && len(issuOrg) == 0 {
		if isExternal {
			return definitionError.NewError(gqlerrors.ERR_ORGANIZATION_FIELD_IS_EMPTY, nil)
		}
	}

	// Validar períodos vacacionales si existen
	if vacaPeriods, ok := restPeMap["vacationPeriods"].([]interface{}); ok && len(vacaPeriods) > 0 {
		// Validar estructura de cada período vacacional
		for _, vp := range vacaPeriods {
			if vpMap, ok := vp.(map[string]any); ok {
				initialYear, hasInitial := vpMap["initialYear"].(int64)
				finishYear, hasFinish := vpMap["finishYear"].(int64)

				if !hasInitial || !hasFinish {
					return definitionError.NewError(gqlerrors.ERR_VACATION_PERIOD_INCOMPLETE, nil)
				}

				if initialYear > finishYear {
					return definitionError.NewError(gqlerrors.ERR_VACATION_PERIOD_INVALID_RANGE, nil)
				}

				// Validar que no exista ya un restPeriod con este período vacacional asignado
				whereVacationExists := map[string]any{
					"patient": patientId,
					"restPeriod.vacationPeriods": bson.M{
						"$elemMatch": bson.M{
							"initialYear": initialYear,
							"finishYear":  finishYear,
						},
					},
				}

				vacationExistsCount, countErr := o.model.Count(whereVacationExists, nil)
				if countErr != nil {
					return definitionError.NewError(gqlerrors.ERR_FETCH_FAILED, nil)
				}
				if vacationExistsCount > 0 {
					return definitionError.NewError(gqlerrors.ERR_VACATION_PERIOD_ALREADY_ASSIGNED, nil)
				}
			}
		}
	}

	input["restPeriod"] = restPeMap
	return nil
}

func (o *MedicalEvaluation) createMedicalEvaluationMutation(info resolvers.ResolverInfo) (r resolvers.DataReturn, err definitionError.GQLError) {
	input := info.Args["input"].(map[string]any)
	if len(input) == 0 {
		return r, definitionError.NewError(gqlerrors.ERR_INVALID_INPUT, nil)
	}

	xdata, sessErr := utils.GetSession(info.SessionID)
	if sessErr != nil {
		return nil, definitionError.NewError(gqlerrors.ERR_COULD_NOT_READ_USER, nil)
	}
	if xdata.UserID == "" {
		return nil, definitionError.NewError(gqlerrors.ERR_USER_NOT_FOUND, nil)
	}
	patientObjectID, ok := input["patient"].(primitive.ObjectID)
	patientIdRaw := patientObjectID.Hex()
	if !ok || !bson.IsObjectIdHex(patientIdRaw) {
		return nil, definitionError.NewError(gqlerrors.ERROR_EMPTY_OR_INVALID_ID, nil)
	}
	patientId, _ := primitive.ObjectIDFromHex(patientIdRaw)
	where := map[string]any{"_id": patientId}
	findID, findErr := o.userModel.Read(where, nil)
	if findErr != nil {
		return nil, definitionError.NewError(gqlerrors.ERR_FETCH_FAILED, nil)
	}
	foundUser, ok := findID.([]models.User)
	if !ok || len(foundUser) == 0 {
		return nil, definitionError.NewError(gqlerrors.ERR_USER_NOT_FOUND, nil)
	}

	if ConsultationReason, ok := input["consultationReason"].(string); ok && len(ConsultationReason) == 0 {
		return nil, definitionError.NewError(gqlerrors.ERR_CONSULTATION_REASON_FIELD_IS_EMPTY, nil)
	}

	if currentIllness, ok := input["currentIllnes"].(string); ok && len(currentIllness) == 0 {
		return nil, definitionError.NewError(gqlerrors.ERR_CURRENT_ILLNES_FIELD_IS_EMPTY, nil)
	}

	prodDateTimestamp, prodOk := input["productionDate"].(int64)

	if prodOk == true {
		t := time.Unix(prodDateTimestamp, 0)
		dayTimestamp := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location()).Unix()
		nextDayTimestamp := time.Date(t.Year(), t.Month(), t.Day()+1, 0, 0, 0, 0, t.Location()).Unix()
		ownEvalsWhere := map[string]any{
			"patient":        patientId,
			"productionDate": bson.M{"$gte": dayTimestamp, "$lt": nextDayTimestamp},
		}

		ownEvals, err := o.model.Count(ownEvalsWhere, nil)
		if err != nil {
			return nil, definitionError.NewError(gqlerrors.ERR_FETCH_FAILED, nil)
		}
		if ownEvals > 0 {
			return nil, definitionError.NewError(gqlerrors.ERR_PATIENT_WITH_MEDICAL_EVALUATION_ON_DATE, nil)
		}
	}

	// Procesar examen físico
	o.processPhysicalExamination(input)
	if _, exists := input["kind"]; !exists {
		return nil, definitionError.NewError(gqlerrors.ERR_KIND_TYPE_NOT_MATCH, nil)
	}
	if diag, ok := input["diagnostic"].(string); ok && len(diag) == 0 {
		return nil, definitionError.NewError(gqlerrors.ERR_DIAGNOSTIC_FIELD_IS_EMPTY, nil)
	}
	if mediTreat, ok := input["medicalTreatment"].(string); ok && len(mediTreat) == 0 {
		return nil, definitionError.NewError(gqlerrors.ERR_MEDICAL_TREATMENT_FIELD_IS_EMPTY, nil)
	}
	// Procesar período de reposo
	if err := o.processRestPeriod(input, patientId, info.SessionID); err != nil {
		return nil, err
	}
	input["treatingDoctor"] = xdata.UserID
	MedicalEva, CreatErr := o.model.Create(input, nil)
	if CreatErr != nil {
		return nil, definitionError.NewError(gqlerrors.ERR_FETCH_FAILED, nil)
	}
	return MedicalEva, nil
}
func (o *MedicalEvaluation) updateMedicalEvaluationMutation(info resolvers.ResolverInfo) (r resolvers.DataReturn, err definitionError.GQLError) {
	// input := info.Args["input"].(map[string]any)
	// if len(input) == 0 {
	// 	return r, definitionError.NewError(gqlerrors.ERR_INVALID_INPUT, nil)
	// }

	// idPatiendraw, ok := input["id"].(string)
	// if !ok || !bson.IsObjectIdHex(idPatiendraw) {
	// 	return nil, definitionError.NewError(gqlerrors.ERROR_EMPTY_OR_INVALID_ID, nil)
	// }
	// idPatient, _ := primitive.ObjectIDFromHex(idPatiendraw)
	// where := map[string]any{"_id": idPatient}
	// findID, findErr := o.model.Read(where, nil)
	// if findErr != nil {
	// 	return nil, definitionError.NewError(gqlerrors.ERR_FETCH_FAILED, nil)
	// }
	// foundMedicalEva, ok := findID.([]models.MedicalEvaluation)
	// if !ok || len(foundMedicalEva) == 0 {
	// 	return nil, definitionError.NewError(gqlerrors.ERR_MEDICAL_EVALUATION_NOT_FOUND, nil)
	// }

	// if ConsultationReason, ok := input["consultationReason"].(string); ok && len(ConsultationReason) == 0 {
	// 	return nil, definitionError.NewError(gqlerrors.ERR_CONSULTATION_REASON_FIELD_IS_EMPTY, nil)
	// }
	// if currenteIllnes, ok := input["currentIllnes"].(string); ok && len(currenteIllnes) == 0 {
	// 	return nil, definitionError.NewError(gqlerrors.ERR_CURRENT_ILLNES_FIELD_IS_EMPTY, nil)
	// }
	// if physicalEx, exist := input["physicalExamination"].(map[string]any); exist {
	// 	if gral, ok := physicalEx["general"].(string); ok {
	// 		physicalEx["general"] = gral
	// 	}
	// 	if skin, ok := physicalEx["skin"].(string); ok {
	// 		physicalEx["skin"] = skin
	// 	}
	// 	if earNoseTh, ok := physicalEx["earNoseThroat"].(string); ok {
	// 		physicalEx["earNoseThroat"] = earNoseTh
	// 	}
	// 	if cardioP, ok := physicalEx["cardiopulmonary"].(string); ok {
	// 		physicalEx["cardiopulmonary"] = cardioP
	// 	}
	// 	if abdomen, ok := physicalEx["abdomen"].(string); ok {
	// 		physicalEx["abdomen"] = abdomen
	// 	}
	// 	if neuro, ok := physicalEx["neurological"].(string); ok {
	// 		physicalEx["neurological"] = neuro
	// 	}
	// 	if psycho, ok := physicalEx["psychiatric"].(string); ok {
	// 		physicalEx["psychiatric"] = psycho
	// 	}
	// 	input["physicalExamination"] = physicalEx
	// }
	// if _, exists := input["kind"]; !exists {
	// 	return nil, definitionError.NewError(gqlerrors.ERR_KIND_TYPE_NOT_MATCH, nil)
	// }
	// if diag, ok := input["diagnostic"].(string); ok && len(diag) == 0 {
	// 	return nil, definitionError.NewError(gqlerrors.ERR_DIAGNOSTIC_FIELD_IS_EMPTY, nil)
	// }
	// if mediTreat, ok := input["medicalTreatment"].(string); ok && len(mediTreat) == 0 {
	// 	return nil, definitionError.NewError(gqlerrors.ERR_MEDICAL_TREATMENT_FIELD_IS_EMPTY, nil)
	// }
	// if restPe, exist := input["restPeriod"].(map[string]any); exist {
	// 	patientIdRaw, _ := input["patient"].(string)
	// 	patientId, _ := primitive.ObjectIDFromHex(patientIdRaw)
	// 	whereLast := map[string]any{
	// 		"patient": patientId,
	// 	}
	// 	lastRestEval, _ := o.model.Read(whereLast, nil)
	// 	if lastList, ok := lastRestEval.([]models.MedicalEvaluation); ok && len(lastList) > 0 {
	// 		lastRest := lastList[0].RestPeriod
	// 		newProdDateInt := restPe["productionDate"].(int64)
	// 		lastReinstatementInt := lastRest.ReinstatementDate

	// 		if newProdDateInt < int64(lastReinstatementInt) {
	// 			return nil, definitionError.NewError(gqlerrors.ERR_REST_PERIOD_OVERLAP, nil)
	// 		}
	// 	}
	// 	if startDateStr, ok := restPe["startDate"].(string); ok && len(startDateStr) == 0 {
	// 		return nil, definitionError.NewError(gqlerrors.ERR_REST_PERIOD_START_DATE_IS_EMPTY, nil)
	// 	}
	// 	if endDateStr, ok := restPe["endDate"].(string); ok && len(endDateStr) == 0 {
	// 		return nil, definitionError.NewError(gqlerrors.ERR_REST_PERIOD_END_DATE_IS_EMPTY, nil)
	// 	}
	// 	if reinstDate, ok := restPe["reinstatementDate"].(string); ok && len(reinstDate) == 0 {
	// 		return nil, definitionError.NewError(gqlerrors.ERR_REINSTATEMENT_DATE_IS_EMPTY, nil)
	// 	}
	// 	if ok := restPe["isExternal"].(bool); ok && false {
	// 		xdata, sessErr := utils.GetSession(info.SessionID)
	// 		if sessErr != nil {
	// 			return nil, definitionError.NewError(gqlerrors.ERR_COULD_NOT_READ_USER, nil)
	// 		}
	// 		restPe["issuingDoctor"] = xdata.UserID
	// 	}
	// }
	// updateME, updateErr := o.model.Update(input, where, nil)
	// if updateErr != nil {
	// 	return nil, definitionError.NewError(gqlerrors.ERR_COULD_NOT_UPDATE_MEDICAL_EVALUATION, nil)
	// }
	return
}
func (o *MedicalEvaluation) deleteMedicalEvaluationMutation(info resolvers.ResolverInfo) (r resolvers.DataReturn, err definitionError.GQLError) {

	return
}
