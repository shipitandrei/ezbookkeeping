package models

import (
	"github.com/mayswind/ezbookkeeping/pkg/utils"
)

const MinimumSavingsGoalTargetAmount = 1
const MaximumSavingsGoalTargetAmount = 999999999999999

// SavingsGoalStatus represents savings goal status
type SavingsGoalStatus byte

// Savings goal statuses
const (
	SAVINGS_GOAL_STATUS_ACTIVE   SavingsGoalStatus = 1
	SAVINGS_GOAL_STATUS_ARCHIVED SavingsGoalStatus = 2
)

// SavingsGoal represents savings goal data stored in database
type SavingsGoal struct {
	GoalId          int64             `xorm:"PK"`
	Uid             int64             `xorm:"INDEX(IDX_savings_goal_uid_deleted_status_display_order) NOT NULL"`
	Deleted         bool              `xorm:"INDEX(IDX_savings_goal_uid_deleted_status_display_order) NOT NULL"`
	Name            string            `xorm:"VARCHAR(64) NOT NULL"`
	Description     string            `xorm:"VARCHAR(255) NOT NULL"`
	TargetAmount    int64             `xorm:"NOT NULL"`
	InitialAmount   int64             `xorm:"NOT NULL"`
	Currency        string            `xorm:"VARCHAR(3) NOT NULL"`
	TargetDate      int64             `xorm:"NOT NULL"`
	AccountId       int64             `xorm:"NOT NULL"`
	Status          SavingsGoalStatus `xorm:"INDEX(IDX_savings_goal_uid_deleted_status_display_order) NOT NULL"`
	DisplayOrder    int32             `xorm:"INDEX(IDX_savings_goal_uid_deleted_status_display_order) NOT NULL"`
	CreatedUnixTime int64
	UpdatedUnixTime int64
	DeletedUnixTime int64
}

// SavingsGoalCreateRequest represents all parameters of savings goal creation request
type SavingsGoalCreateRequest struct {
	Name            string `json:"name" binding:"required,notBlank,max=64"`
	Description     string `json:"description" binding:"max=255"`
	TargetAmount    string `json:"targetAmount" binding:"required,validTransactionAmount"`
	InitialAmount   string `json:"initialAmount" binding:"omitempty,validTransactionAmount"`
	Currency        string `json:"currency" binding:"required,len=3,validCurrency"`
	TargetDate      *int64 `json:"targetDate" binding:"omitempty,min=1"`
	AccountId       int64  `json:"accountId,string" binding:"required,min=1"`
	ClientSessionId string `json:"clientSessionId"`
}

// SavingsGoalModifyRequest represents all parameters of savings goal modification request
type SavingsGoalModifyRequest struct {
	Id            int64  `json:"id,string" binding:"required,min=1"`
	Name          string `json:"name" binding:"required,notBlank,max=64"`
	Description   string `json:"description" binding:"max=255"`
	TargetAmount  string `json:"targetAmount" binding:"required,validTransactionAmount"`
	InitialAmount string `json:"initialAmount" binding:"omitempty,validTransactionAmount"`
	Currency      string `json:"currency" binding:"required,len=3,validCurrency"`
	TargetDate    *int64 `json:"targetDate" binding:"omitempty,min=1"`
	AccountId     int64  `json:"accountId,string" binding:"required,min=1"`
}

// SavingsGoalGetRequest represents all parameters of savings goal getting request
type SavingsGoalGetRequest struct {
	Id int64 `form:"id,string" binding:"required,min=1"`
}

// SavingsGoalArchiveRequest represents all parameters of savings goal archiving request
type SavingsGoalArchiveRequest struct {
	Id       int64 `json:"id,string" binding:"required,min=1"`
	Archived bool  `json:"archived"`
}

// SavingsGoalMoveRequest represents all parameters of savings goal moving request
type SavingsGoalMoveRequest struct {
	NewDisplayOrders []*SavingsGoalNewDisplayOrderRequest `json:"newDisplayOrders" binding:"required,min=1"`
}

// SavingsGoalNewDisplayOrderRequest represents a data pair of id and display order
type SavingsGoalNewDisplayOrderRequest struct {
	Id           int64 `json:"id,string" binding:"required,min=1"`
	DisplayOrder int32 `json:"displayOrder"`
}

// SavingsGoalDeleteRequest represents all parameters of savings goal deleting request
type SavingsGoalDeleteRequest struct {
	Id int64 `json:"id,string" binding:"required,min=1"`
}

// SavingsGoalTransactionUnlinkRequest represents all parameters of unlinking a transaction from a savings goal request
type SavingsGoalTransactionUnlinkRequest struct {
	TransactionId int64 `json:"transactionId,string" binding:"required,min=1"`
}

// SavingsGoalTransactionListRequest represents all parameters of savings goal transaction listing request
type SavingsGoalTransactionListRequest struct {
	SavingsGoalId int64 `form:"savings_goal_id,string" binding:"required,min=1"`
	Page          int32 `form:"page" binding:"min=0"`
	Count         int32 `form:"count" binding:"required,min=1,max=50"`
}

// SavingsGoalInfoResponse represents a view-object of savings goal
type SavingsGoalInfoResponse struct {
	Id                     string            `json:"id"`
	Name                   string            `json:"name"`
	Description            string            `json:"description"`
	TargetAmount           string            `json:"targetAmount"`
	InitialAmount          string            `json:"initialAmount"`
	SavedAmount            string            `json:"savedAmount"`
	Currency               string            `json:"currency"`
	TargetDate             *int64            `json:"targetDate,omitempty"`
	AccountId              string            `json:"accountId"`
	Status                 SavingsGoalStatus `json:"status"`
	DisplayOrder           int32             `json:"displayOrder"`
	LinkedTransactionCount int64             `json:"linkedTransactionCount"`
	CreatedTime            int64             `json:"createdTime"`
}

// ToSavingsGoalInfoResponse returns a view-object according to database model
func (g *SavingsGoal) ToSavingsGoalInfoResponse(savedAmount int64, linkedTransactionCount int64) *SavingsGoalInfoResponse {
	var targetDate *int64

	if g.TargetDate > 0 {
		targetDate = &g.TargetDate
	}

	return &SavingsGoalInfoResponse{
		Id:                     utils.Int64ToString(g.GoalId),
		Name:                   g.Name,
		Description:            g.Description,
		TargetAmount:           utils.Int64ToString(g.TargetAmount),
		InitialAmount:          utils.Int64ToString(g.InitialAmount),
		SavedAmount:            utils.Int64ToString(savedAmount),
		Currency:               g.Currency,
		TargetDate:             targetDate,
		AccountId:              utils.Int64ToString(g.AccountId),
		Status:                 g.Status,
		DisplayOrder:           g.DisplayOrder,
		LinkedTransactionCount: linkedTransactionCount,
		CreatedTime:            g.CreatedUnixTime,
	}
}

// SavingsGoalInfoResponseSlice represents the slice data structure of SavingsGoalInfoResponse
type SavingsGoalInfoResponseSlice []*SavingsGoalInfoResponse

// Len returns the count of items
func (g SavingsGoalInfoResponseSlice) Len() int {
	return len(g)
}

// Swap swaps two items
func (g SavingsGoalInfoResponseSlice) Swap(i, j int) {
	g[i], g[j] = g[j], g[i]
}

// Less reports whether the first item is less than the second one
func (g SavingsGoalInfoResponseSlice) Less(i, j int) bool {
	if g[i].Status != g[j].Status {
		return g[i].Status < g[j].Status
	}

	return g[i].DisplayOrder < g[j].DisplayOrder
}
