package lib

import "github.com/pjmd89/gogql/lib/gql"

var (
	TYPE_EDGEITEM              gql.TypeName = "EdgeItem"
	TYPE_EDGEITEMCATEGORY      gql.TypeName = "EdgeItemCategory"
	TYPE_EDGEJOBTITLE          gql.TypeName = "EdgeJobTitle"
	TYPE_EDGEMEDICALEVALUATION gql.TypeName = "EdgeMedicalEvaluation"
	TYPE_EDGEMOVEMENTCONCEPT   gql.TypeName = "EdgeMovementConcept"
	TYPE_EDGEMOVEMENTDETAIL    gql.TypeName = "EdgeMovementDetail"
	TYPE_EDGESTOCKMOVEMENT     gql.TypeName = "EdgeStockMovement"
	TYPE_EDGEUSER              gql.TypeName = "EdgeUser"
	TYPE_EDGEWORKCENTER        gql.TypeName = "EdgeWorkCenter"
	TYPE_ITEM                  gql.TypeName = "Item"
	TYPE_ITEMCATEGORY          gql.TypeName = "ItemCategory"
	TYPE_JOBTITLE              gql.TypeName = "JobTitle"
	TYPE_MEDICALEVALUATION     gql.TypeName = "MedicalEvaluation"
	TYPE_MOVEMENTCONCEPT       gql.TypeName = "MovementConcept"
	TYPE_MUTATION              gql.TypeName = "Mutation"
	TYPE_QUERY                 gql.TypeName = "Query"
	TYPE_REPORTGENERATOR       gql.TypeName = "ReportGenerator"
	TYPE_STOCKMOVEMENT         gql.TypeName = "StockMovement"
	TYPE_UPLOAD                gql.TypeName = "Upload"
	TYPE_USER                  gql.TypeName = "User"
	TYPE_WORKCENTER            gql.TypeName = "WorkCenter"
)

var (
	RESOLVER_CANCELSTOCKMOVEMENT     gql.ResolverName = "cancelStockMovement"
	RESOLVER_CANCELUPLOAD            gql.ResolverName = "cancelUpload"
	RESOLVER_CHANGEUSERACTIVESTATUS  gql.ResolverName = "changeUserActiveStatus"
	RESOLVER_CHECKFILESIZE           gql.ResolverName = "checkFileSize"
	RESOLVER_CREATEITEM              gql.ResolverName = "createItem"
	RESOLVER_CREATEITEMCATEGORY      gql.ResolverName = "createItemCategory"
	RESOLVER_CREATEJOBTITLE          gql.ResolverName = "createJobTitle"
	RESOLVER_CREATEMEDICALEVALUATION gql.ResolverName = "createMedicalEvaluation"
	RESOLVER_CREATEMOVEMENTCONCEPT   gql.ResolverName = "createMovementConcept"
	RESOLVER_CREATESTOCKMOVEMENT     gql.ResolverName = "createStockMovement"
	RESOLVER_CREATEUSER              gql.ResolverName = "createUser"
	RESOLVER_CREATEWORKCENTER        gql.ResolverName = "createWorkCenter"
	RESOLVER_DELETEJOBTITLE          gql.ResolverName = "deleteJobTitle"
	RESOLVER_DELETEMEDICALEVALUATION gql.ResolverName = "deleteMedicalEvaluation"
	RESOLVER_DELETEWORKCENTER        gql.ResolverName = "deleteWorkCenter"
	RESOLVER_GETITEMCATEGORIES       gql.ResolverName = "getItemCategories"
	RESOLVER_GETITEMS                gql.ResolverName = "getItems"
	RESOLVER_GETJOBTITLES            gql.ResolverName = "getJobTitles"
	RESOLVER_GETMEDICALEVALUATIONS   gql.ResolverName = "getMedicalEvaluations"
	RESOLVER_GETMOVEMENTCONCEPTS     gql.ResolverName = "getMovementConcepts"
	RESOLVER_GETMOVEMENTDETAILS      gql.ResolverName = "getMovementDetails"
	RESOLVER_GETSTOCKMOVEMENTS       gql.ResolverName = "getStockMovements"
	RESOLVER_GETUSERS                gql.ResolverName = "getUsers"
	RESOLVER_GETWORKCENTERS          gql.ResolverName = "getWorkCenters"
	RESOLVER_MANAGEPERMISSIONS       gql.ResolverName = "managePermissions"
	RESOLVER_REPORTGENERATOR         gql.ResolverName = "reportGenerator"
	RESOLVER_UNLOCKBLOCKEDUSER       gql.ResolverName = "unlockBlockedUser"
	RESOLVER_UPDATEITEM              gql.ResolverName = "updateItem"
	RESOLVER_UPDATEITEMCATEGORY      gql.ResolverName = "updateItemCategory"
	RESOLVER_UPDATEJOBTITLE          gql.ResolverName = "updateJobTitle"
	RESOLVER_UPDATEMEDICALEVALUATION gql.ResolverName = "updateMedicalEvaluation"
	RESOLVER_UPDATEMOVEMENTCONCEPT   gql.ResolverName = "updateMovementConcept"
	RESOLVER_UPDATEUSER              gql.ResolverName = "updateUser"
	RESOLVER_UPDATEWORKCENTER        gql.ResolverName = "updateWorkCenter"
	RESOLVER_UPLOAD                  gql.ResolverName = "upload"
)

