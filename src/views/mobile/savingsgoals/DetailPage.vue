<template>
    <f7-page :ptr="true" @ptr:refresh="reload" @page:afterin="onPageAfterIn">
        <f7-navbar>
            <f7-nav-left :back-link="tt('Back')"></f7-nav-left>
            <f7-nav-title :title="currentGoal ? currentGoal.name : tt('Savings Goal')"></f7-nav-title>
            <f7-nav-right :class="{ 'navbar-compact-icons': true }">
                <f7-link icon-f7="ellipsis" :aria-label="tt('More')" @click="showMoreActionSheet = true"></f7-link>
            </f7-nav-right>
        </f7-navbar>

        <f7-block strong class="savings-goal-detail-header" v-if="currentGoal">
            <div class="savings-goal-detail-amounts">
                <div class="ebk-large-amount">{{ goalSavedAmountDisplay }}</div>
                <div class="savings-goal-detail-target text-color-gray" v-if="currentGoal.numericTargetAmount > 0">
                    {{ tt('pageSpecific.savingsGoalDetailPage.ofTarget', { target: goalTargetAmountDisplay }) }}
                </div>
            </div>
            <f7-progressbar class="savings-goal-progressbar" :progress="currentGoal.completionPercent"></f7-progressbar>
            <div class="savings-goal-detail-percent text-align-center text-color-gray">{{ currentGoal.completionPercent }}%</div>

            <div class="savings-goal-detail-info display-flex justify-content-center text-color-gray" v-if="currentGoal.description">
                <span class="text-align-center">{{ currentGoal.description }}</span>
            </div>

            <f7-list strong inset dividers class="savings-goal-detail-info-list">
                <f7-list-item :header="tt('pageSpecific.savingsGoalEditPage.linkedAccount')" :title="linkedAccountName"></f7-list-item>
                <f7-list-item :header="tt('pageSpecific.savingsGoalDetailPage.accountBalance')" :title="linkedAccountBalanceDisplay"></f7-list-item>
                <f7-list-item :header="tt('pageSpecific.savingsGoalDetailPage.remainingAmount')" :title="goalRemainingAmountDisplay" v-if="currentGoal.numericTargetAmount > 0"></f7-list-item>
                <f7-list-item :header="tt('pageSpecific.savingsGoalEditPage.targetDate')" :title="targetDateDisplay" v-if="currentGoal.targetDate"></f7-list-item>
            </f7-list>

            <div class="display-flex">
                <f7-button class="w-100" large fill color="primary" :class="{ 'disabled': updating }" @click="showContributionSheet(true)">{{ tt('pageSpecific.savingsGoalDetailPage.addContribution') }}</f7-button>
            </div>
            <div class="display-flex margin-top-half">
                <f7-button class="w-100" large fill color="orange" :class="{ 'disabled': updating }" @click="showContributionSheet(false)">{{ tt('pageSpecific.savingsGoalDetailPage.addWithdrawal') }}</f7-button>
            </div>
            <div class="display-flex margin-top-half" v-if="canUseAccountBalanceAsSavedAmount">
                <f7-button class="w-100" large outline color="primary" :class="{ 'disabled': updating }" @click="useAccountBalanceAsSavedAmount">{{ tt('pageSpecific.savingsGoalDetailPage.useAccountBalanceAsSavedAmount') }}</f7-button>
            </div>
        </f7-block>

        <f7-block-title>{{ tt('pageSpecific.savingsGoalDetailPage.contributions') }}</f7-block-title>

        <div class="skeleton-text" v-if="loadingTransactions">
            <f7-list strong inset dividers class="margin-vertical">
                <f7-list-item :key="itemIdx" v-for="itemIdx in [ 1, 2, 3 ]" title="Transaction" after="0.00"></f7-list-item>
            </f7-list>
        </div>

        <f7-list strong inset dividers class="margin-vertical" v-else-if="!transactions || transactions.length < 1">
            <f7-list-item :title="tt('pageSpecific.savingsGoalDetailPage.noContributions')"></f7-list-item>
        </f7-list>

        <f7-list strong inset dividers class="margin-vertical" v-else>
            <f7-list-item swipeout
                          class="savings-goal-transaction-list-item"
                          :id="'savings_goal_transaction_' + transaction.id"
                          :key="transaction.id"
                          v-for="transaction in transactions"
            >
                <template #media>
                    <f7-icon :f7="transaction.type === TransactionType.Expense ? 'arrow_down' : 'arrow_up'"></f7-icon>
                </template>

                <template #title>
                    <span>{{ getTransactionTitle(transaction) }}</span>
                    <div class="item-footer" v-if="transaction.comment">{{ transaction.comment }}</div>
                </template>

                <template #after>
                    <span :class="getTransactionAmountColorClass(transaction)">{{ getTransactionAmountDisplay(transaction) }}</span>
                    <div class="item-footer">{{ getTransactionDateDisplay(transaction) }}</div>
                </template>

                <f7-swipeout-actions :left="textDirection === TextDirection.RTL"
                                     :right="textDirection === TextDirection.LTR">
                    <f7-swipeout-button color="gray" close :text="tt('pageSpecific.savingsGoalDetailPage.unlink')" @click="unlink(transaction)"></f7-swipeout-button>
                </f7-swipeout-actions>
            </f7-list-item>

            <f7-list-button :title="tt('pageSpecific.savingsGoalDetailPage.loadMore')" v-if="hasMoreTransactions" @click="loadMoreTransactions"></f7-list-button>
        </f7-list>

        <f7-actions close-by-outside-click close-on-escape :opened="showMoreActionSheet" @actions:closed="showMoreActionSheet = false" v-if="currentGoal">
            <f7-actions-group>
                <f7-actions-button @click="editGoal">{{ tt('Edit') }}</f7-actions-button>
                <f7-actions-button @click="archiveGoal(!currentGoal.archived)">{{ currentGoal.archived ? tt('Unarchive') : tt('Archive') }}</f7-actions-button>
            </f7-actions-group>
            <f7-actions-group>
                <f7-actions-button color="red" @click="removeGoal()">{{ tt('Delete') }}</f7-actions-button>
            </f7-actions-group>
            <f7-actions-group>
                <f7-actions-button bold close>{{ tt('Cancel') }}</f7-actions-button>
            </f7-actions-group>
        </f7-actions>

        <f7-actions close-by-outside-click close-on-escape :opened="showDeleteActionSheet" @actions:closed="showDeleteActionSheet = false">
            <f7-actions-group>
                <f7-actions-label>{{ tt('pageSpecific.savingsGoalListPage.deleteGoalConfirmTip') }}</f7-actions-label>
                <f7-actions-button color="red" @click="removeGoal(true)">{{ tt('Delete') }}</f7-actions-button>
            </f7-actions-group>
            <f7-actions-group>
                <f7-actions-button bold close>{{ tt('Cancel') }}</f7-actions-button>
            </f7-actions-group>
        </f7-actions>

        <f7-sheet style="height: auto" :opened="showSheet" @sheet:closed="showSheet = false" v-if="currentGoal">
            <f7-toolbar>
                <div class="display-flex justify-content-center w-100">
                    <span class="font-weight-bold">{{ isContribution ? tt('pageSpecific.savingsGoalDetailPage.addContribution') : tt('pageSpecific.savingsGoalDetailPage.addWithdrawal') }}</span>
                </div>
            </f7-toolbar>
            <f7-page-content>
                <f7-list strong inset dividers>
                    <f7-list-item
                        link="#" no-chevron
                        class="list-item-with-header-and-title"
                        :header="tt('Amount')"
                        :title="sheetAmountDisplay"
                        @click="showSheetAmountPad = true"
                    >
                        <number-pad-sheet :min-value="1"
                                          :max-value="TRANSACTION_MAX_AMOUNT"
                                          :currency="currentGoal.currency"
                                          v-model:show="showSheetAmountPad"
                                          v-model="sheetAmount">
                        </number-pad-sheet>
                    </f7-list-item>

                    <f7-list-item
                        class="list-item-with-header-and-title"
                        link="#" no-chevron
                        :header="isContribution ? tt('From Account') : tt('To Account')"
                        :title="otherAccountName"
                        @click="showOtherAccountSheet = true"
                    >
                        <two-column-list-item-selection-sheet primary-key-field="id" primary-value-field="category"
                                                              primary-title-field="name" primary-footer-field="displayBalance"
                                                              primary-icon-field="icon" primary-icon-type-field="iconType" primary-icon-type="account"
                                                              primary-sub-items-field="accounts"
                                                              :primary-title-i18n="true"
                                                              secondary-key-field="id" secondary-value-field="id"
                                                              secondary-title-field="name" secondary-footer-field="displayBalance"
                                                              secondary-icon-field="icon" secondary-icon-type-field="iconType" secondary-icon-type="account" secondary-color-field="color"
                                                              :enable-filter="true" :filter-placeholder="tt('Find account')" :filter-no-items-text="tt('No available account')"
                                                              :items="allVisibleCategorizedAccounts"
                                                              v-model:show="showOtherAccountSheet"
                                                              v-model="otherAccountId">
                        </two-column-list-item-selection-sheet>
                    </f7-list-item>

                    <f7-list-input
                        type="text"
                        autocomplete="off"
                        clear-button
                        :label="tt('Comment')"
                        :placeholder="tt('Comment')"
                        v-model:value="sheetComment"
                    ></f7-list-input>
                </f7-list>

                <f7-block class="display-flex justify-content-center">
                    <f7-button class="w-100" large fill color="primary" :class="{ 'disabled': updating }" @click="saveContribution">{{ tt('Save') }}</f7-button>
                </f7-block>
            </f7-page-content>
        </f7-sheet>
    </f7-page>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue';
