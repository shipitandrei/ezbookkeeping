package services

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/mayswind/ezbookkeeping/pkg/models"
)

func TestGetTransactionContributionAmount_Income(t *testing.T) {
	transaction := &models.Transaction{
		Type:   models.TRANSACTION_DB_TYPE_INCOME,
		Amount: 50000,
	}

	assert.Equal(t, int64(50000), getTransactionContributionAmount(transaction))
}

func TestGetTransactionContributionAmount_Expense(t *testing.T) {
	transaction := &models.Transaction{
		Type:   models.TRANSACTION_DB_TYPE_EXPENSE,
		Amount: 50000,
	}

	assert.Equal(t, int64(-50000), getTransactionContributionAmount(transaction))
}

func TestGetTransactionContributionAmount_TransferOut(t *testing.T) {
	transaction := &models.Transaction{
		Type:   models.TRANSACTION_DB_TYPE_TRANSFER_OUT,
		Amount: 50000,
	}

	assert.Equal(t, int64(-50000), getTransactionContributionAmount(transaction))
}

func TestGetTransactionContributionAmount_TransferIn(t *testing.T) {
	transaction := &models.Transaction{
		Type:   models.TRANSACTION_DB_TYPE_TRANSFER_IN,
		Amount: 50000,
	}

	assert.Equal(t, int64(50000), getTransactionContributionAmount(transaction))
}

func TestGetTransactionContributionAmount_ModifyBalance(t *testing.T) {
	transaction := &models.Transaction{
		Type:   models.TRANSACTION_DB_TYPE_MODIFY_BALANCE,
		Amount: 50000,
	}

	assert.Equal(t, int64(0), getTransactionContributionAmount(transaction))
}

func TestAssignSavingsGoalToTransferLeg_Contribution(t *testing.T) {
	// contribution: transfer from checking account to goal account, the goal link moves to the related (transfer-in) leg
	transaction := &models.Transaction{
		Type:              models.TRANSACTION_DB_TYPE_TRANSFER_OUT,
		AccountId:         1001,
		RelatedAccountId:  1002,
		SavingsGoalId:     2001,
	}
	relatedTransaction := &models.Transaction{
		Type:         models.TRANSACTION_DB_TYPE_TRANSFER_IN,
		AccountId:    1002,
		SavingsGoalId: 0,
	}
	goal := &models.SavingsGoal{
		GoalId:    2001,
		AccountId: 1002,
	}

	AssignSavingsGoalToTransferLeg(transaction, relatedTransaction, goal)

	assert.Equal(t, int64(0), transaction.SavingsGoalId)
	assert.Equal(t, int64(2001), relatedTransaction.SavingsGoalId)
}

func TestAssignSavingsGoalToTransferLeg_Withdrawal(t *testing.T) {
	// withdrawal: transfer from goal account to checking account, the goal link stays on the primary (transfer-out) leg
	transaction := &models.Transaction{
		Type:              models.TRANSACTION_DB_TYPE_TRANSFER_OUT,
		AccountId:         1002,
		RelatedAccountId:  1001,
		SavingsGoalId:     2001,
	}
	relatedTransaction := &models.Transaction{
		Type:         models.TRANSACTION_DB_TYPE_TRANSFER_IN,
		AccountId:    1001,
		SavingsGoalId: 0,
	}
	goal := &models.SavingsGoal{
		GoalId:    2001,
		AccountId: 1002,
	}

	AssignSavingsGoalToTransferLeg(transaction, relatedTransaction, goal)

	assert.Equal(t, int64(2001), transaction.SavingsGoalId)
	assert.Equal(t, int64(0), relatedTransaction.SavingsGoalId)
}
