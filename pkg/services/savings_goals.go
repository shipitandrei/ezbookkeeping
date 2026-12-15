package services

import (
	"math"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/datastore"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/utils"
	"github.com/mayswind/ezbookkeeping/pkg/uuid"
)

// SavingsGoalService represents savings goal service
type SavingsGoalService struct {
	ServiceUsingDB
	ServiceUsingUuid
}

// Initialize a savings goal service singleton instance
var (
	SavingsGoals = &SavingsGoalService{
		ServiceUsingDB: ServiceUsingDB{
			container: datastore.Container,
		},
		ServiceUsingUuid: ServiceUsingUuid{
			container: uuid.Container,
		},
	}
)

// GetTotalSavingsGoalCountByUid returns total savings goal count of user
func (s *SavingsGoalService) GetTotalSavingsGoalCountByUid(c core.Context, uid int64) (int64, error) {
	if uid <= 0 {
		return 0, errs.ErrUserIdInvalid
	}

	count, err := s.UserDataDB(uid).NewSession(c).Where("uid=? AND deleted=?", uid, false).Count(&models.SavingsGoal{})

	return count, err
}

// GetAllSavingsGoalsByUid returns all savings goal models of user
func (s *SavingsGoalService) GetAllSavingsGoalsByUid(c core.Context, uid int64) ([]*models.SavingsGoal, error) {
	if uid <= 0 {
		return nil, errs.ErrUserIdInvalid
	}

	var goals []*models.SavingsGoal
	err := s.UserDataDB(uid).NewSession(c).Where("uid=? AND deleted=?", uid, false).OrderBy("status asc, display_order asc").Find(&goals)

	return goals, err
}

// GetSavingsGoalByGoalId returns a savings goal model according to savings goal id
func (s *SavingsGoalService) GetSavingsGoalByGoalId(c core.Context, uid int64, goalId int64) (*models.SavingsGoal, error) {
	if uid <= 0 {
		return nil, errs.ErrUserIdInvalid
	}

	if goalId <= 0 {
		return nil, errs.ErrSavingsGoalIdInvalid
	}

	goal := &models.SavingsGoal{}
	has, err := s.UserDataDB(uid).NewSession(c).ID(goalId).Where("uid=? AND deleted=?", uid, false).Get(goal)

	if err != nil {
		return nil, err
	} else if !has {
		return nil, errs.ErrSavingsGoalNotFound
	}

	return goal, nil
}

// GetMaxDisplayOrder returns the max display order
func (s *SavingsGoalService) GetMaxDisplayOrder(c core.Context, uid int64) (int32, error) {
	if uid <= 0 {
		return 0, errs.ErrUserIdInvalid
	}

	goal := &models.SavingsGoal{}
	has, err := s.UserDataDB(uid).NewSession(c).Cols("uid", "deleted", "display_order").Where("uid=? AND deleted=?", uid, false).OrderBy("display_order desc").Limit(1).Get(goal)

	if err != nil {
		return 0, err
	}

	if has {
		return goal.DisplayOrder, nil
	} else {
		return 0, nil
	}
}

// ExistsSavingsGoalName returns whether the given savings goal name exists
func (s *SavingsGoalService) ExistsSavingsGoalName(c core.Context, uid int64, name string) (bool, error) {
	if name == "" {
		return false, errs.ErrSavingsGoalNameIsEmpty
	}

	return s.UserDataDB(uid).NewSession(c).Cols("name").Where("uid=? AND deleted=? AND name=?", uid, false, name).Exist(&models.SavingsGoal{})
}

// ExistsActiveSavingsGoalByAccountId returns whether user already has an active savings goal linked to given account
func (s *SavingsGoalService) ExistsActiveSavingsGoalByAccountId(c core.Context, uid int64, accountId int64, excludeGoalId int64) (bool, error) {
	if uid <= 0 {
		return false, errs.ErrUserIdInvalid
	}

	if accountId <= 0 {
		return false, nil
	}

	session := s.UserDataDB(uid).NewSession(c).Where("uid=? AND deleted=? AND status=? AND account_id=?", uid, false, models.SAVINGS_GOAL_STATUS_ACTIVE, accountId)

	if excludeGoalId > 0 {
		session = session.Where("goal_id<>?", excludeGoalId)
	}

	return session.Exist(&models.SavingsGoal{})
}

