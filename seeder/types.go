package main

// UserIDs contiene los IDs de los usuarios creados, organizados por tipo
type UserIDs struct {
Doctors         []string
Patients        []string
ExternalDoctors []string
}

// TotalCount retorna el total de usuarios creados
func (u UserIDs) TotalCount() int {
return len(u.Doctors) + len(u.Patients) + len(u.ExternalDoctors)
}
