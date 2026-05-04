package utils

import (
	gqlerrors "medical_history_go_backend/lib/gql_errors"

	"github.com/pjmd89/gogql/lib/gql/definitionError"
	"github.com/pjmd89/gogql/lib/http"
)

type Session struct {
	UserID string
}

func GetSession(sid string) (sess Session, err definitionError.GQLError) {
	sessiontmp, sessErr := http.SessionManager.Get(sid)
	if sessErr != nil {
		//log.Println(gqlerrors.ERROR_USER_NOT_LOGGED)
		err = definitionError.NewError(gqlerrors.ERROR_USER_NOT_LOGGED, definitionError.ExtensionError{"Error": sessErr.Error()})
		return
	}
	sess = sessiontmp.(Session)
	return
}