// CreateSavingsGoal saves a new savings goal model to database
func (s *SavingsGoalService) CreateSavingsGoal(c core.Context, goal *models.SavingsGoal) error {
	if goal.Uid <= 0 {
		return errs.ErrUserIdInvalid
	}

	exists, err := s.ExistsSavingsGoalName(c, goal.Uid, goal.Name)

	if err != nil {
		return err
	} else if exists {
		return errs.ErrSavingsGoalNameAlreadyExists
	}

	accountLinked, err := s.ExistsActiveSavingsGoalByAccountId(c, goal.Uid, goal.AccountId, 0)

	if err != nil {
		return err
	} else if accountLinked {
		return errs.ErrSavingsGoalAccountAlreadyLinked
	}

	goal.GoalId = s.GenerateUuid(uuid.UUID_TYPE_SAVINGS_GOAL)

	if goal.GoalId < 1 {
		return errs.ErrSystemIsBusy
	}

	goal.Deleted = false
	goal.CreatedUnixTime = time.Now().Unix()
	goal.UpdatedUnixTime = time.Now().Unix()

	return s.UserDataDB(goal.Uid).DoTransaction(c, func(sess datastore.DatabaseSession) error {
		_, err := sess.Insert(goal)
		return err
	})
}

// ModifySavingsGoal saves an existed savings goal model to database
func (s *SavingsGoalService) ModifySavingsGoal(c core.Context, goal *models.SavingsGoal, goalNameChanged bool) error {
	if goal.Uid <= 0 {
		return errs.ErrUserIdInvalid
	}

	if goalNameChanged {
		exists, err := s.ExistsSavingsGoalName(c, goal.Uid, goal.Name)

		if err != nil {
			return err
		} else if exists {
			return errs.ErrSavingsGoalNameAlreadyExists
		}
	}

	if goal.Status == models.SAVINGS_GOAL_STATUS_ACTIVE {
		accountLinked, err := s.ExistsActiveSavingsGoalByAccountId(c, goal.Uid, goal.AccountId, goal.GoalId)

		if err != nil {
			return err
		} else if accountLinked {
			return errs.ErrSavingsGoalAccountAlreadyLinked
		}
	}

	goal.UpdatedUnixTime = time.Now().Unix()

	return s.UserDataDB(goal.Uid).DoTransaction(c, func(sess datastore.DatabaseSession) error {
		updatedRows, err := sess.ID(goal.GoalId).Cols("name", "description", "target_amount", "currency", "target_date", "account_id", "updated_unix_time").Where("uid=? AND deleted=?", goal.Uid, false).Update(goal)

		if err != nil {
			return err
		} else if updatedRows < 1 {
			return errs.ErrSavingsGoalNotFound
		}

		return err
	})
}

// ArchiveSavingsGoal updates status of given savings goal
func (s *SavingsGoalService) ArchiveSavingsGoal(c core.Context, uid int64, goalId int64, archived bool) error {
	if uid <= 0 {
		return errs.ErrUserIdInvalid
	}

	goal, err := s.GetSavingsGoalByGoalId(c, uid, goalId)

	if err != nil {
		return err
	}

	now := time.Now().Unix()

	status := models.SAVINGS_GOAL_STATUS_ACTIVE
	archivedSavedAmount := int64(0)

	if archived {
		status = models.SAVINGS_GOAL_STATUS_ARCHIVED

		if goal.AccountId > 0 {
			account := &models.Account{}
			has, err := s.UserDataDB(uid).NewSession(c).Cols("balance").ID(goal.AccountId).Where("uid=? AND deleted=?", uid, false).Get(account)

			if err != nil {
				return err
			} else if has {
				archivedSavedAmount = account.Balance
			}
		}
	} else {
		accountLinked, err := s.ExistsActiveSavingsGoalByAccountId(c, uid, goal.AccountId, goalId)

		if err != nil {
			return err
		} else if accountLinked {
			return errs.ErrSavingsGoalAccountAlreadyLinked
		}
	}

	updateModel := &models.SavingsGoal{
		Status:              status,
		ArchivedSavedAmount: archivedSavedAmount,
		UpdatedUnixTime:     now,
	}

	return s.UserDataDB(uid).DoTransaction(c, func(sess datastore.DatabaseSession) error {
		updatedRows, err := sess.ID(goalId).Cols("status", "archived_saved_amount", "updated_unix_time").Where("uid=? AND deleted=?", uid, false).Update(updateModel)

		if err != nil {
			return err
		} else if updatedRows < 1 {
			return errs.ErrSavingsGoalNotFound
		}

		return err
	})
}

