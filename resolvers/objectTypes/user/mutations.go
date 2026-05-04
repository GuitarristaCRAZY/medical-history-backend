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
package user

import (
	"medical_history_go_backend/lib"
	gqlerrors "medical_history_go_backend/lib/gql_errors"
	"medical_history_go_backend/lib/utils"
	"medical_history_go_backend/models"
	"medical_history_go_backend/resolvers/objectTypes/typeaccess"

	"github.com/pjmd89/gogql/lib/gql/definitionError"
	"github.com/pjmd89/gogql/lib/http"
	"github.com/pjmd89/gogql/lib/resolvers"
	"github.com/pjmd89/goutils/systemutils"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"gopkg.in/mgo.v2/bson"
)

func (o *User) createUserMutation(info resolvers.ResolverInfo) (r resolvers.DataReturn, err definitionError.GQLError) {
	input := info.Args["input"].(map[string]any)
	definedRole, defineRoleErr := o.defineUserRole(input)
	if defineRoleErr != nil {
		err = definitionError.NewError(*defineRoleErr, nil)
		return nil, err
	}
	input["role"] = *definedRole
	var documentID string = input["documentID"].(string)
	documentIDErr := o.documentIDAlreadyExists(documentID)
	if documentIDErr != nil {
		err = definitionError.NewError(*documentIDErr, nil)
		return nil, err
	}
	var cellPhone string = input["cellPhone"].(string)
	cellphoneErr := o.cellPhoneAlreadyExists(cellPhone)
	if cellphoneErr != nil {
		err = definitionError.NewError(*cellphoneErr, nil)
		return nil, err

	}
	emailErr := o.emailAlreadyExists(input["email"].(string))
	if emailErr != nil {
		err = definitionError.NewError(*emailErr, nil)
		return nil, err
	}
	address := input["address"].(string)
	if len(address) == 0 {
		err = definitionError.NewError(gqlerrors.ERR_ADDRESS_IS_EMPTY, nil)
		return nil, err
	}

	if jtObjectID, exists := input["jobTitleID"].(primitive.ObjectID); exists {
		jtIdRaw := jtObjectID.Hex()
		if len(jtIdRaw) == 0 || !bson.IsObjectIdHex(jtIdRaw) {
			return nil, definitionError.NewError(gqlerrors.ERR_INVALID_JOBTITLE_ID, nil)
		}
		jtStartDate, jtStartDateExists := input["jobTitleStartDate"].(int64)
		if !jtStartDateExists || jtStartDate == 0 {
			return nil, definitionError.NewError(gqlerrors.ERR_JOBTITLE_START_DATE_IS_REQUIRED, nil)
		}

		jtRaw, _ := primitive.ObjectIDFromHex(jtIdRaw)
		jtID := map[string]any{"_id": jtRaw}
		jtSearch, _ := o.jtModel.Read(jtID, nil)
		jtDB, ok := jtSearch.([]models.JobTitle)
		if ok && len(jtDB) == 0 {
			return nil, definitionError.NewError(gqlerrors.ERR_JOBTITLE_NOT_EXISTS, nil)
		}

		input["jobTitle"] = jtRaw
		input["jobTitleStartDate"] = jtStartDate
	}

	argon2 := systemutils.NewArgon2()
	password, argError := argon2.Generate(input["password"].(string))
	if argError != nil {
		err = definitionError.NewError(gqlerrors.ERR_COULD_NOT_HASH_PASSWORD, nil)
		return nil, err
	}
	input["password"] = password

	// Manejar isExternalMedic
	if isExternal, exists := input["isExternalMedic"].(bool); exists {
		input["isExternalMedic"] = isExternal
	} else {
		input["isExternalMedic"] = false
	}

	createdUsers, createErr := o.model.Create(input, nil)
	if createErr != nil {
		err = definitionError.NewError(gqlerrors.ERR_COULD_NOT_CREATE_USER, nil)
		return nil, err
	}
	return createdUsers, nil
}
func (o *User) updateUserMutation(info resolvers.ResolverInfo) (r resolvers.DataReturn, err definitionError.GQLError) {
	input := info.Args["input"].(map[string]interface{})

	userObjectID, ok := input["_id"].(primitive.ObjectID)
	userIDRaw := userObjectID.Hex()
	if !ok || !bson.IsObjectIdHex(userIDRaw) {
		return nil, definitionError.NewError(gqlerrors.ERR_INVALID_ID, nil)
	}
	userID, _ := primitive.ObjectIDFromHex(userIDRaw)
	where := map[string]interface{}{"_id": userID}

	updates := map[string]interface{}{}

	userData, findErr := o.model.Read(where, nil)
	if findErr != nil {
		return nil, definitionError.NewError(gqlerrors.ERR_FETCH_FAILED, nil)
	}
	var user map[string]interface{}
	if users, ok := userData.([]models.User); ok && len(users) > 0 {
		userBytes, _ := bson.Marshal(users[0])
		bson.Unmarshal(userBytes, &user)
	} else if users, ok := userData.([]map[string]interface{}); ok && len(users) > 0 {
		user = users[0]
	} else {
		return nil, definitionError.NewError(gqlerrors.ERR_FETCH_FAILED, nil)
	}

	name, ok := input["firstName"].(string)

	if ok && (len(name) > 0) {
		updates["firstName"] = name
	}

	lastName, ok := input["lastName"].(string)
	if ok && (len(lastName) > 0) {
		updates["lastName"] = lastName
	}

	cellPhone, ok := input["cellPhone"].(string)

	if ok && (len(cellPhone) > 0) {
		updates["cellPhone"] = cellPhone
	}

	if address, ok := input["address"].(string); ok && len(address) > 0 {
		updates["address"] = address
	}

	if gender, ok := input["gender"].(string); ok && len(gender) > 0 {
		updates["gender"] = gender
	}

	if birthDate, ok := input["birthDate"].(string); ok && len(birthDate) > 0 {
		updates["birthDate"] = birthDate
	}

	medicalRecord := map[string]interface{}{}
	if userMedicalRecord, ok := user["medicalRecord"].(map[string]interface{}); ok {
		for k, v := range userMedicalRecord {
			medicalRecord[k] = v
		}
	}
	if medicalRecordInput, ok := input["medicalRecord"].(map[string]interface{}); ok {
		if personalHistory, ok := medicalRecordInput["personalMedicalHistory"].(string); ok && len(personalHistory) > 0 {
			medicalRecord["personalMedicalHistory"] = personalHistory
		}
		if familyHistory, ok := medicalRecordInput["familyMedicalHistory"].(string); ok && len(familyHistory) > 0 {
			medicalRecord["familyMedicalHistory"] = familyHistory
		}
		if recordStartDate, ok := medicalRecordInput["recordStartDate"].(int64); ok && recordStartDate > 0 {
			medicalRecord["recordStartDate"] = recordStartDate
		}
	}
	if len(medicalRecord) > 0 {
		updates["medicalRecord"] = medicalRecord
	}

	// Manejar isExternalMedic
	if isExternal, exists := input["isExternalMedic"].(bool); exists {
		updates["isExternalMedic"] = isExternal
	}

	if jtObjectID, exists := input["jobTitleID"].(primitive.ObjectID); exists {
		jtIdRaw := jtObjectID.Hex()
		if len(jtIdRaw) == 0 || !bson.IsObjectIdHex(jtIdRaw) {
			return nil, definitionError.NewError(gqlerrors.ERR_INVALID_JOBTITLE_ID, nil)
		}
		jtStartDate, jtStartDateExists := input["jobTitleStartDate"].(int64)
		if !jtStartDateExists || jtStartDate == 0 {
			return nil, definitionError.NewError(gqlerrors.ERR_JOBTITLE_START_DATE_IS_REQUIRED, nil)
		}

		jtRaw, _ := primitive.ObjectIDFromHex(jtIdRaw)
		jtID := map[string]any{"_id": jtRaw}
		jtSearch, _ := o.jtModel.Read(jtID, nil)
		jtDB, ok := jtSearch.([]models.JobTitle)
		if ok && len(jtDB) == 0 {
			return nil, definitionError.NewError(gqlerrors.ERR_JOBTITLE_NOT_EXISTS, nil)
		}

		updates["jobTitle"] = jtRaw
		updates["jobTitleStartDate"] = jtStartDate
	}

	updatedUsers, updatedErr := o.model.Update(updates, where, nil)
	if updatedErr != nil {
		return nil, definitionError.NewError(gqlerrors.ERR_COULD_NOT_UPDATED_USER, nil)
	}
	if len(updatedUsers.([]models.User)) == 0 {
		return nil, definitionError.NewError(gqlerrors.ERR_COULD_NOT_UPDATED_USER, nil)
	}
	updatedUser := updatedUsers.([]models.User)[0]
	return updatedUser, nil
}

