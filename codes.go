package pgcool

// Source: https://github.com/jackc/pgerrcode/blob/master/errcode.go

type Code string

const (
	// Class 00 — Successful Completion
	CodeSuccessfulCompletion Code = "00000"

	// Class 01 — Warning
	CodeWarning                          Code = "01000"
	CodeDynamicResultSetsReturned        Code = "0100C"
	CodeImplicitZeroBitPadding           Code = "01008"
	CodeNullValueEliminatedInSetFunction Code = "01003"
	CodePrivilegeNotGranted              Code = "01007"
	CodePrivilegeNotRevoked              Code = "01006"
	CodeStringDataRightTruncationWarning Code = "01004"
	CodeDeprecatedFeature                Code = "01P01"

	// Class 02 — No Data (this is also a warning class per the SQL standard)
	CodeNoData                                Code = "02000"
	CodeNoAdditionalDynamicResultSetsReturned Code = "02001"

	// Class 03 — SQL Statement Not Yet Complete
	CodeSQLStatementNotYetComplete Code = "03000"

	// Class 08 — Connection Exception
	CodeConnectionException                           Code = "08000"
	CodeConnectionDoesNotExist                        Code = "08003"
	CodeConnectionFailure                             Code = "08006"
	CodeSQLClientUnableToEstablishSQLConnection       Code = "08001"
	CodeSQLServerRejectedEstablishmentOfSQLConnection Code = "08004"
	CodeTransactionResolutionUnknown                  Code = "08007"
	CodeProtocolViolation                             Code = "08P01"

	// Class 09 — Triggered Action Exception
	CodeTriggeredActionException Code = "09000"

	// Class 0A — Feature Not Supported
	CodeFeatureNotSupported Code = "0A000"

	// Class 0B — Invalid Transaction Initiation
	CodeInvalidTransactionInitiation Code = "0B000"

	// Class 0F — Locator Exception
	CodeLocatorException            Code = "0F000"
	CodeInvalidLocatorSpecification Code = "0F001"

	// Class 0L — Invalid Grantor
	CodeInvalidGrantor        Code = "0L000"
	CodeInvalidGrantOperation Code = "0LP01"

	// Class 0P — Invalid Role Specification
	CodeInvalidRoleSpecification Code = "0P000"

	// Class 0Z — Diagnostics Exception
	CodeDiagnosticsException                           Code = "0Z000"
	CodeStackedDiagnosticsAccessedWithoutActiveHandler Code = "0Z002"

	// Class 20 — Case Not Found
	CodeCaseNotFound Code = "20000"

	// Class 21 — Cardinality Violation
	CodeCardinalityViolation Code = "21000"

	// Class 22 — Data Exception
	CodeDataException                             Code = "22000"
	CodeArraySubscriptError                       Code = "2202E"
	CodeCharacterNotInRepertoire                  Code = "22021"
	CodeDatetimeFieldOverflow                     Code = "22008"
	CodeDivisionByZero                            Code = "22012"
	CodeErrorInAssignment                         Code = "22005"
	CodeEscapeCharacterConflict                   Code = "2200B"
	CodeIndicatorOverflow                         Code = "22022"
	CodeIntervalFieldOverflow                     Code = "22015"
	CodeInvalidArgumentForLogarithm               Code = "2201E"
	CodeInvalidArgumentForNtileFunction           Code = "22014"
	CodeInvalidArgumentForNthValueFunction        Code = "22016"
	CodeInvalidArgumentForPowerFunction           Code = "2201F"
	CodeInvalidArgumentForWidthBucketFunction     Code = "2201G"
	CodeInvalidCharacterValueForCast              Code = "22018"
	CodeInvalidDatetimeFormat                     Code = "22007"
	CodeInvalidEscapeCharacter                    Code = "22019"
	CodeInvalidEscapeOctet                        Code = "2200D"
	CodeInvalidEscapeSequence                     Code = "22025"
	CodeNonstandardUseOfEscapeCharacter           Code = "22P06"
	CodeInvalidIndicatorParameterValue            Code = "22010"
	CodeInvalidParameterValue                     Code = "22023"
	CodeInvalidPrecedingOrFollowingSize           Code = "22013"
	CodeInvalidRegularExpression                  Code = "2201B"
	CodeInvalidRowCountInLimitClause              Code = "2201W"
	CodeInvalidRowCountInResultOffsetClause       Code = "2201X"
	CodeInvalidTablesampleArgument                Code = "2202H"
	CodeInvalidTablesampleRepeat                  Code = "2202G"
	CodeInvalidTimeZoneDisplacementValue          Code = "22009"
	CodeInvalidUseOfEscapeCharacter               Code = "2200C"
	CodeMostSpecificTypeMismatch                  Code = "2200G"
	CodeNullValueNotAllowedDataException          Code = "22004"
	CodeNullValueNoIndicatorParameter             Code = "22002"
	CodeNumericValueOutOfRange                    Code = "22003"
	CodeSequenceGeneratorLimitExceeded            Code = "2200H"
	CodeStringDataLengthMismatch                  Code = "22026"
	CodeStringDataRightTruncationDataException    Code = "22001"
	CodeSubstringError                            Code = "22011"
	CodeTrimError                                 Code = "22027"
	CodeUnterminatedCString                       Code = "22024"
	CodeZeroLengthCharacterString                 Code = "2200F"
	CodeFloatingPointException                    Code = "22P01"
	CodeInvalidTextRepresentation                 Code = "22P02"
	CodeInvalidBinaryRepresentation               Code = "22P03"
	CodeBadCopyFileFormat                         Code = "22P04"
	CodeUntranslatableCharacter                   Code = "22P05"
	CodeNotAnXMLDocument                          Code = "2200L"
	CodeInvalidXMLDocument                        Code = "2200M"
	CodeInvalidXMLContent                         Code = "2200N"
	CodeInvalidXMLComment                         Code = "2200S"
	CodeInvalidXMLProcessingInstruction           Code = "2200T"
	CodeDuplicateJSONObjectKeyValue               Code = "22030"
	CodeInvalidArgumentForSQLJSONDatetimeFunction Code = "22031"
	CodeInvalidJSONText                           Code = "22032"
	CodeInvalidSQLJSONSubscript                   Code = "22033"
	CodeMoreThanOneSQLJSONItem                    Code = "22034"
	CodeNoSQLJSONItem                             Code = "22035"
	CodeNonNumericSQLJSONItem                     Code = "22036"
	CodeNonUniqueKeysInAJSONObject                Code = "22037"
	CodeSingletonSQLJSONItemRequired              Code = "22038"
	CodeSQLJSONArrayNotFound                      Code = "22039"
	CodeSQLJSONMemberNotFound                     Code = "2203A"
	CodeSQLJSONNumberNotFound                     Code = "2203B"
	CodeSQLJSONObjectNotFound                     Code = "2203C"
	CodeTooManyJSONArrayElements                  Code = "2203D"
	CodeTooManyJSONObjectMembers                  Code = "2203E"
	CodeSQLJSONScalarRequired                     Code = "2203F"
	CodeSQLJSONItemCannotBeCastToTargetType       Code = "2203G"

	// Class 23 — Integrity Constraint Violation
	CodeIntegrityConstraintViolation Code = "23000"
	CodeRestrictViolation            Code = "23001"
	CodeNotNullViolation             Code = "23502"
	CodeForeignKeyViolation          Code = "23503"
	CodeUniqueViolation              Code = "23505"
	CodeCheckViolation               Code = "23514"
	CodeExclusionViolation           Code = "23P01"

	// Class 24 — Invalid Cursor State
	CodeInvalidCursorState Code = "24000"

	// Class 25 — Invalid Transaction State
	CodeInvalidTransactionState                         Code = "25000"
	CodeActiveSQLTransaction                            Code = "25001"
	CodeBranchTransactionAlreadyActive                  Code = "25002"
	CodeHeldCursorRequiresSameIsolationLevel            Code = "25008"
	CodeInappropriateAccessModeForBranchTransaction     Code = "25003"
	CodeInappropriateIsolationLevelForBranchTransaction Code = "25004"
	CodeNoActiveSQLTransactionForBranchTransaction      Code = "25005"
	CodeReadOnlySQLTransaction                          Code = "25006"
	CodeSchemaAndDataStatementMixingNotSupported        Code = "25007"
	CodeNoActiveSQLTransaction                          Code = "25P01"
	CodeInFailedSQLTransaction                          Code = "25P02"
	CodeIdleInTransactionSessionTimeout                 Code = "25P03"

	// Class 26 — Invalid SQL Statement Name
	CodeInvalidSQLStatementName Code = "26000"

	// Class 27 — Triggered Data Change Violation
	CodeTriggeredDataChangeViolation Code = "27000"

	// Class 28 — Invalid Authorization Specification
	CodeInvalidAuthorizationSpecification Code = "28000"
	CodeInvalidPassword                   Code = "28P01"

	// Class 2B — Dependent Privilege Descriptors Still Exist
	CodeDependentPrivilegeDescriptorsStillExist Code = "2B000"
	CodeDependentObjectsStillExist              Code = "2BP01"

	// Class 2D — Invalid Transaction Termination
	CodeInvalidTransactionTermination Code = "2D000"

	// Class 2F — SQL Routine Exception
	CodeSQLRoutineException                                Code = "2F000"
	CodeFunctionExecutedNoReturnStatement                  Code = "2F005"
	CodeModifyingSQLDataNotPermittedSQLRoutineException    Code = "2F002"
	CodeProhibitedSQLStatementAttemptedSQLRoutineException Code = "2F003"
	CodeReadingSQLDataNotPermittedSQLRoutineException      Code = "2F004"

	// Class 34 — Invalid Cursor Name
	CodeInvalidCursorName Code = "34000"

	// Class 38 — External Routine Exception
	CodeExternalRoutineException                                Code = "38000"
	CodeContainingSQLNotPermitted                               Code = "38001"
	CodeModifyingSQLDataNotPermittedExternalRoutineException    Code = "38002"
	CodeProhibitedSQLStatementAttemptedExternalRoutineException Code = "38003"
	CodeReadingSQLDataNotPermittedExternalRoutineException      Code = "38004"

	// Class 39 — External Routine Invocation Exception
	CodeExternalRoutineInvocationException                    Code = "39000"
	CodeInvalidSQLstateReturned                               Code = "39001"
	CodeNullValueNotAllowedExternalRoutineInvocationException Code = "39004"
	CodeTriggerProtocolViolated                               Code = "39P01"
	CodeSRFProtocolViolated                                   Code = "39P02"
	CodeEventTriggerProtocolViolated                          Code = "39P03"

	// Class 3B — Savepoint Exception
	CodeSavepointException            Code = "3B000"
	CodeInvalidSavepointSpecification Code = "3B001"

	// Class 3D — Invalid Catalog Name
	CodeInvalidCatalogName Code = "3D000"

	// Class 3F — Invalid Schema Name
	CodeInvalidSchemaName Code = "3F000"

	// Class 40 — Transaction Rollback
	CodeTransactionRollback                     Code = "40000"
	CodeTransactionIntegrityConstraintViolation Code = "40002"
	CodeSerializationFailure                    Code = "40001"
	CodeStatementCompletionUnknown              Code = "40003"
	CodeDeadlockDetected                        Code = "40P01"

	// Class 42 — Syntax Error or Access Rule Violation
	CodeSyntaxErrorOrAccessRuleViolation   Code = "42000"
	CodeSyntaxError                        Code = "42601"
	CodeInsufficientPrivilege              Code = "42501"
	CodeCannotCoerce                       Code = "42846"
	CodeGroupingError                      Code = "42803"
	CodeWindowingError                     Code = "42P20"
	CodeInvalidRecursion                   Code = "42P19"
	CodeInvalidForeignKey                  Code = "42830"
	CodeInvalidName                        Code = "42602"
	CodeNameTooLong                        Code = "42622"
	CodeReservedName                       Code = "42939"
	CodeDatatypeMismatch                   Code = "42804"
	CodeIndeterminateDatatype              Code = "42P18"
	CodeCollationMismatch                  Code = "42P21"
	CodeIndeterminateCollation             Code = "42P22"
	CodeWrongObjectType                    Code = "42809"
	CodeGeneratedAlways                    Code = "428C9"
	CodeUndefinedColumn                    Code = "42703"
	CodeUndefinedFunction                  Code = "42883"
	CodeUndefinedTable                     Code = "42P01"
	CodeUndefinedParameter                 Code = "42P02"
	CodeUndefinedObject                    Code = "42704"
	CodeDuplicateColumn                    Code = "42701"
	CodeDuplicateCursor                    Code = "42P03"
	CodeDuplicateDatabase                  Code = "42P04"
	CodeDuplicateFunction                  Code = "42723"
	CodeDuplicatePreparedStatement         Code = "42P05"
	CodeDuplicateSchema                    Code = "42P06"
	CodeDuplicateTable                     Code = "42P07"
	CodeDuplicateAlias                     Code = "42712"
	CodeDuplicateObject                    Code = "42710"
	CodeAmbiguousColumn                    Code = "42702"
	CodeAmbiguousFunction                  Code = "42725"
	CodeAmbiguousParameter                 Code = "42P08"
	CodeAmbiguousAlias                     Code = "42P09"
	CodeInvalidColumnReference             Code = "42P10"
	CodeInvalidColumnDefinition            Code = "42611"
	CodeInvalidCursorDefinition            Code = "42P11"
	CodeInvalidDatabaseDefinition          Code = "42P12"
	CodeInvalidFunctionDefinition          Code = "42P13"
	CodeInvalidPreparedStatementDefinition Code = "42P14"
	CodeInvalidSchemaDefinition            Code = "42P15"
	CodeInvalidTableDefinition             Code = "42P16"
	CodeInvalidObjectDefinition            Code = "42P17"

	// Class 44 — WITH CHECK OPTION Violation
	CodeWithCheckOptionViolation Code = "44000"

	// Class 53 — Insufficient Resources
	CodeInsufficientResources      Code = "53000"
	CodeDiskFull                   Code = "53100"
	CodeOutOfMemory                Code = "53200"
	CodeTooManyConnections         Code = "53300"
	CodeConfigurationLimitExceeded Code = "53400"

	// Class 54 — Program Limit Exceeded
	CodeProgramLimitExceeded Code = "54000"
	CodeStatementTooComplex  Code = "54001"
	CodeTooManyColumns       Code = "54011"
	CodeTooManyArguments     Code = "54023"

	// Class 55 — Object Not In Prerequisite State
	CodeObjectNotInPrerequisiteState Code = "55000"
	CodeObjectInUse                  Code = "55006"
	CodeCantChangeRuntimeParam       Code = "55P02"
	CodeLockNotAvailable             Code = "55P03"
	CodeUnsafeNewEnumValueUsage      Code = "55P04"

	// Class 57 — Operator Intervention
	CodeOperatorIntervention Code = "57000"
	CodeQueryCanceled        Code = "57014"
	CodeAdminShutdown        Code = "57P01"
	CodeCrashShutdown        Code = "57P02"
	CodeCannotConnectNow     Code = "57P03"
	CodeDatabaseDropped      Code = "57P04"
	CodeIdleSessionTimeout   Code = "57P05"

	// Class 58 — System Error (errors external to PostgreSQL itself)
	CodeSystemError   Code = "58000"
	CodeIOError       Code = "58030"
	CodeUndefinedFile Code = "58P01"
	CodeDuplicateFile Code = "58P02"

	// Class 72 — Snapshot Failure
	CodeSnapshotTooOld Code = "72000"

	// Class F0 — Configuration File Error
	CodeConfigFileError Code = "F0000"
	CodeLockFileExists  Code = "F0001"

	// Class HV — Foreign Data Wrapper Error (SQL/MED)
	CodeFDWError                             Code = "HV000"
	CodeFDWColumnNameNotFound                Code = "HV005"
	CodeFDWDynamicParameterValueNeeded       Code = "HV002"
	CodeFDWFunctionSequenceError             Code = "HV010"
	CodeFDWInconsistentDescriptorInformation Code = "HV021"
	CodeFDWInvalidAttributeValue             Code = "HV024"
	CodeFDWInvalidColumnName                 Code = "HV007"
	CodeFDWInvalidColumnNumber               Code = "HV008"
	CodeFDWInvalidDataType                   Code = "HV004"
	CodeFDWInvalidDataTypeDescriptors        Code = "HV006"
	CodeFDWInvalidDescriptorFieldIdentifier  Code = "HV091"
	CodeFDWInvalidHandle                     Code = "HV00B"
	CodeFDWInvalidOptionIndex                Code = "HV00C"
	CodeFDWInvalidOptionName                 Code = "HV00D"
	CodeFDWInvalidStringLengthOrBufferLength Code = "HV090"
	CodeFDWInvalidStringFormat               Code = "HV00A"
	CodeFDWInvalidUseOfNullPointer           Code = "HV009"
	CodeFDWTooManyHandles                    Code = "HV014"
	CodeFDWOutOfMemory                       Code = "HV001"
	CodeFDWNoSchemas                         Code = "HV00P"
	CodeFDWOptionNameNotFound                Code = "HV00J"
	CodeFDWReplyHandle                       Code = "HV00K"
	CodeFDWSchemaNotFound                    Code = "HV00Q"
	CodeFDWTableNotFound                     Code = "HV00R"
	CodeFDWUnableToCreateExecution           Code = "HV00L"
	CodeFDWUnableToCreateReply               Code = "HV00M"
	CodeFDWUnableToEstablishConnection       Code = "HV00N"

	// Class P0 — PL/pgSQL Error
	CodePLpgSQLError   Code = "P0000"
	CodeRaiseException Code = "P0001"
	CodeNoDataFound    Code = "P0002"
	CodeTooManyRows    Code = "P0003"
	CodeAssertFailure  Code = "P0004"

	// Class XX — Internal Error
	CodeInternalError  Code = "XX000"
	CodeDataCorrupted  Code = "XX001"
	CodeIndexCorrupted Code = "XX002"
)