// ModifySavingsGoalDisplayOrders updates display order of given savings goals
func (s *SavingsGoalService) ModifySavingsGoalDisplayOrders(c core.Context, uid int64, goals []*models.SavingsGoal) error {
	if uid <= 0 {
		return errs.ErrUserIdInvalid
	}

	for i := 0; i < len(goals); i++ {
		goals[i].UpdatedUnixTime = time.Now().Unix()
	}

	return s.UserDataDB(uid).DoTransaction(c, func(sess datastore.DatabaseSession) error {
		for i := 0; i < len(goals); i++ {
			goal := goals[i]
			updatedRows, err := sess.ID(goal.GoalId).Cols("display_order", "updated_unix_time").Where("uid=? AND deleted=?", uid, false).Update(goal)

			if err != nil {
				return err
			} else if updatedRows < 1 {
				return errs.ErrSavingsGoalNotFound
			}
		}

		return nil
	})
}

// DeleteSavingsGoal deletes an existed savings goal from database and unlinks all related transactions
func (s *SavingsGoalService) DeleteSavingsGoal(c core.Context, uid int64, goalId int64) error {
	if uid <= 0 {
		return errs.ErrUserIdInvalid
	}

	now := time.Now().Unix()

	updateModel := &models.SavingsGoal{
		Deleted:         true,
		DeletedUnixTime: now,
	}

	transactionUnlinkModel := &models.Transaction{
		SavingsGoalId:   0,
		UpdatedUnixTime: now,
	}

	return s.UserDataDB(uid).DoTransaction(c, func(sess datastore.DatabaseSession) error {
		_, err := sess.Cols("savings_goal_id", "updated_unix_time").Where("uid=? AND deleted=? AND savings_goal_id=?", uid, false, goalId).Update(transactionUnlinkModel)

		if err != nil {
			return err
		}

		deletedRows, err := sess.ID(goalId).Cols("deleted", "deleted_unix_time").Where("uid=? AND deleted=?", uid, false).Update(updateModel)

		if err != nil {
			return err
		} else if deletedRows < 1 {
			return errs.ErrSavingsGoalNotFound
		}

		return err
	})
}

// DeleteAllSavingsGoals deletes all existed savings goals from database and unlinks all related transactions
func (s *SavingsGoalService) DeleteAllSavingsGoals(c core.Context, uid int64) error {
	if uid <= 0 {
		return errs.ErrUserIdInvalid
	}

	now := time.Now().Unix()

	updateModel := &models.SavingsGoal{
		Deleted:         true,
		DeletedUnixTime: now,
	}

	transactionUnlinkModel := &models.Transaction{
		SavingsGoalId:   0,
		UpdatedUnixTime: now,
	}

	return s.UserDataDB(uid).DoTransaction(c, func(sess datastore.DatabaseSession) error {
		_, err := sess.Cols("savings_goal_id", "updated_unix_time").Where("uid=? AND deleted=? AND savings_goal_id>0", uid, false).Update(transactionUnlinkModel)

		if err != nil {
			return err
		}

		_, err = sess.Cols("deleted", "deleted_unix_time").Where("uid=? AND deleted=?", uid, false).Update(updateModel)

		if err != nil {
			return err
		}

		return nil
	})
}