import type { Router } from 'framework7/types';

import { useI18n } from '@/locales/helpers.ts';
import { useI18nUIComponents, showLoading, hideLoading } from '@/lib/ui/mobile.ts';

import { useAccountsStore } from '@/stores/account.ts';
import { useTransactionCategoriesStore } from '@/stores/transactionCategory.ts';
import { useTransactionsStore } from '@/stores/transaction.ts';
import { useSavingsGoalsStore } from '@/stores/savingsGoal.ts';

import { TextDirection } from '@/core/text.ts';
import { TransactionType } from '@/core/transaction.ts';
import { CategoryType } from '@/core/category.ts';
import type { TransactionInfoResponse } from '@/models/transaction.ts';
import type { SavingsGoal } from '@/models/savings_goal.ts';

import { TRANSACTION_MAX_AMOUNT } from '@/consts/transaction.ts';

import { parseDateTimeFromUnixTimeWithTimezoneOffset, getTimezoneOffsetMinutes, getBrowserTimezoneOffsetMinutes } from '@/lib/datetime.ts';

import services from '@/lib/services.ts';
import { parseBigDecimal } from '@/lib/numeral.ts';

const props = defineProps<{
    f7route: Router.Route;
    f7router: Router.Router;
}>();

const { tt, formatAmountToLocalizedNumeralsWithCurrency, formatDateTimeToLongDate, getCurrentLanguageTextDirection } = useI18n();
const { showToast, showAlert, routeBackOnError } = useI18nUIComponents();