func (o *User) unlockBlockedUserMutation(info resolvers.ResolverInfo) (r resolvers.DataReturn, err definitionError.GQLError) {
	input := info.Args["input"].(map[string]interface{})

	// Validar y obtener el ID del usuario
	userObjectID, ok := input["_id"].(primitive.ObjectID)
	userIDRaw := userObjectID.Hex()
	if !ok || !bson.IsObjectIdHex(userIDRaw) {
		return nil, definitionError.NewError(gqlerrors.ERR_INVALID_ID, nil)
	}
	userID, _ := primitive.ObjectIDFromHex(userIDRaw)
	where := map[string]interface{}{"_id": userID}

	// Verificar que el usuario existe
	userData, findErr := o.model.Read(where, nil)
	if findErr != nil {
		return nil, definitionError.NewError(gqlerrors.ERR_FETCH_FAILED, nil)
	}

	users, ok := userData.([]models.User)
	if !ok || len(users) == 0 {
		return nil, definitionError.NewError(gqlerrors.ERR_USER_NOT_FOUND, nil)
	}

	userToUnlock := users[0]

	// Verificar que el usuario esté bloqueado
	if !userToUnlock.IsBlocked {
		return nil, definitionError.NewError(gqlerrors.ERR_INVALID_ACTIVE_STATUS, nil) // Reusing error, maybe create a specific one
	}

	// Validar la contraseña del admin (asumiendo que el admin está logueado, pero necesitamos verificar su password)
	adminPassword, ok := input["adminPassword"].(string)
	if !ok || len(adminPassword) == 0 {
		return nil, definitionError.NewError(gqlerrors.ERR_PASSWORD_IS_EMPTY, nil)
	}

	// Obtener el admin actual (asumiendo que está en la sesión)
	// Esto requiere acceso a la sesión del admin. Necesitamos obtener el admin user.
	// Para simplificar, asumiremos que el admin está logueado y podemos obtener su ID de la sesión.
	// Pero para verificar la password, necesitamos el admin user.
	// En este contexto, probablemente necesitamos obtener el admin user de la sesión.

	// Para este ejemplo, asumiremos que el admin es el usuario logueado, pero necesitamos verificar su password.
	// Necesitamos acceder al admin user. Quizás usar info.SessionID para obtener el admin.

	// Como no tenemos acceso directo, asumiremos que el admin password es para el admin logueado.
	// Pero para implementar correctamente, necesitamos obtener el admin user.

	// Una forma es obtener el admin user usando el session manager o algo similar.
	// Pero mirando el código, en login se usa http.SessionManager.Set(info.SessionID, utils.Session{UserID: userID})

	// Para verificar el admin password, necesitamos obtener el admin user de la sesión.
	// Pero en este resolver, no tenemos acceso directo al admin user.

	// Quizás el admin password es para confirmar la acción, pero necesitamos el admin user.
	// Para simplificar, asumiremos que el admin es el usuario logueado, y verificamos su password.

	// Necesitamos obtener el admin user ID de la sesión.
	// Pero en resolvers, cómo acceder a la sesión?

	// Mirando otros resolvers, parece que no acceden directamente a la sesión.
	// Quizás necesitamos pasar el admin ID en el input, pero el requerimiento dice "la password del admin".

	// Para implementar correctamente, necesitamos verificar la password del admin logueado.
	// Pero para eso, necesitamos obtener el admin user de la sesión.

	// En el código de login, se usa http.SessionManager.Set(info.SessionID, utils.Session{UserID: userID})

	// Para obtener el admin, podemos usar http.SessionManager.Get(info.SessionID)

	// Necesitamos importar "medical_history_go_backend/lib/utils" y "medical_history_go_backend/lib"

	sessionData, sessErr := http.SessionManager.Get(info.SessionID)
	if sessErr != nil {
		return nil, definitionError.NewError(gqlerrors.ERR_UNAUTHORIZED, nil)
	}
	if sessionData == nil {
		return nil, definitionError.NewError(gqlerrors.ERR_UNAUTHORIZED, nil)
	}

	adminSession, ok := sessionData.(utils.Session)
	if !ok {
		return nil, definitionError.NewError(gqlerrors.ERR_UNAUTHORIZED, nil)
	}

	adminID := adminSession.UserID
	adminObjectID, parseErr := primitive.ObjectIDFromHex(adminID)
	if parseErr != nil {
		return nil, definitionError.NewError(gqlerrors.ERR_INVALID_ID, nil)
	}

	adminWhere := map[string]interface{}{"_id": adminObjectID}
	adminData, adminFindErr := o.model.Read(adminWhere, nil)
	if adminFindErr != nil {
		return nil, definitionError.NewError(gqlerrors.ERR_FETCH_FAILED, nil)
	}

	adminUsers, ok := adminData.([]models.User)
	if !ok || len(adminUsers) == 0 {
		return nil, definitionError.NewError(gqlerrors.ERR_USER_NOT_FOUND, nil)
	}

	adminUser := adminUsers[0]

	// Verificar que el admin tenga rol admin
	if adminUser.Role != "admin" {
		return nil, definitionError.NewError(gqlerrors.ERR_UNAUTHORIZED, nil)
	}

	// Verificar la password del admin
	argon2 := systemutils.NewArgon2()
	adminPasswordMatch, passwErr := argon2.Compare(adminPassword, adminUser.Password)
	if passwErr != nil {
		return nil, definitionError.NewError(gqlerrors.ERROR_WRONG_USER_PASSWORD, nil)
	}
	if !adminPasswordMatch {
		return nil, definitionError.NewError(gqlerrors.ERROR_WRONG_USER_PASSWORD, nil)
	}

	// Preparar el update para desbloquear al usuario
	updates := map[string]interface{}{
		"isBlocked":     false,
		"loginFailures": 0,
	}

	// Realizar el update
	updatedUsers, updatedErr := o.model.Update(updates, where, nil)
	if updatedErr != nil {
		return nil, definitionError.NewError(gqlerrors.ERR_COULD_NOT_UPDATED_USER, nil)
	}

	if len(updatedUsers.([]models.User)) == 0 {
		return nil, definitionError.NewError(gqlerrors.ERR_COULD_NOT_UPDATED_USER, nil)
	}

	updatedUser := updatedUsers.([]models.User)[0]
	return updatedUser, nil
}

