package api

import (
	"sort"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/duplicatechecker"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/log"
	"github.com/mayswind/ezbookkeeping/pkg/models"
	"github.com/mayswind/ezbookkeeping/pkg/services"
	"github.com/mayswind/ezbookkeeping/pkg/settings"
	"github.com/mayswind/ezbookkeeping/pkg/utils"
)

// SavingsGoalsApi represents savings goal api
type SavingsGoalsApi struct {
	ApiUsingConfig
	ApiUsingDuplicateChecker
	savingsGoals *services.SavingsGoalService
	accounts     *services.AccountService
	tags         *services.TransactionTagService
	users        *services.UserService
}

// Initialize a savings goal api singleton instance
var (
	SavingsGoalApis = &SavingsGoalsApi{
		ApiUsingConfig: ApiUsingConfig{
			container: settings.Container,
		},
		ApiUsingDuplicateChecker: ApiUsingDuplicateChecker{
			ApiUsingConfig: ApiUsingConfig{
				container: settings.Container,
			},
			duplicateChecker: duplicatechecker.Container,
		},
		savingsGoals: services.SavingsGoals,
		accounts:     services.Accounts,
		tags:         services.TransactionTags,
		users:        services.Users,
	}
)

// SavingsGoalListHandler returns savings goal list of current user
func (a *SavingsGoalsApi) SavingsGoalListHandler(c *core.WebContext) (any, *errs.Error) {
	uid := c.GetCurrentUid()
	goals, err := a.savingsGoals.GetAllSavingsGoalsByUid(c, uid)

	if err != nil {
		log.Errorf(c, "[savings_goals.SavingsGoalListHandler] failed to get savings goals for user \"uid:%d\", because %s", uid, err.Error())
		return nil, errs.Or(err, errs.ErrOperationFailed)
	}

	goalIds := make([]int64, len(goals))
	for i := 0; i < len(goals); i++ {
		goalIds[i] = goals[i].GoalId
	}

	savedAmounts, linkedTransactionCounts, err := a.savingsGoals.GetSavingsGoalSavedAmounts(c, uid, goalIds)

	if err != nil {
		log.Errorf(c, "[savings_goals.SavingsGoalListHandler] failed to get saved amounts for user \"uid:%d\", because %s", uid, err.Error())
		return nil, errs.Or(err, errs.ErrOperationFailed)
	}

	goalResps := make(models.SavingsGoalInfoResponseSlice, len(goals))

	for i := 0; i < len(goals); i++ {
		goal := goals[i]
		goalResps[i] = goal.ToSavingsGoalInfoResponse(savedAmounts[goal.GoalId], linkedTransactionCounts[goal.GoalId])
	}

	sort.Sort(goalResps)

	return goalResps, nil
}

