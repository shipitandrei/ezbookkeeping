<template>
    <f7-page :ptr="true" @ptr:refresh="reload" @page:afterin="onPageAfterIn">
        <f7-navbar>
            <f7-nav-left :back-link="tt('Back')"></f7-nav-left>
            <f7-nav-title :title="currentGoal ? currentGoal.name : tt('Savings Goal')"></f7-nav-title>
            <f7-nav-right :class="{ 'navbar-compact-icons': true }">
                <f7-link icon-f7="ellipsis" :aria-label="tt('More')" @click="showMoreActionSheet = true"></f7-link>
            </f7-nav-right>
        </f7-navbar>

        <f7-block strong class="savings-goal-hero" v-if="currentGoal">
            <div class="savings-goal-eyebrow">{{ tt('pageSpecific.savingsGoalListPage.savedAmount') }}</div>
            <div class="savings-goal-hero-amount">{{ goalSavedAmountDisplay }}</div>
            <div class="savings-goal-hero-target" v-if="currentGoal.numericTargetAmount > 0">
                {{ tt('pageSpecific.savingsGoalDetailPage.ofTarget', { target: goalTargetAmountDisplay }) }}
            </div>

            <div class="savings-goal-track">
                <div class="savings-goal-track-fill" :style="{ width: goalTrackPercent + '%' }"></div>
                <div class="savings-goal-track-marker" :style="{ left: goalTrackPercent + '%' }">
                    <span>{{ currentGoal.completionPercent }}%</span>
                </div>
                <f7-icon f7="flag_fill" class="savings-goal-track-flag" v-if="currentGoal.completionPercent < 100"></f7-icon>
            </div>

            <div class="savings-goal-hero-description" v-if="currentGoal.description">{{ currentGoal.description }}</div>

            <div class="savings-goal-hero-facts">
                <div class="savings-goal-fact">
                    <f7-icon f7="creditcard"></f7-icon>
                    <span class="savings-goal-fact-label">{{ tt('pageSpecific.savingsGoalEditPage.linkedAccount') }}</span>
                    <span class="savings-goal-fact-value">{{ linkedAccountName }}</span>
                </div>
                <div class="savings-goal-fact" v-if="currentGoal.numericTargetAmount > 0">
                    <f7-icon f7="flag"></f7-icon>
                    <span class="savings-goal-fact-label">{{ tt('pageSpecific.savingsGoalDetailPage.remainingAmount') }}</span>
                    <span class="savings-goal-fact-value">{{ goalRemainingAmountDisplay }}</span>
                </div>
                <div class="savings-goal-fact" v-if="currentGoal.targetDate">
                    <f7-icon f7="calendar"></f7-icon>
                    <span class="savings-goal-fact-label">{{ tt('pageSpecific.savingsGoalEditPage.targetDate') }}</span>
                    <span class="savings-goal-fact-value">{{ targetDateDisplay }}</span>
                </div>
            </div>

            <f7-chip class="savings-goal-archived-chip margin-top" color="orange" :text="tt('Archived')" v-if="currentGoal.archived"></f7-chip>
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

    </f7-page>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue';
import type { Router } from 'framework7/types';

import { useI18n } from '@/locales/helpers.ts';
import { useI18nUIComponents, showLoading, hideLoading } from '@/lib/ui/mobile.ts';

import { useAccountsStore } from '@/stores/account.ts';
import { useSavingsGoalsStore } from '@/stores/savingsGoal.ts';

import { TextDirection } from '@/core/text.ts';
import { TransactionType } from '@/core/transaction.ts';
import type { TransactionInfoResponse } from '@/models/transaction.ts';
import type { SavingsGoal } from '@/models/savings_goal.ts';

import { parseDateTimeFromUnixTimeWithTimezoneOffset, getTimezoneOffsetMinutes } from '@/lib/datetime.ts';

import services from '@/lib/services.ts';
import { parseBigDecimal } from '@/lib/numeral.ts';

const props = defineProps<{
    f7route: Router.Route;
    f7router: Router.Router;
}>();