// IsSuccessfulCompletion asserts the error code class is Class 00 — Successful Completion
func IsSuccessfulCompletion(code Code) bool {
	switch code {
	case CodeSuccessfulCompletion:
		return true
	}
	return false
}

// IsWarning asserts the error code class is Class 01 — Warning
func IsWarning(code Code) bool {
	switch code {
	case CodeWarning, CodeDynamicResultSetsReturned, CodeImplicitZeroBitPadding, CodeNullValueEliminatedInSetFunction, CodePrivilegeNotGranted, CodePrivilegeNotRevoked, CodeStringDataRightTruncationWarning, CodeDeprecatedFeature:
		return true
	}
	return false
}

// IsNoData asserts the error code class is Class 02 — No Data (this is also a warning class per the SQL standard)
func IsNoData(code Code) bool {
	switch code {
	case CodeNoData, CodeNoAdditionalDynamicResultSetsReturned:
		return true
	}
	return false
}

// IsSQLStatementNotYetComplete asserts the error code class is Class 03 — SQL Statement Not Yet Complete
func IsSQLStatementNotYetComplete(code Code) bool {
	switch code {
	case CodeSQLStatementNotYetComplete:
		return true
	}
	return false
}

// IsConnectionException asserts the error code class is Class 08 — Connection Exception
func IsConnectionException(code Code) bool {
	switch code {
	case CodeConnectionException, CodeConnectionDoesNotExist, CodeConnectionFailure, CodeSQLClientUnableToEstablishSQLConnection, CodeSQLServerRejectedEstablishmentOfSQLConnection, CodeTransactionResolutionUnknown, CodeProtocolViolation:
		return true
	}
	return false
}

