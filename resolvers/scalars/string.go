package scalars

import (
	"html"

	"github.com/pjmd89/gogql/lib/gql/definitionError"
	"github.com/pjmd89/gogql/lib/resolvers"
)

type String string

func NewStringScalar() (r resolvers.Scalar) {
	var scalar *String
	r = scalar
	return
}

func (o *String) Set(value interface{}) (r interface{}, err definitionError.GQLError) {
	
	if value != nil {
		value = html.EscapeString(value.(string))
	}
	
	r = value
	
	return
}

func (o *String) Assess(resolved resolvers.ScalarResolved) (r interface{}, err definitionError.GQLError) {
	r = resolved.Value
	return
}
