package lib

import (
	"github.com/pjmd89/goutils/jsonutils"
	"github.com/pjmd89/goutils/systemutils"
	"github.com/pjmd89/goutils/systemutils/debugmode"
)

var MyConfig SysConf
var Logs systemutils.Logs

type SysConf struct {
	HTTPConfigFile string    `json:"httpConfigFile"`
	DBConfigFile   string    `json:"dbConfigFile"`
	SystemLog      string    `json:"systemlog"`
	AccessLog      string    `json:"accesslog"`
	AdminConfig    AdminConf `json:"adminConfig"`
}

type AdminConf struct {
	FirstName       string            `json:"firstName"`
	LastName        string            `json:"lastName"`
	DocumentID      string            `json:"documentID"`
	Password        string            `json:"password"`
	CellPhone       string            `json:"cellPhone"`
	Email           string            `json:"email"`
	Address         string            `json:"address"`
	BirthDate       int64             `json:"birthDate"`
	Role            string            `json:"role"`
	Gender          string            `json:"gender"`
	MedicalRecord   MedicalRecordConf `json:"medicalRecord"`
	IsActive        bool              `json:"isActive"`
	IsBlocked       bool              `json:"isBlocked"`
	IsExternalMedic bool              `json:"isExternalMedic"`
	LoginFailures   int               `json:"loginFailures"`
}

type MedicalRecordConf struct {
	PersonalMedicalHistory string `json:"personalMedicalHistory"`
	FamilyMedicalHistory   string `json:"familyMedicalHistory"`
	RecordStartDate        int64  `json:"recordStartDate"`
}

func Config() (r SysConf) {
	filePath := "etc/config.json"
	if debugmode.Enabled {
		filePath = "etc/config.json"
	}
	jsonutils.GetJson(filePath, &r)
	return
}