// IsTriggeredActionException asserts the error code class is Class 09 — Triggered Action Exception
func IsTriggeredActionException(code Code) bool {
	switch code {
	case CodeTriggeredActionException:
		return true
	}
	return false
}

// IsFeatureNotSupported asserts the error code class is Class 0A — Feature Not Supported
func IsFeatureNotSupported(code Code) bool {
	switch code {
	case CodeFeatureNotSupported:
		return true
	}
	return false
}

// IsInvalidTransactionInitiation asserts the error code class is Class 0B — Invalid Transaction Initiation
func IsInvalidTransactionInitiation(code Code) bool {
	switch code {
	case CodeInvalidTransactionInitiation:
		return true
	}
	return false
}

// IsLocatorException asserts the error code class is Class 0F — Locator Exception
func IsLocatorException(code Code) bool {
	switch code {
	case CodeLocatorException, CodeInvalidLocatorSpecification:
		return true
	}
	return false
}

// IsInvalidGrantor asserts the error code class is Class 0L — Invalid Grantor
func IsInvalidGrantor(code Code) bool {
	switch code {
	case CodeInvalidGrantor, CodeInvalidGrantOperation:
		return true
	}
	return false
}

// IsInvalidRoleSpecification asserts the error code class is Class 0P — Invalid Role Specification
func IsInvalidRoleSpecification(code Code) bool {
	switch code {
	case CodeInvalidRoleSpecification:
		return true
	}
	return false
}