func (o *User) CreateAdminUserIfNotExists() error {
	// Verificar si ya existe un usuario admin
	readAdminWhere := map[string]any{
		"role": "admin",
	}
	adminUsers, adminUsersErr := o.model.Read(readAdminWhere, nil)
	if adminUsersErr != nil {
		return adminUsersErr
	}
	if len(adminUsers.([]models.User)) > 0 {
		// Admin ya existe, no crear
		return nil
	}

	// Obtener seed data y filtrar permisos para admin (excluyendo MedicalEvaluations e inventario)
	seedData := typeaccess.GetTypeAccessSeedData()
	adminPermissions := []interface{}{}
	excludedNames := map[string]bool{
		"MedicalEvaluation":     true,
		"EdgeMedicalEvaluation": true,
		"Item":                  true,
		"EdgeItem":              true,
		"ItemCategory":          true,
		"EdgeItemCategory":      true,
		"StockMovement":         true,
		"EdgeStockMovement":     true,
		"MovementConcept":       true,
		"EdgeMovementConcept":   true,
		"EdgeMovementDetail":    true,
	}
	for _, item := range seedData {
		name := item["name"].(string)
		if !excludedNames[name] {
			adminPermissions = append(adminPermissions, item)
		}
	}

	// Datos por defecto para el admin desde config
	adminConfig := lib.MyConfig.AdminConfig
	adminInput := map[string]any{
		"firstName":  adminConfig.FirstName,
		"lastName":   adminConfig.LastName,
		"documentID": adminConfig.DocumentID,
		"password":   adminConfig.Password, // Se hasheará después
		"cellPhone":  adminConfig.CellPhone,
		"email":      adminConfig.Email,
		"address":    adminConfig.Address,
		"birthDate":  adminConfig.BirthDate,
		"role":       adminConfig.Role,
		"gender":     adminConfig.Gender,
		"medicalRecord": map[string]any{
			"personalMedicalHistory": adminConfig.MedicalRecord.PersonalMedicalHistory,
			"familyMedicalHistory":   adminConfig.MedicalRecord.FamilyMedicalHistory,
			"recordStartDate":        adminConfig.MedicalRecord.RecordStartDate,
		},
		"isActive":        adminConfig.IsActive,
		"isBlocked":       adminConfig.IsBlocked,
		"isExternalMedic": adminConfig.IsExternalMedic,
		"loginFailures":   adminConfig.LoginFailures,
		"permissions":     adminPermissions,
	}

	// Hashear la password
	argon2 := systemutils.NewArgon2()
	password, argError := argon2.Generate(adminInput["password"].(string))
	if argError != nil {
		return argError
	}
	adminInput["password"] = password

	// Crear el usuario admin
	_, createErr := o.model.Create(adminInput, nil)
	if createErr != nil {
		return createErr
	}
	return nil
}

