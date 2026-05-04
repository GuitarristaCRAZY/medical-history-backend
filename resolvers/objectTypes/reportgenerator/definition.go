package reportgenerator

import (
	"github.com/pjmd89/gogql/lib/gql/definitionError"
	"github.com/pjmd89/gogql/lib/resolvers"
	"github.com/pjmd89/goutils/dbutils"
)

func NewReportGenerator(db dbutils.DBInterface) (o resolvers.ObjectTypeInterface) {
	return NewGenerateDoc(db)
}

func (o *generateDoc) Resolver(info resolvers.ResolverInfo) (r resolvers.DataReturn, err definitionError.GQLError) {
	switch info.Operation {
	case "query":
		switch info.Resolver {
		case "generateReport":
			return o.generateReportQuery(info)
		}
	case "rest":
		switch info.RestInfo.PathSplit[1] {
		case "generate":
			return o.generateReportREST(info)
		}
	}
	return
}

func (o *generateDoc) Subscribe(info resolvers.ResolverInfo) (r bool) {
	return false
}