const { tt, formatAmountToLocalizedNumeralsWithCurrency, formatDateTimeToLongDate, getCurrentLanguageTextDirection } = useI18n();
const { showToast, routeBackOnError } = useI18nUIComponents();

const accountsStore = useAccountsStore();
const savingsGoalsStore = useSavingsGoalsStore();

const goalId = ref<string>('');
const loadingTransactions = ref<boolean>(false);
const loadingError = ref<unknown | null>(null);

const transactions = ref<TransactionInfoResponse[]>([]);
const transactionTotalCount = ref<number>(0);
const transactionPage = ref<number>(0);
const hasMoreTransactions = ref<boolean>(false);

const showMoreActionSheet = ref<boolean>(false);
const showDeleteActionSheet = ref<boolean>(false);
const textDirection = computed<TextDirection>(() => getCurrentLanguageTextDirection());

const currentGoal = computed<SavingsGoal | null>(() => savingsGoalsStore.allSavingsGoalsMap[goalId.value] || null);
const linkedAccountName = computed<string>(() => {
    if (!currentGoal.value) {
        return '';
    }

    const account = accountsStore.allAccountsMap[currentGoal.value.accountId];
    return account ? account.name : tt('pageSpecific.savingsGoalDetailPage.accountNotFound');
});
const goalTrackPercent = computed<number>(() => currentGoal.value ? Math.max(0, Math.min(100, currentGoal.value.completionPercent)) : 0);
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
.savings-goal-hero {
    padding: 20px 16px 16px;
}

.savings-goal-eyebrow {
    font-size: 11px;
    font-weight: 700;
    letter-spacing: 0.08em;
    text-transform: uppercase;
    color: var(--f7-list-item-footer-text-color);
}

.savings-goal-hero-amount {
    margin-top: 4px;
    font-size: 38px;
    font-weight: 700;
    line-height: 1.15;
    letter-spacing: -0.02em;
}

.savings-goal-hero-target {
    margin-top: 2px;
    font-size: 15px;
    color: var(--f7-list-item-footer-text-color);
}

.savings-goal-track {
    position: relative;
    height: 10px;
    margin: 34px 12px 28px;
    border-radius: 5px;
    background: rgba(150, 150, 150, 0.28);
}

.savings-goal-track-fill {
    position: absolute;
    inset: 0 auto 0 0;
    border-radius: 5px;
    background: var(--f7-theme-color);
}

.savings-goal-track-marker {
    position: absolute;
    top: 50%;
    width: 22px;
    height: 22px;
    margin-left: -11px;
    margin-top: -11px;
    border-radius: 50%;
    border: 3px solid var(--f7-block-strong-bg-color);
    background: var(--f7-theme-color);
    box-shadow: 0 2px 8px rgba(0, 0, 0, 0.3);
}

.savings-goal-track-marker span {
    position: absolute;
    bottom: 30px;
    left: 50%;
    transform: translateX(-50%);
    font-size: 14px;
    font-weight: 700;
    color: var(--f7-theme-color);
    white-space: nowrap;
}

.savings-goal-track-flag {
    position: absolute;
    top: -19px;
    right: -5px;
    font-size: 22px;
    color: var(--f7-theme-color);
}

.savings-goal-hero-description {
    margin-top: 4px;
    font-size: 14px;
    font-style: italic;
    text-align: center;
    color: var(--f7-list-item-footer-text-color);
}

.savings-goal-hero-facts {
    margin-top: 20px;
    padding-top: 8px;
    border-top: 1px solid var(--f7-list-item-border-color);
}

.savings-goal-fact {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 8px 0;
    font-size: 15px;
}

.savings-goal-fact i {
    width: 22px;
    font-size: 20px;
    text-align: center;
    color: var(--f7-theme-color);
}

.savings-goal-fact-label {
    color: var(--f7-list-item-footer-text-color);
}

.savings-goal-fact-value {
    margin-left: auto;
    font-weight: 600;
    text-align: right;
}

.savings-goal-archived-chip {
    margin-left: 0;
}
</style>