// SavingsGoalGetHandler returns one specific savings goal of current user
func (a *SavingsGoalsApi) SavingsGoalGetHandler(c *core.WebContext) (any, *errs.Error) {
	var goalGetReq models.SavingsGoalGetRequest
	err := c.ShouldBindQuery(&goalGetReq)

	if err != nil {
		log.Warnf(c, "[savings_goals.SavingsGoalGetHandler] parse request failed, because %s", err.Error())
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	uid := c.GetCurrentUid()
	goal, savedAmount, linkedTransactionCount, err := a.getSavingsGoalWithSavedAmount(c, uid, goalGetReq.Id)

	if err != nil {
		log.Errorf(c, "[savings_goals.SavingsGoalGetHandler] failed to get savings goal \"id:%d\" for user \"uid:%d\", because %s", goalGetReq.Id, uid, err.Error())
		return nil, errs.Or(err, errs.ErrOperationFailed)
	}

	goalResp := goal.ToSavingsGoalInfoResponse(savedAmount, linkedTransactionCount)

	return goalResp, nil
}

// SavingsGoalCreateHandler saves a new savings goal by request parameters for current user
func (a *SavingsGoalsApi) SavingsGoalCreateHandler(c *core.WebContext) (any, *errs.Error) {
	var goalCreateReq models.SavingsGoalCreateRequest
	err := c.ShouldBindJSON(&goalCreateReq)

	if err != nil {
		log.Warnf(c, "[savings_goals.SavingsGoalCreateHandler] parse request failed, because %s", err.Error())
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	uid := c.GetCurrentUid()

	targetAmount, err := utils.StringToInt64(goalCreateReq.TargetAmount)

	if err != nil || targetAmount < models.MinimumSavingsGoalTargetAmount || targetAmount > models.MaximumSavingsGoalTargetAmount {
		log.Warnf(c, "[savings_goals.SavingsGoalCreateHandler] target amount \"%s\" is invalid", goalCreateReq.TargetAmount)
		return nil, errs.ErrSavingsGoalTargetAmountInvalid
	}

	initialAmount := int64(0)

	if goalCreateReq.InitialAmount != "" {
		initialAmount, err = utils.StringToInt64(goalCreateReq.InitialAmount)

		if err != nil {
			log.Warnf(c, "[savings_goals.SavingsGoalCreateHandler] initial amount \"%s\" is invalid", goalCreateReq.InitialAmount)
			return nil, errs.ErrNumberInvalid
		}
	}

	checkAccountErr := a.checkSavingsGoalAccount(c, uid, goalCreateReq.AccountId, goalCreateReq.Currency)

	if checkAccountErr != nil {
		return nil, checkAccountErr
	}

	if a.CurrentConfig().EnableDuplicateSubmissionsCheck && goalCreateReq.ClientSessionId != "" {
		found, _ := a.GetSubmissionRemark(duplicatechecker.DUPLICATE_CHECKER_TYPE_NEW_SAVINGS_GOAL, uid, goalCreateReq.ClientSessionId)

		if found {
			log.Infof(c, "[savings_goals.SavingsGoalCreateHandler] another same savings goal has been created for user \"uid:%d\"", uid)
			return nil, errs.ErrRepeatedRequest
		}
	}

	maxOrderId, err := a.savingsGoals.GetMaxDisplayOrder(c, uid)

	if err != nil {
		log.Errorf(c, "[savings_goals.SavingsGoalCreateHandler] failed to get max display order for user \"uid:%d\", because %s", uid, err.Error())
		return nil, errs.Or(err, errs.ErrOperationFailed)
	}

	goal := a.createNewSavingsGoalModel(uid, &goalCreateReq, targetAmount, initialAmount, maxOrderId+1)

	err = a.savingsGoals.CreateSavingsGoal(c, goal)

	if err != nil {
		log.Errorf(c, "[savings_goals.SavingsGoalCreateHandler] failed to create savings goal \"id:%d\" for user \"uid:%d\", because %s", goal.GoalId, uid, err.Error())
		return nil, errs.Or(err, errs.ErrOperationFailed)
	}

	log.Infof(c, "[savings_goals.SavingsGoalCreateHandler] user \"uid:%d\" has created a new savings goal \"id:%d\" successfully", uid, goal.GoalId)

	a.SetSubmissionRemarkIfEnable(duplicatechecker.DUPLICATE_CHECKER_TYPE_NEW_SAVINGS_GOAL, uid, goalCreateReq.ClientSessionId, utils.Int64ToString(goal.GoalId))

	goalResp := goal.ToSavingsGoalInfoResponse(initialAmount, 0)

	return goalResp, nil
}

// SavingsGoalModifyHandler saves an existed savings goal by request parameters for current user
func (a *SavingsGoalsApi) SavingsGoalModifyHandler(c *core.WebContext) (any, *errs.Error) {
	var goalModifyReq models.SavingsGoalModifyRequest
	err := c.ShouldBindJSON(&goalModifyReq)

	if err != nil {
		log.Warnf(c, "[savings_goals.SavingsGoalModifyHandler] parse request failed, because %s", err.Error())
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	uid := c.GetCurrentUid()
	goal, err := a.savingsGoals.GetSavingsGoalByGoalId(c, uid, goalModifyReq.Id)

	if err != nil {
		log.Errorf(c, "[savings_goals.SavingsGoalModifyHandler] failed to get savings goal \"id:%d\" for user \"uid:%d\", because %s", goalModifyReq.Id, uid, err.Error())
		return nil, errs.Or(err, errs.ErrOperationFailed)
	}

	targetAmount, err := utils.StringToInt64(goalModifyReq.TargetAmount)

	if err != nil || targetAmount < models.MinimumSavingsGoalTargetAmount || targetAmount > models.MaximumSavingsGoalTargetAmount {
		log.Warnf(c, "[savings_goals.SavingsGoalModifyHandler] target amount \"%s\" is invalid", goalModifyReq.TargetAmount)
		return nil, errs.ErrSavingsGoalTargetAmountInvalid
	}

	initialAmount := int64(0)

	if goalModifyReq.InitialAmount != "" {
		initialAmount, err = utils.StringToInt64(goalModifyReq.InitialAmount)

		if err != nil {
			log.Warnf(c, "[savings_goals.SavingsGoalModifyHandler] initial amount \"%s\" is invalid", goalModifyReq.InitialAmount)
			return nil, errs.ErrNumberInvalid
		}
	}

	checkAccountErr := a.checkSavingsGoalAccount(c, uid, goalModifyReq.AccountId, goalModifyReq.Currency)

	if checkAccountErr != nil {
		return nil, checkAccountErr
	}

	newGoal := &models.SavingsGoal{
		GoalId:        goal.GoalId,
		Uid:           uid,
		Name:          goalModifyReq.Name,
		Description:   goalModifyReq.Description,
		TargetAmount:  targetAmount,
		InitialAmount: initialAmount,
		Currency:      goalModifyReq.Currency,
		TargetDate:    0,
		AccountId:     goalModifyReq.AccountId,
		Status:        goal.Status,
		DisplayOrder:  goal.DisplayOrder,
	}

	if goalModifyReq.TargetDate != nil {
		newGoal.TargetDate = *goalModifyReq.TargetDate
	}

	goalNameChanged := newGoal.Name != goal.Name

	if !goalNameChanged &&
		newGoal.Description == goal.Description &&
		newGoal.TargetAmount == goal.TargetAmount &&
		newGoal.InitialAmount == goal.InitialAmount &&
		newGoal.Currency == goal.Currency &&
		newGoal.TargetDate == goal.TargetDate &&
		newGoal.AccountId == goal.AccountId {
		return nil, errs.ErrNothingWillBeUpdated
	}

	err = a.savingsGoals.ModifySavingsGoal(c, newGoal, goalNameChanged)

	if err != nil {
		log.Errorf(c, "[savings_goals.SavingsGoalModifyHandler] failed to update savings goal \"id:%d\" for user \"uid:%d\", because %s", goalModifyReq.Id, uid, err.Error())
		return nil, errs.Or(err, errs.ErrOperationFailed)
	}

	log.Infof(c, "[savings_goals.SavingsGoalModifyHandler] user \"uid:%d\" has updated savings goal \"id:%d\" successfully", uid, goalModifyReq.Id)

	_, savedAmount, linkedTransactionCount, err := a.getSavingsGoalWithSavedAmount(c, uid, goal.GoalId)

	if err != nil {
		log.Errorf(c, "[savings_goals.SavingsGoalModifyHandler] failed to get saved amount of savings goal \"id:%d\" for user \"uid:%d\", because %s", goal.GoalId, uid, err.Error())
		return nil, errs.Or(err, errs.ErrOperationFailed)
	}

	goalResp := newGoal.ToSavingsGoalInfoResponse(savedAmount, linkedTransactionCount)

	return goalResp, nil
}

// SavingsGoalArchiveHandler archives or unarchives a savings goal by request parameters for current user
func (a *SavingsGoalsApi) SavingsGoalArchiveHandler(c *core.WebContext) (any, *errs.Error) {
	var goalArchiveReq models.SavingsGoalArchiveRequest
	err := c.ShouldBindJSON(&goalArchiveReq)

	if err != nil {
		log.Warnf(c, "[savings_goals.SavingsGoalArchiveHandler] parse request failed, because %s", err.Error())
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	uid := c.GetCurrentUid()
	err = a.savingsGoals.ArchiveSavingsGoal(c, uid, goalArchiveReq.Id, goalArchiveReq.Archived)

	if err != nil {
		log.Errorf(c, "[savings_goals.SavingsGoalArchiveHandler] failed to archive savings goal \"id:%d\" for user \"uid:%d\", because %s", goalArchiveReq.Id, uid, err.Error())
		return nil, errs.Or(err, errs.ErrOperationFailed)
	}

	log.Infof(c, "[savings_goals.SavingsGoalArchiveHandler] user \"uid:%d\" has archived savings goal \"id:%d\", archived: %t", uid, goalArchiveReq.Id, goalArchiveReq.Archived)
	return true, nil
}

// SavingsGoalMoveHandler moves display order of existed savings goals by request parameters for current user
func (a *SavingsGoalsApi) SavingsGoalMoveHandler(c *core.WebContext) (any, *errs.Error) {
	var goalMoveReq models.SavingsGoalMoveRequest
	err := c.ShouldBindJSON(&goalMoveReq)

	if err != nil {
		log.Warnf(c, "[savings_goals.SavingsGoalMoveHandler] parse request failed, because %s", err.Error())
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	uid := c.GetCurrentUid()
	goals := make([]*models.SavingsGoal, len(goalMoveReq.NewDisplayOrders))

	for i := 0; i < len(goalMoveReq.NewDisplayOrders); i++ {
		newDisplayOrder := goalMoveReq.NewDisplayOrders[i]
		goal := &models.SavingsGoal{
			Uid:          uid,
			GoalId:       newDisplayOrder.Id,
			DisplayOrder: newDisplayOrder.DisplayOrder,
		}

		goals[i] = goal
	}

	err = a.savingsGoals.ModifySavingsGoalDisplayOrders(c, uid, goals)

	if err != nil {
		log.Errorf(c, "[savings_goals.SavingsGoalMoveHandler] failed to move savings goals for user \"uid:%d\", because %s", uid, err.Error())
		return nil, errs.Or(err, errs.ErrOperationFailed)
	}

	log.Infof(c, "[savings_goals.SavingsGoalMoveHandler] user \"uid:%d\" has moved savings goals", uid)
	return true, nil
}

// SavingsGoalDeleteHandler deletes an existed savings goal by request parameters for current user
func (a *SavingsGoalsApi) SavingsGoalDeleteHandler(c *core.WebContext) (any, *errs.Error) {
	var goalDeleteReq models.SavingsGoalDeleteRequest
	err := c.ShouldBindJSON(&goalDeleteReq)

	if err != nil {
		log.Warnf(c, "[savings_goals.SavingsGoalDeleteHandler] parse request failed, because %s", err.Error())
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	uid := c.GetCurrentUid()
	err = a.savingsGoals.DeleteSavingsGoal(c, uid, goalDeleteReq.Id)

	if err != nil {
		log.Errorf(c, "[savings_goals.SavingsGoalDeleteHandler] failed to delete savings goal \"id:%d\" for user \"uid:%d\", because %s", goalDeleteReq.Id, uid, err.Error())
		return nil, errs.Or(err, errs.ErrOperationFailed)
	}

	log.Infof(c, "[savings_goals.SavingsGoalDeleteHandler] user \"uid:%d\" has deleted savings goal \"id:%d\"", uid, goalDeleteReq.Id)
	return true, nil
}

// SavingsGoalTransactionListHandler returns transactions which are linked to one specific savings goal of current user
func (a *SavingsGoalsApi) SavingsGoalTransactionListHandler(c *core.WebContext) (any, *errs.Error) {
	var goalTransactionListReq models.SavingsGoalTransactionListRequest
	err := c.ShouldBindQuery(&goalTransactionListReq)

	if err != nil {
		log.Warnf(c, "[savings_goals.SavingsGoalTransactionListHandler] parse request failed, because %s", err.Error())
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	uid := c.GetCurrentUid()
	user, err := a.users.GetUserById(c, uid)

	if err != nil {
		if !errs.IsCustomError(err) {
			log.Errorf(c, "[savings_goals.SavingsGoalTransactionListHandler] failed to get user, because %s", err.Error())
		}

		return nil, errs.ErrUserNotFound
	}

	transactions, totalCount, err := a.savingsGoals.GetSavingsGoalTransactions(c, uid, goalTransactionListReq.SavingsGoalId, goalTransactionListReq.Page, goalTransactionListReq.Count)

	if err != nil {
		log.Errorf(c, "[savings_goals.SavingsGoalTransactionListHandler] failed to get transactions of savings goal \"id:%d\" for user \"uid:%d\", because %s", goalTransactionListReq.SavingsGoalId, uid, err.Error())
		return nil, errs.Or(err, errs.ErrOperationFailed)
	}

	transactionResult, err := a.getTransactionResponseListOfSavingsGoal(c, user, transactions)

	if err != nil {
		log.Errorf(c, "[savings_goals.SavingsGoalTransactionListHandler] failed to assemble transaction result of savings goal \"id:%d\" for user \"uid:%d\", because %s", goalTransactionListReq.SavingsGoalId, uid, err.Error())
		return nil, errs.Or(err, errs.ErrOperationFailed)
	}

	transactionResps := &models.TransactionInfoPageWrapperResponse{
		Items:      transactionResult,
		TotalCount: &totalCount,
	}

	return transactionResps, nil
}

// SavingsGoalTransactionUnlinkHandler unlinks a transaction from its savings goal by request parameters for current user
func (a *SavingsGoalsApi) SavingsGoalTransactionUnlinkHandler(c *core.WebContext) (any, *errs.Error) {
	var transactionUnlinkReq models.SavingsGoalTransactionUnlinkRequest
	err := c.ShouldBindJSON(&transactionUnlinkReq)

	if err != nil {
		log.Warnf(c, "[savings_goals.SavingsGoalTransactionUnlinkHandler] parse request failed, because %s", err.Error())
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	uid := c.GetCurrentUid()
	err = a.savingsGoals.UnlinkTransaction(c, uid, transactionUnlinkReq.TransactionId)

	if err != nil {
		log.Errorf(c, "[savings_goals.SavingsGoalTransactionUnlinkHandler] failed to unlink transaction \"id:%d\" for user \"uid:%d\", because %s", transactionUnlinkReq.TransactionId, uid, err.Error())
		return nil, errs.Or(err, errs.ErrOperationFailed)
	}

	log.Infof(c, "[savings_goals.SavingsGoalTransactionUnlinkHandler] user \"uid:%d\" has unlinked transaction \"id:%d\" from savings goal", uid, transactionUnlinkReq.TransactionId)
	return true, nil
}

func (a *SavingsGoalsApi) getSavingsGoalWithSavedAmount(c *core.WebContext, uid int64, goalId int64) (*models.SavingsGoal, int64, int64, error) {
	goal, err := a.savingsGoals.GetSavingsGoalByGoalId(c, uid, goalId)

	if err != nil {
		return nil, 0, 0, err
	}

	savedAmounts, linkedTransactionCounts, err := a.savingsGoals.GetSavingsGoalSavedAmounts(c, uid, []int64{goalId})

	if err != nil {
		return nil, 0, 0, err
	}

	return goal, savedAmounts[goalId], linkedTransactionCounts[goalId], nil
}

func (a *SavingsGoalsApi) checkSavingsGoalAccount(c *core.WebContext, uid int64, accountId int64, currency string) *errs.Error {
	account, err := a.accounts.GetAccountByAccountId(c, uid, accountId)

	if err != nil {
		log.Warnf(c, "[savings_goals.checkSavingsGoalAccount] failed to get account \"id:%d\" for user \"uid:%d\", because %s", accountId, uid, err.Error())
		return errs.Or(err, errs.ErrSavingsGoalAccountNotFound)
	}

	if account.Type == models.ACCOUNT_TYPE_MULTI_SUB_ACCOUNTS {
		log.Warnf(c, "[savings_goals.checkSavingsGoalAccount] account \"id:%d\" is a parent account for user \"uid:%d\"", accountId, uid)
		return errs.ErrSavingsGoalAccountNotFound
	}

	if account.Currency != currency {
		log.Warnf(c, "[savings_goals.checkSavingsGoalAccount] account \"id:%d\" currency \"%s\" does not match savings goal currency \"%s\" for user \"uid:%d\"", accountId, account.Currency, currency, uid)
		return errs.ErrSavingsGoalAccountCurrencyNotMatch
	}

	return nil
}

func (a *SavingsGoalsApi) getTransactionResponseListOfSavingsGoal(c *core.WebContext, user *models.User, transactions []*models.Transaction) (models.TransactionInfoResponseSlice, error) {
	clientTimezone, err := c.GetClientTimezone()

	if err != nil {
		return nil, errs.ErrClientTimezoneOffsetInvalid
	}

	allAccountIds := make([]int64, 0, len(transactions)*2)

	for i := 0; i < len(transactions); i++ {
		transaction := transactions[i]
		allAccountIds = append(allAccountIds, transaction.AccountId)

		if transaction.RelatedAccountId != 0 {
			allAccountIds = append(allAccountIds, transaction.RelatedAccountId)
		}
	}

	allAccountIds = utils.ToUniqueInt64Slice(allAccountIds)

	accountMap, err := a.accounts.GetAccountsByAccountIds(c, user.Uid, allAccountIds)

	if err != nil {
		return nil, err
	}

	transactionIds := make([]int64, 0, len(transactions))
	for i := 0; i < len(transactions); i++ {
		transactionIds = append(transactionIds, transactions[i].TransactionId)
	}

	allTransactionTagIds, err := a.tags.GetAllTagIdsOfTransactions(c, user.Uid, transactionIds)

	if err != nil {
		return nil, err
	}

	result := make(models.TransactionInfoResponseSlice, len(transactions))

	for i := 0; i < len(transactions); i++ {
		transaction := transactions[i]

		if transaction.Type == models.TRANSACTION_DB_TYPE_TRANSFER_IN {
			transaction = services.Transactions.GetRelatedTransferTransaction(transaction)
		}

		transactionEditable := transaction.IsEditable(user, clientTimezone, accountMap[transaction.AccountId], accountMap[transaction.RelatedAccountId])
		transactionTagIds := allTransactionTagIds[transaction.TransactionId]
		result[i] = transaction.ToTransactionInfoResponse(transactionTagIds, transactionEditable)

		if sourceAccount := accountMap[transaction.AccountId]; sourceAccount != nil {
			result[i].SourceAccount = sourceAccount.ToAccountInfoResponse()
		}

		if destinationAccount := accountMap[transaction.RelatedAccountId]; destinationAccount != nil {
			result[i].DestinationAccount = destinationAccount.ToAccountInfoResponse()
		}
	}

	return result, nil
}

func (a *SavingsGoalsApi) createNewSavingsGoalModel(uid int64, goalCreateReq *models.SavingsGoalCreateRequest, targetAmount int64, initialAmount int64, order int32) *models.SavingsGoal {
	goal := &models.SavingsGoal{
		Uid:          uid,
		Name:         goalCreateReq.Name,
		Description:  goalCreateReq.Description,
		TargetAmount: targetAmount,
		InitialAmount: initialAmount,
		Currency:     goalCreateReq.Currency,
		TargetDate:   0,
		AccountId:    goalCreateReq.AccountId,
		Status:       models.SAVINGS_GOAL_STATUS_ACTIVE,
		DisplayOrder: order,
	}

	if goalCreateReq.TargetDate != nil {
		goal.TargetDate = *goalCreateReq.TargetDate
	}

	return goal
}