var Auth = gql.Grant{
	TYPE_MUTATION: {
		TYPE_ITEM: {
			RESOLVER_CREATEITEM: {`medic`},
			RESOLVER_UPDATEITEM: {`medic`},
		},
		TYPE_ITEMCATEGORY: {
			RESOLVER_CREATEITEMCATEGORY: {`medic`},
			RESOLVER_UPDATEITEMCATEGORY: {`medic`},
		},
		TYPE_JOBTITLE: {
			RESOLVER_CREATEJOBTITLE: {`admin`, `medic`},
			RESOLVER_DELETEJOBTITLE: {`admin`, `medic`},
			RESOLVER_UPDATEJOBTITLE: {`admin`, `medic`},
		},
		TYPE_MEDICALEVALUATION: {
			RESOLVER_CREATEMEDICALEVALUATION: {`medic`},
			RESOLVER_DELETEMEDICALEVALUATION: {`medic`},
			RESOLVER_UPDATEMEDICALEVALUATION: {`medic`},
		},
		TYPE_MOVEMENTCONCEPT: {
			RESOLVER_CREATEMOVEMENTCONCEPT: {`medic`},
			RESOLVER_UPDATEMOVEMENTCONCEPT: {`medic`},
		},
		TYPE_STOCKMOVEMENT: {
			RESOLVER_CANCELSTOCKMOVEMENT: {`medic`},
			RESOLVER_CREATESTOCKMOVEMENT: {`medic`},
		},
		TYPE_UPLOAD: {
			RESOLVER_CANCELUPLOAD: {`admin`, `organizer`},
			RESOLVER_UPLOAD:       {`admin`, `organizer`},
		},
		TYPE_USER: {
			RESOLVER_CHANGEUSERACTIVESTATUS: {`admin`},
			RESOLVER_CREATEUSER:             {`admin`, `medic`},
			RESOLVER_MANAGEPERMISSIONS:      {`admin`},
			RESOLVER_UNLOCKBLOCKEDUSER:      {`admin`},
			RESOLVER_UPDATEUSER:             {`admin`, `medic`},
		},
		TYPE_WORKCENTER: {
			RESOLVER_CREATEWORKCENTER: {`admin`, `medic`},
			RESOLVER_DELETEWORKCENTER: {`admin`, `medic`},
			RESOLVER_UPDATEWORKCENTER: {`admin`, `medic`},
		},
	},
	TYPE_QUERY: {
		TYPE_EDGEITEM: {
			RESOLVER_GETITEMS: {`medic`},
		},
		TYPE_EDGEITEMCATEGORY: {
			RESOLVER_GETITEMCATEGORIES: {`medic`},
		},
		TYPE_EDGEJOBTITLE: {
			RESOLVER_GETJOBTITLES: {`admin`, `medic`},
		},
		TYPE_EDGEMEDICALEVALUATION: {
			RESOLVER_GETMEDICALEVALUATIONS: {`medic`},
		},
		TYPE_EDGEMOVEMENTCONCEPT: {
			RESOLVER_GETMOVEMENTCONCEPTS: {`medic`},
		},
		TYPE_EDGEMOVEMENTDETAIL: {
			RESOLVER_GETMOVEMENTDETAILS: {`medic`},
		},
		TYPE_EDGESTOCKMOVEMENT: {
			RESOLVER_GETSTOCKMOVEMENTS: {`admin`, `medic`},
		},
		TYPE_EDGEUSER: {
			RESOLVER_GETUSERS: {`admin`, `medic`},
		},
		TYPE_EDGEWORKCENTER: {
			RESOLVER_GETWORKCENTERS: {`admin`, `medic`},
		},
		TYPE_REPORTGENERATOR: {
			RESOLVER_REPORTGENERATOR: {`admin`, `medic`},
		},
		TYPE_UPLOAD: {
			RESOLVER_CHECKFILESIZE: {`admin`, `organizer`},
		},
	},
}