const accountsStore = useAccountsStore();
const transactionCategoriesStore = useTransactionCategoriesStore();
const transactionsStore = useTransactionsStore();
const savingsGoalsStore = useSavingsGoalsStore();

const goalId = ref<string>('');
const loadingTransactions = ref<boolean>(false);
const loadingError = ref<unknown | null>(null);
const updating = ref<boolean>(false);

const transactions = ref<TransactionInfoResponse[]>([]);
const transactionTotalCount = ref<number>(0);
const transactionPage = ref<number>(0);
const hasMoreTransactions = ref<boolean>(false);

const showMoreActionSheet = ref<boolean>(false);
const showDeleteActionSheet = ref<boolean>(false);
const showSheet = ref<boolean>(false);
const showSheetAmountPad = ref<boolean>(false);
const showOtherAccountSheet = ref<boolean>(false);

const isContribution = ref<boolean>(true);
const sheetAmount = ref<number>(0);
const otherAccountId = ref<string>('');
const sheetComment = ref<string>('');

const textDirection = computed<TextDirection>(() => getCurrentLanguageTextDirection());

const currentGoal = computed<SavingsGoal | null>(() => savingsGoalsStore.allSavingsGoalsMap[goalId.value] || null);
const linkedAccountName = computed<string>(() => {
    if (!currentGoal.value) {
        return '';
    }

    const account = accountsStore.allAccountsMap[currentGoal.value.accountId];
    return account ? account.name : tt('pageSpecific.savingsGoalDetailPage.accountNotFound');
});
const linkedAccountBalance = computed<number>(() => {
    if (!currentGoal.value) {
        return 0;
    }

    const account = accountsStore.allAccountsMap[currentGoal.value.accountId];
    return account ? (account.numericBalance || 0) : 0;
});
const linkedAccountBalanceDisplay = computed<string>(() => currentGoal.value ? formatAmountToLocalizedNumeralsWithCurrency(parseBigDecimal(linkedAccountBalance.value), currentGoal.value.currency) : '');
const accountBalanceInitialAmount = computed<number>(() => {
    if (!currentGoal.value) {
        return 0;
    }

    const linkedAmount = currentGoal.value.numericSavedAmount - currentGoal.value.numericInitialAmount;
    return Math.max(0, linkedAccountBalance.value - linkedAmount);
});
const canUseAccountBalanceAsSavedAmount = computed<boolean>(() => !!currentGoal.value && !currentGoal.value.archived && accountBalanceInitialAmount.value !== currentGoal.value.numericInitialAmount);
const goalSavedAmountDisplay = computed<string>(() => currentGoal.value ? formatAmountToLocalizedNumeralsWithCurrency(parseBigDecimal(currentGoal.value.numericSavedAmount), currentGoal.value.currency) : '');
const goalTargetAmountDisplay = computed<string>(() => currentGoal.value ? formatAmountToLocalizedNumeralsWithCurrency(parseBigDecimal(currentGoal.value.numericTargetAmount), currentGoal.value.currency) : '');
const goalRemainingAmountDisplay = computed<string>(() => currentGoal.value ? formatAmountToLocalizedNumeralsWithCurrency(parseBigDecimal(currentGoal.value.numericTargetAmount - currentGoal.value.numericSavedAmount), currentGoal.value.currency) : '');
const targetDateDisplay = computed<string>(() => {
    if (!currentGoal.value || !currentGoal.value.targetDate) {
        return '';
    }

    const dateTime = parseDateTimeFromUnixTimeWithTimezoneOffset(currentGoal.value.targetDate, getTimezoneOffsetMinutes(currentGoal.value.targetDate));
    return formatDateTimeToLongDate(dateTime);
});
const sheetAmountDisplay = computed<string>(() => formatAmountToLocalizedNumeralsWithCurrency(parseBigDecimal(sheetAmount.value), currentGoal.value?.currency || ''));
const otherAccountName = computed<string>(() => {
    const account = accountsStore.allAccountsMap[otherAccountId.value];
    return account ? account.name : tt('pageSpecific.savingsGoalDetailPage.selectAccount');
});
const allVisibleCategorizedAccounts = computed(() => accountsStore.allCategorizedAccountsMap);

