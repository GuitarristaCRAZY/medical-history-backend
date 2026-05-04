package scalars

import (
	"log"
	gqlerrors "medical_history_go_backend/lib/gql_errors"
	"regexp"
	"strconv"

	"github.com/pjmd89/gogql/lib/gql/definitionError"
	"github.com/pjmd89/gogql/lib/resolvers"
)

type Latitude float64

func NewLatitudeScalar() (r resolvers.Scalar) {
	var scalar *Latitude
	r = scalar
	return
}

func (o *Latitude) Set(value interface{}) (r interface{}, err definitionError.GQLError) {

	switch latitude := value.(type) {
	case float64:
		latitudeString := strconv.FormatFloat(latitude, 'f', -1, 64)
		re := regexp.MustCompile(`^-?(\d|1[0-9]|2[0-9]|3[0-9]|4[0-9]|5[0-9]|6[0-9]|7[0-9]|8[0-9]|90)\.\d+$`)
		if !re.MatchString(latitudeString) {
			log.Println("invalid latitude: ", latitudeString)
			errExtension := definitionError.ExtensionError{
				"code":  gqlerrors.ERROR_LON_AND_LAT_FORMAT.Code,
				"level": gqlerrors.ERROR_LON_AND_LAT_FORMAT.Level,
			}
			return nil, definitionError.NewFatal(gqlerrors.ERROR_LON_AND_LAT_FORMAT.Message, errExtension)
		}
		r = latitude
	}
	return

}

func (o *Latitude) Assess(resolved resolvers.ScalarResolved) (r interface{}, err definitionError.GQLError) {
	r = resolved.Value
	return
}
