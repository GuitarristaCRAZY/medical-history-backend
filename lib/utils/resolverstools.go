// package utils

// import (
// 	"crypto/rand"
// 	"gama23_torneos_backend/lib"
// 	gqlerrors "gama23_torneos_backend/lib/gql_errors"
// 	"gama23_torneos_backend/models/enums"
// 	"gama23_torneos_backend/resolvers/scalars"
// 	"math/big"
// 	"os"
// 	"path/filepath"
// 	"reflect"
// 	"strings"
// 	"time"

// 	"github.com/pjmd89/gogql/lib/gql/definitionError"
// 	"go.mongodb.org/mongo-driver/bson"
// 	"go.mongodb.org/mongo-driver/bson/primitive"
// )

// var FiliationEs = map[enums.FiliationEnum]string{
// 	enums.FILIATIONENUM_BROTHER: "hermano/a",
// 	enums.FILIATIONENUM_COUSIN:  "primo/a",
// 	enums.FILIATIONENUM_PARENT:  "hijo/a",
// 	enums.FILIATIONENUM_UNCLE:   "sobrino/a",
// 	enums.FILIATIONENUM_GRANDPA: "nieto/a",
// }

// func GenerateVerificationCode(length int) (verificationCode string) {
// 	digits := make([]string, length)
// 	max := big.NewInt(9)
// 	for i := 0; i < length; i++ {
// 		n, _ := rand.Int(rand.Reader, max)

// 		digits[i] = n.String()
// 	}
// 	verificationCode = strings.Join(digits, "")

// 	return
// }

// func CreateFile(file string) (createErrr definitionError.GQLError) {
// 	filePath := filepath.Join(lib.MyConfig.FilesFolder, file)
// 	newFile, createErr := os.Create(filePath)
// 	if createErr != nil {
// 		lib.Logs.System.Warning().Println(createErr.Error())
// 		createErrr = definitionError.NewWarning(createErr.Error(), nil)
// 		return
// 	}
// 	_, createErr = os.Stat(newFile.Name())
// 	if createErr != nil {
// 		lib.Logs.System.Warning().Println(createErr.Error())
// 		createErrr = definitionError.NewWarning(createErr.Error(), nil)
// 		return
// 	}
// 	return
// }
// func RemoveFile(file string) (removeErrr definitionError.GQLError) {
// 	filePath := filepath.Join(lib.MyConfig.FilesFolder, file)
// 	removeErr := os.Remove(filePath)
// 	if removeErr != nil {
// 		lib.Logs.System.Warning().Println(removeErr)
// 		//removeErrr = definitionError.NewWarning(fmt.Sprintf("%s", removeErr), nil)
// 	}
// 	return
// }
// func UserIsOwner(ownerId primitive.ObjectID, sid string) (err definitionError.GQLError) {
// 	sessionTmp, getErr := GetSession(sid)
// 	if getErr != nil || sessionTmp.UserID != ownerId {
// 		lib.Logs.System.Warning().Println(gqlerrors.ERROR_USER_IS_NOT_OWNER)
// 		err = definitionError.NewError(gqlerrors.ERROR_USER_IS_NOT_OWNER, nil)
// 	}
// 	return
// }

// func GetGqlField(gqlTagName string, obj any) (fieldValue any) {

// 	reflectStruct := reflect.TypeOf(obj)

// 	if reflectStruct.Kind() != reflect.Struct {
// 		return
// 	}

// 	for i := 0; i < reflectStruct.NumField(); i++ {
// 		structField := reflectStruct.Field(i)
// 		tag := structField.Tag.Get("gql")
// 		tagValues := strings.Split(tag, ",")
// 		fieldName := strings.Split(tagValues[0], "=")
// 		if len(fieldName) > 1 {
// 			if fieldName[1] == gqlTagName {
// 				fieldValue = reflect.ValueOf(obj).Field(i).Interface()
// 				break
// 			}
// 		}
// 	}

// 	return
// }

// func IsInLegalAge(birthDate int64) bool {
// 	birthTime := time.Unix(birthDate, 0)
// 	currentTime := time.Now()
// 	// if birthDate > currentTime.Unix() {
// 	// lib.Logs.System.Warning().Println(gqlerrors.ERROR_BAD_BIRTHDATE)
// 	// err = definitionError.NewError(gqlerrors.ERROR_BAD_BIRTHDATE, nil)
// 	// return
// 	// }

// 	years := currentTime.Year() - birthTime.Year()
// 	if currentTime.YearDay() < birthTime.YearDay() {
// 		years--
// 	}

// 	//lib.Logs.System.Warning().Println(gqlerrors.ERROR_USER_IS_NOT_OF_LEGAL_AGE)
// 	//err = definitionError.NewError(gqlerrors.ERROR_USER_IS_NOT_OF_LEGAL_AGE, nil)

// 	return years > 18
// }

// func ParseSliceToBsonA(slice any) (r bson.A) {
// 	sliceValue := reflect.ValueOf(slice)
// 	if sliceValue.Kind() != reflect.Slice {
// 		return
// 	}

// 	for i := 0; i < sliceValue.Len(); i++ {
// 		r = append(r, sliceValue.Index(i).Interface())
// 	}

// 	return
// }

// func CheckMapElements(parentM map[string]any, key string) {
// 	nilElements := true
// 	if val, ok := parentM[key]; ok && reflect.ValueOf(val).Kind() == reflect.Map {
// 		for _, v := range parentM[key].(map[string]any) {
// 			if v != nil {
// 				nilElements = false
// 				break
// 			}
// 		}
// 	}

// 	if nilElements {
// 		delete(parentM, key)
// 	}

// }

// func ParseDBObj(obj any) (parsedObj any) {
// 	if obj == nil {
// 		return
// 	}

// 	typeOfObj := reflect.TypeOf(obj)
// 	valueOfObj := reflect.ValueOf(obj)
// 	if typeOfObj.Kind() == reflect.Slice {
// 		anyValues := []any{}
// 		for i := 0; i < valueOfObj.Len(); i++ {
// 			anyValues = append(anyValues, ParseDBObj(valueOfObj.Index(i).Interface()))
// 		}
// 		return anyValues
// 	}

//		mapObj := map[string]any{}
//		for i := 0; i < typeOfObj.NumField(); i++ {
//			fieldName := typeOfObj.Field(i).Name
//			fieldName = strings.ToLower(string(fieldName[0])) + fieldName[1:]
//			field := valueOfObj.Field(i)
//			var fieldValue any
//			if field.CanInterface() {
//				fieldValue = field.Interface()
//			}
//			switch val := fieldValue.(type) {
//			case scalars.DateTime:
//				mapObj[fieldName] = int64(val)
//			case scalars.Latitude:
//				mapObj[fieldName] = float64(val)
//			case scalars.Longitude:
//				mapObj[fieldName] = float64(val)
//			default:
//				if val != nil && reflect.TypeOf(val).Kind() == reflect.Struct {
//					val = ParseDBObj(val)
//				}
//				mapObj[fieldName] = val
//			}
//		}
//		parsedObj = mapObj
//		return
//	}
package utils