func (o *User) createAdminUserMutation(info resolvers.ResolverInfo) (r resolvers.DataReturn, err definitionError.GQLError) {
	createErr := o.CreateAdminUserIfNotExists()
	if createErr != nil {
		err = definitionError.NewError(gqlerrors.ERR_COULD_NOT_CREATE_USER, nil)
		return nil, err
	}
	// Retornar el admin creado o algo, pero como es mutation, quizás retornar success
	// Para simplificar, retornar nil o el admin
	readAdminWhere := map[string]any{
		"role": "admin",
	}
	adminUsers, _ := o.model.Read(readAdminWhere, nil)
	if len(adminUsers.([]models.User)) > 0 {
		return adminUsers.([]models.User)[0], nil
	}
	return nil, nil
}

func (o *User) defineUserRole(userInput map[string]any) (role *string, err *definitionError.ErrorDescriptor) {
	roleValue := "user"
	role = &roleValue
	readAdminWhere := map[string]any{
		"role": "admin",
	}
	adminUsers, adminUsersErr := o.model.Read(readAdminWhere, nil)
	if adminUsersErr != nil {
		err = &gqlerrors.ERR_COULD_NOT_READ_ADMIN
		return nil, err
	}
	if len(adminUsers.([]models.User)) == 0 {
		roleValue = "admin"
		role = &roleValue
		return
	}
	if userInput["healthRegistration"] != nil && len(userInput["healthRegistration"].(string)) > 0 {
		roleValue = "medic"
		role = &roleValue
		return
	}
	return

}