// IsDiagnosticsException asserts the error code class is Class 0Z — Diagnostics Exception
func IsDiagnosticsException(code Code) bool {
	switch code {
	case CodeDiagnosticsException, CodeStackedDiagnosticsAccessedWithoutActiveHandler:
		return true
	}
	return false
}

// IsCaseNotFound asserts the error code class is Class 20 — Case Not Found
func IsCaseNotFound(code Code) bool {
	switch code {
	case CodeCaseNotFound:
		return true
	}
	return false
}

// IsCardinalityViolation asserts the error code class is Class 21 — Cardinality Violation
func IsCardinalityViolation(code Code) bool {
	switch code {
	case CodeCardinalityViolation:
		return true
	}
	return false
}

// IsDataException asserts the error code class is Class 22 — Data Exception
func IsDataException(code Code) bool {
	switch code {
	case CodeDataException, CodeArraySubscriptError, CodeCharacterNotInRepertoire, CodeDatetimeFieldOverflow, CodeDivisionByZero, CodeErrorInAssignment, CodeEscapeCharacterConflict, CodeIndicatorOverflow, CodeIntervalFieldOverflow, CodeInvalidArgumentForLogarithm, CodeInvalidArgumentForNtileFunction, CodeInvalidArgumentForNthValueFunction, CodeInvalidArgumentForPowerFunction, CodeInvalidArgumentForWidthBucketFunction, CodeInvalidCharacterValueForCast, CodeInvalidDatetimeFormat, CodeInvalidEscapeCharacter, CodeInvalidEscapeOctet, CodeInvalidEscapeSequence, CodeNonstandardUseOfEscapeCharacter, CodeInvalidIndicatorParameterValue, CodeInvalidParameterValue, CodeInvalidPrecedingOrFollowingSize, CodeInvalidRegularExpression, CodeInvalidRowCountInLimitClause, CodeInvalidRowCountInResultOffsetClause, CodeInvalidTablesampleArgument, CodeInvalidTablesampleRepeat, CodeInvalidTimeZoneDisplacementValue, CodeInvalidUseOfEscapeCharacter, CodeMostSpecificTypeMismatch, CodeNullValueNotAllowedDataException, CodeNullValueNoIndicatorParameter, CodeNumericValueOutOfRange, CodeSequenceGeneratorLimitExceeded, CodeStringDataLengthMismatch, CodeStringDataRightTruncationDataException, CodeSubstringError, CodeTrimError, CodeUnterminatedCString, CodeZeroLengthCharacterString, CodeFloatingPointException, CodeInvalidTextRepresentation, CodeInvalidBinaryRepresentation, CodeBadCopyFileFormat, CodeUntranslatableCharacter, CodeNotAnXMLDocument, CodeInvalidXMLDocument, CodeInvalidXMLContent, CodeInvalidXMLComment, CodeInvalidXMLProcessingInstruction, CodeDuplicateJSONObjectKeyValue, CodeInvalidArgumentForSQLJSONDatetimeFunction, CodeInvalidJSONText, CodeInvalidSQLJSONSubscript, CodeMoreThanOneSQLJSONItem, CodeNoSQLJSONItem, CodeNonNumericSQLJSONItem, CodeNonUniqueKeysInAJSONObject, CodeSingletonSQLJSONItemRequired, CodeSQLJSONArrayNotFound, CodeSQLJSONMemberNotFound, CodeSQLJSONNumberNotFound, CodeSQLJSONObjectNotFound, CodeTooManyJSONArrayElements, CodeTooManyJSONObjectMembers, CodeSQLJSONScalarRequired, CodeSQLJSONItemCannotBeCastToTargetType:
		return true
	}
	return false
}

// IsIntegrityConstraintViolation asserts the error code class is Class 23 — Integrity Constraint Violation
func IsIntegrityConstraintViolation(code Code) bool {
	switch code {
	case CodeIntegrityConstraintViolation, CodeRestrictViolation, CodeNotNullViolation, CodeForeignKeyViolation, CodeUniqueViolation, CodeCheckViolation, CodeExclusionViolation:
		return true
	}
	return false
}

// IsInvalidCursorState asserts the error code class is Class 24 — Invalid Cursor State
func IsInvalidCursorState(code Code) bool {
	switch code {
	case CodeInvalidCursorState:
		return true
	}
	return false
}

