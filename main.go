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
package main

import (
	"embed"
	"encoding/gob"
	"flag"
	"fmt"

	"medical_history_go_backend/lib"
	"medical_history_go_backend/lib/generateauth"
	"medical_history_go_backend/lib/utils"
	"medical_history_go_backend/resolvers/directives"
	"medical_history_go_backend/resolvers/objectTypes/changelog"
	"medical_history_go_backend/resolvers/objectTypes/edgeitem"
	"medical_history_go_backend/resolvers/objectTypes/edgeitemcategory"
	"medical_history_go_backend/resolvers/objectTypes/edgejobtitle"
	"medical_history_go_backend/resolvers/objectTypes/edgemedicalevaluation"
	"medical_history_go_backend/resolvers/objectTypes/edgemovementconcept"
	"medical_history_go_backend/resolvers/objectTypes/edgemovementdetail"
	"medical_history_go_backend/resolvers/objectTypes/edgerestperiod"
	"medical_history_go_backend/resolvers/objectTypes/edgestock"
	"medical_history_go_backend/resolvers/objectTypes/edgestockmovement"
	"medical_history_go_backend/resolvers/objectTypes/edgetypeaccess"
	"medical_history_go_backend/resolvers/objectTypes/edgeuser"
	"medical_history_go_backend/resolvers/objectTypes/edgeworkcenter"
	"medical_history_go_backend/resolvers/objectTypes/item"
	"medical_history_go_backend/resolvers/objectTypes/itemcategory"
	"medical_history_go_backend/resolvers/objectTypes/jobtitle"
	Logged "medical_history_go_backend/resolvers/objectTypes/logged"
	"medical_history_go_backend/resolvers/objectTypes/medicalevaluation"
	"medical_history_go_backend/resolvers/objectTypes/medicalrecord"
	"medical_history_go_backend/resolvers/objectTypes/movementconcept"
	"medical_history_go_backend/resolvers/objectTypes/movementdetail"
	"medical_history_go_backend/resolvers/objectTypes/pageinfo"
	"medical_history_go_backend/resolvers/objectTypes/physicalexamination"
	"medical_history_go_backend/resolvers/objectTypes/reportgenerator"
	"medical_history_go_backend/resolvers/objectTypes/restperiod"
	"medical_history_go_backend/resolvers/objectTypes/stock"
	"medical_history_go_backend/resolvers/objectTypes/stockmovement"
	"medical_history_go_backend/resolvers/objectTypes/systeminfo"
	"medical_history_go_backend/resolvers/objectTypes/typeaccess"
	"medical_history_go_backend/resolvers/objectTypes/upload"
	"medical_history_go_backend/resolvers/objectTypes/user"
	"medical_history_go_backend/resolvers/objectTypes/vacationperiod"
	"medical_history_go_backend/resolvers/objectTypes/verificationcode"
	"medical_history_go_backend/resolvers/objectTypes/workcenter"
	"medical_history_go_backend/resolvers/scalars"

	gqlerrors "medical_history_go_backend/lib/gql_errors"

	"github.com/pjmd89/gogql/lib/gql"
	"github.com/pjmd89/gogql/lib/gql/definitionError"
	"github.com/pjmd89/gogql/lib/http"
	"github.com/pjmd89/gogql/lib/rest"
	"github.com/pjmd89/goutils/systemutils"
	"github.com/pjmd89/goutils/systemutils/debugmode"
	"github.com/pjmd89/mongomodel/mongomodel"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

var (
	//go:embed "schema"
	embedFS embed.FS
)

var myConfig = lib.Config()
var systemLog = systemutils.NewLog(myConfig.SystemLog)
var accessLog = systemutils.NewLog(myConfig.AccessLog)
var logs = systemutils.Logs{System: systemLog, Access: accessLog}
var db = mongomodel.NewConn(&myConfig.DBConfigFile)
var schema = gql.Init(embedFS, "schema")

var restfull = rest.Init()
var myHttp = http.Init(logs, myConfig.HTTPConfigFile).SetGql(schema).SetRest(restfull)

func main() {
	// Definir flag para cargar datos dummy
	//loadSeedData := flag.Bool("seed", false, "Cargar datos dummy en la base de datos (solo ejecutar una vez)")
	flag.Parse()

	fmt.Println("Starting server...")
	lib.MyConfig = myConfig
	lib.Logs = logs
	systemLog.Info().Println("debugmode: ", debugmode.Enabled)

	// Sincronizar TypeAccess al iniciar el servidor
	typeAccessResolver := typeaccess.NewTypeAccess(db).(*typeaccess.TypeAccess)
	if err := typeAccessResolver.SyncTypeAccessData(); err != nil {
		systemLog.Warning().Println("Error al sincronizar TypeAccess:", err)
	} else {
		systemLog.Info().Println("TypeAccess sincronizado exitosamente")
	}

	// Crear usuario admin si no existe
	userResolver := user.NewUser(db).(*user.User)
	if err := userResolver.CreateAdminUserIfNotExists(); err != nil {
		systemLog.Warning().Println("Error al crear usuario admin:", err)
	} else {
		systemLog.Info().Println("Usuario admin verificado/creado exitosamente")
	}

	if generateauth.Enabled {
		generateauth.GenerateAuth(schema.GetSchema(), "schema")
	}
	myHttp.Start()
}
func OnDB(currentDB string, currentCollection string) (r string) {
	r = currentDB
	return
}
func httpOnSession() (r interface{}) {
	return
}
func httpCheckOrigin(url http.URL) (r bool, info interface{}) {
	r = true
	return
}
func httpOnBegin(url http.URL, httpPath *http.Path, originData interface{}, uid string) (r bool) {
	return
}
func httpOnFinish(isErr bool, uid string) {}
func OnIntrospection() (err definitionError.GQLError) {
	return
}
func OnAuthorizate(authInfo gql.AuthorizateInfo) (err definitionError.GQLError) {
	if _, isNotNull := lib.Auth[authInfo.SrcType][authInfo.DstType][authInfo.Resolver]; !isNotNull {
		return
	}
	sessionData, err := utils.GetSession(authInfo.SessionID)
	if err != nil {
		return
	}
	userID, _ := primitive.ObjectIDFromHex(sessionData.UserID)
	isAuthorized := user.UserIsAuthorized(userID, authInfo, db)
	if !isAuthorized {
		err = definitionError.NewError(gqlerrors.ERR_UNAUTHORIZED, nil)
		return
	}
	return
}

func init() {
	db.(*mongomodel.MongoDBConn).OnDatabase = OnDB
	myHttp.OnSession = httpOnSession
	myHttp.CheckOrigin = httpCheckOrigin
	myHttp.OnBegin = httpOnBegin
	myHttp.OnFinish = httpOnFinish
	schema.OnIntrospection = OnIntrospection
	schema.OnAuthorizate = OnAuthorizate
	restfull.ObjectType("/generate", "generateDoc", reportgenerator.NewGenerateDoc(db))
	gob.Register(utils.Session{})
	schema.ObjectType("VacationPeriod", vacationperiod.NewVacationPeriod(db))
	schema.ObjectType("EdgeItem", edgeitem.NewEdgeItem(db))
	schema.ObjectType("EdgeMedicalEvaluation", edgemedicalevaluation.NewEdgeMedicalEvaluation(db))
	schema.ObjectType("Stock", stock.NewStock(db))
	schema.ObjectType("Logged", Logged.NewLogged(db))
	schema.ObjectType("RestPeriod", restperiod.NewRestPeriod(db))
	schema.ObjectType("EdgeUser", edgeuser.NewEdgeUser(db))
	schema.ObjectType("PageInfo", pageinfo.NewPageInfo(db))
	schema.ObjectType("EdgeMovementDetail", edgemovementdetail.NewEdgeMovementDetail(db))
	schema.ObjectType("EdgeStock", edgestock.NewEdgeStock(db))
	schema.ObjectType("MedicalEvaluation", medicalevaluation.NewMedicalEvaluation(db))
	schema.ObjectType("WorkCenter", workcenter.NewWorkCenter(db))
	schema.ObjectType("MovementDetail", movementdetail.NewMovementDetail(db))
	schema.ObjectType("EdgeRestPeriod", edgerestperiod.NewEdgeRestPeriod(db))
	schema.ObjectType("StockMovement", stockmovement.NewStockMovement(db))
	schema.ObjectType("User", user.NewUser(db))
	schema.ObjectType("EdgeMovementConcept", edgemovementconcept.NewEdgeMovementConcept(db))
	schema.ObjectType("MedicalRecord", medicalrecord.NewMedicalRecord(db))
	schema.ObjectType("EdgeItemCategory", edgeitemcategory.NewEdgeItemCategory(db))
	schema.ObjectType("Item", item.NewItem(db))
	schema.ObjectType("VerificationCode", verificationcode.NewVerificationCode(db))
	schema.ObjectType("EdgeWorkCenter", edgeworkcenter.NewEdgeWorkCenter(db))
	schema.ObjectType("Upload", upload.NewUpload(db))
	schema.ObjectType("MovementConcept", movementconcept.NewMovementConcept(db))
	schema.ObjectType("PhysicalExamination", physicalexamination.NewPhysicalExamination(db))
	schema.ObjectType("ItemCategory", itemcategory.NewItemCategory(db))
	schema.ObjectType("JobTitle", jobtitle.NewJobTitle(db))
	schema.ObjectType("EdgeJobTitle", edgejobtitle.NewEdgeJobTitle(db))
	schema.ObjectType("EdgeStockMovement", edgestockmovement.NewEdgeStockMovement(db))
	schema.ObjectType("SystemInfo", systeminfo.NewSystemInfo(db))
	schema.ObjectType("ChangeLog", changelog.NewChangeLog(db))
	schema.ObjectType("TypeAccess", typeaccess.NewTypeAccess(db))
	schema.ObjectType("EdgeTypeAccess", edgetypeaccess.NewEdgeTypeAccess(db))
	// Registrar ReportData como ObjectType para la query generateReport
	schema.ObjectType("ReportData", reportgenerator.NewReportGenerator(db))
	schema.Scalar("ID", scalars.NewIDScalar())
	schema.Scalar("URL", scalars.NewURLScalar())
	schema.Scalar("Longitude", scalars.NewLongitudeScalar())
	schema.Scalar("Age", scalars.NewAgeScalar())
	schema.Scalar("DateTime", scalars.NewDateTimeScalar())
	schema.Scalar("Description", scalars.NewDescriptionScalar())
	schema.Scalar("Birthday", scalars.NewBirthdayScalar())
	schema.Scalar("Latitude", scalars.NewLatitudeScalar())
	schema.Scalar("Name", scalars.NewNameScalar())
	schema.Scalar("Email", scalars.NewEmailScalar())
	schema.Scalar("GeoAddress", scalars.NewGeoAddressScalar())
	schema.Scalar("CellPhone", scalars.NewCellPhoneScalar())
	schema.Directive("search", directives.NewSearch(schema.GetScalars()))
	schema.Directive("sort", directives.NewSort())
	schema.Directive("paginate", directives.NewPaginate())
}
