package scalars

import (
	"log"
	gqlerrors "medical_history_go_backend/lib/gql_errors"
	"regexp"

	"github.com/pjmd89/gogql/lib/gql/definitionError"
	"github.com/pjmd89/gogql/lib/resolvers"
)

type CellPhone String

func NewCellPhoneScalar() (r resolvers.Scalar) {
	var scalar *CellPhone
	r = scalar
	return
}

func (o *CellPhone) Set(value interface{}) (r interface{}, err definitionError.GQLError) {
	switch phoneNumberString := value.(type) {
	case string:
		re := regexp.MustCompile(`^\+\d{11,15}$`)
		if !re.MatchString(phoneNumberString) {
			log.Println("Wrong phone number: " + phoneNumberString)
			errorExt := definitionError.ExtensionError{
				"code": gqlerrors.ERROR_INVALID_CELLPHONE.Code,
			}
			err = definitionError.NewFatal(gqlerrors.ERROR_INVALID_CELLPHONE.Message, errorExt)
			return
		}
		r = phoneNumberString
	}
	return
}

func (o *CellPhone) Assess(resolved resolvers.ScalarResolved) (r interface{}, err definitionError.GQLError) {
	r = resolved.Value
	return
}