func (o *User) documentIDAlreadyExists(documentID string) (err *definitionError.ErrorDescriptor) {
	if len(documentID) == 0 {
		err = &gqlerrors.ERR_DOCUMENT_ID_IS_EMPTY
		return
	}
	readByDocumentIDWhere := map[string]any{
		"documentID": documentID,
	}
	usersByDocumentID, readByDocumentIDErr := o.model.Read(readByDocumentIDWhere, nil)
	if readByDocumentIDErr != nil {
		err = &gqlerrors.ERR_COULD_NOT_READ_USER_BY_DOCUMENT_ID
		return
	}
	if len(usersByDocumentID.([]models.User)) > 0 {
		err = &gqlerrors.ERR_USER_WITH_DOCUMENT_ID_ALREADY_EXISTS
		return
	}
	return
}

func (o *User) cellPhoneAlreadyExists(cellPhone string) (err *definitionError.ErrorDescriptor) {
	if len(cellPhone) == 0 {
		err = &gqlerrors.ERR_CELL_PHONE_IS_EMPTY
		return

	}
	readByCellPhoneWhere := map[string]interface{}{
		"cellPhone": cellPhone,
	}
	usersByCellPhone, readByCellPhoneErr := o.model.Read(readByCellPhoneWhere, nil)
	if readByCellPhoneErr != nil {
		err = &gqlerrors.ERR_COULD_NOT_READ_USER_BY_CELL_PHONE
		return
	}

	if len(usersByCellPhone.([]models.User)) > 0 {
		err = &gqlerrors.ERR_USER_WITH_CELLPHONE_ALREADY_EXISTS
		return
	}
	return
}