function getTransactionTitle(transaction: TransactionInfoResponse): string {
    if (transaction.sourceAccountId === (currentGoal.value?.accountId || '')) {
        return tt('pageSpecific.savingsGoalDetailPage.toAccount', { account: accountsStore.allAccountsMap[transaction.destinationAccountId]?.name || '' });
    } else {
        return tt('pageSpecific.savingsGoalDetailPage.fromAccount', { account: accountsStore.allAccountsMap[transaction.sourceAccountId]?.name || '' });
    }
}

function isTransactionContribution(transaction: TransactionInfoResponse): boolean {
    return transaction.destinationAccountId === (currentGoal.value?.accountId || '');
}

function getTransactionAmountDisplay(transaction: TransactionInfoResponse): string {
    const amount = isTransactionContribution(transaction) ? transaction.sourceAmount : -transaction.sourceAmount;
    return formatAmountToLocalizedNumeralsWithCurrency(parseBigDecimal(amount), currentGoal.value?.currency || '');
}

function getTransactionAmountColorClass(transaction: TransactionInfoResponse): string {
    return isTransactionContribution(transaction) ? 'text-color-green' : 'text-color-red';
}

function getTransactionDateDisplay(transaction: TransactionInfoResponse): string {
    const dateTime = parseDateTimeFromUnixTimeWithTimezoneOffset(transaction.time, getTimezoneOffsetMinutes(transaction.time));
    return formatDateTimeToLongDate(dateTime);
}

