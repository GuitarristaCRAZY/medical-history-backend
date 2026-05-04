package scalars

import (
	"log"
	gqlerrors "medical_history_go_backend/lib/gql_errors"
	"regexp"
	"strconv"

	"github.com/pjmd89/gogql/lib/gql/definitionError"
	"github.com/pjmd89/gogql/lib/resolvers"
)

type Longitude float64

func NewLongitudeScalar() (r resolvers.Scalar) {
	var scalar *Longitude
	r = scalar
	return
}

func (o *Longitude) Set(value interface{}) (r interface{}, err definitionError.GQLError) {

	switch longitude := value.(type) {
	case float64:
		longitudeString := strconv.FormatFloat(longitude, 'f', -1, 64)
		re := regexp.MustCompile(`^-?(\d|1[0-9]|2[0-9]|3[0-9]|4[0-9]|5[0-9]|6[0-9]|7[0-9]|8[0-9]|9[0-9]|10[0-9]|11[0-9]|12[0-9]|13[0-9]|14[0-9]|15[0-9]|16[0-9]|17[0-9]|180)\.\d+$`)
		if !re.MatchString(longitudeString) {
			log.Println("invalid latitude: ", longitudeString)
			errExtension := definitionError.ExtensionError{
				"code": gqlerrors.ERROR_LON_AND_LAT_FORMAT.Code,
			}
			err = definitionError.NewFatal(gqlerrors.ERROR_LON_AND_LAT_FORMAT.Message, errExtension)
			return
		}
		r = longitude
	}

	return

}

func (o *Longitude) Assess(resolved resolvers.ScalarResolved) (r interface{}, err definitionError.GQLError) {
	r = resolved.Value
	return
}
