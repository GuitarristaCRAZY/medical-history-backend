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
package scalars

import (
	"log"
	gqlerrors "medical_history_go_backend/lib/gql_errors"
	"strconv"

	"github.com/pjmd89/gogql/lib/gql/definitionError"
	"github.com/pjmd89/gogql/lib/resolvers"
)

type DateTime int64

func NewDateTimeScalar() (r resolvers.Scalar) {
	var scalar *DateTime
	r = scalar
	return
}

func (o *DateTime) Set(value interface{}) (r interface{}, err definitionError.GQLError) {
	r = value
	if value != nil {
		var er error
		r, er = strconv.ParseInt(value.(string), 10, 64)
		if er != nil {
			log.Println("Wrong Datetime: ", value)
			errExtension := definitionError.ExtensionError{
				"code": gqlerrors.ERROR_INVALID_DATETIME.Code,
			}
			err = definitionError.NewFatal(gqlerrors.ERROR_INVALID_DATETIME.Message, errExtension)
			return
		}
	}
	return
}

func (o *DateTime) Assess(resolved resolvers.ScalarResolved) (r interface{}, err definitionError.GQLError) {
	dateTime := int64(resolved.Value.(DateTime))
	if dateTime == 0 {
		r = 0
		return
	}
	r = dateTime
	//r = strconv.FormatInt(resolved.Value.(int64), 10)
	return
}

/*
func (o *DateTime) Set(value interface{}) (r interface{}, err definitionError.GQLError) {
	r = int64(0)
	switch valueString := value.(type) {
	case string:

		re := regexp.MustCompile(`^(\d{2})/(\d{2})/(\d{4})\s(0[0-9]|1\d|2[0-3]):(0[0-9]|1\d|2\d|3\d|4\d|5\d)$`)
		if !re.MatchString(valueString) {
			err = definitionError.NewFatal("Date string ("+valueString+") is wrong", nil)
			log.Println("Date string (" + valueString + ") is wrong")
			return
		}
		result := re.FindStringSubmatch(valueString)
		year, _ := strconv.ParseInt(result[3], 10, 32)
		month, _ := strconv.ParseInt(result[2], 10, 32)
		day, _ := strconv.ParseInt(result[1], 10, 32)
		hour, _ := strconv.ParseInt(result[4], 10, 32)
		minutes, _ := strconv.ParseInt(result[5], 10, 32)

		location, _ := time.LoadLocation("UTC")
		timeObject := time.Date(int(year), time.Month(month), int(day), int(hour), int(minutes), 0, 0, location)
		//r = Birthday(timeObject.Unix())
		r = int64(timeObject.Unix())
	}
	return
}

func (o *DateTime) Assess(resolved resolvers.ScalarResolved) (r interface{}, err definitionError.GQLError) {
	r = resolved.Value
	return
}
*/