// UnlinkTransaction removes the savings goal link of given transaction and its related transfer transaction
func (s *SavingsGoalService) UnlinkTransaction(c core.Context, uid int64, transactionId int64) error {
	if uid <= 0 {
		return errs.ErrUserIdInvalid
	}

	now := time.Now().Unix()

	transaction := &models.Transaction{}
	has, err := s.UserDataDB(uid).NewSession(c).ID(transactionId).Where("uid=? AND deleted=?", uid, false).Get(transaction)

	if err != nil {
		return err
	} else if !has {
		return errs.ErrSavingsGoalTransactionNotFound
	}

	if transaction.SavingsGoalId <= 0 && transaction.RelatedId > 0 {
		relatedTransaction := &models.Transaction{}
		has, err = s.UserDataDB(uid).NewSession(c).ID(transaction.RelatedId).Where("uid=? AND deleted=?", uid, false).Get(relatedTransaction)

		if err != nil {
			return err
		} else if has {
			transaction.SavingsGoalId = relatedTransaction.SavingsGoalId
		}
	}

	if transaction.SavingsGoalId <= 0 {
		return errs.ErrSavingsGoalTransactionNotLinked
	}

	unlinkModel := &models.Transaction{
		SavingsGoalId:   0,
		UpdatedUnixTime: now,
	}

	return s.UserDataDB(uid).DoTransaction(c, func(sess datastore.DatabaseSession) error {
		updatedRows, err := sess.Cols("savings_goal_id", "updated_unix_time").Where("uid=? AND deleted=? AND savings_goal_id>0", uid, false).In("transaction_id", []int64{transaction.TransactionId, transaction.RelatedId}).Update(unlinkModel)

		if err != nil {
			return err
		} else if updatedRows < 1 {
			return errs.ErrSavingsGoalTransactionNotFound
		}

		return nil
	})
}

// GetSavingsGoalSavedAmounts returns the saved amounts and linked transaction counts of given savings goals.
// The saved amount of an active goal is the current balance of its linked account; an archived goal keeps the balance it had when it was archived.
func (s *SavingsGoalService) GetSavingsGoalSavedAmounts(c core.Context, uid int64, goalIds []int64) (map[int64]int64, map[int64]int64, error) {
	savedAmounts := make(map[int64]int64)
	linkedTransactionCounts := make(map[int64]int64)

	if uid <= 0 {
		return nil, nil, errs.ErrUserIdInvalid
	}

	if len(goalIds) < 1 {
		return savedAmounts, linkedTransactionCounts, nil
	}

	var goals []*models.SavingsGoal
	err := s.UserDataDB(uid).NewSession(c).Cols("goal_id", "account_id", "status", "archived_saved_amount").Where("uid=? AND deleted=?", uid, false).In("goal_id", goalIds).Find(&goals)

	if err != nil {
		return nil, nil, err
	}

	accountIds := make([]int64, 0, len(goals))
	seenAccountIds := make(map[int64]bool)

	for i := 0; i < len(goals); i++ {
		goal := goals[i]

		if goal.Status == models.SAVINGS_GOAL_STATUS_ARCHIVED {
			savedAmounts[goal.GoalId] = goal.ArchivedSavedAmount
		} else if goal.AccountId > 0 && !seenAccountIds[goal.AccountId] {
			seenAccountIds[goal.AccountId] = true
			accountIds = append(accountIds, goal.AccountId)
		}
	}

	if len(accountIds) > 0 {
		var accounts []*models.Account
		err = s.UserDataDB(uid).NewSession(c).Cols("account_id", "balance").Where("uid=? AND deleted=?", uid, false).In("account_id", accountIds).Find(&accounts)

		if err != nil {
			return nil, nil, err
		}

		accountBalances := make(map[int64]int64, len(accounts))

		for i := 0; i < len(accounts); i++ {
			accountBalances[accounts[i].AccountId] = accounts[i].Balance
		}

		for i := 0; i < len(goals); i++ {
			goal := goals[i]

			if goal.Status != models.SAVINGS_GOAL_STATUS_ARCHIVED {
				savedAmounts[goal.GoalId] = accountBalances[goal.AccountId]
			}
		}
	}

	var transactions []*models.Transaction
	err = s.UserDataDB(uid).NewSession(c).Cols("savings_goal_id").Where("uid=? AND deleted=?", uid, false).In("savings_goal_id", goalIds).Find(&transactions)

	if err != nil {
		return nil, nil, err
	}

	for i := 0; i < len(transactions); i++ {
		if transactions[i].SavingsGoalId > 0 {
			linkedTransactionCounts[transactions[i].SavingsGoalId]++
		}
	}

	return savedAmounts, linkedTransactionCounts, nil
}