function loadGoalTransactions(force: boolean): void {
    if (!currentGoal.value) {
        return;
    }

    loadingTransactions.value = true;

    services.getSavingsGoalTransactions({
        savingsGoalId: currentGoal.value.id,
        page: transactionPage.value,
        count: TRANSACTION_PAGE_COUNT
    }).then(response => {
        const data = response.data;

        if (!data || !data.success || !data.result) {
            loadingTransactions.value = false;
            showToast('Unable to retrieve transactions');
            return;
        }

        if (force || transactionPage.value === 0) {
            transactions.value = data.result.items || [];
        } else {
            transactions.value = transactions.value.concat(data.result.items || []);
        }

        if (data.result.totalCount) {
            transactionTotalCount.value = data.result.totalCount;
        }

        hasMoreTransactions.value = transactions.value.length < transactionTotalCount.value;
        loadingTransactions.value = false;
    }).catch(error => {
        loadingTransactions.value = false;

        if (!error.processed) {
            showToast(error.message || error);
        }
    });
}

function loadMoreTransactions(): void {
    transactionPage.value++;
    loadGoalTransactions(false);
}

function reload(done?: () => void): void {
    savingsGoalsStore.loadAllSavingsGoals({ force: true }).then(() => {
        transactionPage.value = 0;
        loadGoalTransactions(true);
        done?.();
    }).catch(error => {
        done?.();

        if (!error.processed) {
            showToast(error.message || error);
        }
    });
}

function showContributionSheet(contribution: boolean): void {
    if (!currentGoal.value) {
        return;
    }

    if (currentGoal.value.archived) {
        showAlert(tt('pageSpecific.savingsGoalDetailPage.cannotModifyArchivedGoal'));
        return;
    }

    isContribution.value = contribution;
    sheetAmount.value = 0;
    sheetComment.value = '';
    otherAccountId.value = '';
    showSheet.value = true;
}

function saveContribution(): void {
    if (!currentGoal.value) {
        return;
    }

    if (!sheetAmount.value || sheetAmount.value === 0) {
        showToast(tt('pageSpecific.savingsGoalEditPage.inputTargetAmount'));
        return;
    }

    if (!otherAccountId.value) {
        showToast(tt('pageSpecific.savingsGoalDetailPage.selectAccount'));
        return;
    }

    const transferCategoryId = findFirstTransferCategoryId();

    if (!transferCategoryId) {
        showToast(tt('pageSpecific.savingsGoalDetailPage.noTransferCategory'));
        return;
    }

    updating.value = true;
    showLoading(() => updating.value);

    const goalAccount = currentGoal.value.accountId;
    const otherAccount = otherAccountId.value;

    services.addTransaction({
        type: TransactionType.Transfer,
        categoryId: transferCategoryId,
        time: Math.floor(Date.now() / 1000),
        utcOffset: getBrowserTimezoneOffsetMinutes(Math.floor(Date.now() / 1000)),
        sourceAccountId: isContribution.value ? otherAccount : goalAccount,
        destinationAccountId: isContribution.value ? goalAccount : otherAccount,
        sourceAmount: Math.abs(sheetAmount.value),
        destinationAmount: Math.abs(sheetAmount.value),
        hideAmount: false,
        tagIds: [],
        pictureIds: [],
        comment: sheetComment.value,
        savingsGoalId: currentGoal.value.id,
        clientSessionId: 'sgt_' + Date.now().toString(36) + '_' + Math.random().toString(36).substring(2, 10)
    }).then(response => {
        const data = response.data;

        updating.value = false;
        hideLoading();

        if (!data || !data.success || !data.result) {
            showToast('Unable to add transaction');
            return;
        }

        transactionsStore.updateStoreInvalidState({
            reconciliationStatement: true,
            accountList: true,
            overview: true,
            statistics: true,
            explorer: true
        });

        showSheet.value = false;
        transactionPage.value = 0;
        loadGoalTransactions(true);

        savingsGoalsStore.loadAllSavingsGoals({ force: true }).catch(() => {
            //
        });
    }).catch(error => {
        updating.value = false;
        hideLoading();

        if (!error.processed) {
            showToast(error.message || error);
        }
    });
}

