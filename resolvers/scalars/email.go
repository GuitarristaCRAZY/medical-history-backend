package scalars

import (
	gqlerrors "medical_history_go_backend/lib/gql_errors"
	"regexp"

	"github.com/pjmd89/gogql/lib/gql/definitionError"
	"github.com/pjmd89/gogql/lib/resolvers"
)

type Email string

func NewEmailScalar() (r resolvers.Scalar) {
	var scalar *Email
	r = scalar
	return
}

func (o *Email) Set(value interface{}) (r interface{}, err definitionError.GQLError) {

	switch valueString := value.(type) {
	case string:
		// Regex mejorada que permite:
		// - Caracteres con acentos y ñ en el nombre local
		// - Punto en el nombre local
		// - Dominios con múltiples niveles (ej: .gob.ve, .org.ve)
		// - Diferentes TLDs (.com, .org, .ve, etc.)
		re := regexp.MustCompile(`^([a-zA-Z0-9áéíóúñÁÉÍÓÚÑ\.]+)@([a-zA-Z0-9áéíóúñÁÉÍÓÚÑ]+)(\.[a-zA-Z]{2,})+$`)
		if !re.MatchString(valueString) {
			errExtension := definitionError.ExtensionError{
				"code": gqlerrors.ERROR_EMAIL_REQUERIDED.Code,
			}
			err = definitionError.NewFatal(gqlerrors.ERROR_EMAIL_REQUERIDED.Message, errExtension)
			// log.Println("Email  (" + valueString + ") is wrong")
			return
		}
		r = valueString
	}
	return
}
func (o *Email) Assess(resolved resolvers.ScalarResolved) (r interface{}, err definitionError.GQLError) {
	r = resolved.Value
	return
}