// IsInvalidTransactionState asserts the error code class is Class 25 — Invalid Transaction State
func IsInvalidTransactionState(code Code) bool {
	switch code {
	case CodeInvalidTransactionState, CodeActiveSQLTransaction, CodeBranchTransactionAlreadyActive, CodeHeldCursorRequiresSameIsolationLevel, CodeInappropriateAccessModeForBranchTransaction, CodeInappropriateIsolationLevelForBranchTransaction, CodeNoActiveSQLTransactionForBranchTransaction, CodeReadOnlySQLTransaction, CodeSchemaAndDataStatementMixingNotSupported, CodeNoActiveSQLTransaction, CodeInFailedSQLTransaction, CodeIdleInTransactionSessionTimeout:
		return true
	}
	return false
}

// IsInvalidSQLStatementName asserts the error code class is Class 26 — Invalid SQL Statement Name
func IsInvalidSQLStatementName(code Code) bool {
	switch code {
	case CodeInvalidSQLStatementName:
		return true
	}
	return false
}

// IsTriggeredDataChangeViolation asserts the error code class is Class 27 — Triggered Data Change Violation
func IsTriggeredDataChangeViolation(code Code) bool {
	switch code {
	case CodeTriggeredDataChangeViolation:
		return true
	}
	return false
}

// IsInvalidAuthorizationSpecification asserts the error code class is Class 28 — Invalid Authorization Specification
func IsInvalidAuthorizationSpecification(code Code) bool {
	switch code {
	case CodeInvalidAuthorizationSpecification, CodeInvalidPassword:
		return true
	}
	return false
}

// IsDependentPrivilegeDescriptorsStillExist asserts the error code class is Class 2B — Dependent Privilege Descriptors Still Exist
func IsDependentPrivilegeDescriptorsStillExist(code Code) bool {
	switch code {
	case CodeDependentPrivilegeDescriptorsStillExist, CodeDependentObjectsStillExist:
		return true
	}
	return false
}

// IsInvalidTransactionTermination asserts the error code class is Class 2D — Invalid Transaction Termination
func IsInvalidTransactionTermination(code Code) bool {
	switch code {
	case CodeInvalidTransactionTermination:
		return true
	}
	return false
}

// IsSQLRoutineException asserts the error code class is Class 2F — SQL Routine Exception
func IsSQLRoutineException(code Code) bool {
	switch code {
	case CodeSQLRoutineException, CodeFunctionExecutedNoReturnStatement, CodeModifyingSQLDataNotPermittedSQLRoutineException, CodeProhibitedSQLStatementAttemptedSQLRoutineException, CodeReadingSQLDataNotPermittedSQLRoutineException:
		return true
	}
	return false
}

// IsInvalidCursorName asserts the error code class is Class 34 — Invalid Cursor Name
func IsInvalidCursorName(code Code) bool {
	switch code {
	case CodeInvalidCursorName:
		return true
	}
	return false
}

// IsExternalRoutineException asserts the error code class is Class 38 — External Routine Exception
func IsExternalRoutineException(code Code) bool {
	switch code {
	case CodeExternalRoutineException, CodeContainingSQLNotPermitted, CodeModifyingSQLDataNotPermittedExternalRoutineException, CodeProhibitedSQLStatementAttemptedExternalRoutineException, CodeReadingSQLDataNotPermittedExternalRoutineException:
		return true
	}
	return false
}

// IsExternalRoutineInvocationException asserts the error code class is Class 39 — External Routine Invocation Exception
func IsExternalRoutineInvocationException(code Code) bool {
	switch code {
	case CodeExternalRoutineInvocationException, CodeInvalidSQLstateReturned, CodeNullValueNotAllowedExternalRoutineInvocationException, CodeTriggerProtocolViolated, CodeSRFProtocolViolated, CodeEventTriggerProtocolViolated:
		return true
	}
	return false
}

// IsSavepointException asserts the error code class is Class 3B — Savepoint Exception
func IsSavepointException(code Code) bool {
	switch code {
	case CodeSavepointException, CodeInvalidSavepointSpecification:
		return true
	}
	return false
}

// IsInvalidCatalogName asserts the error code class is Class 3D — Invalid Catalog Name
func IsInvalidCatalogName(code Code) bool {
	switch code {
	case CodeInvalidCatalogName:
		return true
	}
	return false
}

// IsInvalidSchemaName asserts the error code class is Class 3F — Invalid Schema Name
func IsInvalidSchemaName(code Code) bool {
	switch code {
	case CodeInvalidSchemaName:
		return true
	}
	return false
}

// IsTransactionRollback asserts the error code class is Class 40 — Transaction Rollback
func IsTransactionRollback(code Code) bool {
	switch code {
	case CodeTransactionRollback, CodeTransactionIntegrityConstraintViolation, CodeSerializationFailure, CodeStatementCompletionUnknown, CodeDeadlockDetected:
		return true
	}
	return false
}

// IsSyntaxErrororAccessRuleViolation asserts the error code class is Class 42 — Syntax Error or Access Rule Violation
func IsSyntaxErrororAccessRuleViolation(code Code) bool {
	switch code {
	case CodeSyntaxErrorOrAccessRuleViolation, CodeSyntaxError, CodeInsufficientPrivilege, CodeCannotCoerce, CodeGroupingError, CodeWindowingError, CodeInvalidRecursion, CodeInvalidForeignKey, CodeInvalidName, CodeNameTooLong, CodeReservedName, CodeDatatypeMismatch, CodeIndeterminateDatatype, CodeCollationMismatch, CodeIndeterminateCollation, CodeWrongObjectType, CodeGeneratedAlways, CodeUndefinedColumn, CodeUndefinedFunction, CodeUndefinedTable, CodeUndefinedParameter, CodeUndefinedObject, CodeDuplicateColumn, CodeDuplicateCursor, CodeDuplicateDatabase, CodeDuplicateFunction, CodeDuplicatePreparedStatement, CodeDuplicateSchema, CodeDuplicateTable, CodeDuplicateAlias, CodeDuplicateObject, CodeAmbiguousColumn, CodeAmbiguousFunction, CodeAmbiguousParameter, CodeAmbiguousAlias, CodeInvalidColumnReference, CodeInvalidColumnDefinition, CodeInvalidCursorDefinition, CodeInvalidDatabaseDefinition, CodeInvalidFunctionDefinition, CodeInvalidPreparedStatementDefinition, CodeInvalidSchemaDefinition, CodeInvalidTableDefinition, CodeInvalidObjectDefinition:
		return true
	}
	return false
}

// IsWithCheckOptionViolation asserts the error code class is Class 44 — WITH CHECK OPTION Violation
func IsWithCheckOptionViolation(code Code) bool {
	switch code {
	case CodeWithCheckOptionViolation:
		return true
	}
	return false
}