// GetSavingsGoalTransactions returns transactions linked to given savings goal
func (s *SavingsGoalService) GetSavingsGoalTransactions(c core.Context, uid int64, goalId int64, page int32, count int32) ([]*models.Transaction, int64, error) {
	if uid <= 0 {
		return nil, 0, errs.ErrUserIdInvalid
	}

	if goalId <= 0 {
		return nil, 0, errs.ErrSavingsGoalIdInvalid
	}

	session := s.UserDataDB(uid).NewSession(c).Where("uid=? AND deleted=? AND savings_goal_id=?", uid, false, goalId)

	totalCount, err := session.Count(&models.Transaction{})

	if err != nil {
		return nil, 0, err
	}

	var transactions []*models.Transaction
	err = s.UserDataDB(uid).NewSession(c).Where("uid=? AND deleted=? AND savings_goal_id=?", uid, false, goalId).OrderBy("transaction_time desc").Limit(int(count), int(page*count)).Find(&transactions)

	if err != nil {
		return nil, 0, err
	}

	return transactions, totalCount, nil
}

// GetSavingsGoalByGoalIdWithSession returns a savings goal model with given database session
func GetSavingsGoalByGoalIdWithSession(sess datastore.DatabaseSession, uid int64, goalId int64) (*models.SavingsGoal, error) {
	goal := &models.SavingsGoal{}
	has, err := sess.ID(goalId).Where("uid=? AND deleted=?", uid, false).Get(goal)

	if err != nil {
		return nil, err
	} else if !has {
		return nil, errs.ErrSavingsGoalNotFound
	}

	return goal, nil
}

// ValidateGoalLinkedTransaction validates whether the transaction can be linked to given savings goal
// and returns the validated savings goal model
func ValidateGoalLinkedTransaction(sess datastore.DatabaseSession, uid int64, transaction *models.Transaction, sourceAccount *models.Account, destinationAccount *models.Account) (*models.SavingsGoal, error) {
	if transaction.SavingsGoalId <= 0 {
		return nil, nil
	}

	if transaction.Type != models.TRANSACTION_DB_TYPE_TRANSFER_OUT && transaction.Type != models.TRANSACTION_DB_TYPE_TRANSFER_IN {
		return nil, errs.ErrSavingsGoalTransactionNotTransfer
	}

	goal, err := GetSavingsGoalByGoalIdWithSession(sess, uid, transaction.SavingsGoalId)

	if err != nil {
		return nil, err
	}

	if goal.Status == models.SAVINGS_GOAL_STATUS_ARCHIVED {
		return nil, errs.ErrSavingsGoalArchived
	}

	if transaction.Type == models.TRANSACTION_DB_TYPE_TRANSFER_OUT {
		if goal.AccountId != transaction.AccountId && goal.AccountId != transaction.RelatedAccountId {
			return nil, errs.ErrSavingsGoalAccountNotInvolved
		}

		if goal.AccountId == transaction.AccountId {
			if goal.Currency != sourceAccount.Currency {
				return nil, errs.ErrSavingsGoalAccountCurrencyNotMatch
			}
		} else {
			if goal.Currency != destinationAccount.Currency {
				return nil, errs.ErrSavingsGoalAccountCurrencyNotMatch
			}
		}
	}

	return goal, nil
}

// AssignSavingsGoalToTransferLeg moves the savings goal link of a transfer transaction to the goal side transaction leg
func AssignSavingsGoalToTransferLeg(transaction *models.Transaction, relatedTransaction *models.Transaction, goal *models.SavingsGoal) {
	if transaction == nil || relatedTransaction == nil || goal == nil || goal.GoalId <= 0 {
		return
	}

	if transaction.Type != models.TRANSACTION_DB_TYPE_TRANSFER_OUT {
		return
	}

	if transaction.AccountId == goal.AccountId {
		relatedTransaction.SavingsGoalId = 0
	} else {
		transaction.SavingsGoalId = 0
		relatedTransaction.SavingsGoalId = goal.GoalId
	}
}

func safeAdd(a int64, b int64) int64 {
	if b > 0 {
		if sum, ok := utils.AddInt64(a, b); ok {
			return sum
		}

		return math.MaxInt64
	}

	if b < 0 {
		if sum, ok := utils.SubtractInt64(a, -b); ok {
			return sum
		}

		return math.MinInt64
	}

	return a
}
