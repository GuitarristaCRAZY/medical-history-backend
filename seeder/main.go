package main

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"os"
	"time"
)

type GraphQLClient struct {
	URL        string
	HTTPClient *http.Client
}

type GraphQLRequest struct {
	Query     string                 `json:"query"`
	Variables map[string]interface{} `json:"variables,omitempty"`
}

type GraphQLResponse struct {
	Data   map[string]interface{} `json:"data"`
	Errors []GraphQLError         `json:"errors,omitempty"`
}

type GraphQLError struct {
	Message string `json:"message"`
}

type TypeAccess struct {
	Name       string   `json:"name"`
	Operations []string `json:"operations"`
}

func NewGraphQLClient(url string) *GraphQLClient {
	jar, _ := cookiejar.New(nil)

	tr := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
	}

	return &GraphQLClient{
		URL: url,
		HTTPClient: &http.Client{
			Jar:       jar,
			Transport: tr,
			Timeout:   120 * time.Second,
		},
	}
}

func (c *GraphQLClient) Execute(query string, variables map[string]interface{}) (*GraphQLResponse, error) {
	reqBody := GraphQLRequest{
		Query:     query,
		Variables: variables,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("error marshaling request: %w", err)
	}

	req, err := http.NewRequest("POST", c.URL, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("error creating request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error executing request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("error reading response: %w", err)
	}

	var gqlResp GraphQLResponse
	if err := json.Unmarshal(body, &gqlResp); err != nil {
		return nil, fmt.Errorf("error unmarshaling response: %w", err)
	}

	if len(gqlResp.Errors) > 0 {
		return nil, fmt.Errorf("GraphQL error: %s", gqlResp.Errors[0].Message)
	}

	return &gqlResp, nil
}

func (c *GraphQLClient) Login(email, password string) error {
	query := `
query Login($input: LoginInput!) {
login(input: $input) {
user {
_id
email
role
}
}
}
`

	variables := map[string]interface{}{
		"input": map[string]interface{}{
			"email":    email,
			"password": password,
		},
	}

	resp, err := c.Execute(query, variables)
	if err != nil {
		return err
	}

	if resp.Data["login"] == nil {
		return fmt.Errorf("login failed: no data returned")
	}

	return nil
}

func (c *GraphQLClient) Logout() error {
	query := `
query {
logout {
user {
_id
}
}
}
`

	_, err := c.Execute(query, nil)
	return err
}

func (c *GraphQLClient) GetAccess() ([]TypeAccess, error) {
	query := `
query {
getAccess {
edges {
name
operations
}
}
}
`

	resp, err := c.Execute(query, nil)
	if err != nil {
		return nil, err
	}

	getAccessData, ok := resp.Data["getAccess"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("invalid getAccess response format")
	}

	edgesData, ok := getAccessData["edges"].([]interface{})
	if !ok {
		return nil, fmt.Errorf("invalid edges format")
	}

	var typeAccesses []TypeAccess
	for _, edge := range edgesData {
		edgeMap, ok := edge.(map[string]interface{})
		if !ok {
			continue
		}

		name, _ := edgeMap["name"].(string)
		opsInterface, _ := edgeMap["operations"].([]interface{})

		operations := make([]string, 0, len(opsInterface))
		for _, op := range opsInterface {
			if opStr, ok := op.(string); ok {
				operations = append(operations, opStr)
			}
		}

		typeAccesses = append(typeAccesses, TypeAccess{
			Name:       name,
			Operations: operations,
		})
	}

	return typeAccesses, nil
}

func (c *GraphQLClient) CreateWorkCenter(name string) (string, error) {
	query := `
mutation CreateWorkCenter($input: CreateWorkCenterInput!) {
createWorkCenter(input: $input) {
_id
name
}
}
`

	variables := map[string]interface{}{
		"input": map[string]interface{}{
			"name": name,
		},
	}

	resp, err := c.Execute(query, variables)
	if err != nil {
		return "", err
	}

	data := resp.Data["createWorkCenter"].(map[string]interface{})
	return data["_id"].(string), nil
}

func (c *GraphQLClient) CreateJobTitle(name string, workCenterID string) (string, error) {
	query := `
mutation CreateJobTitle($input: CreateJobTitleInput!) {
createJobTitle(input: $input) {
_id
name
}
}
`

	variables := map[string]interface{}{
		"input": map[string]interface{}{
			"name":         name,
			"workCenterID": workCenterID,
		},
	}

	resp, err := c.Execute(query, variables)
	if err != nil {
		return "", err
	}

	data := resp.Data["createJobTitle"].(map[string]interface{})
	return data["_id"].(string), nil
}

func (c *GraphQLClient) CreateUser(input map[string]interface{}) (string, error) {
	query := `
mutation CreateUser($input: CreateUserInput!) {
createUser(input: $input) {
_id
email
role
}
}
`

	variables := map[string]interface{}{
		"input": input,
	}

	resp, err := c.Execute(query, variables)
	if err != nil {
		return "", err
	}

	data := resp.Data["createUser"].(map[string]interface{})
	return data["_id"].(string), nil
}

func (c *GraphQLClient) ManagePermissions(userID string, typeAccesses []TypeAccess) error {
	query := `
mutation ManagePermissions($input: ManagePermissionsInput!) {
managePermissions(input: $input) {
_id
}
}
`

	// Convertir TypeAccess a formato de input
	permissions := make([]map[string]interface{}, 0, len(typeAccesses))
	for _, ta := range typeAccesses {
		permissions = append(permissions, map[string]interface{}{
			"name":       ta.Name,
			"operations": ta.Operations,
		})
	}

	variables := map[string]interface{}{
		"input": map[string]interface{}{
			"_id":         userID,
			"permissions": permissions,
		},
	}

	_, err := c.Execute(query, variables)
	return err
}

func (c *GraphQLClient) ActivateUser(userID string) error {
	query := `
mutation ChangeUserActiveStatus($input: ChangeUserActiveStatusInput!) {
changeUserActiveStatus(input: $input) {
_id
isActive
}
}
`

	variables := map[string]interface{}{
		"input": map[string]interface{}{
			"_id":      userID,
			"isActive": true,
		},
	}

	_, err := c.Execute(query, variables)
	return err
}

func (c *GraphQLClient) CreateItemCategory(name string) (string, error) {
	query := `
mutation CreateItemCategory($input: CreateItemCategoryInput!) {
createItemCategory(input: $input) {
_id
name
}
}
`

	variables := map[string]interface{}{
		"input": map[string]interface{}{
			"name": name,
		},
	}

	resp, err := c.Execute(query, variables)
	if err != nil {
		return "", err
	}

	data := resp.Data["createItemCategory"].(map[string]interface{})
	return data["_id"].(string), nil
}

func (c *GraphQLClient) CreateItem(name string, categoryID string, quantity float64) (string, error) {
	query := `
mutation CreateItem($input: CreateItemInput!) {
	createItem(input: $input) {
		_id
		name
	}
}
`

	variables := map[string]interface{}{
		"input": map[string]interface{}{
			"name":         name,
			"itemCategory": categoryID,
		},
	}

	resp, err := c.Execute(query, variables)
	if err != nil {
		return "", err
	}

	data := resp.Data["createItem"].(map[string]interface{})
	return data["_id"].(string), nil
}

func (c *GraphQLClient) CreateMovementConcept(name string) (string, error) {
	query := `
mutation CreateMovementConcept($input: CreateMovementConceptInput!) {
createMovementConcept(input: $input) {
_id
name
}
}
`

	variables := map[string]interface{}{
		"input": map[string]interface{}{
			"name": name,
		},
	}

	resp, err := c.Execute(query, variables)
	if err != nil {
		return "", err
	}

	data := resp.Data["createMovementConcept"].(map[string]interface{})
	return data["_id"].(string), nil
}

func (c *GraphQLClient) CreateMedicalEvaluation(input map[string]interface{}) (string, error) {
	query := `
mutation CreateMedicalEvaluation($input: CreateMedicalEvaluationInput!) {
createMedicalEvaluation(input: $input) {
_id
}
}
`

	variables := map[string]interface{}{
		"input": input,
	}

	resp, err := c.Execute(query, variables)
	if err != nil {
		return "", err
	}

	data := resp.Data["createMedicalEvaluation"].(map[string]interface{})
	return data["_id"].(string), nil
}

func (c *GraphQLClient) CreateStockMovement(input map[string]interface{}) (string, error) {
	query := `
mutation CreateStockMovement($input: CreateStockMovementInput!) {
createStockMovement(input: $input) {
_id
}
}
`

	variables := map[string]interface{}{
		"input": input,
	}

	resp, err := c.Execute(query, variables)
	if err != nil {
		return "", err
	}

	data := resp.Data["createStockMovement"].(map[string]interface{})
	return data["_id"].(string), nil
}

func main() {
	fmt.Println("🌱 Medical History Seeder")
	fmt.Println("========================\n")

	apiURL := os.Getenv("SEED_API_URL")
	if apiURL == "" {
		apiURL = "https://localhost:8443/graphql"
	}

	adminEmail := os.Getenv("SEED_ADMIN_EMAIL")
	adminPassword := os.Getenv("SEED_ADMIN_PASSWORD")

	if adminEmail == "" || adminPassword == "" {
		fmt.Println("❌ Error: SEED_ADMIN_EMAIL y SEED_ADMIN_PASSWORD son requeridos")
		fmt.Println("\nEjemplo de uso:")
		fmt.Println("  export SEED_ADMIN_EMAIL=admin@example.com")
		fmt.Println("  export SEED_ADMIN_PASSWORD=admin_password")
		fmt.Println("  cd seeder && ./run.sh")
		os.Exit(1)
	}

	fmt.Printf("📡 API URL: %s\n", apiURL)
	fmt.Printf("👤 Admin Email: %s\n\n", adminEmail)

	client := NewGraphQLClient(apiURL)

	// FASE 1: Login como Admin
	fmt.Println("🔐 Fase 1: Autenticación como Admin")
	fmt.Println("-----------------------------------")
	if err := client.Login(adminEmail, adminPassword); err != nil {
		fmt.Printf("❌ Error en login admin: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("✅ Login admin exitoso\n")

	// Obtener permisos disponibles del sistema
	fmt.Print("Obteniendo permisos disponibles del sistema... ")
	availablePermissions, err := client.GetAccess()
	if err != nil {
		fmt.Printf("\n❌ Error obteniendo permisos: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("✅ %d módulos encontrados\n\n", len(availablePermissions))

	// FASE 2: Crear datos base
	fmt.Println("📦 Fase 2: Creando Datos Base")
	fmt.Println("-----------------------------")

	// Crear WorkCenters
	fmt.Print("Creando WorkCenters... ")
	workCenterIDs, err := SeedWorkCenters(client)
	if err != nil {
		fmt.Printf("\n❌ Error creando WorkCenters: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("✅ %d creados\n", len(workCenterIDs))

	// Crear JobTitles
	fmt.Print("Creando JobTitles... ")
	jobTitleIDs, err := SeedJobTitles(client, workCenterIDs)
	if err != nil {
		fmt.Printf("\n❌ Error creando JobTitles: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("✅ %d creados\n", len(jobTitleIDs))

	// Crear Users
	fmt.Print("Creando Users... ")
	userIDs, medicCreds, err := SeedUsers(client, jobTitleIDs, availablePermissions)
	if err != nil {
		fmt.Printf("\n❌ Error creando Users: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("✅ %d creados\n", userIDs.TotalCount())

	fmt.Println()

	// FASE 3: Logout Admin
	fmt.Println("🔓 Fase 3: Logout Admin")
	fmt.Println("----------------------")
	if err := client.Logout(); err != nil {
		fmt.Printf("⚠️  Advertencia en logout admin: %v\n", err)
	} else {
		fmt.Println("✅ Logout admin exitoso")
	}
	fmt.Println()

	// FASE 4: Login como Médico
	fmt.Println("🔐 Fase 4: Autenticación como Médico")
	fmt.Println("------------------------------------")
	fmt.Printf("👨‍⚕️  Médico: %s\n", medicCreds.Email)

	if err := client.Login(medicCreds.Email, medicCreds.Password); err != nil {
		fmt.Printf("❌ Error en login médico: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("✅ Login médico exitoso\n")

	// FASE 5: Crear datos de médico
	fmt.Println("📦 Fase 5: Creando Datos Médicos")
	fmt.Println("--------------------------------")

	// Crear ItemCategories
	fmt.Print("Creando ItemCategories... ")
	categoryIDs, err := SeedItemCategories(client)
	if err != nil {
		fmt.Printf("\n❌ Error creando ItemCategories: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("✅ %d creadas\n", len(categoryIDs))

	// Crear Items
	fmt.Print("Creando Items... ")
	itemIDs, err := SeedItems(client, categoryIDs)
	if err != nil {
		fmt.Printf("\n❌ Error creando Items: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("✅ %d creados\n", len(itemIDs))

	// Crear MovementConcepts
	fmt.Print("Creando MovementConcepts... ")
	conceptIDs, err := SeedMovementConcepts(client)
	if err != nil {
		fmt.Printf("\n❌ Error creando MovementConcepts: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("✅ %d creados\n", len(conceptIDs))

	// Crear MedicalEvaluations
	fmt.Print("Creando MedicalEvaluations (esto puede tardar)... ")
	evalCount, err := SeedMedicalEvaluations(client, userIDs)
	if err != nil {
		fmt.Printf("\n❌ Error creando MedicalEvaluations: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("✅ %d creadas\n", evalCount)

	// Crear StockMovements
	fmt.Print("Creando StockMovements (esto puede tardar)... ")
	movCount, err := SeedStockMovements(client, itemIDs, conceptIDs)
	if err != nil {
		fmt.Printf("\n❌ Error creando StockMovements: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("✅ %d creados\n", movCount)

	fmt.Println()

	// FASE 6: Logout Médico
	fmt.Println("🔓 Fase 6: Logout Médico")
	fmt.Println("-----------------------")
	if err := client.Logout(); err != nil {
		fmt.Printf("⚠️  Advertencia en logout médico: %v\n", err)
	} else {
		fmt.Println("✅ Logout médico exitoso")
	}
	fmt.Println()

	// RESUMEN FINAL
	fmt.Println("🎉 ¡Seeding Completado Exitosamente!")
	fmt.Println("====================================")
	fmt.Printf("\n📊 Resumen Total:\n")
	fmt.Printf("   Datos Base:\n")
	fmt.Printf("      • WorkCenters: %d\n", len(workCenterIDs))
	fmt.Printf("      • JobTitles: %d\n", len(jobTitleIDs))
	fmt.Printf("      • Users: %d\n", userIDs.TotalCount())
	fmt.Printf("\n   Datos Médicos:\n")
	fmt.Printf("      • ItemCategories: %d\n", len(categoryIDs))
	fmt.Printf("      • Items: %d\n", len(itemIDs))
	fmt.Printf("      • MovementConcepts: %d\n", len(conceptIDs))
	fmt.Printf("      • MedicalEvaluations: %d ⭐\n", evalCount)
	fmt.Printf("      • StockMovements: %d ⭐\n", movCount)
	fmt.Println("\n✨ La base de datos ha sido poblada con datos de prueba")
	fmt.Printf("\n📝 Credenciales del médico creado:\n")
	fmt.Printf("   Email: %s\n", medicCreds.Email)
	fmt.Printf("   Password: %s\n", medicCreds.Password)
}
