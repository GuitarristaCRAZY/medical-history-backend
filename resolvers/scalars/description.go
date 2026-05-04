package scalars

import (
	"html"
	"log"
	gqlerrors "medical_history_go_backend/lib/gql_errors"

	"github.com/pjmd89/gogql/lib/gql/definitionError"
	"github.com/pjmd89/gogql/lib/resolvers"
)

type Description string

func NewDescriptionScalar() (r resolvers.Scalar) {
	var scalar *Description
	r = scalar
	return
}

func (o *Description) Set(value interface{}) (r interface{}, err definitionError.GQLError) {

	if value != nil {
		description := html.EscapeString(value.(string))
		if len(description) > 150 {
			log.Println("invalid Description: ", description)
			errExtension := definitionError.ExtensionError{
				"code": gqlerrors.ERROR_DESCRIPTION_MAXIMUN_CHARACTERS.Code,
			}
			err = definitionError.NewFatal(gqlerrors.ERROR_DESCRIPTION_MAXIMUN_CHARACTERS.Message, errExtension)
			return
		}
		r = description
	}

	return
}

func (o *Description) Assess(resolved resolvers.ScalarResolved) (r interface{}, err definitionError.GQLError) {
	r = resolved.Value
	return
}
