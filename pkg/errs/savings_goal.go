package errs

import "net/http"

// Error codes related to savings goals
var (
	ErrSavingsGoalIdInvalid               = NewNormalError(NormalSubcategorySavingsGoal, 0, http.StatusBadRequest, "savings goal id is invalid")
	ErrSavingsGoalNotFound                = NewNormalError(NormalSubcategorySavingsGoal, 1, http.StatusBadRequest, "savings goal not found")
	ErrSavingsGoalNameIsEmpty             = NewNormalError(NormalSubcategorySavingsGoal, 2, http.StatusBadRequest, "savings goal name is empty")
	ErrSavingsGoalNameAlreadyExists       = NewNormalError(NormalSubcategorySavingsGoal, 3, http.StatusBadRequest, "savings goal name already exists")
	ErrSavingsGoalTargetAmountInvalid     = NewNormalError(NormalSubcategorySavingsGoal, 4, http.StatusBadRequest, "savings goal target amount is invalid")
	ErrSavingsGoalCurrencyInvalid         = NewNormalError(NormalSubcategorySavingsGoal, 5, http.StatusBadRequest, "savings goal currency is invalid")
	ErrSavingsGoalAccountNotFound         = NewNormalError(NormalSubcategorySavingsGoal, 6, http.StatusBadRequest, "savings goal account not found")
	ErrSavingsGoalAccountCurrencyNotMatch = NewNormalError(NormalSubcategorySavingsGoal, 7, http.StatusBadRequest, "savings goal account currency does not match the goal currency")
	ErrSavingsGoalTransactionNotTransfer  = NewNormalError(NormalSubcategorySavingsGoal, 8, http.StatusBadRequest, "transaction linked to a savings goal must be a transfer")
	ErrSavingsGoalAccountNotInvolved      = NewNormalError(NormalSubcategorySavingsGoal, 9, http.StatusBadRequest, "savings goal account is not involved in the transaction")
	ErrSavingsGoalArchived                = NewNormalError(NormalSubcategorySavingsGoal, 10, http.StatusBadRequest, "savings goal is archived")
	ErrSavingsGoalTransactionNotFound     = NewNormalError(NormalSubcategorySavingsGoal, 11, http.StatusBadRequest, "savings goal transaction not found")
	ErrSavingsGoalTransactionNotLinked    = NewNormalError(NormalSubcategorySavingsGoal, 12, http.StatusBadRequest, "transaction is not linked to a savings goal")
	ErrSavingsGoalAccountAlreadyLinked    = NewNormalError(NormalSubcategorySavingsGoal, 13, http.StatusBadRequest, "another active savings goal already uses this account")
)
