package Logged

import (
	"fmt"
	"medical_history_go_backend/lib"
	gqlerrors "medical_history_go_backend/lib/gql_errors"
	"medical_history_go_backend/lib/utils"
	"medical_history_go_backend/models"

	"github.com/pjmd89/gogql/lib/gql/definitionError"
	"github.com/pjmd89/gogql/lib/http"
	"github.com/pjmd89/gogql/lib/resolvers"
	"github.com/pjmd89/goutils/systemutils"
)

func (o *Logged) Login(info resolvers.ResolverInfo) (r resolvers.DataReturn, err definitionError.GQLError) {
	input := info.Args["input"].(map[string]interface{})
	password := input["password"]
	if password == nil || len(password.(string)) == 0 {
		err = definitionError.NewError(gqlerrors.ERR_PASSWORD_IS_EMPTY, nil)
		return
	}
	where := map[string]interface{}{
		"email": input["email"],
	}
	matchUsers, loggedErr := o.user.Read(where, nil)
	if loggedErr != nil || len(matchUsers.([]models.User)) == 0 {
		err = definitionError.NewError(gqlerrors.ERR_USER_NOT_FOUND, nil)
		return
	}
	userToLogin := matchUsers.([]models.User)[0]

	if userToLogin.IsBlocked {
		err = definitionError.NewError(gqlerrors.ERROR_USER_BLOCKED, nil)
		return
	}

	argon2 := systemutils.NewArgon2()
	matchPassword, passwErr := argon2.Compare(password.(string), userToLogin.Password)
	if passwErr != nil {
		err = definitionError.NewError(gqlerrors.ERROR_WRONG_USER_PASSWORD, nil)
		return
	}
	if !matchPassword {
		lib.Logs.System.Warning().Println(gqlerrors.ERROR_WRONG_USER_PASSWORD)
		// Increment login failures
		newFailures := userToLogin.LoginFailures + 1
		updates := map[string]interface{}{
			"loginFailures": newFailures,
		}
		if newFailures >= 3 {
			updates["isBlocked"] = true
		}
		where := map[string]interface{}{
			"_id": userToLogin.Id,
		}
		if userToLogin.Role != "admin" {
			_, updateErr := o.user.Update(updates, where, nil)
			if updateErr != nil {
				lib.Logs.System.Error().Println("Failed to update login failures:", updateErr)
			}
		}
		err = definitionError.NewError(gqlerrors.ERROR_WRONG_USER_PASSWORD, nil)
		return nil, err
	}

	// Reset login failures on successful login
	if userToLogin.LoginFailures > 0 {
		updates := map[string]interface{}{
			"loginFailures": 0,
		}
		where := map[string]interface{}{
			"_id": userToLogin.Id,
		}
		_, updateErr := o.user.Update(updates, where, nil)
		if updateErr != nil {
			lib.Logs.System.Error().Println("Failed to reset login failures:", updateErr)
		}
	}

	if userToLogin.IsActive == false {
		err = definitionError.NewError(gqlerrors.ERROR_USER_NOT_ACTIVE, nil)
		return
	}
	userID := userToLogin.Id.Hex()
	http.SessionManager.Set(info.SessionID, utils.Session{
		UserID: userID,
	})
	r = userToLogin
	return
}
func (o *Logged) Logout(info resolvers.ResolverInfo) (r resolvers.DataReturn, err definitionError.GQLError) {
	logoutErr := http.SessionManager.Destroy(info.SessionID)
	if logoutErr != nil {
		err = definitionError.NewError(gqlerrors.ERR_FAILED_TO_LOGOUT, nil)
		return
	}
	fmt.Println("Logout successfully")
	return
}
