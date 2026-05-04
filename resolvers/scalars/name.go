package scalars

import (
	"html"
	"log"
	gqlerrors "medical_history_go_backend/lib/gql_errors"

	"github.com/pjmd89/gogql/lib/gql/definitionError"
	"github.com/pjmd89/gogql/lib/resolvers"
)

type Name string

func NewNameScalar() (r resolvers.Scalar) {
	var scalar *Name
	r = scalar
	return
}

func (o *Name) Set(value interface{}) (r interface{}, err definitionError.GQLError) {

	if value != nil {
		name := html.EscapeString(value.(string))
		if len(name) > 40 {
			log.Println("invalid name: ", name)
			errExtension := definitionError.ExtensionError{
				"code": gqlerrors.ERROR_NAME_MAXIMUN_CHARACTERS.Code,
			}
			err = definitionError.NewFatal(gqlerrors.ERROR_NAME_MAXIMUN_CHARACTERS.Message, errExtension)
			return
		}
		r = name
	}

	return
}

func (o *Name) Assess(resolved resolvers.ScalarResolved) (r interface{}, err definitionError.GQLError) {
	r = resolved.Value
	return
}