func (o *User) emailAlreadyExists(email string) (err *definitionError.ErrorDescriptor) {
	if len(email) == 0 {
		err = &gqlerrors.ERR_EMAIL_IS_EMPTY
		return
	}
	readByEmailWhere := map[string]interface{}{
		"email": email,
	}
	usersByEmail, readByEmailErr := o.model.Read(readByEmailWhere, nil)
	if readByEmailErr != nil {
		err = &gqlerrors.ERR_COULD_NOT_READ_USER_BY_EMAIL
		return
	}

	if len(usersByEmail.([]models.User)) > 0 {
		err = &gqlerrors.ERR_USER_WITH_EMAIL_ALREADY_EXISTS
		return
	}
	return
}

func (o *User) changeUserActiveStatusMutation(info resolvers.ResolverInfo) (r resolvers.DataReturn, err definitionError.GQLError) {
	input := info.Args["input"].(map[string]interface{})

	// Validar y obtener el ID del usuario
	userObjectID, ok := input["_id"].(primitive.ObjectID)
	userIDRaw := userObjectID.Hex()
	if !ok || !bson.IsObjectIdHex(userIDRaw) {
		return nil, definitionError.NewError(gqlerrors.ERR_INVALID_ID, nil)
	}
	userID, _ := primitive.ObjectIDFromHex(userIDRaw)
	where := map[string]interface{}{"_id": userID}

	// Verificar que el usuario existe
	userData, findErr := o.model.Read(where, nil)
	if findErr != nil {
		return nil, definitionError.NewError(gqlerrors.ERR_FETCH_FAILED, nil)
	}

	users, ok := userData.([]models.User)
	if !ok || len(users) == 0 {
		return nil, definitionError.NewError(gqlerrors.ERR_USER_NOT_FOUND, nil)
	}

	// Validar que isActive esté presente
	isActive, ok := input["isActive"].(bool)
	if !ok {
		return nil, definitionError.NewError(gqlerrors.ERR_INVALID_ACTIVE_STATUS, nil)
	}

	// Si se intenta activar el usuario, verificar que tenga permisos en al menos un módulo con operaciones
	if isActive {
		user := users[0]
		hasAnyModuleAccess := false
		for _, perm := range user.Permissions {
			if len(perm.Operations) > 0 {
				hasAnyModuleAccess = true
				break
			}
		}
		if !hasAnyModuleAccess {
			return nil, definitionError.NewError(gqlerrors.ERR_USER_CANNOT_BE_ACTIVATED_WITHOUT_USERS_MODULE_ACCESS, nil)
		}
	}

	// Preparar el update solo con el campo isActive
	updates := map[string]interface{}{
		"isActive": isActive,
	}

	// Realizar el update
	updatedUsers, updatedErr := o.model.Update(updates, where, nil)
	if updatedErr != nil {
		return nil, definitionError.NewError(gqlerrors.ERR_COULD_NOT_UPDATED_USER, nil)
	}

	if len(updatedUsers.([]models.User)) == 0 {
		return nil, definitionError.NewError(gqlerrors.ERR_COULD_NOT_UPDATED_USER, nil)
	}

	updatedUser := updatedUsers.([]models.User)[0]
	return updatedUser, nil
}

