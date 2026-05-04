package gqlerrors

import (
	"fmt"

	"github.com/pjmd89/gogql/lib/gql/definitionError"
)

var (
	ERROR_USER_NOT_LOGGED                                    = definitionError.ErrorDescriptor{Code: "001", Message: "User not logged", Level: definitionError.LEVEL_FATAL}
	ERROR_EMPTY_OR_INVALID_ID                                = definitionError.ErrorDescriptor{Code: "002", Message: "Empty or invalid input id", Level: definitionError.LEVEL_FATAL}
	ERROR_INVALID_CELLPHONE                                  = definitionError.ErrorDescriptor{Code: "003", Message: "Empty or invalid cellphone format", Level: definitionError.LEVEL_FATAL}
	ERROR_INVALID_DATETIME                                   = definitionError.ErrorDescriptor{Code: "004", Message: "Empty or invalid datetime format", Level: definitionError.LEVEL_FATAL}
	ERROR_DESCRIPTION_MAXIMUN_CHARACTERS                     = definitionError.ErrorDescriptor{Code: "005", Message: "The description must be a maximun of 150 characters", Level: definitionError.LEVEL_FATAL}
	ERROR_EMAIL_REQUERIDED                                   = definitionError.ErrorDescriptor{Code: "006", Message: "Empty or invalid email", Level: definitionError.LEVEL_FATAL}
	ERROR_LON_AND_LAT_FORMAT                                 = definitionError.ErrorDescriptor{Code: "007", Message: "Latitude values range between 90 and -90 (180 degrees), while longitude values range between 180 and -180 (360 degrees). Check if one of these fields meets the above", Level: definitionError.LEVEL_FATAL}
	ERROR_NAME_MAXIMUN_CHARACTERS                            = definitionError.ErrorDescriptor{Code: "008", Message: "The name must be a maximun of 40 characters", Level: definitionError.LEVEL_FATAL}
	ERR_ADDRESS_IS_EMPTY                                     = definitionError.ErrorDescriptor{Code: "009", Message: "The address field is empty.", Level: definitionError.LEVEL_FATAL}
	ERR_DOCUMENT_ID_IS_EMPTY                                 = definitionError.ErrorDescriptor{Code: "010", Message: "The document ID field is empty.", Level: definitionError.LEVEL_FATAL}
	ERR_COULD_NOT_READ_USER_BY_DOCUMENT_ID                   = definitionError.ErrorDescriptor{Code: "011", Message: "Could not read user by document ID.", Level: definitionError.LEVEL_FATAL}
	ERR_USER_WITH_DOCUMENT_ID_ALREADY_EXISTS                 = definitionError.ErrorDescriptor{Code: "012", Message: "A user with this document ID already exists.", Level: definitionError.LEVEL_FATAL}
	ERR_CELL_PHONE_IS_EMPTY                                  = definitionError.ErrorDescriptor{Code: "013", Message: "The cell phone field is empty.", Level: definitionError.LEVEL_FATAL}
	ERR_COULD_NOT_READ_USER_BY_CELL_PHONE                    = definitionError.ErrorDescriptor{Code: "014", Message: "Could not read user by cell phone.", Level: definitionError.LEVEL_FATAL}
	ERR_USER_WITH_CELLPHONE_ALREADY_EXISTS                   = definitionError.ErrorDescriptor{Code: "015", Message: "A user with this cell phone already exists.", Level: definitionError.LEVEL_FATAL}
	ERR_EMAIL_IS_EMPTY                                       = definitionError.ErrorDescriptor{Code: "016", Message: "The email field is empty.", Level: definitionError.LEVEL_FATAL}
	ERR_COULD_NOT_READ_USER_BY_EMAIL                         = definitionError.ErrorDescriptor{Code: "017", Message: "Could not read user by email.", Level: definitionError.LEVEL_FATAL}
	ERR_USER_WITH_EMAIL_ALREADY_EXISTS                       = definitionError.ErrorDescriptor{Code: "018", Message: "A user with this email already exists.", Level: definitionError.LEVEL_FATAL}
	ERR_COULD_NOT_READ_ADMIN                                 = definitionError.ErrorDescriptor{Code: "019", Message: "Could not read admin users.", Level: definitionError.LEVEL_FATAL}
	ERR_COULD_NOT_CREATE_USER                                = definitionError.ErrorDescriptor{Code: "020", Message: "An error occurred while trying to create a user.", Level: definitionError.LEVEL_FATAL}
	ERR_PASSWORD_IS_EMPTY                                    = definitionError.ErrorDescriptor{Code: "021", Message: "The password field is empty.", Level: definitionError.LEVEL_FATAL}
	ERR_COULD_NOT_HASH_PASSWORD                              = definitionError.ErrorDescriptor{Code: "022", Message: "An error occurred while trying to hash password.", Level: definitionError.LEVEL_FATAL}
	ERROR_WRONG_USER_PASSWORD                                = definitionError.ErrorDescriptor{Code: "023", Message: "Password is incorrect", Level: definitionError.LEVEL_FATAL}
	ERR_FAILED_TO_LOGOUT                                     = definitionError.ErrorDescriptor{Code: "024", Message: "Couldn't close session", Level: definitionError.LEVEL_FATAL}
	ERR_UNAUTHORIZED                                         = definitionError.ErrorDescriptor{Code: "025", Message: "Unauthorized user", Level: definitionError.LEVEL_FATAL}
	ERR_COULD_NOT_READ_USER                                  = definitionError.ErrorDescriptor{Code: "026", Message: "Could not read current user ID", Level: definitionError.LEVEL_FATAL}
	ERR_USER_NOT_FOUND                                       = definitionError.ErrorDescriptor{Code: "027", Message: "User not found in database", Level: definitionError.LEVEL_FATAL}
	ERR_COULD_NOT_UPDATED_USER                               = definitionError.ErrorDescriptor{Code: "028", Message: "Could not updated user data", Level: definitionError.LEVEL_FATAL}
	ERR_INVALID_ID                                           = definitionError.ErrorDescriptor{Code: "029", Message: "Invalid ID or not exist", Level: definitionError.LEVEL_FATAL}
	ERR_FETCH_FAILED                                         = definitionError.ErrorDescriptor{Code: "030", Message: "Error fetch", Level: definitionError.LEVEL_FATAL}
	ERR_WORKCENTER_FIELD_NAME_IS_EMPTY                       = definitionError.ErrorDescriptor{Code: "031", Message: "Workcenter name is empty", Level: definitionError.LEVEL_FATAL}
	ERR_WORKCENTER_ALREADY_EXISTS                            = definitionError.ErrorDescriptor{Code: "032", Message: "Workcenter already exists", Level: definitionError.LEVEL_FATAL}
	ERR_COULD_NOT_CREATE_WORKCENTER                          = definitionError.ErrorDescriptor{Code: "033", Message: "Couldn't create workCenter", Level: definitionError.LEVEL_FATAL}
	ERR_JOBTITLE_FIELD_IS_EMPTY                              = definitionError.ErrorDescriptor{Code: "034", Message: "Jobtitle name is empty", Level: definitionError.LEVEL_FATAL}
	ERR_JOBTITLE_ALREADY_EXISTS                              = definitionError.ErrorDescriptor{Code: "035", Message: "Jobtitle already exists", Level: definitionError.LEVEL_FATAL}
	ERR_COULD_NOT_CREATE_JOBTITLE                            = definitionError.ErrorDescriptor{Code: "036", Message: "Couldn't create jobtitle", Level: definitionError.LEVEL_FATAL}
	ERR_INVALID_WORKCENTER_ID                                = definitionError.ErrorDescriptor{Code: "037", Message: "Invalid workcenter ID or not exists", Level: definitionError.LEVEL_FATAL}
	ERR_INVALID_INPUT                                        = definitionError.ErrorDescriptor{Code: "038", Message: "Invalid input", Level: definitionError.LEVEL_FATAL}
	ERR_WORKCENTER_NOT_EXIST                                 = definitionError.ErrorDescriptor{Code: "039", Message: "Workcenter not exists", Level: definitionError.LEVEL_FATAL}
	ERR_COULD_NOT_UPDATE_WORKCENTER                          = definitionError.ErrorDescriptor{Code: "040", Message: "Couldn't not update workcenter", Level: definitionError.LEVEL_FATAL}
	ERR_WORKCENTER_HAS_ASSOCIATED_JOBTITLES                  = definitionError.ErrorDescriptor{Code: "041", Message: "Couldn't deleted workcenter because has jobtitles associated", Level: definitionError.LEVEL_FATAL}
	ERR_COULD_NOT_DELETE_WORKCENTER                          = definitionError.ErrorDescriptor{Code: "042", Message: "Couldn't deleted workcenter", Level: definitionError.LEVEL_FATAL}
	ERR_INVALID_JOBTITLE_ID                                  = definitionError.ErrorDescriptor{Code: "043", Message: "Invalid jobtitle ID or not exists", Level: definitionError.LEVEL_FATAL}
	ERR_JOBTITLE_NOT_EXISTS                                  = definitionError.ErrorDescriptor{Code: "044", Message: "Jobtitle not exists", Level: definitionError.LEVEL_FATAL}
	ERR_COULD_NOT_UPDATE_JOBTITLE                            = definitionError.ErrorDescriptor{Code: "045", Message: "Couldn't update jobtitle", Level: definitionError.LEVEL_FATAL}
	ERR_JOBTITLE_IS_ASSOCIATED_WITH_A_USER                   = definitionError.ErrorDescriptor{Code: "046", Message: "Cannot delete jobtitle that is associated with a user", Level: definitionError.LEVEL_FATAL}
	ERR_COULD_NOT_DELETE_JOBTITLE                            = definitionError.ErrorDescriptor{Code: "047", Message: "Couldn't delete jobtitle", Level: definitionError.LEVEL_FATAL}
	ERROR_QUERY_USER                                         = definitionError.ErrorDescriptor{Code: "048", Message: "Error querying user", Level: definitionError.LEVEL_FATAL}
	ERR_CONSULTATION_REASON_FIELD_IS_EMPTY                   = definitionError.ErrorDescriptor{Code: "049", Message: "Consultation field is empty", Level: definitionError.LEVEL_FATAL}
	ERR_CURRENT_ILLNES_FIELD_IS_EMPTY                        = definitionError.ErrorDescriptor{Code: "050", Message: "Current illnes field is empty", Level: definitionError.LEVEL_FATAL}
	ERR_KIND_TYPE_NOT_MATCH                                  = definitionError.ErrorDescriptor{Code: "051", Message: "type of ", Level: definitionError.LEVEL_FATAL}
	ERR_DIAGNOSTIC_FIELD_IS_EMPTY                            = definitionError.ErrorDescriptor{Code: "052", Message: "Diagnostic field is empty", Level: definitionError.LEVEL_FATAL}
	ERR_MEDICAL_TREATMENT_FIELD_IS_EMPTY                     = definitionError.ErrorDescriptor{Code: "053", Message: "Medical treatment field is empty", Level: definitionError.LEVEL_FATAL}
	ERR_INVALID_DATE_FORMAT                                  = definitionError.ErrorDescriptor{Code: "054", Message: "Invalid date format", Level: definitionError.LEVEL_FATAL}
	ERR_REST_PERIOD_END_DATE_IS_EMPTY                        = definitionError.ErrorDescriptor{Code: "055", Message: "Rest period end date is empty", Level: definitionError.LEVEL_FATAL}
	ERR_REST_PERIOD_OVERLAP                                  = definitionError.ErrorDescriptor{Code: "056", Message: "Rest period is overlapping with another rest period", Level: definitionError.LEVEL_FATAL}
	ERR_REST_PERIOD_START_DATE_IS_EMPTY                      = definitionError.ErrorDescriptor{Code: "057", Message: "Rest period start date is empty", Level: definitionError.LEVEL_FATAL}
	ERR_REINSTATEMENT_DATE_IS_EMPTY                          = definitionError.ErrorDescriptor{Code: "058", Message: "Reinstatement date is empty", Level: definitionError.LEVEL_FATAL}
	ERR_ORGANIZATION_FIELD_IS_EMPTY                          = definitionError.ErrorDescriptor{Code: "059", Message: "Organization field is empty", Level: definitionError.LEVEL_FATAL}
	ERR_REST_PERIOD_NOT_FOUND                                = definitionError.ErrorDescriptor{Code: "060", Message: "Rest period not found", Level: definitionError.LEVEL_FATAL}
	ERR_NAME_FIELD_IS_EMPTY                                  = definitionError.ErrorDescriptor{Code: "061", Message: "Name field is empty", Level: definitionError.LEVEL_FATAL}
	ERR_CREATE_ITEM_CATEGORY_FAILED                          = definitionError.ErrorDescriptor{Code: "062", Message: "Could not create item category", Level: definitionError.LEVEL_FATAL}
	ERR_ITEM_CATEGORY_NOT_FOUND                              = definitionError.ErrorDescriptor{Code: "063", Message: "Item category not found", Level: definitionError.LEVEL_FATAL}
	ERR_UPDATE_ITEM_CATEGORY_FAILED                          = definitionError.ErrorDescriptor{Code: "064", Message: "Could not update item category", Level: definitionError.LEVEL_FATAL}
	ERR_ITEM_CATEGORY_ALREADY_EXISTS                         = definitionError.ErrorDescriptor{Code: "065", Message: "Item category already exists", Level: definitionError.LEVEL_FATAL}
	ERR_ITEM_CATEGORY_INVALID_ID                             = definitionError.ErrorDescriptor{Code: "066", Message: "Item category invalid ID", Level: definitionError.LEVEL_FATAL}
	ERR_ITEM_ALREADY_EXISTS                                  = definitionError.ErrorDescriptor{Code: "067", Message: "Item already exists", Level: definitionError.LEVEL_FATAL}
	ERR_CREATE_ITEM_FAILED                                   = definitionError.ErrorDescriptor{Code: "068", Message: "Could not create item", Level: definitionError.LEVEL_FATAL}
	ERR_MOVEMENT_CONCEPT_ALREADY_EXISTS                      = definitionError.ErrorDescriptor{Code: "069", Message: "Movement concept already exists", Level: definitionError.LEVEL_FATAL}
	ERR_CREATE_MOVEMENT_CONCEPT_FAILED                       = definitionError.ErrorDescriptor{Code: "070", Message: "Could not create movement concept", Level: definitionError.LEVEL_FATAL}
	ERR_MOVEMENT_CONCEPT_INVALID_ID                          = definitionError.ErrorDescriptor{Code: "071", Message: "Movement concept invalid ID", Level: definitionError.LEVEL_FATAL}
	ERR_MOVEMENT_CONCEPT_NOT_FOUND                           = definitionError.ErrorDescriptor{Code: "072", Message: "Movement concept not found", Level: definitionError.LEVEL_FATAL}
	ERR_UPDATE_MOVEMENT_CONCEPT_FAILED                       = definitionError.ErrorDescriptor{Code: "073", Message: "Could not update movement concept", Level: definitionError.LEVEL_FATAL}
	ERR_ITEM_INVALID_ID                                      = definitionError.ErrorDescriptor{Code: "074", Message: "Item invalid ID", Level: definitionError.LEVEL_FATAL}
	ERR_ITEM_NOT_FOUND                                       = definitionError.ErrorDescriptor{Code: "075", Message: "Item not found", Level: definitionError.LEVEL_FATAL}
	ERR_UPDATE_ITEM_FAILED                                   = definitionError.ErrorDescriptor{Code: "076", Message: "Could not update item", Level: definitionError.LEVEL_FATAL}
	ERR_VACATION_DAYS_FIELD_IS_EMPTY                         = definitionError.ErrorDescriptor{Code: "077", Message: "Vacation days field is empty when vacation period is true", Level: definitionError.LEVEL_FATAL}
	ERR_INVALID_STOCKMOVEMENT_CONCEPT                        = definitionError.ErrorDescriptor{Code: "078", Message: "Invalid stock movement concept", Level: definitionError.LEVEL_FATAL}
	ERR_CONCEPT_NOT_FOUND                                    = definitionError.ErrorDescriptor{Code: "079", Message: "Concept not found", Level: definitionError.LEVEL_FATAL}
	ERR_INVALID_PRODUCT_ID_IN_DETAILS                        = definitionError.ErrorDescriptor{Code: "080", Message: "Invalid product ID in details", Level: definitionError.LEVEL_FATAL}
	ERR_INVALID_STOCKMOVEMENT_DETAILS                        = definitionError.ErrorDescriptor{Code: "081", Message: "Invalid stock movement details", Level: definitionError.LEVEL_FATAL}
	ERR_PRODUCT_NOT_FOUND_IN_DETAILS                         = definitionError.ErrorDescriptor{Code: "082", Message: "Product not found in details", Level: definitionError.LEVEL_FATAL}
	ERR_INVALID_QUANTITY_IN_DETAILS                          = definitionError.ErrorDescriptor{Code: "083", Message: "Invalid quantity in details", Level: definitionError.LEVEL_FATAL}
	ERR_CREATE_STOCKMOVEMENT_FAILED                          = definitionError.ErrorDescriptor{Code: "084", Message: "Could not create stock movement", Level: definitionError.LEVEL_FATAL}
	ERR_INVALID_STOCKMOVEMENT_DATA                           = definitionError.ErrorDescriptor{Code: "085", Message: "Invalid stock movement data", Level: definitionError.LEVEL_FATAL}
	ERR_CREATE_MOVEMENT_DETAIL_FAILED                        = definitionError.ErrorDescriptor{Code: "086", Message: "Could not create movement detail", Level: definitionError.LEVEL_FATAL}
	ERR_COULD_NOT_UPDATE_STOCK_MOVEMENT                      = definitionError.ErrorDescriptor{Code: "087", Message: "Could not update stock movement", Level: definitionError.LEVEL_FATAL}
	ERR_INVALID_STOCKMOVEMENT_KIND                           = definitionError.ErrorDescriptor{Code: "088", Message: "Invalid stock movement kind", Level: definitionError.LEVEL_FATAL}
	ERR_INVALID_PRODUCT_STOCK                                = definitionError.ErrorDescriptor{Code: "089", Message: "Invalid product stock", Level: definitionError.LEVEL_FATAL}
	ERR_NOT_ENOUGH_STOCK                                     = definitionError.ErrorDescriptor{Code: "090", Message: "Not enough stock", Level: definitionError.LEVEL_FATAL}
	ERR_COULD_NOT_UPDATE_PRODUCT_STOCK                       = definitionError.ErrorDescriptor{Code: "091", Message: "Could not update product stock", Level: definitionError.LEVEL_FATAL}
	ERR_JOBTITLE_START_DATE_IS_REQUIRED                      = definitionError.ErrorDescriptor{Code: "092", Message: "Job title start date is required", Level: definitionError.LEVEL_FATAL}
	ERR_INVALID_ACTIVE_STATUS                                = definitionError.ErrorDescriptor{Code: "093", Message: "Invalid active status value", Level: definitionError.LEVEL_FATAL}
	ERROR_USER_NOT_ACTIVE                                    = definitionError.ErrorDescriptor{Code: "094", Message: "This user is not active, please contact support", Level: definitionError.LEVEL_FATAL}
	ERROR_USER_BLOCKED                                       = definitionError.ErrorDescriptor{Code: "095", Message: "This user is blocked due to multiple failed login attempts, please contact support", Level: definitionError.LEVEL_FATAL}
	ERR_PATIENT_WITH_MEDICAL_EVALUATION_ON_DATE              = definitionError.ErrorDescriptor{Code: "096", Message: "The patient already has a medical evaluation on the specified date", Level: definitionError.LEVEL_FATAL}
	ERR_REST_PERIOD_PRODUCTION_DATE_IS_EMPTY                 = definitionError.ErrorDescriptor{Code: "097", Message: "Rest period production date is empty", Level: definitionError.LEVEL_FATAL}
	ERR_VACATION_PERIOD_INCOMPLETE                           = definitionError.ErrorDescriptor{Code: "098", Message: "Vacation period must have both initialYear and finishYear", Level: definitionError.LEVEL_FATAL}
	ERR_VACATION_PERIOD_INVALID_RANGE                        = definitionError.ErrorDescriptor{Code: "099", Message: "Vacation period initialYear cannot be greater than finishYear", Level: definitionError.LEVEL_FATAL}
	ERR_VACATION_PERIOD_ALREADY_ASSIGNED                     = definitionError.ErrorDescriptor{Code: "100", Message: "This vacation period is already assigned to another rest period for this patient", Level: definitionError.LEVEL_FATAL}
	ERR_REST_PERIOD_ENVELOPED_BY_PAST                        = definitionError.ErrorDescriptor{Code: "101", Message: "The new rest period start date falls within an existing rest period", Level: definitionError.LEVEL_FATAL}
	ERR_REST_PERIOD_OVERLAPS_PAST_PERIOD                     = definitionError.ErrorDescriptor{Code: "102", Message: "The new rest period overlaps with an existing rest period", Level: definitionError.LEVEL_FATAL}
	ERR_REST_PERIOD_INSIDE_EXISTING_PERIOD                   = definitionError.ErrorDescriptor{Code: "103", Message: "The new rest period is completely contained within an existing rest period", Level: definitionError.LEVEL_FATAL}
	ERR_DOCTOR_NOT_EXTERNAL_MEDIC                            = definitionError.ErrorDescriptor{Code: "104", Message: "The issuing doctor for external certificates must have isExternalMedic set to true", Level: definitionError.LEVEL_FATAL}
	ERR_USER_CANNOT_BE_ACTIVATED_WITHOUT_USERS_MODULE_ACCESS = definitionError.ErrorDescriptor{Code: "105", Message: "User cannot be activated without access to at least one module with operations", Level: definitionError.LEVEL_FATAL}
	ERR_PERMISSION_MODULE_NOT_FOUND                          = definitionError.ErrorDescriptor{Code: "106", Message: "The specified permission module does not exist", Level: definitionError.LEVEL_FATAL}
	ERR_PERMISSION_OPERATION_NOT_FOUND                       = definitionError.ErrorDescriptor{Code: "107", Message: "The specified operation does not exist for this module", Level: definitionError.LEVEL_FATAL}
	ERR_PERMISSION_INVALID_FORMAT                            = definitionError.ErrorDescriptor{Code: "108", Message: "Invalid permission format", Level: definitionError.LEVEL_FATAL}
	ERR_RESET_PASSWORD_NEW_PASSWORD_REQUIRED                 = definitionError.ErrorDescriptor{Code: "109", Message: "New password is required", Level: definitionError.LEVEL_FATAL}
	ERR_RESET_PASSWORD_EMAIL_REQUIRED                        = definitionError.ErrorDescriptor{Code: "110", Message: "Email is required", Level: definitionError.LEVEL_FATAL}
	ERR_RESET_PASSWORD_ADMIN_PASSWORD_REQUIRED               = definitionError.ErrorDescriptor{Code: "111", Message: "Admin password is required", Level: definitionError.LEVEL_FATAL}
	ERR_RESET_PASSWORD_USER_NOT_FOUND                        = definitionError.ErrorDescriptor{Code: "112", Message: "User with the specified email not found", Level: definitionError.LEVEL_FATAL}
	ERR_RESET_PASSWORD_ADMIN_PASSWORD_INVALID                = definitionError.ErrorDescriptor{Code: "113", Message: "Admin password is invalid", Level: definitionError.LEVEL_FATAL}
)

func Format(err definitionError.ErrorDescriptor, v ...any) (formattedErr definitionError.ErrorDescriptor) {
	msg := fmt.Sprintf(err.Message, v...)
	err.Message = msg

	return err
}
