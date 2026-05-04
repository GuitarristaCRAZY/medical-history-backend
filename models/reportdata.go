package models

import (
	"github.com/pjmd89/mongomodel/mongomodel"
)

type ReportData struct {
	mongomodel.Model `bson:"-" gql:"omit=true"`
	Content          string `bson:"content" gql:"name=content"`
	Filename         string `bson:"filename" gql:"name=filename"`
	MimeType         string `bson:"mimeType" gql:"name=mimeType"`
	Size             int    `bson:"size" gql:"name=size"`
	RecordCount      int    `bson:"recordCount" gql:"name=recordCount"`
	Spilled          bool   `bson:"spilled" gql:"name=spilled"`
}