func (o *User) managePermissionsMutation(info resolvers.ResolverInfo) (r resolvers.DataReturn, err definitionError.GQLError) {
	input := info.Args["input"].(map[string]interface{})

	// Validar y obtener el ID del usuario
	userObjectID, ok := input["_id"].(primitive.ObjectID)
	userIDRaw := userObjectID.Hex()
	if !ok || !bson.IsObjectIdHex(userIDRaw) {
		return nil, definitionError.NewError(gqlerrors.ERR_INVALID_ID, nil)
	}
	userID, _ := primitive.ObjectIDFromHex(userIDRaw)
	where := map[string]interface{}{"_id": userID}

	// Verificar que el usuario existe
	userData, findErr := o.model.Read(where, nil)
	if findErr != nil {
		return nil, definitionError.NewError(gqlerrors.ERR_FETCH_FAILED, nil)
	}

	users, ok := userData.([]models.User)
	if !ok || len(users) == 0 {
		return nil, definitionError.NewError(gqlerrors.ERR_USER_NOT_FOUND, nil)
	}

	// Obtener los permisos del input
	permissionsInput, ok := input["permissions"].([]interface{})
	if !ok {
		return nil, definitionError.NewError(gqlerrors.ERR_INVALID_INPUT, nil)
	}

	// Validar cada permiso
	var validatedPermissions []interface{}
	seedData := typeaccess.GetTypeAccessSeedData()
	seedMap := make(map[string]map[string]interface{})
	for _, seed := range seedData {
		name := seed["name"].(string)
		seedMap[name] = seed
	}

	for _, permInterface := range permissionsInput {
		permMap, ok := permInterface.(map[string]interface{})
		if !ok {
			return nil, definitionError.NewError(gqlerrors.ERR_PERMISSION_INVALID_FORMAT, nil)
		}

		name, ok := permMap["name"].(string)
		if !ok {
			return nil, definitionError.NewError(gqlerrors.ERR_PERMISSION_INVALID_FORMAT, nil)
		}

		// Verificar que el módulo exista en seed
		seedPerm, exists := seedMap[name]
		if !exists {
			return nil, definitionError.NewError(gqlerrors.ERR_PERMISSION_MODULE_NOT_FOUND, nil)
		}

		operationsInterface, ok := permMap["operations"].([]interface{})
		if !ok {
			return nil, definitionError.NewError(gqlerrors.ERR_PERMISSION_INVALID_FORMAT, nil)
		}

		var operations []string
		for _, op := range operationsInterface {
			opStr, ok := op.(string)
			if !ok {
				return nil, definitionError.NewError(gqlerrors.ERR_PERMISSION_INVALID_FORMAT, nil)
			}
			operations = append(operations, opStr)
		}

		// Verificar que las operaciones existan en seed
		seedOpsInterface, ok := seedPerm["operations"].([]string)
		if !ok {
			return nil, definitionError.NewError(gqlerrors.ERR_PERMISSION_INVALID_FORMAT, nil)
		}

		seedOpsMap := make(map[string]bool)
		for _, op := range seedOpsInterface {
			opStr := op
			seedOpsMap[opStr] = true
		}

		for _, op := range operations {
			if !seedOpsMap[op] {
				return nil, definitionError.NewError(gqlerrors.ERR_PERMISSION_OPERATION_NOT_FOUND, nil)
			}
		}

		validatedPermissions = append(validatedPermissions, map[string]interface{}{
			"name":       name,
			"operations": operations,
		})
	}

	// Preparar el update
	updates := map[string]interface{}{
		"permissions": validatedPermissions,
	}

	// Realizar el update
	updatedUsers, updatedErr := o.model.Update(updates, where, nil)
	if updatedErr != nil {
		return nil, definitionError.NewError(gqlerrors.ERR_COULD_NOT_UPDATED_USER, nil)
	}

	if len(updatedUsers.([]models.User)) == 0 {
		return nil, definitionError.NewError(gqlerrors.ERR_COULD_NOT_UPDATED_USER, nil)
	}

	updatedUser := updatedUsers.([]models.User)[0]
	return updatedUser, nil
}