function findFirstTransferCategoryId(): string {
    const transferCategories = transactionCategoriesStore.allTransactionCategories[CategoryType.Transfer];

    if (!transferCategories || transferCategories.length < 1) {
        return '';
    }

    for (const category of transferCategories) {
        if (category.hidden) {
            continue;
        }

        if (category.subCategories && category.subCategories.length > 0) {
            for (const subCategory of category.subCategories) {
                if (!subCategory.hidden) {
                    return subCategory.id;
                }
            }
        }
    }

    return '';
}

function unlink(transaction: TransactionInfoResponse): void {
    showLoading();

    services.unlinkSavingsGoalTransaction({
        transactionId: transaction.id
    }).then(response => {
        hideLoading();
        const data = response.data;

        if (!data || !data.success || !data.result) {
            showToast('Unable to unlink this transaction');
            return;
        }

        transactionPage.value = 0;
        loadGoalTransactions(true);

        savingsGoalsStore.loadAllSavingsGoals({ force: true }).catch(() => {
            //
        });
    }).catch(error => {
        hideLoading();

        if (!error.processed) {
            showToast(error.message || error);
        }
    });
}

function editGoal(): void {
    if (!currentGoal.value) {
        return;
    }

    props.f7router.navigate('/savings_goals/edit?id=' + currentGoal.value.id);
}

function archiveGoal(archived: boolean): void {
    if (!currentGoal.value) {
        return;
    }

    showLoading();

    savingsGoalsStore.archiveSavingsGoal({
        goal: currentGoal.value,
        archived: archived
    }).then(() => {
        hideLoading();
        showMoreActionSheet.value = false;
    }).catch(error => {
        hideLoading();

        if (!error.processed) {
            showToast(error.message || error);
        }
    });
}

function useAccountBalanceAsSavedAmount(): void {
    if (!currentGoal.value || updating.value) {
        return;
    }

    const updatedGoal = currentGoal.value.clone();
    updatedGoal.numericInitialAmount = accountBalanceInitialAmount.value;

    updating.value = true;
    showLoading(() => updating.value);

    savingsGoalsStore.saveSavingsGoal({
        goal: updatedGoal
    }).then(() => {
        updating.value = false;
        hideLoading();
    }).catch(error => {
        updating.value = false;
        hideLoading();

        if (!error.processed) {
            showToast(error.message || error);
        }
    });
}

function removeGoal(confirm = false): void {
    if (!currentGoal.value) {
        return;
    }

    if (!confirm) {
        showMoreActionSheet.value = false;
        showDeleteActionSheet.value = true;
        return;
    }

    showDeleteActionSheet.value = false;
    showLoading();

    savingsGoalsStore.deleteSavingsGoal({
        goal: currentGoal.value
    }).then(() => {
        hideLoading();
        props.f7router.back();
    }).catch(error => {
        hideLoading();

        if (!error.processed) {
            showToast(error.message || error);
        }
    });
}

function onPageAfterIn(): void {
    if (savingsGoalsStore.savingsGoalListStateInvalid) {
        savingsGoalsStore.loadAllSavingsGoals({ force: false }).then(() => {
            transactionPage.value = 0;
            loadGoalTransactions(true);
        }).catch(error => {
            if (!error.processed) {
                showToast(error.message || error);
            }
        });
    }

    routeBackOnError(props.f7router, loadingError);
}

function init(): void {
    const query = props.f7route.query;

    if (query['id']) {
        goalId.value = query['id'];
    }

    accountsStore.loadAllAccounts({ force: false }).catch(() => {
        //
    });

    transactionCategoriesStore.loadAllCategories({ force: false }).catch(() => {
        //
    });

    if (savingsGoalsStore.savingsGoalListStateInvalid) {
        savingsGoalsStore.loadAllSavingsGoals({ force: false }).then(() => {
            loadGoalTransactions(true);
        }).catch(error => {
            if (!error.processed) {
                showToast(error.message || error);
            }
        });
    } else {
        loadGoalTransactions(true);
    }
}

const TRANSACTION_PAGE_COUNT = 20;

init();
</script>

<style>
.savings-goal-detail-header {
    text-align: center;
}

.savings-goal-detail-target {
    margin-top: 4px;
}

.savings-goal-detail-percent {
    margin-top: 8px;
}

.savings-goal-progressbar {
    margin-top: 12px;
    height: 8px;
}

.savings-goal-detail-info {
    margin-top: 12px;
}

.savings-goal-detail-info-list {
    margin-top: 12px;
    text-align: start;
}
</style>