// IsInsufficientResources asserts the error code class is Class 53 — Insufficient Resources
func IsInsufficientResources(code Code) bool {
	switch code {
	case CodeInsufficientResources, CodeDiskFull, CodeOutOfMemory, CodeTooManyConnections, CodeConfigurationLimitExceeded:
		return true
	}
	return false
}

// IsProgramLimitExceeded asserts the error code class is Class 54 — Program Limit Exceeded
func IsProgramLimitExceeded(code Code) bool {
	switch code {
	case CodeProgramLimitExceeded, CodeStatementTooComplex, CodeTooManyColumns, CodeTooManyArguments:
		return true
	}
	return false
}

// IsObjectNotInPrerequisiteState asserts the error code class is Class 55 — Object Not In Prerequisite State
func IsObjectNotInPrerequisiteState(code Code) bool {
	switch code {
	case CodeObjectNotInPrerequisiteState, CodeObjectInUse, CodeCantChangeRuntimeParam, CodeLockNotAvailable, CodeUnsafeNewEnumValueUsage:
		return true
	}
	return false
}

// IsOperatorIntervention asserts the error code class is Class 57 — Operator Intervention
func IsOperatorIntervention(code Code) bool {
	switch code {
	case CodeOperatorIntervention, CodeQueryCanceled, CodeAdminShutdown, CodeCrashShutdown, CodeCannotConnectNow, CodeDatabaseDropped, CodeIdleSessionTimeout:
		return true
	}
	return false
}

// IsSystemError asserts the error code class is Class 58 — System Error (errors external to PostgreSQL itself)
func IsSystemError(code Code) bool {
	switch code {
	case CodeSystemError, CodeIOError, CodeUndefinedFile, CodeDuplicateFile:
		return true
	}
	return false
}

// IsSnapshotFailure asserts the error code class is Class 72 — Snapshot Failure
func IsSnapshotFailure(code Code) bool {
	switch code {
	case CodeSnapshotTooOld:
		return true
	}
	return false
}

// IsConfigurationFileError asserts the error code class is Class F0 — Configuration File Error
func IsConfigurationFileError(code Code) bool {
	switch code {
	case CodeConfigFileError, CodeLockFileExists:
		return true
	}
	return false
}

// IsForeignDataWrapperError asserts the error code class is Class HV — Foreign Data Wrapper Error (SQL/MED)
func IsForeignDataWrapperError(code Code) bool {
	switch code {
	case CodeFDWError, CodeFDWColumnNameNotFound, CodeFDWDynamicParameterValueNeeded, CodeFDWFunctionSequenceError, CodeFDWInconsistentDescriptorInformation, CodeFDWInvalidAttributeValue, CodeFDWInvalidColumnName, CodeFDWInvalidColumnNumber, CodeFDWInvalidDataType, CodeFDWInvalidDataTypeDescriptors, CodeFDWInvalidDescriptorFieldIdentifier, CodeFDWInvalidHandle, CodeFDWInvalidOptionIndex, CodeFDWInvalidOptionName, CodeFDWInvalidStringLengthOrBufferLength, CodeFDWInvalidStringFormat, CodeFDWInvalidUseOfNullPointer, CodeFDWTooManyHandles, CodeFDWOutOfMemory, CodeFDWNoSchemas, CodeFDWOptionNameNotFound, CodeFDWReplyHandle, CodeFDWSchemaNotFound, CodeFDWTableNotFound, CodeFDWUnableToCreateExecution, CodeFDWUnableToCreateReply, CodeFDWUnableToEstablishConnection:
		return true
	}
	return false
}

// IsPLpgSQLError asserts the error code class is Class P0 — PL/pgSQL Error
func IsPLpgSQLError(code Code) bool {
	switch code {
	case CodePLpgSQLError, CodeRaiseException, CodeNoDataFound, CodeTooManyRows, CodeAssertFailure:
		return true
	}
	return false
}

// IsInternalError asserts the error code class is Class XX — Internal Error
func IsInternalError(code Code) bool {
	switch code {
	case CodeInternalError, CodeDataCorrupted, CodeIndexCorrupted:
		return true
	}
	return false
}

