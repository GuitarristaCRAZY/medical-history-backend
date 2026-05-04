package core

import (
	"fmt"
)

// Authenticator maneja la autenticación GraphQL
type Authenticator struct {
	client      *Client
	loginQuery  string
	loginVars   map[string]interface{}
	logoutQuery string
}

// NewAuthenticator crea un nuevo autenticador
func NewAuthenticator(client *Client, loginQuery string, loginVars map[string]interface{}, logoutQuery string) *Authenticator {
	return &Authenticator{
		client:      client,
		loginQuery:  loginQuery,
		loginVars:   loginVars,
		logoutQuery: logoutQuery,
	}
}

// Login ejecuta la autenticación
func (a *Authenticator) Login() error {
	if a.loginQuery == "" {
		return fmt.Errorf("login query not provided")
	}

	fmt.Println("\n🔐 Authenticating...")

	resp, err := a.client.Execute(a.loginQuery, a.loginVars)
	if err != nil {
		return fmt.Errorf("login failed: %w", err)
	}

	if len(resp.Errors) > 0 {
		return fmt.Errorf("login returned errors: %v", resp.Errors[0].Message)
	}

	fmt.Println("✅ Authentication successful")
	return nil
}

// Logout ejecuta el cierre de sesión
func (a *Authenticator) Logout() error {
	if a.logoutQuery == "" {
		if a.client.verbose {
			fmt.Println("\n⚠️  Logout query not provided, skipping...")
		}
		return nil
	}

	fmt.Println("\n🔓 Logging out...")

	resp, err := a.client.Execute(a.logoutQuery, nil)
	if err != nil {
		return fmt.Errorf("logout failed: %w", err)
	}

	if len(resp.Errors) > 0 {
		return fmt.Errorf("logout returned errors: %v", resp.Errors[0].Message)
	}

	fmt.Println("✅ Logout successful")
	return nil
}
