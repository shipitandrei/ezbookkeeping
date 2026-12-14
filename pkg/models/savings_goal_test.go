package models

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestToSavingsGoalInfoResponse_WithoutTargetDate(t *testing.T) {
	goal := &SavingsGoal{
		GoalId:        10001,
		Name:          "Emergency Fund",
		Description:   "Save for emergencies",
		TargetAmount:  1000000,
		InitialAmount: 250000,
		Currency:      "USD",
		TargetDate:    0,
		AccountId:     20001,
		Status:        SAVINGS_GOAL_STATUS_ACTIVE,
		DisplayOrder:  1,
	}
	goalResp := goal.ToSavingsGoalInfoResponse(375000, 5)

	assert.Equal(t, "10001", goalResp.Id)
	assert.Equal(t, "Emergency Fund", goalResp.Name)
	assert.Equal(t, "Save for emergencies", goalResp.Description)
	assert.Equal(t, "1000000", goalResp.TargetAmount)
	assert.Equal(t, "250000", goalResp.InitialAmount)
	assert.Equal(t, "375000", goalResp.SavedAmount)
	assert.Equal(t, "USD", goalResp.Currency)
	assert.Nil(t, goalResp.TargetDate)
	assert.Equal(t, "20001", goalResp.AccountId)
	assert.Equal(t, SAVINGS_GOAL_STATUS_ACTIVE, goalResp.Status)
	assert.Equal(t, int32(1), goalResp.DisplayOrder)
	assert.Equal(t, int64(5), goalResp.LinkedTransactionCount)
}

func TestToSavingsGoalInfoResponse_WithTargetDate(t *testing.T) {
	goal := &SavingsGoal{
		GoalId:       10001,
		Name:         "New Car",
		TargetAmount: 5000000,
		Currency:     "EUR",
		TargetDate:   1798761600,
		AccountId:    20002,
		Status:       SAVINGS_GOAL_STATUS_ARCHIVED,
		DisplayOrder: 2,
	}
	goalResp := goal.ToSavingsGoalInfoResponse(0, 0)

	assert.NotNil(t, goalResp.TargetDate)
	assert.Equal(t, int64(1798761600), *goalResp.TargetDate)
	assert.Equal(t, SAVINGS_GOAL_STATUS_ARCHIVED, goalResp.Status)
}

func TestSavingsGoalInfoResponseSlice_Less(t *testing.T) {
	goals := SavingsGoalInfoResponseSlice{
		{
			Id:           "10003",
			Status:       SAVINGS_GOAL_STATUS_ACTIVE,
			DisplayOrder: 2,
		},
		{
			Id:           "10002",
			Status:       SAVINGS_GOAL_STATUS_ARCHIVED,
			DisplayOrder: 1,
		},
		{
			Id:           "10001",
			Status:       SAVINGS_GOAL_STATUS_ACTIVE,
			DisplayOrder: 1,
		},
	}

	assert.True(t, goals.Less(0, 1))   // active goals come before archived ones
	assert.True(t, goals.Less(2, 0))   // lower display order first
	assert.False(t, goals.Less(0, 2))  // higher display order after
}