// Name returns the string name for a given PostgreSQL error code.
// Returns an empty string if the error code is not recognized.
func Name(code Code) string {
	switch code {
	case "00000":
		return "SuccessfulCompletion"
	case "01000":
		return "Warning"
	case "0100C":
		return "DynamicResultSetsReturned"
	case "01008":
		return "ImplicitZeroBitPadding"
	case "01003":
		return "NullValueEliminatedInSetFunction"
	case "01007":
		return "PrivilegeNotGranted"
	case "01006":
		return "PrivilegeNotRevoked"
	case "01004":
		return "StringDataRightTruncationWarning"
	case "01P01":
		return "DeprecatedFeature"
	case "02000":
		return "NoData"
	case "02001":
		return "NoAdditionalDynamicResultSetsReturned"
	case "03000":
		return "SQLStatementNotYetComplete"
	case "08000":
		return "ConnectionException"
	case "08003":
		return "ConnectionDoesNotExist"
	case "08006":
		return "ConnectionFailure"
	case "08001":
		return "SQLClientUnableToEstablishSQLConnection"
	case "08004":
		return "SQLServerRejectedEstablishmentOfSQLConnection"
	case "08007":
		return "TransactionResolutionUnknown"
	case "08P01":
		return "ProtocolViolation"
	case "09000":
		return "TriggeredActionException"
	case "0A000":
		return "FeatureNotSupported"
	case "0B000":
		return "InvalidTransactionInitiation"
	case "0F000":
		return "LocatorException"
	case "0F001":
		return "InvalidLocatorSpecification"
	case "0L000":
		return "InvalidGrantor"
	case "0LP01":
		return "InvalidGrantOperation"
	case "0P000":
		return "InvalidRoleSpecification"
	case "0Z000":
		return "DiagnosticsException"
	case "0Z002":
		return "StackedDiagnosticsAccessedWithoutActiveHandler"
	case "20000":
		return "CaseNotFound"
	case "21000":
		return "CardinalityViolation"
	case "22000":
		return "DataException"
	case "2202E":
		return "ArraySubscriptError"
	case "22021":
		return "CharacterNotInRepertoire"
	case "22008":
		return "DatetimeFieldOverflow"
	case "22012":
		return "DivisionByZero"
	case "22005":
		return "ErrorInAssignment"
	case "2200B":
		return "EscapeCharacterConflict"
	case "22022":
		return "IndicatorOverflow"
	case "22015":
		return "IntervalFieldOverflow"
	case "2201E":
		return "InvalidArgumentForLogarithm"
	case "22014":
		return "InvalidArgumentForNtileFunction"
	case "22016":
		return "InvalidArgumentForNthValueFunction"
	case "2201F":
		return "InvalidArgumentForPowerFunction"
	case "2201G":
		return "InvalidArgumentForWidthBucketFunction"
	case "22018":
		return "InvalidCharacterValueForCast"
	case "22007":
		return "InvalidDatetimeFormat"
	case "22019":
		return "InvalidEscapeCharacter"
	case "2200D":
		return "InvalidEscapeOctet"
	case "22025":
		return "InvalidEscapeSequence"
	case "22P06":
		return "NonstandardUseOfEscapeCharacter"
	case "22010":
		return "InvalidIndicatorParameterValue"
	case "22023":
		return "InvalidParameterValue"
	case "22013":
		return "InvalidPrecedingOrFollowingSize"
	case "2201B":
		return "InvalidRegularExpression"
	case "2201W":
		return "InvalidRowCountInLimitClause"
	case "2201X":
		return "InvalidRowCountInResultOffsetClause"
	case "2202H":
		return "InvalidTablesampleArgument"
	case "2202G":
		return "InvalidTablesampleRepeat"
	case "22009":
		return "InvalidTimeZoneDisplacementValue"
	case "2200C":
		return "InvalidUseOfEscapeCharacter"
	case "2200G":
		return "MostSpecificTypeMismatch"
	case "22004":
		return "NullValueNotAllowedDataException"
	case "22002":
		return "NullValueNoIndicatorParameter"
	case "22003":
		return "NumericValueOutOfRange"
	case "2200H":
		return "SequenceGeneratorLimitExceeded"
	case "22026":
		return "StringDataLengthMismatch"
	case "22001":
		return "StringDataRightTruncationDataException"
	case "22011":
		return "SubstringError"
	case "22027":
		return "TrimError"
	case "22024":
		return "UnterminatedCString"
	case "2200F":
		return "ZeroLengthCharacterString"
	case "22P01":
		return "FloatingPointException"
	case "22P02":
		return "InvalidTextRepresentation"
	case "22P03":
		return "InvalidBinaryRepresentation"
	case "22P04":
		return "BadCopyFileFormat"
	case "22P05":
		return "UntranslatableCharacter"
	case "2200L":
		return "NotAnXMLDocument"
	case "2200M":
		return "InvalidXMLDocument"
	case "2200N":
		return "InvalidXMLContent"
	case "2200S":
		return "InvalidXMLComment"
	case "2200T":
		return "InvalidXMLProcessingInstruction"
	case "22030":
		return "DuplicateJSONObjectKeyValue"
	case "22031":
		return "InvalidArgumentForSQLJSONDatetimeFunction"
	case "22032":
		return "InvalidJSONText"
	case "22033":
		return "InvalidSQLJSONSubscript"
	case "22034":
		return "MoreThanOneSQLJSONItem"
	case "22035":
		return "NoSQLJSONItem"
	case "22036":
		return "NonNumericSQLJSONItem"
	case "22037":
		return "NonUniqueKeysInAJSONObject"
	case "22038":
		return "SingletonSQLJSONItemRequired"
	case "22039":
		return "SQLJSONArrayNotFound"
	case "2203A":
		return "SQLJSONMemberNotFound"
	case "2203B":
		return "SQLJSONNumberNotFound"
	case "2203C":
		return "SQLJSONObjectNotFound"
	case "2203D":
		return "TooManyJSONArrayElements"
	case "2203E":
		return "TooManyJSONObjectMembers"
	case "2203F":
		return "SQLJSONScalarRequired"
	case "2203G":
		return "SQLJSONItemCannotBeCastToTargetType"
	case "23000":
		return "IntegrityConstraintViolation"
	case "23001":
		return "RestrictViolation"
	case "23502":
		return "NotNullViolation"
	case "23503":
		return "ForeignKeyViolation"
	case "23505":
		return "UniqueViolation"
	case "23514":
		return "CheckViolation"
	case "23P01":
		return "ExclusionViolation"
	case "24000":
		return "InvalidCursorState"
	case "25000":
		return "InvalidTransactionState"
	case "25001":
		return "ActiveSQLTransaction"
	case "25002":
		return "BranchTransactionAlreadyActive"
	case "25008":
		return "HeldCursorRequiresSameIsolationLevel"
	case "25003":
		return "InappropriateAccessModeForBranchTransaction"
	case "25004":
		return "InappropriateIsolationLevelForBranchTransaction"
	case "25005":
		return "NoActiveSQLTransactionForBranchTransaction"
	case "25006":
		return "ReadOnlySQLTransaction"
	case "25007":
		return "SchemaAndDataStatementMixingNotSupported"
	case "25P01":
		return "NoActiveSQLTransaction"
	case "25P02":
		return "InFailedSQLTransaction"
	case "25P03":
		return "IdleInTransactionSessionTimeout"
	case "26000":
		return "InvalidSQLStatementName"
	case "27000":
		return "TriggeredDataChangeViolation"
	case "28000":
		return "InvalidAuthorizationSpecification"
	case "28P01":
		return "InvalidPassword"
	case "2B000":
		return "DependentPrivilegeDescriptorsStillExist"
	case "2BP01":
		return "DependentObjectsStillExist"
	case "2D000":
		return "InvalidTransactionTermination"
	case "2F000":
		return "SQLRoutineException"
	case "2F005":
		return "FunctionExecutedNoReturnStatement"
	case "2F002":
		return "ModifyingSQLDataNotPermittedSQLRoutineException"
	case "2F003":
		return "ProhibitedSQLStatementAttemptedSQLRoutineException"
	case "2F004":
		return "ReadingSQLDataNotPermittedSQLRoutineException"
	case "34000":
		return "InvalidCursorName"
	case "38000":
		return "ExternalRoutineException"
	case "38001":
		return "ContainingSQLNotPermitted"
	case "38002":
		return "ModifyingSQLDataNotPermittedExternalRoutineException"
	case "38003":
		return "ProhibitedSQLStatementAttemptedExternalRoutineException"
	case "38004":
		return "ReadingSQLDataNotPermittedExternalRoutineException"
	case "39000":
		return "ExternalRoutineInvocationException"
	case "39001":
		return "InvalidSQLstateReturned"
	case "39004":
		return "NullValueNotAllowedExternalRoutineInvocationException"
	case "39P01":
		return "TriggerProtocolViolated"
	case "39P02":
		return "SRFProtocolViolated"
	case "39P03":
		return "EventTriggerProtocolViolated"
	case "3B000":
		return "SavepointException"
	case "3B001":
		return "InvalidSavepointSpecification"
	case "3D000":
		return "InvalidCatalogName"
	case "3F000":
		return "InvalidSchemaName"
	case "40000":
		return "TransactionRollback"
	case "40002":
		return "TransactionIntegrityConstraintViolation"
	case "40001":
		return "SerializationFailure"
	case "40003":
		return "StatementCompletionUnknown"
	case "40P01":
		return "DeadlockDetected"
	case "42000":
		return "SyntaxErrorOrAccessRuleViolation"
	case "42601":
		return "SyntaxError"
	case "42501":
		return "InsufficientPrivilege"
	case "42846":
		return "CannotCoerce"
	case "42803":
		return "GroupingError"
	case "42P20":
		return "WindowingError"
	case "42P19":
		return "InvalidRecursion"
	case "42830":
		return "InvalidForeignKey"
	case "42602":
		return "InvalidName"
	case "42622":
		return "NameTooLong"
	case "42939":
		return "ReservedName"
	case "42804":
		return "DatatypeMismatch"
	case "42P18":
		return "IndeterminateDatatype"
	case "42P21":
		return "CollationMismatch"
	case "42P22":
		return "IndeterminateCollation"
	case "42809":
		return "WrongObjectType"
	case "428C9":
		return "GeneratedAlways"
	case "42703":
		return "UndefinedColumn"
	case "42883":
		return "UndefinedFunction"
	case "42P01":
		return "UndefinedTable"
	case "42P02":
		return "UndefinedParameter"
	case "42704":
		return "UndefinedObject"
	case "42701":
		return "DuplicateColumn"
	case "42P03":
		return "DuplicateCursor"
	case "42P04":
		return "DuplicateDatabase"
	case "42723":
		return "DuplicateFunction"
	case "42P05":
		return "DuplicatePreparedStatement"
	case "42P06":
		return "DuplicateSchema"
	case "42P07":
		return "DuplicateTable"
	case "42712":
		return "DuplicateAlias"
	case "42710":
		return "DuplicateObject"
	case "42702":
		return "AmbiguousColumn"
	case "42725":
		return "AmbiguousFunction"
	case "42P08":
		return "AmbiguousParameter"
	case "42P09":
		return "AmbiguousAlias"
	case "42P10":
		return "InvalidColumnReference"
	case "42611":
		return "InvalidColumnDefinition"
	case "42P11":
		return "InvalidCursorDefinition"
	case "42P12":
		return "InvalidDatabaseDefinition"
	case "42P13":
		return "InvalidFunctionDefinition"
	case "42P14":
		return "InvalidPreparedStatementDefinition"
	case "42P15":
		return "InvalidSchemaDefinition"
	case "42P16":
		return "InvalidTableDefinition"
	case "42P17":
		return "InvalidObjectDefinition"
	case "44000":
		return "WithCheckOptionViolation"
	case "53000":
		return "InsufficientResources"
	case "53100":
		return "DiskFull"
	case "53200":
		return "OutOfMemory"
	case "53300":
		return "TooManyConnections"
	case "53400":
		return "ConfigurationLimitExceeded"
	case "54000":
		return "ProgramLimitExceeded"
	case "54001":
		return "StatementTooComplex"
	case "54011":
		return "TooManyColumns"
	case "54023":
		return "TooManyArguments"
	case "55000":
		return "ObjectNotInPrerequisiteState"
	case "55006":
		return "ObjectInUse"
	case "55P02":
		return "CantChangeRuntimeParam"
	case "55P03":
		return "LockNotAvailable"
	case "55P04":
		return "UnsafeNewEnumValueUsage"
	case "57000":
		return "OperatorIntervention"
	case "57014":
		return "QueryCanceled"
	case "57P01":
		return "AdminShutdown"
	case "57P02":
		return "CrashShutdown"
	case "57P03":
		return "CannotConnectNow"
	case "57P04":
		return "DatabaseDropped"
	case "57P05":
		return "IdleSessionTimeout"
	case "58000":
		return "SystemError"
	case "58030":
		return "IOError"
	case "58P01":
		return "UndefinedFile"
	case "58P02":
		return "DuplicateFile"
	case "72000":
		return "SnapshotTooOld"
	case "F0000":
		return "ConfigFileError"
	case "F0001":
		return "LockFileExists"
	case "HV000":
		return "FDWError"
	case "HV005":
		return "FDWColumnNameNotFound"
	case "HV002":
		return "FDWDynamicParameterValueNeeded"
	case "HV010":
		return "FDWFunctionSequenceError"
	case "HV021":
		return "FDWInconsistentDescriptorInformation"
	case "HV024":
		return "FDWInvalidAttributeValue"
	case "HV007":
		return "FDWInvalidColumnName"
	case "HV008":
		return "FDWInvalidColumnNumber"
	case "HV004":
		return "FDWInvalidDataType"
	case "HV006":
		return "FDWInvalidDataTypeDescriptors"
	case "HV091":
		return "FDWInvalidDescriptorFieldIdentifier"
	case "HV00B":
		return "FDWInvalidHandle"
	case "HV00C":
		return "FDWInvalidOptionIndex"
	case "HV00D":
		return "FDWInvalidOptionName"
	case "HV090":
		return "FDWInvalidStringLengthOrBufferLength"
	case "HV00A":
		return "FDWInvalidStringFormat"
	case "HV009":
		return "FDWInvalidUseOfNullPointer"
	case "HV014":
		return "FDWTooManyHandles"
	case "HV001":
		return "FDWOutOfMemory"
	case "HV00P":
		return "FDWNoSchemas"
	case "HV00J":
		return "FDWOptionNameNotFound"
	case "HV00K":
		return "FDWReplyHandle"
	case "HV00Q":
		return "FDWSchemaNotFound"
	case "HV00R":
		return "FDWTableNotFound"
	case "HV00L":
		return "FDWUnableToCreateExecution"
	case "HV00M":
		return "FDWUnableToCreateReply"
	case "HV00N":
		return "FDWUnableToEstablishConnection"
	case "P0000":
		return "PLpgSQLError"
	case "P0001":
		return "RaiseException"
	case "P0002":
		return "NoDataFound"
	case "P0003":
		return "TooManyRows"
	case "P0004":
		return "AssertFailure"
	case "XX000":
		return "InternalError"
	case "XX001":
		return "DataCorrupted"
	case "XX002":
		return "IndexCorrupted"
	}
	return ""
}