func (o *User) resetPasswordMutation(info resolvers.ResolverInfo) (r resolvers.DataReturn, err definitionError.GQLError) {
	input := info.Args["input"].(map[string]interface{})

	// Obtener los campos del input
	newPassword, ok := input["newPassword"].(string)
	if !ok || len(newPassword) == 0 {
		return nil, definitionError.NewError(gqlerrors.ERR_RESET_PASSWORD_NEW_PASSWORD_REQUIRED, nil)
	}

	email, ok := input["email"].(string)
	if !ok || len(email) == 0 {
		return nil, definitionError.NewError(gqlerrors.ERR_RESET_PASSWORD_EMAIL_REQUIRED, nil)
	}

	adminPassword, ok := input["adminPassword"].(string)
	if !ok || len(adminPassword) == 0 {
		return nil, definitionError.NewError(gqlerrors.ERR_RESET_PASSWORD_ADMIN_PASSWORD_REQUIRED, nil)
	}

	// Buscar un usuario admin
	adminWhere := map[string]interface{}{"role": "admin"}
	adminResults, adminErr := o.model.Read(adminWhere, nil)
	if adminErr != nil {
		return nil, definitionError.NewError(gqlerrors.ERR_COULD_NOT_READ_USER, nil)
	}
	admins, ok := adminResults.([]models.User)
	if !ok || len(admins) == 0 {
		return nil, definitionError.NewError(gqlerrors.ERR_USER_NOT_FOUND, nil)
	}
	admin := admins[0] // Usar el primer admin encontrado

	// Verificar que la adminPassword coincida
	argon2 := systemutils.NewArgon2()
	match, verifyErr := argon2.Compare(adminPassword, admin.Password)
	if verifyErr != nil || !match {
		return nil, definitionError.NewError(gqlerrors.ERR_RESET_PASSWORD_ADMIN_PASSWORD_INVALID, nil)
	}

	// Buscar el usuario por email
	userWhere := map[string]interface{}{"email": email}
	userResults, userErr := o.model.Read(userWhere, nil)
	if userErr != nil {
		return nil, definitionError.NewError(gqlerrors.ERR_COULD_NOT_READ_USER, nil)
	}
	users, ok := userResults.([]models.User)
	if !ok || len(users) == 0 {
		return nil, definitionError.NewError(gqlerrors.ERR_RESET_PASSWORD_USER_NOT_FOUND, nil)
	}

	// Hashear la nueva password
	hashedPassword, hashErr := argon2.Generate(newPassword)
	if hashErr != nil {
		return nil, definitionError.NewError(gqlerrors.ERR_COULD_NOT_HASH_PASSWORD, nil)
	}

	// Actualizar la password del usuario
	updates := map[string]interface{}{
		"password": hashedPassword,
	}
	updatedUsers, updateErr := o.model.Update(updates, userWhere, nil)
	if updateErr != nil {
		return nil, definitionError.NewError(gqlerrors.ERR_COULD_NOT_UPDATED_USER, nil)
	}

	if len(updatedUsers.([]models.User)) == 0 {
		return nil, definitionError.NewError(gqlerrors.ERR_COULD_NOT_UPDATED_USER, nil)
	}

	updatedUser := updatedUsers.([]models.User)[0]
	return updatedUser, nil
}
